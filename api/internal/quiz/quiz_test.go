package quiz

import (
	"math"
	"math/rand/v2"
	"testing"
	"time"
)

func TestBankIsWellFormed(t *testing.T) {
	seen := map[string]bool{}
	counts := map[string]int{}
	for _, q := range Questions() {
		if seen[q.ID] {
			t.Errorf("duplicate question id for %q", q.Text)
		}
		seen[q.ID] = true
		counts[q.Category]++
		opts := map[string]bool{}
		for _, a := range q.Answers {
			if a == "" || opts[a] {
				t.Errorf("%q has an empty or repeated option", q.Text)
			}
			opts[a] = true
		}
	}
	for _, c := range Categories {
		if c.ID != "mixed" && counts[c.ID] < 2*QuestionsPerMatch {
			t.Errorf("category %s has only %d questions", c.ID, counts[c.ID])
		}
	}
}

func TestSetsAreDistinctAndCorrectIsTracked(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for _, c := range Categories {
		set := NewSet(c.ID, rng)
		if len(set) != QuestionsPerMatch {
			t.Fatalf("%s: %d questions", c.ID, len(set))
		}
		ids := map[string]bool{}
		for i, it := range set {
			if ids[it.QID] {
				t.Fatalf("%s: repeated question", c.ID)
			}
			ids[it.QID] = true
			shown := it.Show(i)
			if shown.Options[it.Correct()] != byID[it.QID].Answers[0] {
				t.Fatalf("correct option lost in shuffle")
			}
			if c.ID != "mixed" && shown.Category != c.ID {
				t.Fatalf("question from %s in a %s set", shown.Category, c.ID)
			}
		}
	}
}

func TestPoints(t *testing.T) {
	cases := []struct {
		correct bool
		took    time.Duration
		want    int
	}{
		{true, 0, 100},
		{true, 15 * time.Second, 75},
		{true, 30 * time.Second, 50},
		{true, 31 * time.Second, 50}, // inside the grace window
		{true, 32 * time.Second, 0},  // too late
		{false, time.Second, 0},
	}
	for _, c := range cases {
		if got := Points(c.correct, c.took); got != c.want {
			t.Errorf("Points(%v, %v) = %d, want %d", c.correct, c.took, got, c.want)
		}
	}
}

func TestElo(t *testing.T) {
	a, b := Elo(1500, 1500, 1)
	if math.Abs(a-1512) > 0.01 || math.Abs(b-1488) > 0.01 {
		t.Fatalf("even game: %v %v", a, b)
	}
	a, b = Elo(1600, 1400, 1) // favourite wins: small change
	if a-1600 > 6 || 1400-b > 6 {
		t.Fatalf("favourite win moved too much: %v %v", a, b)
	}
	a, b = Elo(1500, 1500, 0.5)
	if a != 1500 || b != 1500 {
		t.Fatalf("draw between equals should not move: %v %v", a, b)
	}
}

func TestUnisAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, u := range Unis() {
		if seen[u.ID] || u.Short == "" || u.Name == "" {
			t.Fatalf("bad or duplicate uni %+v", u)
		}
		seen[u.ID] = true
	}
}
