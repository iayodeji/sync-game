package game

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

var cfg = Config{BotNumber: "2348000000000", WebURL: "https://sync.example"}

func newGame(t *testing.T, deck string) (*Room, time.Time, *rand.Rand) {
	t.Helper()
	rng := rand.New(rand.NewPCG(1, 2))
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	r, err := NewRoom("K7Q2", deck, Player{ID: "111", Name: "Tolu"}, now, rng)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Join(Player{ID: "222", Name: "Dami"}, cfg, now, rng); err != nil {
		t.Fatal(err)
	}
	return r, now, rng
}

func play(t *testing.T, r *Room, i int, answer, guess int, now time.Time) Effects {
	t.Helper()
	r.Pick(i, ids("a", r.Round, answer), cfg, now)
	return r.Pick(i, ids("g", r.Round, guess), cfg, now)
}

func ids(kind string, round, n int) string { return fmt.Sprintf("%s:%d:%d", kind, round, n) }

func TestDeckButtonsFitWhatsApp(t *testing.T) {
	for _, d := range Decks() {
		if len(d.Questions) < TotalRounds {
			t.Errorf("%s has %d questions, need %d", d.ID, len(d.Questions), TotalRounds)
		}
		for _, q := range d.Questions {
			for _, o := range q.Options {
				if utf8.RuneCountInString(o) > maxButtonText {
					t.Errorf("%s: option %q is over %d characters", d.ID, o, maxButtonText)
				}
			}
		}
	}
}

func TestJoinStartsRoundOneForBoth(t *testing.T) {
	r, _, _ := newGame(t, "naija-life")
	if r.Phase != PhaseReadMe || r.Round != 1 {
		t.Fatalf("phase %s round %d", r.Phase, r.Round)
	}
	if _, err := r.Join(Player{ID: "333", Name: "X"}, cfg, time.Now(), rand.New(rand.NewPCG(1, 1))); err != ErrNotWaiting {
		t.Fatalf("third player: %v", err)
	}
}

func TestCannotJoinOwnRoom(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	r, _ := NewRoom("AAAA", "first-meet", Player{ID: "111", Name: "Tolu"}, time.Now(), rng)
	if _, err := r.Join(Player{ID: "111", Name: "Tolu"}, cfg, time.Now(), rng); err != ErrOwnRoom {
		t.Fatalf("got %v", err)
	}
}

func TestReadMeScoring(t *testing.T) {
	r, now, _ := newGame(t, "naija-life")
	// Both pick option 0 (in sync). Tolu guesses right, Dami guesses wrong.
	fx := play(t, r, 0, 0, 0, now)
	if len(fx.Sends) != 1 || !strings.Contains(fx.Sends[0].Msg.Body, "Waiting for Dami") {
		t.Fatalf("expected a waiting message, got %+v", fx.Sends)
	}
	fx = play(t, r, 1, 0, 1, now)
	if r.Phase != PhaseReveal {
		t.Fatalf("phase %s", r.Phase)
	}
	if got := [2]int{r.Players[0].Score, r.Players[1].Score}; got != [2]int{3, 1} {
		t.Fatalf("scores %v, want [3 1]", got)
	}
	if len(fx.Sends) != 2 || len(fx.Timers) != 1 || fx.Timers[0].Kind != "next_round" {
		t.Fatalf("reveal effects %+v", fx)
	}
	if !r.History[0].InSync {
		t.Fatal("expected in sync")
	}
}

func TestWhoQuestionsCompareThePerson(t *testing.T) {
	r, now, _ := newGame(t, "squad")
	// Force a who-question.
	for i, q := range r.deck().Questions {
		if isWho(q) {
			r.Order[0] = i
			break
		}
	}
	// Tolu says "Me" (Tolu). Dami says "You" (also Tolu): they agree.
	// Tolu guesses Dami picked "Me" from Tolu's view = button 1 (guesser).
	r.Pick(0, "a:1:0", cfg, now)
	r.Pick(1, "a:1:1", cfg, now)
	r.Pick(0, "g:1:1", cfg, now) // Tolu guesses Dami chose Tolu
	r.Pick(1, "g:1:0", cfg, now) // Dami guesses Tolu chose Tolu (the other)
	h := r.History[0]
	if !h.InSync {
		t.Fatalf("expected agreement, got %+v", h)
	}
	if h.Points != [2]int{3, 3} {
		t.Fatalf("points %v, want [3 3]", h.Points)
	}
	if h.Answers[0] != "Tolu" || h.Answers[1] != "Tolu" {
		t.Fatalf("answers %v", h.Answers)
	}
}

func TestStaleAndDuplicateTapsAreIgnored(t *testing.T) {
	r, now, _ := newGame(t, "first-meet")
	r.Pick(0, "a:1:0", cfg, now)
	if fx := r.Pick(0, "a:1:2", cfg, now); len(fx.Sends) != 0 {
		t.Fatal("second answer should be ignored")
	}
	if r.ReadMe.Answer[0] != "o0" {
		t.Fatalf("answer changed to %s", r.ReadMe.Answer[0])
	}
	if fx := r.Pick(1, "a:7:0", cfg, now); len(fx.Sends) != 0 {
		t.Fatal("tap for another round should be ignored")
	}
	if fx := r.Pick(1, "g:1:0", cfg, now); len(fx.Sends) != 0 {
		t.Fatal("guess before answering should be ignored")
	}
}

func advanceToSnap(t *testing.T, r *Room, now time.Time, rng *rand.Rand) {
	t.Helper()
	for r.Phase != PhaseSnapReady {
		switch r.Phase {
		case PhaseReadMe:
			play(t, r, 0, 0, 0, now)
			play(t, r, 1, 1, 1, now)
		case PhaseReveal:
			r.Tick("next_round", r.Seq, cfg, now, rng)
		default:
			t.Fatalf("unexpected phase %s", r.Phase)
		}
	}
}

func TestSnapUsesDeliveryTimeForFairness(t *testing.T) {
	r, now, rng := newGame(t, "first-meet")
	advanceToSnap(t, r, now, rng)
	if r.Round != 3 {
		t.Fatalf("snap on round %d", r.Round)
	}
	before := [2]int{r.Players[0].Score, r.Players[1].Score}
	goAt := now.Add(4 * time.Second)
	fx := r.Tick("snap_go", r.Seq, cfg, goAt, rng)
	if len(fx.Sends) != 2 || fx.Sends[0].Msg.Tag != "snap_go" {
		t.Fatalf("GO effects %+v", fx)
	}
	// Tolu's GO arrives fast; Dami's network is slow by 900 ms.
	r.Delivered(0, "snap_go", goAt.Add(100*time.Millisecond))
	r.Delivered(1, "snap_go", goAt.Add(1000*time.Millisecond))
	r.Reply(0, goAt.Add(700*time.Millisecond))  // 600 ms reaction
	r.Reply(1, goAt.Add(1400*time.Millisecond)) // 400 ms reaction: Dami wins
	h := r.History[len(r.History)-1]
	if h.Kind != "snap" || h.Winner != 1 || h.Ms != [2]int{600, 400} {
		t.Fatalf("snap result %+v", h)
	}
	if r.Players[1].Score != before[1]+PointsSnap {
		t.Fatal("winner did not get snap points")
	}
}

func TestSnapFalseStart(t *testing.T) {
	r, now, rng := newGame(t, "first-meet")
	advanceToSnap(t, r, now, rng)
	before := r.Players[1].Score
	r.Reply(0, now.Add(time.Second))
	h := r.History[len(r.History)-1]
	if h.Winner != 1 || r.Players[1].Score != before+PointsSnap {
		t.Fatalf("false start result %+v", h)
	}
	if r.Phase != PhaseReveal {
		t.Fatalf("phase %s", r.Phase)
	}
}

func TestSnapSingleReplyWinsAfterSettle(t *testing.T) {
	r, now, rng := newGame(t, "first-meet")
	advanceToSnap(t, r, now, rng)
	r.Tick("snap_go", r.Seq, cfg, now, rng)
	fx, used := r.Reply(0, now.Add(300*time.Millisecond))
	if !used || len(fx.Timers) != 1 || fx.Timers[0].Kind != "snap_settle" {
		t.Fatalf("expected settle timer, got %+v", fx)
	}
	r.Tick("snap_settle", fx.Timers[0].Seq, cfg, now.Add(3*time.Second), rng)
	h := r.History[len(r.History)-1]
	if h.Winner != 0 || h.Ms[1] != 0 {
		t.Fatalf("result %+v", h)
	}
}

func TestStaleTimersAreIgnored(t *testing.T) {
	r, now, rng := newGame(t, "first-meet")
	old := r.Seq - 1
	if fx := r.Tick("next_round", old, cfg, now, rng); len(fx.Sends) != 0 || r.Round != 1 {
		t.Fatal("stale timer changed the room")
	}
}

func TestFullGameFinishes(t *testing.T) {
	r, now, rng := newGame(t, "christmas")
	for steps := 0; r.Phase != PhaseFinished; steps++ {
		if steps > 200 {
			t.Fatal("game did not finish")
		}
		switch r.Phase {
		case PhaseReadMe:
			play(t, r, 0, 0, 0, now)
			play(t, r, 1, 0, 0, now)
		case PhaseSnapReady:
			r.Tick("snap_go", r.Seq, cfg, now, rng)
		case PhaseSnapGo:
			r.Reply(1, now.Add(200*time.Millisecond))
			r.Reply(0, now.Add(300*time.Millisecond))
		case PhaseReveal:
			r.Tick("next_round", r.Seq, cfg, now, rng)
		}
	}
	if len(r.History) != TotalRounds {
		t.Fatalf("history has %d rounds", len(r.History))
	}
	var sum [2]int
	for _, h := range r.History {
		sum[0] += h.Points[0]
		sum[1] += h.Points[1]
	}
	if sum != [2]int{r.Players[0].Score, r.Players[1].Score} {
		t.Fatalf("history points %v do not match scores", sum)
	}
	if last := r.History[len(r.History)-1]; last.Kind != "readme" || r.History[2].Winner != 1 || r.History[5].Winner != 1 {
		t.Fatalf("expected Dami to win both snaps: %+v %+v", r.History[2], r.History[5])
	}
}

func TestQuitEndsGame(t *testing.T) {
	r, _, _ := newGame(t, "first-meet")
	fx := r.Quit(1, cfg)
	if r.Phase != PhaseFinished || r.EndedBy != "Dami" || len(fx.Sends) != 2 {
		t.Fatalf("quit: phase %s ended %q sends %d", r.Phase, r.EndedBy, len(fx.Sends))
	}
}

func TestInviteLink(t *testing.T) {
	if got := InviteLink(cfg, "K7Q2"); got != "https://wa.me/2348000000000?text=JOIN+K7Q2" {
		t.Fatal(got)
	}
}
