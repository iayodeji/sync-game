// Package store keeps players, matches, runs, university ratings and
// rivalries in PostgreSQL. Each change to a match locks its row, so two
// players answering at the same moment are applied in order.
package store

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const schema = `
create table if not exists players (
  id text primary key,
  uni text not null,
  name text not null default '',
  created_at timestamptz not null default now(),
  seen_at timestamptz not null default now()
);
create table if not exists matches (
  id text primary key,
  category text not null,
  mode text not null,           -- live, ghost, solo, friend
  status text not null,         -- waiting, playing, done, expired
  questions jsonb not null,
  a_run bigint,
  b_run bigint,
  result jsonb,
  created_at timestamptz not null default now(),
  started_at timestamptz,
  finished_at timestamptz
);
create index if not exists matches_waiting on matches (status, category, created_at);
create table if not exists runs (
  id bigserial primary key,
  match_id text not null references matches(id),
  player_id text not null,
  uni text not null,
  name text not null default '',
  answers jsonb not null default '[]',
  served jsonb not null default '[]',
  score int not null default 0,
  finished boolean not null default false,
  created_at timestamptz not null default now(),
  finished_at timestamptz
);
create index if not exists runs_ghosts on runs (finished, uni);
create table if not exists uni_ratings (
  uni text primary key,
  rating double precision not null default 1500,
  games int not null default 0,
  wins int not null default 0,
  draws int not null default 0,
  losses int not null default 0
);
create table if not exists rivalries (
  a text not null,
  b text not null,
  a_wins int not null default 0,
  b_wins int not null default 0,
  draws int not null default 0,
  games int not null default 0,
  primary key (a, b)
);
`

var (
	ErrNotFound = errors.New("not found")
	ErrNotYours = errors.New("not your match")
	ErrBadMove  = errors.New("that question isn't open")
)

type Store struct{ Pool *pgxpool.Pool }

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
	return &Store{Pool: pool}, nil
}

// NewID makes a short random ID for players and matches.
func NewID(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return strings.ToLower(strings.TrimRight(base32.StdEncoding.EncodeToString(b), "="))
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

func notify(ctx context.Context, tx pgx.Tx, matchID string) error {
	_, err := tx.Exec(ctx, `select pg_notify('match', $1)`, matchID)
	return err
}

// ---- players ----

type Player struct {
	ID   string `json:"id"`
	Uni  string `json:"uni"`
	Name string `json:"name"`
}

func (s *Store) SavePlayer(ctx context.Context, p Player) error {
	_, err := s.Pool.Exec(ctx, `insert into players (id, uni, name) values ($1, $2, $3)
		on conflict (id) do update set uni = excluded.uni, name = excluded.name, seen_at = now()`, p.ID, p.Uni, p.Name)
	return err
}

func (s *Store) Player(ctx context.Context, id string) (Player, error) {
	var p Player
	err := s.Pool.QueryRow(ctx, `update players set seen_at = now() where id = $1 returning id, uni, name`, id).Scan(&p.ID, &p.Uni, &p.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ErrNotFound
	}
	return p, err
}

// Online counts players active in the last few minutes.
func (s *Store) Online(ctx context.Context) int {
	var n int
	_ = s.Pool.QueryRow(ctx, `select count(*) from players where seen_at > now() - interval '5 minutes'`).Scan(&n)
	return n
}
