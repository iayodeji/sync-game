// Package server is Rep Your Uni's HTTP API, live match updates and the
// website.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	mrand "math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"syncgame/api/internal/quiz"
	"syncgame/api/internal/store"
)

const cookieName = "ryu"

type Server struct {
	Store  *store.Store
	Log    *slog.Logger
	Hub    *Hub
	WebDir string

	limitMu sync.Mutex
	starts  map[string][]time.Time
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Store.Pool.Ping(r.Context()); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("GET /api/meta", s.meta)
	mux.HandleFunc("GET /api/me", s.getMe)
	mux.HandleFunc("POST /api/me", s.setMe)
	mux.HandleFunc("POST /api/play", s.play)
	mux.HandleFunc("POST /api/rooms", s.openRoom)
	mux.HandleFunc("GET /api/rooms/{id}", s.getRoom)
	mux.HandleFunc("POST /api/rooms/{id}/join", s.joinRoom)
	mux.HandleFunc("GET /api/invite/{code}", s.invite)
	mux.HandleFunc("POST /api/match/{id}/fallback", s.fallback)
	mux.HandleFunc("POST /api/match/{id}/next", s.next)
	mux.HandleFunc("POST /api/match/{id}/answer", s.answer)
	mux.HandleFunc("GET /api/match/{id}", s.getMatch)
	mux.HandleFunc("GET /api/match/{id}/events", s.matchEvents)
	mux.HandleFunc("GET /api/challenge/{run}", s.getChallenge)
	mux.HandleFunc("POST /api/challenge/{run}", s.acceptChallenge)
	mux.HandleFunc("GET /api/rankings", s.rankings)
	mux.HandleFunc("GET /api/unis/{id}", s.uni)
	mux.HandleFunc("GET /api/vs/{x}/{y}", s.vs)
	mux.Handle("GET /", siteHandler(s.WebDir))
	return mux
}

// ---- helpers ----

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (s *Server) storeErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		fail(w, http.StatusNotFound, "not found")
	case errors.Is(err, store.ErrNotYours):
		fail(w, http.StatusForbidden, "that isn't your match")
	case errors.Is(err, store.ErrBadMove):
		fail(w, http.StatusConflict, "that question isn't open")
	default:
		s.Log.Error("request", "err", err)
		fail(w, http.StatusInternalServerError, "something went wrong")
	}
}

func readJSON(r *http.Request, v any) error {
	return json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(v)
}

// player reads the player from their cookie.
func (s *Server) player(r *http.Request) (store.Player, bool) {
	c, err := r.Cookie(cookieName)
	if err != nil || len(c.Value) < 10 || len(c.Value) > 40 {
		return store.Player{}, false
	}
	p, err := s.Store.Player(r.Context(), c.Value)
	return p, err == nil
}

func rng() *mrand.Rand { return mrand.New(mrand.NewPCG(mrand.Uint64(), mrand.Uint64())) }

// allowStart limits how often one player can start matches.
func (s *Server) allowStart(id string) bool {
	s.limitMu.Lock()
	defer s.limitMu.Unlock()
	if s.starts == nil {
		s.starts = map[string][]time.Time{}
	}
	cut := time.Now().Add(-10 * time.Minute)
	keep := s.starts[id][:0]
	for _, t := range s.starts[id] {
		if t.After(cut) {
			keep = append(keep, t)
		}
	}
	if len(keep) >= 40 {
		s.starts[id] = keep
		return false
	}
	s.starts[id] = append(keep, time.Now())
	return true
}

func cleanName(s string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' ' || r == '_' || r == '-' || r == '.' {
			b.WriteRune(r)
		}
	}
	out := []rune(strings.Join(strings.Fields(b.String()), " "))
	if len(out) > 20 {
		out = out[:20]
	}
	return string(out)
}

// ---- handlers ----

func (s *Server) meta(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"unis":       quiz.Unis(),
		"categories": quiz.Categories,
		"totals":     s.Store.Totals(r.Context()),
		"per_match":  quiz.QuestionsPerMatch,
		"seconds":    int(quiz.TimeLimit / time.Second),
	})
}

func (s *Server) getMe(w http.ResponseWriter, r *http.Request) {
	p, ok := s.player(r)
	if !ok {
		fail(w, http.StatusNotFound, "no player yet")
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) setMe(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Uni  string `json:"uni"`
		Name string `json:"name"`
		Ref  string `json:"ref"` // invite code of whoever brought them
	}
	if err := readJSON(r, &in); err != nil {
		fail(w, http.StatusBadRequest, "bad request")
		return
	}
	if _, ok := quiz.UniByID(in.Uni); !ok {
		fail(w, http.StatusBadRequest, "pick a university from the list")
		return
	}
	p, ok := s.player(r)
	if !ok {
		p = store.Player{ID: store.NewID(12)}
	}
	p.Uni, p.Name = in.Uni, cleanName(in.Name)
	p, err := s.Store.SavePlayer(r.Context(), p, strings.ToLower(strings.TrimSpace(in.Ref)))
	if err != nil {
		s.storeErr(w, err)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: p.ID, Path: "/", MaxAge: 365 * 24 * 3600,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"})
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) play(w http.ResponseWriter, r *http.Request) {
	p, ok := s.player(r)
	if !ok {
		fail(w, http.StatusUnauthorized, "pick your university first")
		return
	}
	var in struct {
		Category string `json:"category"`
	}
	if err := readJSON(r, &in); err != nil || !quiz.ValidCategory(in.Category) {
		fail(w, http.StatusBadRequest, "pick a category")
		return
	}
	if !s.allowStart(p.ID) {
		fail(w, http.StatusTooManyRequests, "easy! take a short break and play again")
		return
	}
	id, err := s.Store.StartMatch(r.Context(), p, in.Category, quiz.NewSet(in.Category, rng()))
	if err != nil {
		s.storeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"match": id})
}

func (s *Server) openRoom(w http.ResponseWriter, r *http.Request) {
	p, ok := s.player(r)
	if !ok {
		fail(w, http.StatusUnauthorized, "pick your university first")
		return
	}
	var in struct {
		Category string `json:"category"`
	}
	if err := readJSON(r, &in); err != nil || !quiz.ValidCategory(in.Category) {
		fail(w, http.StatusBadRequest, "pick a category")
		return
	}
	if !s.allowStart(p.ID) {
		fail(w, http.StatusTooManyRequests, "easy! take a short break and play again")
		return
	}
	id, err := s.Store.OpenRoom(r.Context(), p, in.Category, quiz.NewSet(in.Category, rng()))
	if err != nil {
		s.storeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"match": id})
}

func (s *Server) getRoom(w http.ResponseWriter, r *http.Request) {
	ri, err := s.Store.Room(r.Context(), r.PathValue("id"))
	if err != nil {
		s.storeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ri)
}

func (s *Server) joinRoom(w http.ResponseWriter, r *http.Request) {
	p, ok := s.player(r)
	if !ok {
		fail(w, http.StatusUnauthorized, "pick your university first")
		return
	}
	err := s.Store.JoinRoom(r.Context(), r.PathValue("id"), p)
	switch {
	case errors.Is(err, store.ErrNotYours):
		fail(w, http.StatusConflict, "that's your own room. Send the link to a friend!")
	case errors.Is(err, store.ErrBadMove):
		fail(w, http.StatusConflict, "someone already joined this room, or it has closed")
	case err != nil:
		s.storeErr(w, err)
	default:
		writeJSON(w, http.StatusOK, map[string]string{"match": r.PathValue("id")})
	}
}

func (s *Server) invite(w http.ResponseWriter, r *http.Request) {
	p, err := s.Store.PlayerByCode(r.Context(), strings.ToLower(r.PathValue("code")))
	if err != nil {
		s.storeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) fallback(w http.ResponseWriter, r *http.Request) {
	p, ok := s.player(r)
	if !ok {
		fail(w, http.StatusUnauthorized, "pick your university first")
		return
	}
	if err := s.Store.FallBack(r.Context(), r.PathValue("id"), p); err != nil {
		s.storeErr(w, err)
		return
	}
	s.getMatch(w, r)
}

func (s *Server) next(w http.ResponseWriter, r *http.Request) {
	p, ok := s.player(r)
	if !ok {
		fail(w, http.StatusUnauthorized, "pick your university first")
		return
	}
	now := time.Now()
	shown, deadline, err := s.Store.Serve(r.Context(), r.PathValue("id"), p.ID, now)
	if err != nil {
		s.storeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"question": shown, "ms_left": max(0, deadline.Sub(now).Milliseconds()),
		"ms_total": quiz.TimeLimit.Milliseconds()})
}

func (s *Server) answer(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	p, ok := s.player(r)
	if !ok {
		fail(w, http.StatusUnauthorized, "pick your university first")
		return
	}
	var in struct {
		Index  int `json:"index"`
		Choice int `json:"choice"`
	}
	if err := readJSON(r, &in); err != nil {
		fail(w, http.StatusBadRequest, "bad request")
		return
	}
	res, err := s.Store.Answer(r.Context(), r.PathValue("id"), p.ID, in.Index, in.Choice, now)
	if err != nil {
		s.storeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) getMatch(w http.ResponseWriter, r *http.Request) {
	p, _ := s.player(r)
	v, err := s.Store.View(r.Context(), r.PathValue("id"), p.ID)
	if err != nil {
		s.storeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// matchEvents streams the match view whenever it changes (Server-Sent Events).
func (s *Server) matchEvents(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	p, _ := s.player(r)
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	ch := s.Hub.Subscribe(id)
	defer s.Hub.Unsubscribe(id, ch)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("X-Accel-Buffering", "no")
	push := func() bool {
		v, err := s.Store.View(r.Context(), id, p.ID)
		if err != nil {
			return false
		}
		raw, _ := json.Marshal(v)
		if _, err := w.Write([]byte("event: match\ndata: " + string(raw) + "\n\n")); err != nil {
			return false
		}
		flusher.Flush()
		return v.Status != "done" && v.Status != "expired"
	}
	if !push() {
		return
	}
	beat := time.NewTicker(15 * time.Second)
	defer beat.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ch:
			if !push() {
				return
			}
		case <-beat.C:
			if _, err := w.Write([]byte(": ping\n\n")); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

func runID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("run"), 10, 64)
	return id, err == nil && id > 0
}

func (s *Server) getChallenge(w http.ResponseWriter, r *http.Request) {
	id, ok := runID(r)
	if !ok {
		fail(w, http.StatusNotFound, "not found")
		return
	}
	var out struct {
		Uni      string `json:"uni"`
		Name     string `json:"name"`
		Score    int    `json:"score"`
		Category string `json:"category"`
		Code     string `json:"code"` // challenger's invite code, so new players are credited to them
	}
	err := s.Store.Pool.QueryRow(r.Context(), `select r.uni, r.name, r.score, m.category, coalesce(p.code, '')
		from runs r join matches m on m.id = r.match_id left join players p on p.id = r.player_id
		where r.id = $1 and r.finished`, id).Scan(&out.Uni, &out.Name, &out.Score, &out.Category, &out.Code)
	if errors.Is(err, pgx.ErrNoRows) {
		fail(w, http.StatusNotFound, "that challenge doesn't exist")
		return
	}
	if err != nil {
		s.storeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) acceptChallenge(w http.ResponseWriter, r *http.Request) {
	p, ok := s.player(r)
	if !ok {
		fail(w, http.StatusUnauthorized, "pick your university first")
		return
	}
	id, ok := runID(r)
	if !ok {
		fail(w, http.StatusNotFound, "not found")
		return
	}
	if !s.allowStart(p.ID) {
		fail(w, http.StatusTooManyRequests, "easy! take a short break and play again")
		return
	}
	matchID, err := s.Store.Challenge(r.Context(), id, p)
	if errors.Is(err, store.ErrNotYours) {
		fail(w, http.StatusConflict, "that's your own challenge. Send it to a friend!")
		return
	}
	if err != nil {
		s.storeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"match": matchID})
}

func (s *Server) rankings(w http.ResponseWriter, r *http.Request) {
	ranks, err := s.Store.Rankings(r.Context())
	if err != nil {
		s.storeErr(w, err)
		return
	}
	rivals, err := s.Store.Rivalries(r.Context(), "", 12)
	if err != nil {
		s.storeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"rankings": ranks, "rivalries": rivals, "totals": s.Store.Totals(r.Context())})
}

func (s *Server) uni(w http.ResponseWriter, r *http.Request) {
	u, ok := quiz.UniByID(r.PathValue("id"))
	if !ok {
		fail(w, http.StatusNotFound, "no such university")
		return
	}
	rivals, err := s.Store.Rivalries(r.Context(), u.ID, 50)
	if err != nil {
		s.storeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"uni": u, "ranking": s.Store.Ranking(r.Context(), u.ID), "rivalries": rivals})
}

func (s *Server) vs(w http.ResponseWriter, r *http.Request) {
	x, okx := quiz.UniByID(r.PathValue("x"))
	y, oky := quiz.UniByID(r.PathValue("y"))
	if !okx || !oky || x.ID == y.ID {
		fail(w, http.StatusNotFound, "pick two different universities")
		return
	}
	rec, err := s.Store.Rivalry(r.Context(), x.ID, y.ID)
	if err != nil {
		s.storeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"x": x, "y": y, "record": rec,
		"ratings": []store.Ranking{s.Store.Ranking(r.Context(), x.ID), s.Store.Ranking(r.Context(), y.ID)}})
}

// ---- background work ----

// RunSweeper expires abandoned waiting matches and settles stalled live ones.
func (s *Server) RunSweeper(ctx context.Context) {
	t := time.NewTicker(10 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if _, err := s.Store.Sweep(ctx); err != nil {
				s.Log.Warn("sweep", "err", err)
			}
		}
	}
}

// Hub fans Postgres NOTIFY events out to live match subscribers.
type Hub struct {
	mu   sync.Mutex
	subs map[string]map[chan struct{}]struct{}
}

func NewHub() *Hub { return &Hub{subs: map[string]map[chan struct{}]struct{}{}} }

func (h *Hub) Subscribe(id string) chan struct{} {
	ch := make(chan struct{}, 1)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.subs[id] == nil {
		h.subs[id] = map[chan struct{}]struct{}{}
	}
	h.subs[id][ch] = struct{}{}
	return ch
}

func (h *Hub) Unsubscribe(id string, ch chan struct{}) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.subs[id], ch)
	if len(h.subs[id]) == 0 {
		delete(h.subs, id)
	}
}

func (h *Hub) Notify(id string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subs[id] {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

// Listen holds one connection on LISTEN match, reconnecting with a pause.
func (h *Hub) Listen(ctx context.Context, databaseURL string, log *slog.Logger) {
	for ctx.Err() == nil {
		conn, err := pgx.Connect(ctx, databaseURL)
		if err == nil {
			_, err = conn.Exec(ctx, "listen match")
		}
		for err == nil {
			var n *pgconn.Notification
			n, err = conn.WaitForNotification(ctx)
			if err == nil {
				h.Notify(n.Payload)
			}
		}
		if conn != nil {
			conn.Close(context.Background())
		}
		if ctx.Err() == nil {
			log.Warn("live updates reconnecting", "err", err)
			time.Sleep(2 * time.Second)
		}
	}
}
