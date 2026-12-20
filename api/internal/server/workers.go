package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"syncgame/api/internal/game"
	"syncgame/api/internal/store"
	"syncgame/api/internal/wa"
)

// RunSender drains the outbox. Messages to different players go out in
// parallel (both phones get GO at the same moment); messages to one player
// keep their order.
func (s *Server) RunSender(ctx context.Context) {
	poll := time.NewTicker(250 * time.Millisecond)
	defer poll.Stop()
	for ctx.Err() == nil {
		batch, err := s.Store.ClaimOutbox(ctx, 50)
		if err != nil {
			s.Log.Error("claim outbox", "err", err)
		}
		if len(batch) == 0 {
			select {
			case <-ctx.Done():
			case <-s.Store.Wake:
			case <-poll.C:
			}
			continue
		}
		byPhone := map[string][]store.Outgoing{}
		var order []string
		for _, o := range batch {
			if _, seen := byPhone[o.To]; !seen {
				order = append(order, o.To)
			}
			byPhone[o.To] = append(byPhone[o.To], o)
		}
		var wg sync.WaitGroup
		for _, phone := range order {
			msgs := byPhone[phone]
			wg.Go(func() {
				for _, o := range msgs {
					// Remember numbered options so a reply like "2" can be understood.
					if ids := wa.OptionIDs(o.Msg); len(ids) > 0 {
						if err := s.Store.SaveMenu(ctx, o.To, ids); err != nil {
							s.Log.Warn("save menu", "err", err)
						}
					}
					sendCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
					start := time.Now()
					id, err := s.Sender.Send(sendCtx, o.To, o.Msg)
					cancel()
					took := time.Since(start).Milliseconds()
					if err != nil {
						s.Log.Warn("send failed", "outbox", o.ID, "attempt", o.Attempts+1, "took_ms", took, "err", err)
						_ = s.Store.MarkFailed(ctx, o.ID, o.Attempts, err.Error())
						return // keep this player's order: later messages wait for the retry
					}
					s.Log.Info("sent", "outbox", o.ID, "took_ms", took)
					_ = s.Store.MarkSent(ctx, o.ID, id)
				}
			})
		}
		wg.Wait()
	}
}

// RunTimers fires due timers (next round, Snap GO, Snap settle).
func (s *Server) RunTimers(ctx context.Context) {
	for ctx.Err() == nil {
		due, err := s.Store.ClaimTimers(ctx, 50)
		if err != nil {
			s.Log.Error("claim timers", "err", err)
		}
		for _, t := range due {
			now := time.Now()
			_, err := s.Store.Update(ctx, t.Room, time.Time{}, func(r *game.Room) (game.Effects, error) {
				return r.Tick(t.Kind, t.Seq, s.Cfg, now, s.rng()), nil
			})
			if err != nil {
				s.Log.Error("timer", "room", t.Room, "kind", t.Kind, "err", err)
			}
		}
		if len(due) > 0 {
			continue
		}
		wait := 250 * time.Millisecond
		if next, ok := s.Store.NextTimer(ctx); ok {
			if d := time.Until(next); d < wait {
				wait = max(d, 5*time.Millisecond)
			}
		}
		select {
		case <-ctx.Done():
		case <-time.After(wait):
		}
	}
}

// Hub fans Postgres NOTIFY events out to live room subscribers, so every
// API instance can push updates whichever instance changed the room.
type Hub struct {
	mu   sync.Mutex
	subs map[string]map[chan struct{}]struct{}
}

func NewHub() *Hub { return &Hub{subs: map[string]map[chan struct{}]struct{}{}} }

func (h *Hub) Subscribe(code string) chan struct{} {
	ch := make(chan struct{}, 1)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.subs[code] == nil {
		h.subs[code] = map[chan struct{}]struct{}{}
	}
	h.subs[code][ch] = struct{}{}
	return ch
}

func (h *Hub) Unsubscribe(code string, ch chan struct{}) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.subs[code], ch)
	if len(h.subs[code]) == 0 {
		delete(h.subs, code)
	}
}

func (h *Hub) Notify(code string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subs[code] {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

// Listen holds one connection on LISTEN room and reconnects if it drops.
func (h *Hub) Listen(ctx context.Context, databaseURL string, log func(string, ...any)) {
	for ctx.Err() == nil {
		conn, err := pgx.Connect(ctx, databaseURL)
		if err == nil {
			_, err = conn.Exec(ctx, "listen room")
		}
		for err == nil {
			var n *pgconn.Notification
			n, err = conn.WaitForNotification(ctx)
			if err == nil {
				h.Notify(n.Payload)
			}
		}
		if conn != nil {
			conn.Close(context.Background())
		}
		if ctx.Err() == nil {
			log("live updates listener reconnecting", "err", err)
			time.Sleep(time.Second)
		}
	}
}

// ---- dev sender ----

// DevSender stores messages for the browser simulator instead of calling
// WhatsApp, then fakes a delivery receipt a moment later.
type DevSender struct{ S *Server }

func (d DevSender) Send(ctx context.Context, to string, m game.Message) (string, error) {
	var b [8]byte
	_, _ = rand.Read(b[:])
	id := "dev-out-" + hex.EncodeToString(b[:])
	if err := d.S.Store.DevLog(ctx, to, "out", m); err != nil {
		return "", err
	}
	go func() {
		time.Sleep(time.Duration(60+b[0]%90) * time.Millisecond)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = d.S.handleStatus(ctx, wa.Status{MessageID: id, Status: "delivered", To: to}, time.Now())
	}()
	return id, nil
}
