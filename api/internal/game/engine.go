// Package game holds Sync's rules. It is pure: every call takes the current
// time and returns the messages to send and timers to set, so the rules can be
// tested without WhatsApp, a database or a clock.
package game

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"net/url"
	"strings"
	"time"
)

const (
	TotalRounds   = 8
	PointsGuess   = 2
	PointsInSync  = 1
	PointsSnap    = 3
	revealPause   = 3 * time.Second
	snapMinWait   = 2 * time.Second
	snapMaxWait   = 6 * time.Second
	snapSettle    = 2500 * time.Millisecond // wait for the slower player after the first reply
	snapTimeout   = 15 * time.Second
	maxButtonText = 20
)

type Phase string

const (
	PhaseWaiting   Phase = "waiting"
	PhaseReadMe    Phase = "readme"
	PhaseSnapReady Phase = "snap_ready"
	PhaseSnapGo    Phase = "snap_go"
	PhaseReveal    Phase = "reveal"
	PhaseFinished  Phase = "finished"
)

// Config carries the deployment details messages need.
type Config struct {
	BotNumber string // digits only, used for wa.me invite links
	WebURL    string // public site, used for live room links
}

type Player struct {
	ID    string `json:"id"` // WhatsApp number; never shown on the web
	Name  string `json:"name"`
	Score int    `json:"score"`
}

type ReadMe struct {
	Question int       `json:"question"`
	Answer   [2]string `json:"answer"` // canonical values, "" = not yet
	Guess    [2]string `json:"guess"`
}

type Snap struct {
	GoAt      time.Time    `json:"go_at"`
	Delivered [2]time.Time `json:"delivered"`
	Reply     [2]time.Time `json:"reply"`
}

type Result struct {
	Round    int       `json:"round"`
	Kind     string    `json:"kind"` // "readme" or "snap"
	Question string    `json:"question,omitempty"`
	Answers  [2]string `json:"answers,omitempty"`
	Guesses  [2]string `json:"guesses,omitempty"`
	InSync   bool      `json:"in_sync,omitempty"`
	Points   [2]int    `json:"points"`
	Ms       [2]int    `json:"ms,omitempty"` // snap reaction times, 0 = no reply
	Winner   int       `json:"winner"`       // snap winner, -1 = none
	Note     string    `json:"note,omitempty"`
}

type Room struct {
	Code      string    `json:"code"`
	DeckID    string    `json:"deck_id"`
	Phase     Phase     `json:"phase"`
	Players   []Player  `json:"players"`
	Round     int       `json:"round"`
	Order     []int     `json:"order"`
	ReadMe    *ReadMe   `json:"readme,omitempty"`
	Snap      *Snap     `json:"snap,omitempty"`
	History   []Result  `json:"history"`
	Seq       int       `json:"seq"`
	EndedBy   string    `json:"ended_by,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	// LatencyMs is how long the last move took from webhook receipt to saved
	// state. The store fills it in; the live room shows it.
	LatencyMs int `json:"latency_ms"`
}

// Message is a channel-neutral outgoing message.
type Message struct {
	Kind       string   `json:"kind"` // text, buttons, list
	Body       string   `json:"body"`
	Buttons    []Button `json:"buttons,omitempty"`
	ListButton string   `json:"list_button,omitempty"`
	Rows       []Row    `json:"rows,omitempty"`
	Tag        string   `json:"tag,omitempty"` // "snap_go" asks for delivery tracking
}

type Button struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type Row struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
}

type Send struct {
	To  string  `json:"to"`
	Msg Message `json:"msg"`
}

type Timer struct {
	At   time.Time `json:"at"`
	Kind string    `json:"kind"` // next_round, snap_go, snap_settle, snap_timeout
	Seq  int       `json:"seq"`
}

type Effects struct {
	Sends  []Send
	Timers []Timer
}

func (e *Effects) send(to string, m Message) { e.Sends = append(e.Sends, Send{To: to, Msg: m}) }

var (
	ErrNotWaiting = errors.New("room is not waiting for a player")
	ErrOwnRoom    = errors.New("you cannot join your own room")
)

// IsSnapRound says whether round n is a Snap round (every third round).
func IsSnapRound(n int) bool { return n%3 == 0 }

func NewRoom(code, deckID string, host Player, now time.Time, rng *rand.Rand) (*Room, error) {
	d, ok := DeckByID(deckID)
	if !ok {
		return nil, fmt.Errorf("unknown deck %q", deckID)
	}
	order := rng.Perm(len(d.Questions))
	return &Room{Code: code, DeckID: deckID, Phase: PhaseWaiting, Players: []Player{host}, Order: order,
		History: []Result{}, CreatedAt: now, UpdatedAt: now}, nil
}

func (r *Room) deck() Deck { d, _ := DeckByID(r.DeckID); return d }

// DeckName is the human name of the room's deck.
func (r *Room) DeckName() string { return r.deck().Name }

// question returns the question for the room's current Read Me round.
func (r *Room) question(i int) Question {
	d := r.deck()
	if len(d.Questions) == 0 {
		return Question{}
	}
	return d.Questions[r.Order[i%len(r.Order)]%len(d.Questions)]
}

// QuestionText is the current Read Me question, or "".
func (r *Room) QuestionText() string {
	if r.ReadMe == nil {
		return ""
	}
	return r.question(r.ReadMe.Question).Text
}

// PlayerIndex finds a player by WhatsApp ID, or -1.
func (r *Room) PlayerIndex(id string) int {
	for i, p := range r.Players {
		if p.ID == id {
			return i
		}
	}
	return -1
}

func (r *Room) other(i int) int { return 1 - i }

func (r *Room) both(fx *Effects, m Message) {
	for _, p := range r.Players {
		fx.send(p.ID, m)
	}
}

// InviteLink is the wa.me link a host forwards to a friend.
func InviteLink(cfg Config, code string) string {
	return "https://wa.me/" + cfg.BotNumber + "?text=" + url.QueryEscape("JOIN "+code)
}

func liveLink(cfg Config, code string) string {
	return strings.TrimRight(cfg.WebURL, "/") + "/r/" + code
}

// HostMessages are sent to the host right after the room is created.
func (r *Room) HostMessages(cfg Config) Effects {
	var fx Effects
	host := r.Players[0]
	fx.send(host.ID, Message{Kind: "text", Body: fmt.Sprintf(
		"Nice, *%s* it is. Forward the next message to the person you want to play with.", r.DeckName())})
	fx.send(host.ID, Message{Kind: "text", Body: fmt.Sprintf(
		"Play *Sync* with me? Deck: %s. Tap to join:\n%s", r.DeckName(), InviteLink(cfg, r.Code))})
	fx.send(host.ID, Message{Kind: "text", Body: "I'll start the game as soon as they join. Send *stop* to cancel."})
	return fx
}

// Join adds the second player and starts round 1.
func (r *Room) Join(p Player, cfg Config, now time.Time, rng *rand.Rand) (Effects, error) {
	if r.Phase != PhaseWaiting || len(r.Players) != 1 {
		return Effects{}, ErrNotWaiting
	}
	if r.Players[0].ID == p.ID {
		return Effects{}, ErrOwnRoom
	}
	r.Players = append(r.Players, p)
	var fx Effects
	a, b := r.Players[0], r.Players[1]
	intro := "You're in with *%s*. Deck: %s · %d rounds.\nAnswer for yourself, then guess their answer. Every third round is a *Snap* round: fastest reply wins.\nWatch live: %s"
	fx.send(a.ID, Message{Kind: "text", Body: fmt.Sprintf(intro, b.Name, r.DeckName(), TotalRounds, liveLink(cfg, r.Code))})
	fx.send(b.ID, Message{Kind: "text", Body: fmt.Sprintf(intro, a.Name, r.DeckName(), TotalRounds, liveLink(cfg, r.Code))})
	r.Round = 1
	r.startRound(&fx, cfg, now, rng)
	r.UpdatedAt = now
	return fx, nil
}

func (r *Room) startRound(fx *Effects, cfg Config, now time.Time, rng *rand.Rand) {
	if r.Round > TotalRounds {
		r.finish(fx, cfg, "")
		return
	}
	r.Seq++
	if IsSnapRound(r.Round) {
		r.Phase, r.ReadMe, r.Snap = PhaseSnapReady, nil, &Snap{}
		r.both(fx, Message{Kind: "text", Body: fmt.Sprintf(
			"*Round %d of %d · SNAP*\nWait for it… when you see *GO*, reply with anything. Reply too early and it's a false start.", r.Round, TotalRounds)})
		wait := snapMinWait + time.Duration(rng.Int64N(int64(snapMaxWait-snapMinWait)))
		fx.Timers = append(fx.Timers, Timer{At: now.Add(wait), Kind: "snap_go", Seq: r.Seq})
		return
	}
	r.Phase, r.Snap = PhaseReadMe, nil
	r.ReadMe = &ReadMe{Question: r.Round - 1}
	qs := r.question(r.ReadMe.Question)
	buttons := make([]Button, 3)
	for i, o := range qs.Options {
		buttons[i] = Button{ID: fmt.Sprintf("a:%d:%d", r.Round, i), Title: clip(o)}
	}
	r.both(fx, Message{Kind: "buttons", Body: fmt.Sprintf("*Round %d of %d · About you*\n%s", r.Round, TotalRounds, qs.Text), Buttons: buttons})
}

// isWho reports whether a question's options are "Me" / "You" / other.
func isWho(q Question) bool { return q.Options[0] == "Me" && q.Options[1] == "You" }

// canonical turns player i's chosen option into a value both players share,
// so that "Me" from one player and "You" from the other mean the same person.
func canonical(q Question, i, opt int) string {
	if isWho(q) {
		switch opt {
		case 0:
			return fmt.Sprintf("p%d", i)
		case 1:
			return fmt.Sprintf("p%d", 1-i)
		}
	}
	return fmt.Sprintf("o%d", opt)
}

// label turns a canonical value into words for player `viewer`.
func (r *Room) label(q Question, val string, viewer int) string {
	switch val {
	case "p0", "p1":
		who := int(val[1] - '0')
		if who == viewer {
			return "You"
		}
		return r.Players[who].Name
	}
	if len(val) == 2 && val[0] == 'o' {
		return q.Options[int(val[1]-'0')]
	}
	return ""
}

// guessOptions are the buttons shown when player g guesses the other's answer.
func (r *Room) guessOptions(q Question, g int) ([3]string, [3]string) {
	o := r.other(g)
	if isWho(q) {
		return [3]string{fmt.Sprintf("p%d", o), fmt.Sprintf("p%d", g), "o2"},
			[3]string{clip(r.Players[o].Name), "Me", clip(q.Options[2])}
	}
	return [3]string{"o0", "o1", "o2"}, [3]string{clip(q.Options[0]), clip(q.Options[1]), clip(q.Options[2])}
}

// Pick handles a button tap: "a:<round>:<n>" to answer, "g:<round>:<n>" to guess.
func (r *Room) Pick(i int, buttonID string, cfg Config, now time.Time) Effects {
	var fx Effects
	var kind string
	var round, opt int
	if _, err := fmt.Sscanf(strings.ReplaceAll(buttonID, ":", " "), "%s %d %d", &kind, &round, &opt); err != nil {
		return fx
	}
	if r.Phase != PhaseReadMe || r.ReadMe == nil || round != r.Round || opt < 0 || opt > 2 {
		return fx // stale or unknown tap
	}
	q := r.question(r.ReadMe.Question)
	me := r.Players[i]
	switch kind {
	case "a":
		if r.ReadMe.Answer[i] != "" {
			return fx
		}
		r.ReadMe.Answer[i] = canonical(q, i, opt)
		_, titles := r.guessOptions(q, i)
		buttons := make([]Button, 3)
		for n := range 3 {
			buttons[n] = Button{ID: fmt.Sprintf("g:%d:%d", r.Round, n), Title: titles[n]}
		}
		fx.send(me.ID, Message{Kind: "buttons", Body: fmt.Sprintf("*Now guess:* what did %s pick?", r.Players[r.other(i)].Name), Buttons: buttons})
	case "g":
		if r.ReadMe.Answer[i] == "" || r.ReadMe.Guess[i] != "" {
			return fx
		}
		vals, _ := r.guessOptions(q, i)
		r.ReadMe.Guess[i] = vals[opt]
		o := r.other(i)
		if r.ReadMe.Guess[o] == "" {
			fx.send(me.ID, Message{Kind: "text", Body: fmt.Sprintf("Locked in. Waiting for %s…", r.Players[o].Name)})
			break
		}
		r.revealReadMe(&fx, cfg, now)
	}
	r.UpdatedAt = now
	return fx
}

func (r *Room) revealReadMe(fx *Effects, cfg Config, now time.Time) {
	q := r.question(r.ReadMe.Question)
	rm := r.ReadMe
	res := Result{Round: r.Round, Kind: "readme", Question: q.Text, Winner: -1}
	inSync := rm.Answer[0] == rm.Answer[1]
	for i := range 2 {
		if rm.Guess[i] == rm.Answer[r.other(i)] {
			res.Points[i] += PointsGuess
		}
		if inSync {
			res.Points[i] += PointsInSync
		}
		res.Answers[i] = r.label(q, rm.Answer[i], -1)
		res.Guesses[i] = r.label(q, rm.Guess[i], -1)
		r.Players[i].Score += res.Points[i]
	}
	res.InSync = inSync
	r.History = append(r.History, res)
	for i, p := range r.Players {
		o := r.other(i)
		var b strings.Builder
		fmt.Fprintf(&b, "*Round %d · Reveal*\n", r.Round)
		if inSync {
			fmt.Fprintf(&b, "You both picked *%s*. In sync, +%d each.\n", r.label(q, rm.Answer[i], i), PointsInSync)
		} else {
			fmt.Fprintf(&b, "You picked *%s*. %s picked *%s*.\n", r.label(q, rm.Answer[i], i), r.Players[o].Name, r.label(q, rm.Answer[o], i))
		}
		if rm.Guess[i] == rm.Answer[o] {
			fmt.Fprintf(&b, "Your guess was right: *+%d*\n", PointsGuess)
		} else {
			b.WriteString("Your guess missed.\n")
		}
		if rm.Guess[o] == rm.Answer[i] {
			fmt.Fprintf(&b, "%s read you right: +%d for them\n", r.Players[o].Name, PointsGuess)
		} else {
			fmt.Fprintf(&b, "%s guessed wrong about you.\n", r.Players[o].Name)
		}
		b.WriteString(r.scoreLine(i))
		if IsSnapRound(r.Round+1) && r.Round < TotalRounds {
			b.WriteString("\n\nNext up: a *Snap* round. Keep this chat open.")
		}
		fx.send(p.ID, Message{Kind: "text", Body: b.String()})
	}
	r.toReveal(fx, now)
}

func (r *Room) scoreLine(viewer int) string {
	o := r.other(viewer)
	return fmt.Sprintf("\nScore: You %d · %s %d", r.Players[viewer].Score, r.Players[o].Name, r.Players[o].Score)
}

func (r *Room) toReveal(fx *Effects, now time.Time) {
	r.Phase = PhaseReveal
	r.Seq++
	fx.Timers = append(fx.Timers, Timer{At: now.Add(revealPause), Kind: "next_round", Seq: r.Seq})
}

// Tick handles a timer firing. Timers from an earlier phase are ignored.
func (r *Room) Tick(kind string, seq int, cfg Config, now time.Time, rng *rand.Rand) Effects {
	var fx Effects
	if seq != r.Seq || r.Phase == PhaseFinished {
		return fx
	}
	switch kind {
	case "next_round":
		if r.Phase == PhaseReveal {
			r.Round++
			r.startRound(&fx, cfg, now, rng)
		}
	case "snap_go":
		if r.Phase == PhaseSnapReady {
			r.Phase = PhaseSnapGo
			r.Snap.GoAt = now
			r.Seq++
			r.both(&fx, Message{Kind: "text", Body: "*GO*", Tag: "snap_go"})
			fx.Timers = append(fx.Timers, Timer{At: now.Add(snapTimeout), Kind: "snap_timeout", Seq: r.Seq})
		}
	case "snap_settle", "snap_timeout":
		if r.Phase == PhaseSnapGo {
			r.resolveSnap(&fx, -1, now)
		}
	}
	if len(fx.Sends) > 0 || len(fx.Timers) > 0 {
		r.UpdatedAt = now
	}
	return fx
}

// Delivered records when WhatsApp delivered the GO message to player i, so
// each player's reaction time starts from when GO actually reached them.
func (r *Room) Delivered(i int, tag string, at time.Time) {
	if tag != "snap_go" || r.Snap == nil || r.Phase != PhaseSnapGo {
		return
	}
	if r.Snap.Delivered[i].IsZero() && !at.Before(r.Snap.GoAt) {
		r.Snap.Delivered[i] = at
	}
}

// Reply handles any free text during a Snap round. It reports whether the
// text was used, so the caller can nudge the player otherwise.
func (r *Room) Reply(i int, at time.Time) (Effects, bool) {
	var fx Effects
	switch r.Phase {
	case PhaseSnapReady:
		r.resolveSnap(&fx, i, at) // false start
		return fx, true
	case PhaseSnapGo:
		if !r.Snap.Reply[i].IsZero() {
			return fx, true
		}
		r.Snap.Reply[i] = at
		if !r.Snap.Reply[r.other(i)].IsZero() {
			r.resolveSnap(&fx, -1, at)
			return fx, true
		}
		r.Seq++
		fx.Timers = append(fx.Timers, Timer{At: at.Add(snapSettle), Kind: "snap_settle", Seq: r.Seq})
		r.UpdatedAt = at
		return fx, true
	}
	return fx, false
}

func (r *Room) reaction(i int) int {
	s := r.Snap
	if s.Reply[i].IsZero() {
		return 0
	}
	start := s.GoAt
	if !s.Delivered[i].IsZero() && s.Delivered[i].Before(s.Reply[i]) {
		start = s.Delivered[i]
	}
	ms := int(s.Reply[i].Sub(start) / time.Millisecond)
	return max(ms, 1)
}

func (r *Room) resolveSnap(fx *Effects, falseStart int, now time.Time) {
	res := Result{Round: r.Round, Kind: "snap", Winner: -1}
	if falseStart >= 0 {
		res.Winner = r.other(falseStart)
		res.Note = r.Players[falseStart].Name + " jumped early"
	} else {
		res.Ms = [2]int{r.reaction(0), r.reaction(1)}
		switch {
		case res.Ms[0] > 0 && (res.Ms[1] == 0 || res.Ms[0] <= res.Ms[1]):
			res.Winner = 0
		case res.Ms[1] > 0:
			res.Winner = 1
		}
	}
	if res.Winner >= 0 {
		res.Points[res.Winner] = PointsSnap
		r.Players[res.Winner].Score += PointsSnap
	}
	r.History = append(r.History, res)
	for i, p := range r.Players {
		o := r.other(i)
		var b strings.Builder
		fmt.Fprintf(&b, "*Round %d · Snap result*\n", r.Round)
		switch {
		case falseStart == i:
			fmt.Fprintf(&b, "False start! You replied before GO. *+%d %s*", PointsSnap, r.Players[o].Name)
		case falseStart == o:
			fmt.Fprintf(&b, "%s replied before GO. Free points: *+%d you*", r.Players[o].Name, PointsSnap)
		case res.Winner < 0:
			b.WriteString("Nobody replied. No points this time.")
		default:
			for _, k := range []int{i, o} {
				name := "You"
				if k == o {
					name = r.Players[o].Name
				}
				if res.Ms[k] > 0 {
					fmt.Fprintf(&b, "%s: %d ms\n", name, res.Ms[k])
				} else {
					fmt.Fprintf(&b, "%s: no reply\n", name)
				}
			}
			if res.Winner == i {
				fmt.Fprintf(&b, "You snapped it. *+%d*", PointsSnap)
			} else {
				fmt.Fprintf(&b, "%s snapped it. +%d for them", r.Players[o].Name, PointsSnap)
			}
		}
		b.WriteString("\n" + r.scoreLine(i))
		fx.send(p.ID, Message{Kind: "text", Body: b.String()})
	}
	r.Snap = nil
	r.toReveal(fx, now)
}

// Quit ends the game early on behalf of player i.
func (r *Room) Quit(i int, cfg Config) Effects {
	var fx Effects
	if r.Phase == PhaseFinished {
		return fx
	}
	if r.Phase == PhaseWaiting {
		r.Phase, r.EndedBy = PhaseFinished, r.Players[i].Name
		fx.send(r.Players[i].ID, Message{Kind: "text", Body: "Cancelled. Send *play* whenever you want a new game."})
		return fx
	}
	r.finish(&fx, cfg, r.Players[i].Name)
	return fx
}

func (r *Room) finish(fx *Effects, cfg Config, endedBy string) {
	r.Phase, r.EndedBy, r.ReadMe, r.Snap = PhaseFinished, endedBy, nil, nil
	r.Seq++
	syncs, readmes := 0, 0
	for _, h := range r.History {
		if h.Kind == "readme" {
			readmes++
			if h.InSync {
				syncs++
			}
		}
	}
	for i, p := range r.Players {
		o := r.other(i)
		var b strings.Builder
		if endedBy != "" {
			fmt.Fprintf(&b, "*Game ended by %s*\n", endedBy)
		} else {
			b.WriteString("*Game over*\n")
		}
		me, them := r.Players[i].Score, r.Players[o].Score
		switch {
		case me > them:
			fmt.Fprintf(&b, "You win, %d to %d.\n", me, them)
		case me < them:
			fmt.Fprintf(&b, "%s wins, %d to %d.\n", r.Players[o].Name, them, me)
		default:
			fmt.Fprintf(&b, "A draw at %d each.\n", me)
		}
		if readmes > 0 {
			fmt.Fprintf(&b, "You were in sync on %d of %d questions.\n", syncs, readmes)
		}
		fmt.Fprintf(&b, "Full recap: %s", liveLink(cfg, r.Code))
		fx.send(p.ID, Message{Kind: "buttons", Body: b.String(), Buttons: []Button{{ID: "again", Title: "Play again"}}})
	}
}

// clip keeps button titles within WhatsApp's 20-character limit.
func clip(s string) string {
	rs := []rune(s)
	if len(rs) <= maxButtonText {
		return s
	}
	return string(rs[:maxButtonText-1]) + "…"
}
