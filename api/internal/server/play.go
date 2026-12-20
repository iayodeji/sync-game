package server

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"syncgame/api/internal/game"
	"syncgame/api/internal/store"
	"syncgame/api/internal/wa"
)

var joinRE = regexp.MustCompile(`(?i)^\s*join\s+([a-z0-9]{4})\s*$`)

var stopWords = map[string]bool{"stop": true, "quit": true, "end": true, "cancel": true, "leave": true}

// handleInbound routes one WhatsApp message from a player.
func (s *Server) handleInbound(ctx context.Context, in wa.Inbound, at time.Time) error {
	if in.ID != "" {
		first, err := s.Store.FirstSeen(ctx, in.ID)
		if err != nil || !first {
			return err
		}
	}
	// A reply of "1", "2"… picks from the options last sent to this player.
	if in.ReplyID == "" {
		if n, err := strconv.Atoi(strings.TrimSpace(in.Text)); err == nil && n >= 1 && n <= 10 {
			ids, err := s.Store.Menu(ctx, in.From)
			if err != nil {
				return err
			}
			if n <= len(ids) {
				in.ReplyID = ids[n-1]
			}
		}
	}
	player := game.Player{ID: in.From, Name: displayName(in.Name, in.From)}
	code, err := s.Store.ActiveRoom(ctx, in.From)
	if errors.Is(err, store.ErrNotFound) {
		return s.lobby(ctx, in, player, at)
	}
	if err != nil {
		return err
	}
	return s.inRoom(ctx, code, in, player, at)
}

// lobby handles players who are not in a game.
func (s *Server) lobby(ctx context.Context, in wa.Inbound, p game.Player, at time.Time) error {
	if deck, ok := strings.CutPrefix(in.ReplyID, "deck:"); ok {
		if _, known := game.DeckByID(deck); known {
			_, err := s.Store.CreateRoom(ctx, p, deck, s.Cfg, at, s.rng())
			return err
		}
	}
	if m := joinRE.FindStringSubmatch(in.Text); m != nil {
		return s.join(ctx, strings.ToUpper(m[1]), p, at)
	}
	return s.sendMenu(ctx, p, "")
}

func (s *Server) join(ctx context.Context, code string, p game.Player, at time.Time) error {
	_, err := s.Store.Update(ctx, code, at, func(r *game.Room) (game.Effects, error) {
		return r.Join(p, s.Cfg, at, s.rng())
	})
	switch {
	case errors.Is(err, store.ErrNotFound):
		return s.say(ctx, p.ID, fmt.Sprintf("I couldn't find a game with code *%s*. Check the code, or send *play* to start your own.", code))
	case errors.Is(err, game.ErrOwnRoom):
		return s.say(ctx, p.ID, "That's your own invite. Forward it to a friend so they can join.")
	case errors.Is(err, game.ErrNotWaiting):
		return s.say(ctx, p.ID, fmt.Sprintf("Game *%s* already has two players or has ended. Send *play* to start your own.", code))
	}
	return err
}

// inRoom handles players who are in an unfinished game.
func (s *Server) inRoom(ctx context.Context, code string, in wa.Inbound, p game.Player, at time.Time) error {
	text := strings.ToLower(strings.TrimSpace(in.Text))
	if in.ReplyID == "" && stopWords[text] {
		_, err := s.Store.Update(ctx, code, at, func(r *game.Room) (game.Effects, error) {
			i := r.PlayerIndex(p.ID)
			if i < 0 {
				return game.Effects{}, nil
			}
			return r.Quit(i, s.Cfg), nil
		})
		return err
	}
	// Someone who opened a game and then got a friend's invite: leave the
	// empty game and join theirs.
	if m := joinRE.FindStringSubmatch(in.Text); m != nil && strings.ToUpper(m[1]) != code {
		room, err := s.Store.Room(ctx, code)
		if err != nil {
			return err
		}
		if room.Phase == game.PhaseWaiting {
			if _, err := s.Store.Update(ctx, code, time.Time{}, func(r *game.Room) (game.Effects, error) {
				r.Phase, r.EndedBy = game.PhaseFinished, p.Name
				return game.Effects{}, nil
			}); err != nil {
				return err
			}
			return s.join(ctx, strings.ToUpper(m[1]), p, at)
		}
		return s.say(ctx, p.ID, "You're in the middle of a game. Send *stop* to end it first.")
	}

	var nudge string
	_, err := s.Store.Update(ctx, code, at, func(r *game.Room) (game.Effects, error) {
		i := r.PlayerIndex(p.ID)
		if i < 0 {
			return game.Effects{}, nil
		}
		// In a Snap round any reply counts, even a number or a stale button.
		if fx, used := r.Reply(i, at); used {
			return fx, nil
		}
		if strings.HasPrefix(in.ReplyID, "a:") || strings.HasPrefix(in.ReplyID, "g:") {
			return r.Pick(i, in.ReplyID, s.Cfg, at), nil
		}
		switch r.Phase {
		case game.PhaseWaiting:
			nudge = fmt.Sprintf("Still waiting for your friend to join *%s*. Forward them this link:\n%s\n\nSend *stop* to cancel.", r.Code, game.InviteLink(s.Cfg, r.Code))
		case game.PhaseReadMe:
			nudge = "Reply with the number of your answer. Send *stop* to end the game."
			if !s.TextMode {
				nudge = "Tap one of the buttons above to answer. Send *stop* to end the game."
			}
		case game.PhaseReveal:
			nudge = "Next round is on its way."
		}
		return game.Effects{}, nil
	})
	if err != nil || nudge == "" {
		return err
	}
	return s.say(ctx, p.ID, nudge)
}

// handleStatus feeds delivery receipts for GO messages into Snap timing.
func (s *Server) handleStatus(ctx context.Context, st wa.Status, at time.Time) error {
	if st.Status != "delivered" && st.Status != "read" {
		return nil
	}
	room, to, tag, err := s.Store.SentMessage(ctx, st.MessageID)
	if errors.Is(err, store.ErrNotFound) || tag != "snap_go" || room == "" {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = s.Store.Update(ctx, room, time.Time{}, func(r *game.Room) (game.Effects, error) {
		if i := r.PlayerIndex(to); i >= 0 {
			r.Delivered(i, tag, at)
		}
		return game.Effects{}, nil
	})
	return err
}

func (s *Server) say(ctx context.Context, to, body string) error {
	return s.Store.QueueDirect(ctx, []game.Send{{To: to, Msg: game.Message{Kind: "text", Body: body}}})
}

func (s *Server) sendMenu(ctx context.Context, p game.Player, intro string) error {
	if intro == "" {
		intro = fmt.Sprintf("Hey %s, this is *Sync*: a two-player game about how well you know each other.\n\nPick a deck, then I'll give you a link to send to anyone you want to play with.", p.Name)
	}
	rows := make([]game.Row, 0, 10)
	for _, d := range game.Decks() {
		rows = append(rows, game.Row{ID: "deck:" + d.ID, Title: d.Name, Description: d.Blurb})
	}
	rows = append(rows, game.Row{ID: "deck:shuffle", Title: "Shuffle", Description: "A bit of every deck."})
	return s.Store.QueueDirect(ctx, []game.Send{{To: p.ID, Msg: game.Message{Kind: "list", Body: intro, ListButton: "See decks", Rows: rows}}})
}

// displayName keeps the first name from a WhatsApp profile.
func displayName(profile, phone string) string {
	f := strings.FieldsFunc(profile, func(r rune) bool { return unicode.IsSpace(r) })
	if len(f) > 0 {
		name := []rune(f[0])
		if len(name) > 16 {
			name = name[:16]
		}
		return string(name)
	}
	if len(phone) >= 4 {
		return "Player " + phone[len(phone)-4:]
	}
	return "Player"
}
