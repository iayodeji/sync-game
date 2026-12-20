// Package store keeps rooms, the outgoing message queue and timers in
// PostgreSQL. Every change to a room runs in one transaction that locks the
// room row, so two players tapping at the same moment are applied in order.
package store

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"syncgame/api/internal/game"
)

const schema = `
create table if not exists rooms (
  code text primary key,
  phase text not null,
  state jsonb not null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);
create table if not exists active_players (
  phone text primary key,
  room_code text not null references rooms(code) on delete cascade
);
create table if not exists inbox (
  id text primary key,
  received_at timestamptz not null default now()
);
create table if not exists outbox (
  id bigserial primary key,
  room_code text,
  to_phone text not null,
  payload jsonb not null,
  tag text not null default '',
  status text not null default 'pending',
  attempts int not null default 0,
  next_at timestamptz not null default now(),
  claimed_at timestamptz,
  wa_id text,
  sent_at timestamptz,
  error text
);
create index if not exists outbox_due on outbox (status, next_at);
create index if not exists outbox_wa_id on outbox (wa_id);
create table if not exists timers (
  id bigserial primary key,
  room_code text not null references rooms(code) on delete cascade,
  kind text not null,
  seq int not null,
  due_at timestamptz not null,
  done boolean not null default false
);
create index if not exists timers_due on timers (done, due_at);
create table if not exists dev_messages (
  id bigserial primary key,
  phone text not null,
  direction text not null,
  payload jsonb not null,
  created_at timestamptz not null default now()
);
create index if not exists dev_messages_phone on dev_messages (phone, id);
create table if not exists menus (
  phone text primary key,
  ids jsonb not null,
  updated_at timestamptz not null default now()
);
`

var ErrNotFound = errors.New("not found")

type Store struct {
	Pool *pgxpool.Pool
	// Wake is signalled after a commit that queued messages or timers, so the
	// workers react at once instead of waiting for their next poll.
	Wake chan struct{}
}

func Open(ctx context.Context, url string) (*Store, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("database not reachable: %w", err)
	}
	if _, err := pool.Exec(ctx, schema); err != nil {
		pool.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return &Store{Pool: pool, Wake: make(chan struct{}, 1)}, nil
}

func (s *Store) wake() {
	select {
	case s.Wake <- struct{}{}:
	default:
	}
}

// FirstSeen records an inbound WhatsApp message ID. It returns false when the
// message was already handled (WhatsApp retries webhooks).
func (s *Store) FirstSeen(ctx context.Context, id string) (bool, error) {
	tag, err := s.Pool.Exec(ctx, `insert into inbox (id) values ($1) on conflict do nothing`, id)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// ActiveRoom returns the code of the unfinished room a phone is in.
func (s *Store) ActiveRoom(ctx context.Context, phone string) (string, error) {
	var code string
	err := s.Pool.QueryRow(ctx, `select room_code from active_players where phone = $1`, phone).Scan(&code)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return code, err
}

func (s *Store) Room(ctx context.Context, code string) (*game.Room, error) {
	var raw []byte
	err := s.Pool.QueryRow(ctx, `select state from rooms where code = $1`, code).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	var r game.Room
	return &r, json.Unmarshal(raw, &r)
}

const codeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

func newCode(rng *rand.Rand) string {
	b := make([]byte, 4)
	for i := range b {
		b[i] = codeAlphabet[rng.IntN(len(codeAlphabet))]
	}
	return string(b)
}

// CreateRoom opens a room for the host and queues the invite messages.
func (s *Store) CreateRoom(ctx context.Context, host game.Player, deckID string, cfg game.Config, now time.Time, rng *rand.Rand) (*game.Room, error) {
	for attempt := 0; attempt < 8; attempt++ {
		r, err := game.NewRoom(newCode(rng), deckID, host, now, rng)
		if err != nil {
			return nil, err
		}
		fx := r.HostMessages(cfg)
		err = s.inTx(ctx, func(tx pgx.Tx) error {
			raw, _ := json.Marshal(r)
			if _, err := tx.Exec(ctx, `insert into rooms (code, phase, state) values ($1, $2, $3)`, r.Code, r.Phase, raw); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `insert into active_players (phone, room_code) values ($1, $2)
				on conflict (phone) do update set room_code = excluded.room_code`, host.ID, r.Code); err != nil {
				return err
			}
			return queue(ctx, tx, r.Code, fx)
		})
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			continue // code taken, try another
		}
		if err != nil {
			return nil, err
		}
		s.wake()
		return r, nil
	}
	return nil, errors.New("could not find a free room code")
}

// Update locks a room, applies fn and saves the result together with the
// messages and timers it produced. receivedAt (optional) is when the webhook
// that caused the change arrived; it is used for the live latency figure.
func (s *Store) Update(ctx context.Context, code string, receivedAt time.Time, fn func(*game.Room) (game.Effects, error)) (*game.Room, error) {
	var room game.Room
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		var raw []byte
		if err := tx.QueryRow(ctx, `select state from rooms where code = $1 for update`, code).Scan(&raw); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		if err := json.Unmarshal(raw, &room); err != nil {
			return err
		}
		fx, err := fn(&room)
		if err != nil {
			return err
		}
		if !receivedAt.IsZero() {
			room.LatencyMs = int(time.Since(receivedAt) / time.Millisecond)
		}
		raw, _ = json.Marshal(&room)
		if _, err := tx.Exec(ctx, `update rooms set state = $2, phase = $3, updated_at = now() where code = $1`, code, raw, room.Phase); err != nil {
			return err
		}
		if room.Phase == game.PhaseFinished {
			if _, err := tx.Exec(ctx, `delete from active_players where room_code = $1`, code); err != nil {
				return err
			}
		} else {
			for _, p := range room.Players {
				if _, err := tx.Exec(ctx, `insert into active_players (phone, room_code) values ($1, $2)
					on conflict (phone) do update set room_code = excluded.room_code`, p.ID, code); err != nil {
					return err
				}
			}
		}
		if err := queue(ctx, tx, code, fx); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `select pg_notify('room', $1)`, code)
		return err
	})
	if err != nil {
		return nil, err
	}
	s.wake()
	return &room, nil
}

func queue(ctx context.Context, tx pgx.Tx, code string, fx game.Effects) error {
	for _, snd := range fx.Sends {
		raw, _ := json.Marshal(snd.Msg)
		if _, err := tx.Exec(ctx, `insert into outbox (room_code, to_phone, payload, tag) values ($1, $2, $3, $4)`,
			code, snd.To, raw, snd.Msg.Tag); err != nil {
			return err
		}
	}
	for _, t := range fx.Timers {
		if _, err := tx.Exec(ctx, `insert into timers (room_code, kind, seq, due_at) values ($1, $2, $3, $4)`,
			code, t.Kind, t.Seq, t.At); err != nil {
			return err
		}
	}
	return nil
}

// QueueDirect queues messages that belong to no room (menus, help).
func (s *Store) QueueDirect(ctx context.Context, sends []game.Send) error {
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		for _, snd := range sends {
			raw, _ := json.Marshal(snd.Msg)
			if _, err := tx.Exec(ctx, `insert into outbox (to_phone, payload, tag) values ($1, $2, $3)`, snd.To, raw, snd.Msg.Tag); err != nil {
				return err
			}
		}
		return nil
	})
	if err == nil {
		s.wake()
	}
	return err
}

func (s *Store) inTx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after commit
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ---- outbox ----

type Outgoing struct {
	ID       int64
	Room     string
	To       string
	Msg      game.Message
	Attempts int
}

// ClaimOutbox takes due messages in queue order. Rows stuck in "sending" for a
// minute (a crash mid-send) are taken again.
func (s *Store) ClaimOutbox(ctx context.Context, limit int) ([]Outgoing, error) {
	rows, err := s.Pool.Query(ctx, `
		update outbox set status = 'sending', claimed_at = now()
		where id in (
		  select id from outbox
		  where (status = 'pending' and next_at <= now())
		     or (status = 'sending' and claimed_at < now() - interval '1 minute')
		  order by id
		  for update skip locked
		  limit $1)
		returning id, coalesce(room_code, ''), to_phone, payload, attempts`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Outgoing
	for rows.Next() {
		var o Outgoing
		var raw []byte
		if err := rows.Scan(&o.ID, &o.Room, &o.To, &raw, &o.Attempts); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(raw, &o.Msg); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	// UPDATE … RETURNING does not keep the subquery's order; restore queue order
	// so each player's messages arrive in sequence.
	slices.SortFunc(out, func(a, b Outgoing) int { return cmp.Compare(a.ID, b.ID) })
	return out, rows.Err()
}

func (s *Store) MarkSent(ctx context.Context, id int64, waID string) error {
	_, err := s.Pool.Exec(ctx, `update outbox set status = 'sent', wa_id = $2, sent_at = now(), error = null where id = $1`, id, waID)
	return err
}

// MarkFailed schedules a retry with backoff, giving up after five attempts.
func (s *Store) MarkFailed(ctx context.Context, id int64, attempts int, msg string) error {
	attempts++
	status := "pending"
	if attempts >= 5 {
		status = "failed"
	}
	backoff := time.Duration(attempts*attempts) * time.Second
	_, err := s.Pool.Exec(ctx, `update outbox set status = $2, attempts = $3, error = $4, next_at = now() + $5::interval where id = $1`,
		id, status, attempts, msg, fmt.Sprintf("%d milliseconds", backoff.Milliseconds()))
	return err
}

// SentMessage looks up a sent message by its WhatsApp ID (for delivery receipts).
func (s *Store) SentMessage(ctx context.Context, waID string) (room, to, tag string, err error) {
	err = s.Pool.QueryRow(ctx, `select coalesce(room_code, ''), to_phone, tag from outbox where wa_id = $1`, waID).Scan(&room, &to, &tag)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	return
}

// ---- timers ----

type DueTimer struct {
	ID   int64
	Room string
	Kind string
	Seq  int
}

func (s *Store) ClaimTimers(ctx context.Context, limit int) ([]DueTimer, error) {
	rows, err := s.Pool.Query(ctx, `
		update timers set done = true
		where id in (select id from timers where not done and due_at <= now() order by due_at for update skip locked limit $1)
		returning id, room_code, kind, seq`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DueTimer
	for rows.Next() {
		var t DueTimer
		if err := rows.Scan(&t.ID, &t.Room, &t.Kind, &t.Seq); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// NextTimer says when the next timer is due, so the worker can sleep exactly.
func (s *Store) NextTimer(ctx context.Context) (time.Time, bool) {
	var at time.Time
	if err := s.Pool.QueryRow(ctx, `select min(due_at) from timers where not done`).Scan(&at); err != nil {
		return time.Time{}, false
	}
	return at, !at.IsZero()
}

// ---- numbered replies ----

// SaveMenu remembers the options last offered to a phone, so a reply of "2"
// can be read as the second option.
func (s *Store) SaveMenu(ctx context.Context, phone string, ids []string) error {
	raw, _ := json.Marshal(ids)
	_, err := s.Pool.Exec(ctx, `insert into menus (phone, ids) values ($1, $2)
		on conflict (phone) do update set ids = excluded.ids, updated_at = now()`, phone, raw)
	return err
}

// Menu returns the options last offered to a phone, or nil.
func (s *Store) Menu(ctx context.Context, phone string) ([]string, error) {
	var raw []byte
	err := s.Pool.QueryRow(ctx, `select ids from menus where phone = $1`, phone).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var ids []string
	return ids, json.Unmarshal(raw, &ids)
}

// ---- dev simulator ----

type DevMessage struct {
	ID        int64           `json:"id"`
	Direction string          `json:"direction"` // in or out
	Payload   json.RawMessage `json:"payload"`
	At        time.Time       `json:"at"`
}

func (s *Store) DevLog(ctx context.Context, phone, direction string, payload any) error {
	raw, _ := json.Marshal(payload)
	_, err := s.Pool.Exec(ctx, `insert into dev_messages (phone, direction, payload) values ($1, $2, $3)`, phone, direction, raw)
	return err
}

func (s *Store) DevMessages(ctx context.Context, phone string, after int64) ([]DevMessage, error) {
	rows, err := s.Pool.Query(ctx, `select id, direction, payload, created_at from dev_messages where phone = $1 and id > $2 order by id limit 200`, phone, after)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []DevMessage{}
	for rows.Next() {
		var m DevMessage
		if err := rows.Scan(&m.ID, &m.Direction, &m.Payload, &m.At); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
