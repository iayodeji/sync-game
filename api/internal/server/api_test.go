package server

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"testing"

	"syncgame/api/internal/quiz"
	"syncgame/api/internal/store"
)

type client struct {
	t    *testing.T
	base string
	http *http.Client
}

func newClient(t *testing.T, base string) *client {
	jar, _ := cookiejar.New(nil)
	return &client{t: t, base: base, http: &http.Client{Jar: jar}}
}

func (c *client) do(method, path string, body any, out any) int {
	c.t.Helper()
	var r io.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		r = bytes.NewReader(raw)
	}
	req, _ := http.NewRequest(method, c.base+path, r)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	if out != nil {
		json.NewDecoder(resp.Body).Decode(out)
	}
	return resp.StatusCode
}

func setup(t *testing.T) (*httptest.Server, *store.Store) {
	t.Helper()
	url := os.Getenv("SYNC_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set SYNC_TEST_DATABASE_URL to run the database tests")
	}
	ctx := context.Background()
	st, err := store.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Pool.Close)
	if _, err := st.Pool.Exec(ctx, `truncate players, matches, runs, uni_ratings, rivalries restart identity cascade`); err != nil {
		t.Fatal(err)
	}
	srv := &Server{Store: st, Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Hub: NewHub()}
	ts := httptest.NewServer(srv.Routes())
	t.Cleanup(ts.Close)
	return ts, st
}

func (c *client) join(uni, name string) {
	c.t.Helper()
	if code := c.do("POST", "/api/me", map[string]string{"uni": uni, "name": name}, nil); code != 200 {
		c.t.Fatalf("join %s: %d", uni, code)
	}
}

func (c *client) start(category string) string {
	c.t.Helper()
	var out struct{ Match string }
	if code := c.do("POST", "/api/play", map[string]string{"category": category}, &out); code != 200 {
		c.t.Fatalf("play: %d", code)
	}
	return out.Match
}

// playAll answers every question; right picks the correct option for the first n.
func (c *client) playAll(match string, right int) int {
	c.t.Helper()
	score := 0
	for i := 0; i < quiz.QuestionsPerMatch; i++ {
		var q struct {
			Question struct{ Index int }
		}
		if code := c.do("POST", "/api/match/"+match+"/next", nil, &q); code != 200 {
			c.t.Fatalf("next %d: %d", i, code)
		}
		// Right answers for the first `right` questions, wrong ones after.
		choice := (c.peekCorrect(match, i) + 1) % 4
		if i < right {
			choice = c.peekCorrect(match, i)
		}
		var res store.AnswerResult
		if code := c.do("POST", "/api/match/"+match+"/answer", map[string]int{"index": q.Question.Index, "choice": choice}, &res); code != 200 {
			c.t.Fatalf("answer %d: %d", i, code)
		}
		score = res.Score
	}
	return score
}

var testStore *store.Store

// peekCorrect reads the correct option straight from the database (tests only).
func (c *client) peekCorrect(match string, i int) int {
	var raw []byte
	if err := testStore.Pool.QueryRow(context.Background(), `select questions from matches where id = $1`, match).Scan(&raw); err != nil {
		c.t.Fatal(err)
	}
	var items []quiz.Item
	json.Unmarshal(raw, &items)
	return items[i].Correct()
}

func TestLiveMatchBetweenTwoUnis(t *testing.T) {
	ts, st := setup(t)
	testStore = st
	ui, lag := newClient(t, ts.URL), newClient(t, ts.URL)
	ui.join("ui", "Tolu")
	lag.join("unilag", "Dami")

	m1 := ui.start("ges")
	m2 := lag.start("ges")
	if m1 != m2 {
		t.Fatalf("players from different unis were not matched: %s vs %s", m1, m2)
	}
	ui.playAll(m1, 5)
	var mid store.View
	lag.do("GET", "/api/match/"+m1, nil, &mid)
	if mid.Status != "playing" || mid.Them == nil || mid.Them.Answered != 5 {
		t.Fatalf("mid-game view %+v", mid)
	}
	lag.playAll(m1, 2)

	var v store.View
	ui.do("GET", "/api/match/"+m1, nil, &v)
	if v.Status != "done" || v.Outcome != "win" || !v.Result.Counted || len(v.Review) != 5 {
		t.Fatalf("final view %+v", v)
	}
	var ranks struct {
		Rankings  []store.Ranking
		Rivalries []store.Rivalry
	}
	ui.do("GET", "/api/rankings", nil, &ranks)
	if len(ranks.Rankings) != 2 || ranks.Rankings[0].Uni != "ui" || ranks.Rankings[0].Rating <= 1500 {
		t.Fatalf("rankings %+v", ranks.Rankings)
	}
	var vs struct{ Record store.Rivalry }
	ui.do("GET", "/api/vs/unilag/ui", nil, &vs)
	if vs.Record.Games != 1 || vs.Record.XWins != 0 || vs.Record.YWins != 1 {
		t.Fatalf("rivalry from UNILAG's side %+v", vs.Record)
	}
}

func TestSameUniIsNotMatchedAndGhostsFillIn(t *testing.T) {
	ts, st := setup(t)
	testStore = st
	a, b, c := newClient(t, ts.URL), newClient(t, ts.URL), newClient(t, ts.URL)
	a.join("oau", "A")
	b.join("oau", "B")
	c.join("unn", "C")

	ma := a.start("sciences")
	mb := b.start("sciences")
	if ma == mb {
		t.Fatal("two OAU players were matched against each other")
	}
	// Nobody else came: A falls back. No ghosts exist yet, so it's solo.
	var v store.View
	a.do("POST", "/api/match/"+ma+"/fallback", nil, &v)
	if v.Mode != "solo" {
		t.Fatalf("expected solo, got %s", v.Mode)
	}
	a.playAll(ma, 3)
	a.do("GET", "/api/match/"+ma, nil, &v)
	if v.Status != "done" || v.Outcome != "solo" || v.Result.Counted {
		t.Fatalf("solo result %+v", v)
	}
	// B leaves (their waiting match expires); C (UNN) falls back and meets A's ghost.
	if _, err := st.Pool.Exec(context.Background(), `update matches set status = 'expired' where id = $1`, mb); err != nil {
		t.Fatal(err)
	}
	mc := c.start("sciences")
	c.do("POST", "/api/match/"+mc+"/fallback", nil, &v)
	if v.Mode != "ghost" || v.Them == nil || v.Them.Uni != "oau" || v.Them.Answered != 0 {
		t.Fatalf("expected an OAU ghost revealed step by step, got %+v", v.Them)
	}
	c.playAll(mc, 5)
	c.do("GET", "/api/match/"+mc, nil, &v)
	if v.Status != "done" || !v.Result.Counted || v.Outcome == "solo" {
		t.Fatalf("ghost result %+v", v)
	}
}

func TestServerTimesAnswersAndKeepsTheClock(t *testing.T) {
	ts, st := setup(t)
	testStore = st
	a := newClient(t, ts.URL)
	a.join("abu", "")
	m := a.start("eng")
	a.do("POST", "/api/match/"+m+"/fallback", nil, nil)
	var q1, q2 struct {
		Question quiz.Shown
		MsLeft   int64 `json:"ms_left"`
	}
	a.do("POST", "/api/match/"+m+"/next", nil, &q1)
	// Backdate the clock to simulate a slow answer.
	if _, err := st.Pool.Exec(context.Background(), `update runs set served = jsonb_build_array(to_jsonb(now() - interval '60 seconds')) where match_id = $1`, m); err != nil {
		t.Fatal(err)
	}
	a.do("POST", "/api/match/"+m+"/next", nil, &q2)
	if q2.Question.Text != q1.Question.Text || q2.MsLeft != 0 {
		t.Fatalf("asking again should keep the same question and clock: %+v", q2)
	}
	var res store.AnswerResult
	a.do("POST", "/api/match/"+m+"/answer", map[string]int{"index": 0, "choice": a.peekCorrect(m, 0)}, &res)
	if !res.Late || res.Points != 0 {
		t.Fatalf("late answer scored: %+v", res)
	}
	if code := a.do("POST", "/api/match/"+m+"/answer", map[string]int{"index": 0, "choice": 0}, nil); code != 409 {
		t.Fatalf("answering the same question twice: %d", code)
	}
}

func TestChallengeLink(t *testing.T) {
	ts, st := setup(t)
	testStore = st
	a, b := newClient(t, ts.URL), newClient(t, ts.URL)
	a.join("covenant", "A")
	b.join("babcock", "B")
	m := a.start("fin")
	a.do("POST", "/api/match/"+m+"/fallback", nil, nil)
	a.playAll(m, 4)
	var v store.View
	a.do("GET", "/api/match/"+m, nil, &v)
	run := v.You.RunID
	path := "/api/challenge/" + itoa(run)
	if code := a.do("POST", path, nil, nil); code != 409 {
		t.Fatalf("own challenge accepted: %d", code)
	}
	var out struct{ Match string }
	if code := b.do("POST", path, nil, &out); code != 200 {
		t.Fatalf("challenge: %d", code)
	}
	b.playAll(out.Match, 0)
	b.do("GET", "/api/match/"+out.Match, nil, &v)
	if v.Mode != "friend" || v.Outcome != "loss" || !v.Result.Counted {
		t.Fatalf("challenge result %+v", v)
	}
}

func itoa(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}

func TestInvitesCountRecruits(t *testing.T) {
	ts, st := setup(t)
	testStore = st
	a, b, c := newClient(t, ts.URL), newClient(t, ts.URL), newClient(t, ts.URL)
	a.join("unilag", "A")
	var me store.Player
	a.do("GET", "/api/me", nil, &me)
	if len(me.Code) < 4 || me.Recruits != 0 {
		t.Fatalf("new player %+v", me)
	}
	// The invite page shows who invited you, without their secret ID.
	var host map[string]any
	b.do("GET", "/api/invite/"+me.Code, nil, &host)
	if host["uni"] != "unilag" || host["id"] != nil {
		t.Fatalf("invite lookup %v", host)
	}
	for _, cl := range []*client{b, c} {
		if code := cl.do("POST", "/api/me", map[string]string{"uni": "ui", "name": "x", "ref": me.Code}, nil); code != 200 {
			t.Fatalf("join with ref: %d", code)
		}
	}
	// Saving again with a ref doesn't count twice; your own code never counts.
	b.do("POST", "/api/me", map[string]string{"uni": "oau", "ref": me.Code}, nil)
	a.do("POST", "/api/me", map[string]string{"uni": "unilag", "ref": me.Code}, nil)
	a.do("GET", "/api/me", nil, &me)
	if me.Recruits != 2 {
		t.Fatalf("recruits %d, want 2", me.Recruits)
	}
}

func TestFriendRoom(t *testing.T) {
	ts, st := setup(t)
	testStore = st
	host, friend, late := newClient(t, ts.URL), newClient(t, ts.URL), newClient(t, ts.URL)
	host.join("futa", "Host")
	friend.join("futminna", "Friend")
	late.join("unn", "Late")
	var out struct{ Match string }
	if code := host.do("POST", "/api/rooms", map[string]string{"category": "eng"}, &out); code != 200 {
		t.Fatalf("open room: %d", code)
	}
	room := out.Match
	// Waiting for a friend: no ghost fallback for rooms.
	var v store.View
	host.do("POST", "/api/match/"+room+"/fallback", nil, &v)
	if v.Mode != "room" || v.Status != "waiting" {
		t.Fatalf("room fell back: %+v", v)
	}
	var info store.RoomInfo
	friend.do("GET", "/api/rooms/"+room, nil, &info)
	if info.Host.Uni != "futa" || info.Category != "eng" {
		t.Fatalf("room info %+v", info)
	}
	if code := host.do("POST", "/api/rooms/"+room+"/join", nil, nil); code != 409 {
		t.Fatalf("host joined own room: %d", code)
	}
	if code := friend.do("POST", "/api/rooms/"+room+"/join", nil, nil); code != 200 {
		t.Fatalf("friend join: %d", code)
	}
	if code := late.do("POST", "/api/rooms/"+room+"/join", nil, nil); code != 409 {
		t.Fatalf("third player joined a full room: %d", code)
	}
	host.playAll(room, 5)
	friend.playAll(room, 1)
	host.do("GET", "/api/match/"+room, nil, &v)
	if v.Status != "done" || v.Outcome != "win" || !v.Result.Counted {
		t.Fatalf("room result %+v", v)
	}
	var ranks struct{ Rankings []store.Ranking }
	host.do("GET", "/api/rankings", nil, &ranks)
	if len(ranks.Rankings) != 2 || ranks.Rankings[0].Uni != "futa" || ranks.Rankings[0].Players != 1 {
		t.Fatalf("rankings %+v", ranks.Rankings)
	}
}
