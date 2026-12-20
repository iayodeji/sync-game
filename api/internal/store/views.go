package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"syncgame/api/internal/quiz"
)

type Side struct {
	Uni      string `json:"uni"`
	Name     string `json:"name"`
	Answered int    `json:"answered"`
	Score    int    `json:"score"`
	Finished bool   `json:"finished"`
	RunID    int64  `json:"run_id,omitempty"`
}

type ReviewAnswer struct {
	Choice int `json:"choice"`
	Points int `json:"points"`
	Ms     int `json:"ms"`
}

type ReviewItem struct {
	Text    string        `json:"text"`
	Options [4]string     `json:"options"`
	Correct int           `json:"correct"`
	You     *ReviewAnswer `json:"you,omitempty"`
	Them    *ReviewAnswer `json:"them,omitempty"`
}

// View is a match as one player sees it. A ghost's progress is revealed in
// step with the player's own, so it feels like a race.
type View struct {
	ID       string       `json:"id"`
	Category string       `json:"category"`
	Mode     string       `json:"mode"`
	Status   string       `json:"status"`
	Total    int          `json:"total"`
	Seat     int          `json:"seat"` // -1 for someone looking at a shared result
	You      *Side        `json:"you,omitempty"`
	Them     *Side        `json:"them,omitempty"`
	Result   *Result      `json:"result,omitempty"`
	Outcome  string       `json:"outcome,omitempty"` // win, loss, draw, solo (for the viewer)
	Review   []ReviewItem `json:"review,omitempty"`
}

func side(r *Run, upTo int) *Side {
	s := &Side{Uni: r.Uni, Name: r.Name, Finished: r.Finished, RunID: r.ID}
	n := len(r.Answers)
	if upTo >= 0 && upTo < n {
		n = upTo
	}
	s.Answered = n
	for _, a := range r.Answers[:n] {
		s.Score += a.Points
	}
	if upTo < 0 || n == len(r.Answers) {
		s.Finished = r.Finished && n == len(r.Answers)
	} else {
		s.Finished = false
	}
	return s
}

func (s *Store) View(ctx context.Context, matchID, playerID string) (*View, error) {
	m, err := loadMatch(ctx, s.Pool, matchID, false)
	if err != nil {
		return nil, err
	}
	var runs [2]*Run
	for i, id := range []*int64{m.ARun, m.BRun} {
		if id != nil {
			if runs[i], err = loadRun(ctx, s.Pool, *id, false); err != nil {
				return nil, err
			}
		}
	}
	v := &View{ID: m.ID, Category: m.Category, Mode: m.Mode, Status: m.Status, Total: len(m.Questions), Seat: -1, Result: m.Result}
	for i, r := range runs {
		if r != nil && r.PlayerID == playerID && r.MatchID == m.ID {
			v.Seat = i
		}
	}
	done := m.Status == "done"
	if v.Seat < 0 {
		// Someone opening a shared link: only finished matches, from seat a's side.
		if !done || runs[0] == nil {
			return nil, ErrNotYours
		}
		v.You = side(runs[0], -1)
		if runs[1] != nil {
			v.Them = side(runs[1], -1)
		}
	} else {
		me, other := runs[v.Seat], runs[1-v.Seat]
		v.You = side(me, -1)
		if other != nil {
			limit := -1
			// Recorded opponents (ghosts, friend challenges) are revealed in step.
			if !done && other.MatchID != m.ID {
				limit = len(me.Answers)
			}
			v.Them = side(other, limit)
		}
	}
	if done && m.Result != nil {
		seat := max(v.Seat, 0)
		switch {
		case m.Result.Note == "solo":
			v.Outcome = "solo"
		case m.Result.Winner == -1:
			v.Outcome = "draw"
		case m.Result.Winner == seat:
			v.Outcome = "win"
		default:
			v.Outcome = "loss"
		}
		mine, theirs := runs[seat], runs[1-seat]
		for i, it := range m.Questions {
			sh := it.Show(i)
			item := ReviewItem{Text: sh.Text, Options: sh.Options, Correct: it.Correct()}
			if mine != nil && i < len(mine.Answers) {
				a := mine.Answers[i]
				item.You = &ReviewAnswer{a.Choice, a.Points, a.Ms}
			}
			if theirs != nil && i < len(theirs.Answers) {
				a := theirs.Answers[i]
				item.Them = &ReviewAnswer{a.Choice, a.Points, a.Ms}
			}
			v.Review = append(v.Review, item)
		}
	}
	return v, nil
}

// ---- rankings and rivalries ----

type Ranking struct {
	Uni     string  `json:"uni"`
	Players int     `json:"players"`
	Rating  float64 `json:"rating"`
	Games   int     `json:"games"`
	Wins    int     `json:"wins"`
	Draws   int     `json:"draws"`
	Losses  int     `json:"losses"`
}

func (s *Store) Rankings(ctx context.Context) ([]Ranking, error) {
	rows, err := s.Pool.Query(ctx, `select r.uni, r.rating, r.games, r.wins, r.draws, r.losses,
		(select count(*) from players p where p.uni = r.uni)
		from uni_ratings r order by r.rating desc, r.games desc`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Ranking{}
	for rows.Next() {
		var r Ranking
		if err := rows.Scan(&r.Uni, &r.Rating, &r.Games, &r.Wins, &r.Draws, &r.Losses, &r.Players); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) Ranking(ctx context.Context, uni string) Ranking {
	r := Ranking{Uni: uni, Rating: quiz.StartRating}
	_ = s.Pool.QueryRow(ctx, `select rating, games, wins, draws, losses from uni_ratings where uni = $1`, uni).
		Scan(&r.Rating, &r.Games, &r.Wins, &r.Draws, &r.Losses)
	_ = s.Pool.QueryRow(ctx, `select count(*) from players where uni = $1`, uni).Scan(&r.Players)
	return r
}

// Rivalry is a head-to-head record, told from X's side.
type Rivalry struct {
	X     string `json:"x"`
	Y     string `json:"y"`
	XWins int    `json:"x_wins"`
	YWins int    `json:"y_wins"`
	Draws int    `json:"draws"`
	Games int    `json:"games"`
}

func (s *Store) Rivalry(ctx context.Context, x, y string) (Rivalry, error) {
	r := Rivalry{X: x, Y: y}
	a, b := x, y
	if b < a {
		a, b = b, a
	}
	var aw, bw int
	err := s.Pool.QueryRow(ctx, `select a_wins, b_wins, draws, games from rivalries where a = $1 and b = $2`, a, b).Scan(&aw, &bw, &r.Draws, &r.Games)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, nil
	}
	if a == x {
		r.XWins, r.YWins = aw, bw
	} else {
		r.XWins, r.YWins = bw, aw
	}
	return r, err
}

// Rivalries lists the most-played match-ups, optionally only those involving one uni.
func (s *Store) Rivalries(ctx context.Context, uni string, limit int) ([]Rivalry, error) {
	rows, err := s.Pool.Query(ctx, `select a, b, a_wins, b_wins, draws, games from rivalries
		where $1 = '' or a = $1 or b = $1 order by games desc, a limit $2`, uni, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Rivalry{}
	for rows.Next() {
		var r Rivalry
		if err := rows.Scan(&r.X, &r.Y, &r.XWins, &r.YWins, &r.Draws, &r.Games); err != nil {
			return nil, err
		}
		if uni != "" && r.Y == uni { // tell it from the asked uni's side
			r.X, r.Y, r.XWins, r.YWins = r.Y, r.X, r.YWins, r.XWins
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

type Totals struct {
	Matches int `json:"matches"`
	Online  int `json:"online"`
}

func (s *Store) Totals(ctx context.Context) Totals {
	var t Totals
	_ = s.Pool.QueryRow(ctx, `select count(*) from matches where status = 'done' and (result->>'counted')::boolean`).Scan(&t.Matches)
	t.Online = s.Online(ctx)
	return t
}
