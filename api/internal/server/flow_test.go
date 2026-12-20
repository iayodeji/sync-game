package server

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"syncgame/api/internal/game"
	"syncgame/api/internal/store"
	"syncgame/api/internal/wa"
)

// recorder is a Sender that keeps every message per phone.
type recorder struct {
	mu   sync.Mutex
	msgs map[string][]game.Message
	n    int
}

func (r *recorder) Send(_ context.Context, to string, m game.Message) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.n++
	r.msgs[to] = append(r.msgs[to], m)
	return fmt.Sprintf("wamid.%d", r.n), nil
}

func (r *recorder) all(phone string) []game.Message {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]game.Message(nil), r.msgs[phone]...)
}

// waitFor polls until some message to phone satisfies ok.
func (r *recorder) waitFor(t *testing.T, phone string, what string, ok func(game.Message) bool) game.Message {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		for _, m := range r.all(phone) {
			if ok(m) {
				return m
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("%s never received %s; got %+v", phone, what, r.all(phone))
	return game.Message{}
}

func count(r *recorder, phone, substr string) int {
	n := 0
	for _, m := range r.all(phone) {
		if strings.Contains(m.Body, substr) {
			n++
		}
	}
	return n
}

func setup(t *testing.T) (*Server, *recorder) {
	t.Helper()
	url := os.Getenv("SYNC_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set SYNC_TEST_DATABASE_URL to run the database flow tests")
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	st, err := store.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Pool.Close)
	if _, err := st.Pool.Exec(ctx, `truncate rooms, active_players, inbox, outbox, timers, dev_messages, menus restart identity cascade`); err != nil {
		t.Fatal(err)
	}
	rec := &recorder{msgs: map[string][]game.Message{}}
	s := &Server{Store: st, Sender: rec, Cfg: game.Config{BotNumber: "2348000000000", WebURL: "https://sync.test"},
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Hub: NewHub()}
	go s.RunSender(ctx)
	go s.RunTimers(ctx)
	return s, rec
}

var msgN int

func say(t *testing.T, s *Server, from, name, text, reply string) {
	t.Helper()
	msgN++
	in := wa.Inbound{ID: fmt.Sprintf("in-%d-%d", time.Now().UnixNano(), msgN), From: from, Name: name, Text: text, ReplyID: reply}
	if err := s.handleInbound(context.Background(), in, time.Now()); err != nil {
		t.Fatal(err)
	}
}

const tolu, dami = "2348011111111", "2348022222222"

func startGame(t *testing.T, s *Server, rec *recorder) string {
	t.Helper()
	say(t, s, tolu, "Tolu Ade", "hi", "")
	rec.waitFor(t, tolu, "the deck menu", func(m game.Message) bool { return m.Kind == "list" && len(m.Rows) == 10 })
	say(t, s, tolu, "Tolu Ade", "Naija Life", "deck:naija-life")
	invite := rec.waitFor(t, tolu, "an invite", func(m game.Message) bool { return strings.Contains(m.Body, "wa.me/") })
	code := invite.Body[len(invite.Body)-4:]
	say(t, s, dami, "Dami", "JOIN "+code, "")
	for _, p := range []string{tolu, dami} {
		rec.waitFor(t, p, "round 1", func(m game.Message) bool { return m.Kind == "buttons" && strings.Contains(m.Body, "Round 1 of 8") })
		// Messages to one player keep their queue order.
		intro, first := -1, -1
		for i, m := range rec.all(p) {
			if strings.Contains(m.Body, "You're in with") && intro < 0 {
				intro = i
			}
			if strings.Contains(m.Body, "Round 1 of 8") && first < 0 {
				first = i
			}
		}
		if intro < 0 || intro > first {
			t.Fatalf("%s got round 1 before the welcome (welcome %d, round %d)", p, intro, first)
		}
	}
	return code
}

func TestWhatsAppFlowThroughDatabase(t *testing.T) {
	s, rec := setup(t)
	code := startGame(t, s, rec)

	// Duplicate webhook deliveries are ignored.
	in := wa.Inbound{ID: "dup-1", From: tolu, Name: "Tolu", ReplyID: "a:1:0", Text: "Party jollof"}
	for range 3 {
		if err := s.handleInbound(context.Background(), in, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	rec.waitFor(t, tolu, "the guess prompt", func(m game.Message) bool { return strings.Contains(m.Body, "Now guess") })
	say(t, s, dami, "Dami", "Party jollof", "a:1:0")
	rec.waitFor(t, dami, "the guess prompt", func(m game.Message) bool { return strings.Contains(m.Body, "Now guess") })

	// Both guesses land at the same moment: exactly one reveal each.
	var wg sync.WaitGroup
	wg.Go(func() { say(t, s, tolu, "Tolu", "Party jollof", "g:1:0") })
	wg.Go(func() { say(t, s, dami, "Dami", "Home jollof", "g:1:1") })
	wg.Wait()
	for _, p := range []string{tolu, dami} {
		rec.waitFor(t, p, "the reveal", func(m game.Message) bool { return strings.Contains(m.Body, "Round 1 · Reveal") })
	}
	time.Sleep(200 * time.Millisecond)
	if count(rec, tolu, "Round 1 · Reveal") != 1 || count(rec, dami, "Round 1 · Reveal") != 1 {
		t.Fatal("reveal sent more than once")
	}
	if n := count(rec, tolu, "Now guess"); n != 1 {
		t.Fatalf("duplicate webhook produced %d guess prompts", n)
	}
	room, err := s.Store.Room(context.Background(), code)
	if err != nil {
		t.Fatal(err)
	}
	if room.Players[0].Score != 3 || room.Players[1].Score != 1 {
		t.Fatalf("scores %d %d", room.Players[0].Score, room.Players[1].Score)
	}
	if v := NewView(room); v.Players[0].Name != "Tolu" || strings.Contains(fmt.Sprint(v), tolu) {
		t.Fatalf("view leaks or misnames players: %+v", v)
	}

	// The next round starts by itself after the reveal pause.
	rec.waitFor(t, tolu, "round 2", func(m game.Message) bool { return strings.Contains(m.Body, "Round 2 of 8") })

	// Stop ends the game for both and frees them to start again.
	say(t, s, dami, "Dami", "stop", "")
	rec.waitFor(t, tolu, "the end message", func(m game.Message) bool { return strings.Contains(m.Body, "Game ended by Dami") })
	if _, err := s.Store.ActiveRoom(context.Background(), tolu); err != store.ErrNotFound {
		t.Fatalf("Tolu still in a room: %v", err)
	}
}

func TestSnapRoundOverDatabase(t *testing.T) {
	s, rec := setup(t)
	code := startGame(t, s, rec)
	for round := 1; round <= 2; round++ {
		for _, p := range []string{tolu, dami} {
			say(t, s, p, "", "x", fmt.Sprintf("a:%d:0", round))
			say(t, s, p, "", "x", fmt.Sprintf("g:%d:0", round))
		}
		want := fmt.Sprintf("Round %d of 8", round+1)
		rec.waitFor(t, tolu, want, func(m game.Message) bool { return strings.Contains(m.Body, want) })
	}
	// GO arrives 2–6 s after the Snap round starts.
	rec.waitFor(t, dami, "GO", func(m game.Message) bool { return m.Tag == "snap_go" })
	s.handleStatus(context.Background(), wa.Status{MessageID: lastID(t, s, dami), Status: "delivered"}, time.Now())
	say(t, s, dami, "Dami", "!", "")
	say(t, s, tolu, "Tolu", "!", "")
	rec.waitFor(t, tolu, "the snap result", func(m game.Message) bool { return strings.Contains(m.Body, "Snap result") })
	room, _ := s.Store.Room(context.Background(), code)
	snap := room.History[len(room.History)-1]
	if snap.Kind != "snap" || snap.Winner < 0 || snap.Ms[0] == 0 || snap.Ms[1] == 0 {
		t.Fatalf("snap %+v", snap)
	}
}

func lastID(t *testing.T, s *Server, phone string) string {
	t.Helper()
	var id string
	err := s.Store.Pool.QueryRow(context.Background(), `select coalesce(wa_id,'') from outbox where to_phone = $1 and tag = 'snap_go' order by id desc limit 1`, phone).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// TestNumberedRepliesOverDatabase plays with plain-number replies, as players
// do on Rimbra's WhatsApp, which can't show buttons.
func TestNumberedRepliesOverDatabase(t *testing.T) {
	s, rec := setup(t)
	s.TextMode = true
	say(t, s, tolu, "Tolu", "hi", "")
	rec.waitFor(t, tolu, "the deck menu", func(m game.Message) bool { return m.Kind == "list" })
	time.Sleep(100 * time.Millisecond) // menu is saved as the message is sent
	say(t, s, tolu, "Tolu", "2", "")   // 2 = Naija Life
	invite := rec.waitFor(t, tolu, "an invite", func(m game.Message) bool { return strings.Contains(m.Body, "wa.me/") })
	if !strings.Contains(rec.all(tolu)[1].Body, "Naija Life") {
		t.Fatalf("2 did not pick Naija Life: %q", rec.all(tolu)[1].Body)
	}
	code := invite.Body[len(invite.Body)-4:]
	say(t, s, dami, "Dami", "join "+code, "")
	for _, p := range []string{tolu, dami} {
		rec.waitFor(t, p, "round 1", func(m game.Message) bool { return strings.Contains(m.Body, "Round 1 of 8") })
	}
	time.Sleep(100 * time.Millisecond)
	say(t, s, tolu, "", "1", "")
	say(t, s, dami, "", "1", "")
	for _, p := range []string{tolu, dami} {
		rec.waitFor(t, p, "the guess prompt", func(m game.Message) bool { return strings.Contains(m.Body, "Now guess") })
	}
	time.Sleep(100 * time.Millisecond)
	say(t, s, tolu, "", "1", "")
	say(t, s, dami, "", "3", "")
	rec.waitFor(t, dami, "the reveal", func(m game.Message) bool { return strings.Contains(m.Body, "Round 1 · Reveal") })
	room, _ := s.Store.Room(context.Background(), code)
	if room.Players[0].Score != 3 || room.Players[1].Score != 1 {
		t.Fatalf("scores %d %d", room.Players[0].Score, room.Players[1].Score)
	}
	// A typed number that isn't an option gets a nudge, not a crash.
	say(t, s, tolu, "", "9", "")
}
