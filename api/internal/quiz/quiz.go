// Package quiz holds Rep Your Uni's rules: the question bank, question sets,
// scoring and university ratings. It does no I/O.
package quiz

import (
	"crypto/sha1"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"math"
	"math/rand/v2"
	"time"
)

const (
	QuestionsPerMatch = 5
	TimeLimit         = 30 * time.Second        // objective questions solvable by hand
	Grace             = 1500 * time.Millisecond // network allowance on top of TimeLimit
	MaxPoints         = 100                     // per question: 50 for right + up to 50 for speed
	StartRating       = 1500.0
	K                 = 24.0
)

type Category struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// Categories in menu order. "mixed" draws from all of them.
var Categories = []Category{
	{"mixed", "Mixed"},
	{"arts", "Arts"},
	{"sciences", "Sciences"},
	{"eng", "Engineering"},
	{"ges", "GES"},
	{"fin", "Finance"},
}

func ValidCategory(id string) bool {
	for _, c := range Categories {
		if c.ID == id {
			return true
		}
	}
	return false
}

type Question struct {
	ID       string    `json:"id"`
	Category string    `json:"c"`
	Text     string    `json:"q"`
	Answers  [4]string `json:"a"` // the first is correct
}

//go:embed questions.json
var questionsJSON []byte

var (
	questions []Question
	byID      map[string]Question
)

func init() {
	if err := json.Unmarshal(questionsJSON, &questions); err != nil {
		panic("quiz: bad questions.json: " + err.Error())
	}
	byID = make(map[string]Question, len(questions))
	for i := range questions {
		sum := sha1.Sum([]byte(questions[i].Text))
		questions[i].ID = hex.EncodeToString(sum[:5]) // stable across reorders
		byID[questions[i].ID] = questions[i]
	}
}

func Questions() []Question { return questions }

// Item is one question in a match with its option order. Both players see
// the same order, so a match is fair.
type Item struct {
	QID  string `json:"qid"`
	Perm [4]int `json:"perm"` // shown option i is Answers[Perm[i]]
}

// Shown is a question as sent to a player: no answer included.
type Shown struct {
	Index    int       `json:"index"`
	Category string    `json:"category"`
	Text     string    `json:"text"`
	Options  [4]string `json:"options"`
}

func (it Item) Show(index int) Shown {
	q := byID[it.QID]
	s := Shown{Index: index, Category: q.Category, Text: q.Text}
	for i, p := range it.Perm {
		s.Options[i] = q.Answers[p]
	}
	return s
}

// Correct is the shown position of the right answer.
func (it Item) Correct() int {
	for i, p := range it.Perm {
		if p == 0 {
			return i
		}
	}
	return -1
}

// NewSet picks QuestionsPerMatch distinct questions from a category.
func NewSet(category string, rng *rand.Rand) []Item {
	var pool []Question
	for _, q := range questions {
		if category == "mixed" || q.Category == category {
			pool = append(pool, q)
		}
	}
	rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	n := min(QuestionsPerMatch, len(pool))
	set := make([]Item, n)
	for i := 0; i < n; i++ {
		perm := rng.Perm(4)
		set[i] = Item{QID: pool[i].ID, Perm: [4]int{perm[0], perm[1], perm[2], perm[3]}}
	}
	return set
}

// Points for one answer: nothing if wrong or late, else 50 plus up to 50 for
// speed, falling evenly to 0 at the time limit.
func Points(correct bool, took time.Duration) int {
	if !correct || took > TimeLimit+Grace {
		return 0
	}
	left := TimeLimit - took
	if left < 0 {
		left = 0
	}
	return 50 + int(math.Round(50*float64(left)/float64(TimeLimit)))
}

// Late reports whether an answer came after the limit (and grace).
func Late(took time.Duration) bool { return took > TimeLimit+Grace }

// Elo returns new ratings after a game; score is 1 if a won, 0.5 for a draw,
// 0 if b won.
func Elo(a, b, score float64) (float64, float64) {
	expected := 1 / (1 + math.Pow(10, (b-a)/400))
	delta := K * (score - expected)
	return a + delta, b - delta
}
