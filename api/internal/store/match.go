package store

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"syncgame/api/internal/quiz"
)

type Answer struct {
	Choice int `json:"choice"` // shown option index, -1 = no answer
	Ms     int `json:"ms"`
	Points int `json:"points"`
}

type Run struct {
	ID       int64
	MatchID  string
	PlayerID string
	Uni      string
	Name     string
	Answers  []Answer
	Served   []time.Time
	Score    int
	Finished bool
}

type RatingChange struct {
	Uni    string  `json:"uni"`
	Before float64 `json:"before"`
	After  float64 `json:"after"`
}

type Result struct {
	Winner  int             `json:"winner"` // run seat 0 (a) or 1 (b); -1 draw or solo
	Counted bool            `json:"counted"`
	Changes []RatingChange  `json:"changes,omitempty"`
	Note    string          `json:"note,omitempty"`
	Scores  [2]int          `json:"scores"`
	Unis    [2]string       `json:"unis"`
	Extra   json.RawMessage `json:"-"`
}

type Match struct {
	ID        string
	Category  string
	Mode      string
	Status    string
	Questions []quiz.Item
	ARun      *int64
	BRun      *int64
	Result    *Result
	StartedAt *time.Time
}

type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func loadMatch(ctx context.Context, q querier, id string, lock bool) (*Match, error) {
	sql := `select id, category, mode, status, questions, a_run, b_run, result, started_at from matches where id = $1`
	if lock {
		sql += ` for update`
	}
	var m Match
	var qs, res []byte
	err := q.QueryRow(ctx, sql, id).Scan(&m.ID, &m.Category, &m.Mode, &m.Status, &qs, &m.ARun, &m.BRun, &res, &m.StartedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(qs, &m.Questions); err != nil {
		return nil, err
	}
	if len(res) > 0 {
		m.Result = &Result{}
		if err := json.Unmarshal(res, m.Result); err != nil {
			return nil, err
		}
	}
	return &m, nil
}

func loadRun(ctx context.Context, q querier, id int64, lock bool) (*Run, error) {
	sql := `select id, match_id, player_id, uni, name, answers, served, score, finished from runs where id = $1`
	if lock {
		sql += ` for update`
	}
	var r Run
	var ans, served []byte
	err := q.QueryRow(ctx, sql, id).Scan(&r.ID, &r.MatchID, &r.PlayerID, &r.Uni, &r.Name, &ans, &served, &r.Score, &r.Finished)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(ans, &r.Answers); err != nil {
		return nil, err
	}
	return &r, json.Unmarshal(served, &r.Served)
}

func saveRun(ctx context.Context, tx pgx.Tx, r *Run) error {
	ans, _ := json.Marshal(r.Answers)
	served, _ := json.Marshal(r.Served)
	_, err := tx.Exec(ctx, `update runs set answers = $2, served = $3, score = $4, finished = $5,
		finished_at = case when $5 and finished_at is null then now() else finished_at end where id = $1`,
		r.ID, ans, served, r.Score, r.Finished)
	return err
}

func newRun(ctx context.Context, tx pgx.Tx, matchID string, p Player) (int64, error) {
	var id int64
	err := tx.QueryRow(ctx, `insert into runs (match_id, player_id, uni, name) values ($1, $2, $3, $4) returning id`,
		matchID, p.ID, p.Uni, p.Name).Scan(&id)
	return id, err
}

// myRun finds the caller's run in a match and its seat (0 = a, 1 = b).
func myRun(ctx context.Context, tx querier, m *Match, playerID string, lock bool) (*Run, int, error) {
	for seat, id := range []*int64{m.ARun, m.BRun} {
		if id == nil {
			continue
		}
		r, err := loadRun(ctx, tx, *id, lock)
		if err != nil {
			return nil, 0, err
		}
		if r.PlayerID == playerID && r.MatchID == m.ID {
			return r, seat, nil
		}
	}
	return nil, -1, ErrNotYours
}

// StartMatch joins a rival from another uni who is waiting in the same
// category, or opens a new match and waits.
func (s *Store) StartMatch(ctx context.Context, p Player, category string, set []quiz.Item) (string, error) {
	var matchID string
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		// Drop any match this player left waiting.
		if _, err := tx.Exec(ctx, `update matches set status = 'expired' where status = 'waiting'
			and a_run in (select id from runs where player_id = $1)`, p.ID); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `select m.id from matches m join runs r on r.id = m.a_run
			where m.status = 'waiting' and m.mode = 'live' and m.category = $1
			  and m.created_at > now() - interval '20 seconds'
			  and r.uni <> $2 and r.player_id <> $3
			order by m.created_at limit 1 for update of m skip locked`, category, p.Uni, p.ID).Scan(&matchID)
		if err == nil {
			runID, err := newRun(ctx, tx, matchID, p)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `update matches set b_run = $2, status = 'playing', started_at = now() where id = $1`, matchID, runID); err != nil {
				return err
			}
			return notify(ctx, tx, matchID)
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		matchID = NewID(6)
		qs, _ := json.Marshal(set)
		if _, err := tx.Exec(ctx, `insert into matches (id, category, mode, status, questions) values ($1, $2, 'live', 'waiting', $3)`,
			matchID, category, qs); err != nil {
			return err
		}
		runID, err := newRun(ctx, tx, matchID, p)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `update matches set a_run = $2 where id = $1`, matchID, runID)
		return err
	})
	return matchID, err
}

// FallBack is used when nobody joined in time: the player gets a ghost (the
// recorded answers of a player from another uni) or, if none exists yet,
// plays solo and becomes someone else's ghost.
func (s *Store) FallBack(ctx context.Context, matchID string, p Player) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		m, err := loadMatch(ctx, tx, matchID, true)
		if err != nil {
			return err
		}
		if m.Status != "waiting" || m.Mode == "room" {
			return nil // a live rival joined meanwhile, or a room waiting for a friend
		}
		if _, _, err := myRun(ctx, tx, m, p.ID, false); err != nil {
			return err
		}
		var ghost int64
		var qs []byte
		err = tx.QueryRow(ctx, `select r.id, m2.questions from runs r join matches m2 on m2.id = r.match_id
			where r.finished and r.uni <> $1 and r.player_id <> $2 and m2.category = $3
			order by random() limit 1`, p.Uni, p.ID, m.Category).Scan(&ghost, &qs)
		switch {
		case err == nil:
			_, err = tx.Exec(ctx, `update matches set mode = 'ghost', questions = $2, b_run = $3, status = 'playing', started_at = now() where id = $1`,
				matchID, qs, ghost)
		case errors.Is(err, pgx.ErrNoRows):
			_, err = tx.Exec(ctx, `update matches set mode = 'solo', status = 'playing', started_at = now() where id = $1`, matchID)
		}
		if err != nil {
			return err
		}
		return notify(ctx, tx, matchID)
	})
}

// OpenRoom starts a private match that waits for one friend to join by link.
func (s *Store) OpenRoom(ctx context.Context, p Player, category string, set []quiz.Item) (string, error) {
	var matchID string
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		matchID = NewID(6)
		qs, _ := json.Marshal(set)
		if _, err := tx.Exec(ctx, `insert into matches (id, category, mode, status, questions) values ($1, $2, 'room', 'waiting', $3)`,
			matchID, category, qs); err != nil {
			return err
		}
		runID, err := newRun(ctx, tx, matchID, p)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `update matches set a_run = $2 where id = $1`, matchID, runID)
		return err
	})
	return matchID, err
}

// RoomInfo is what a friend sees before joining a room.
type RoomInfo struct {
	Host     Player `json:"host"`
	Category string `json:"category"`
	Status   string `json:"status"`
}

func (s *Store) Room(ctx context.Context, matchID string) (RoomInfo, error) {
	var ri RoomInfo
	err := s.Pool.QueryRow(ctx, `select coalesce(p.code, ''), r.uni, r.name, m.category, m.status
		from matches m join runs r on r.id = m.a_run left join players p on p.id = r.player_id
		where m.id = $1 and m.mode = 'room'`, matchID).Scan(&ri.Host.Code, &ri.Host.Uni, &ri.Host.Name, &ri.Category, &ri.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return ri, ErrNotFound
	}
	return ri, err
}

// JoinRoom puts a friend in a waiting room and starts the match.
func (s *Store) JoinRoom(ctx context.Context, matchID string, p Player) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		m, err := loadMatch(ctx, tx, matchID, true)
		if err != nil {
			return err
		}
		if m.Mode != "room" {
			return ErrNotFound
		}
		if _, _, err := myRun(ctx, tx, m, p.ID, false); err == nil {
			return ErrNotYours // the host can't join their own room
		}
		if m.Status != "waiting" {
			return ErrBadMove
		}
		runID, err := newRun(ctx, tx, matchID, p)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update matches set b_run = $2, status = 'playing', started_at = now() where id = $1`, matchID, runID); err != nil {
			return err
		}
		return notify(ctx, tx, matchID)
	})
}

// Challenge starts a match against a finished run, for links shared with friends.
func (s *Store) Challenge(ctx context.Context, runID int64, p Player) (string, error) {
	var matchID string
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		src, err := loadRun(ctx, tx, runID, false)
		if err != nil {
			return err
		}
		if !src.Finished {
			return ErrBadMove
		}
		if src.PlayerID == p.ID {
			return ErrNotYours
		}
		srcMatch, err := loadMatch(ctx, tx, src.MatchID, false)
		if err != nil {
			return err
		}
		matchID = NewID(6)
		qs, _ := json.Marshal(srcMatch.Questions)
		if _, err := tx.Exec(ctx, `insert into matches (id, category, mode, status, questions, a_run, started_at)
			values ($1, $2, 'friend', 'playing', $3, $4, now())`, matchID, srcMatch.Category, qs, runID); err != nil {
			return err
		}
		mine, err := newRun(ctx, tx, matchID, p)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `update matches set b_run = $2 where id = $1`, matchID, mine)
		return err
	})
	return matchID, err
}

// Serve opens the player's next question and starts its clock. Asking again
// returns the same question with the same clock.
func (s *Store) Serve(ctx context.Context, matchID, playerID string, now time.Time) (quiz.Shown, time.Time, error) {
	var shown quiz.Shown
	var deadline time.Time
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		m, err := loadMatch(ctx, tx, matchID, true)
		if err != nil {
			return err
		}
		if m.Status != "playing" {
			return ErrBadMove
		}
		r, _, err := myRun(ctx, tx, m, playerID, true)
		if err != nil {
			return err
		}
		idx := len(r.Answers)
		if idx >= len(m.Questions) {
			return ErrBadMove
		}
		if len(r.Served) <= idx {
			r.Served = append(r.Served, now)
			if err := saveRun(ctx, tx, r); err != nil {
				return err
			}
		}
		shown = m.Questions[idx].Show(idx)
		deadline = r.Served[idx].Add(quiz.TimeLimit)
		return nil
	})
	return shown, deadline, err
}

type AnswerResult struct {
	Correct int  `json:"correct"`
	Points  int  `json:"points"`
	Score   int  `json:"score"`
	Late    bool `json:"late"`
	Done    bool `json:"done"`
}

// Answer records the player's choice for the open question, timed by the server.
func (s *Store) Answer(ctx context.Context, matchID, playerID string, index, choice int, now time.Time) (AnswerResult, error) {
	var res AnswerResult
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		m, err := loadMatch(ctx, tx, matchID, true)
		if err != nil {
			return err
		}
		if m.Status != "playing" {
			return ErrBadMove
		}
		r, _, err := myRun(ctx, tx, m, playerID, true)
		if err != nil {
			return err
		}
		idx := len(r.Answers)
		if index != idx || idx >= len(m.Questions) || len(r.Served) <= idx {
			return ErrBadMove
		}
		took := now.Sub(r.Served[idx])
		item := m.Questions[idx]
		res.Correct = item.Correct()
		res.Late = quiz.Late(took)
		if choice < 0 || choice > 3 || res.Late {
			choice = -1
		}
		res.Points = quiz.Points(choice == res.Correct, took)
		r.Answers = append(r.Answers, Answer{Choice: choice, Ms: int(took / time.Millisecond), Points: res.Points})
		r.Score += res.Points
		r.Finished = len(r.Answers) == len(m.Questions)
		res.Score, res.Done = r.Score, r.Finished
		if err := saveRun(ctx, tx, r); err != nil {
			return err
		}
		if err := finalize(ctx, tx, m, false); err != nil {
			return err
		}
		return notify(ctx, tx, matchID)
	})
	return res, err
}

// finalize settles a match once both runs are done (or force, for abandoned
// live matches): winner, university ratings and the rivalry record.
func finalize(ctx context.Context, tx pgx.Tx, m *Match, force bool) error {
	if m.Status == "done" {
		return nil
	}
	a, err := loadRun(ctx, tx, *m.ARun, false)
	if err != nil {
		return err
	}
	res := Result{Winner: -1, Unis: [2]string{a.Uni, ""}, Scores: [2]int{a.Score, 0}}
	if m.Mode == "solo" || m.BRun == nil {
		if !a.Finished && !force {
			return nil
		}
		res.Note = "solo"
	} else {
		b, err := loadRun(ctx, tx, *m.BRun, false)
		if err != nil {
			return err
		}
		if !(a.Finished && b.Finished) && !force {
			return nil
		}
		res.Unis[1], res.Scores[1] = b.Uni, b.Score
		switch {
		case a.Score > b.Score:
			res.Winner = 0
		case b.Score > a.Score:
			res.Winner = 1
		}
		res.Counted = a.Uni != b.Uni
		if res.Counted {
			if err := applyRatings(ctx, tx, &res); err != nil {
				return err
			}
		}
	}
	raw, _ := json.Marshal(res)
	_, err = tx.Exec(ctx, `update matches set status = 'done', result = $2, finished_at = now() where id = $1`, m.ID, raw)
	m.Status, m.Result = "done", &res
	return err
}

func applyRatings(ctx context.Context, tx pgx.Tx, res *Result) error {
	ra, rb := res.Unis[0], res.Unis[1]
	if _, err := tx.Exec(ctx, `insert into uni_ratings (uni, rating) values ($1, $3), ($2, $3) on conflict do nothing`, ra, rb, quiz.StartRating); err != nil {
		return err
	}
	var before [2]float64
	// Lock in a fixed order so two matches between the same unis can't deadlock.
	first, second := ra, rb
	if second < first {
		first, second = second, first
	}
	ratings := map[string]float64{}
	for _, u := range []string{first, second} {
		var r float64
		if err := tx.QueryRow(ctx, `select rating from uni_ratings where uni = $1 for update`, u).Scan(&r); err != nil {
			return err
		}
		ratings[u] = r
	}
	before[0], before[1] = ratings[ra], ratings[rb]
	score := 0.5
	switch res.Winner {
	case 0:
		score = 1
	case 1:
		score = 0
	}
	afterA, afterB := quiz.Elo(before[0], before[1], score)
	res.Changes = []RatingChange{{ra, before[0], afterA}, {rb, before[1], afterB}}
	upd := `update uni_ratings set rating = $2, games = games + 1, wins = wins + $3, draws = draws + $4, losses = losses + $5 where uni = $1`
	w := func(won, drew bool) (int, int, int) {
		switch {
		case won:
			return 1, 0, 0
		case drew:
			return 0, 1, 0
		}
		return 0, 0, 1
	}
	aw, ad, al := w(res.Winner == 0, res.Winner == -1)
	bw, bd, bl := w(res.Winner == 1, res.Winner == -1)
	if _, err := tx.Exec(ctx, upd, ra, afterA, aw, ad, al); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, upd, rb, afterB, bw, bd, bl); err != nil {
		return err
	}
	// Rivalry rows keep the pair in alphabetical order.
	x, y, xw, yw := ra, rb, aw, bw
	if y < x {
		x, y, xw, yw = rb, ra, bw, aw
	}
	_, err := tx.Exec(ctx, `insert into rivalries (a, b, a_wins, b_wins, draws, games) values ($1, $2, $3, $4, $5, 1)
		on conflict (a, b) do update set a_wins = rivalries.a_wins + $3, b_wins = rivalries.b_wins + $4,
		draws = rivalries.draws + $5, games = rivalries.games + 1`, x, y, xw, yw, ad)
	return err
}

// Sweep expires matches nobody joined and settles live matches someone
// walked away from. It returns the IDs of matches it changed.
func (s *Store) Sweep(ctx context.Context) ([]string, error) {
	if _, err := s.Pool.Exec(ctx, `update matches set status = 'expired' where status = 'waiting'
		and created_at < now() - case when mode = 'room' then interval '30 minutes' else interval '2 minutes' end`); err != nil {
		return nil, err
	}
	rows, err := s.Pool.Query(ctx, `select id from matches where status = 'playing' and started_at < now() - interval '7 minutes' limit 50`)
	if err != nil {
		return nil, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	for _, id := range ids {
		err := s.inTx(ctx, func(tx pgx.Tx) error {
			m, err := loadMatch(ctx, tx, id, true)
			if err != nil || m.Status != "playing" {
				return err
			}
			if err := finalize(ctx, tx, m, true); err != nil {
				return err
			}
			return notify(ctx, tx, id)
		})
		if err != nil {
			return ids, err
		}
	}
	return ids, nil
}
