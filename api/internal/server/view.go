package server

import (
	"time"

	"syncgame/api/internal/game"
)

// View is the public, phone-number-free picture of a room for the live page.
type View struct {
	Code      string        `json:"code"`
	Deck      string        `json:"deck"`
	Phase     game.Phase    `json:"phase"`
	Round     int           `json:"round"`
	Total     int           `json:"total"`
	SnapNext  bool          `json:"snap_next"`
	Players   []PlayerView  `json:"players"`
	Question  string        `json:"question,omitempty"`
	History   []game.Result `json:"history"`
	LatencyMs int           `json:"latency_ms"`
	EndedBy   string        `json:"ended_by,omitempty"`
	UpdatedAt time.Time     `json:"updated_at"`
}

type PlayerView struct {
	Name   string `json:"name"`
	Score  int    `json:"score"`
	Status string `json:"status"`
	Done   bool   `json:"done"`
}

func NewView(r *game.Room) View {
	v := View{Code: r.Code, Deck: r.DeckName(), Phase: r.Phase, Round: r.Round, Total: game.TotalRounds,
		SnapNext: game.IsSnapRound(r.Round + 1), History: r.History, LatencyMs: r.LatencyMs, EndedBy: r.EndedBy, UpdatedAt: r.UpdatedAt}
	if v.History == nil {
		v.History = []game.Result{}
	}
	if r.Phase == game.PhaseReadMe && r.ReadMe != nil {
		v.Question = r.QuestionText()
	}
	for i, p := range r.Players {
		pv := PlayerView{Name: p.Name, Score: p.Score}
		switch r.Phase {
		case game.PhaseWaiting:
			pv.Status = "Waiting for a friend"
		case game.PhaseReadMe:
			switch {
			case r.ReadMe.Guess[i] != "":
				pv.Status, pv.Done = "Answered and guessed", true
			case r.ReadMe.Answer[i] != "":
				pv.Status = "Guessing…"
			default:
				pv.Status = "Thinking…"
			}
		case game.PhaseSnapReady:
			pv.Status = "Waiting for GO"
		case game.PhaseSnapGo:
			if r.Snap != nil && !r.Snap.Reply[i].IsZero() {
				pv.Status, pv.Done = "Replied", true
			} else {
				pv.Status = "GO!"
			}
		case game.PhaseReveal:
			pv.Status = "Seeing the reveal"
		case game.PhaseFinished:
			pv.Status = "Finished"
		}
		v.Players = append(v.Players, pv)
	}
	return v
}
