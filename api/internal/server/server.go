// Package server exposes the WhatsApp webhook, the live room API and the
// background workers that send messages and fire timers.
package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	mrand "math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"time"

	"syncgame/api/internal/game"
	"syncgame/api/internal/store"
	"syncgame/api/internal/wa"
)

type Server struct {
	Store        *store.Store
	Cfg          game.Config
	Sender       wa.Sender
	AppSecret    string
	VerifyToken  string
	DevSimulator bool
	// TextMode: the WhatsApp provider can't show buttons, so options are
	// numbered (Rimbra's WhatsApp).
	TextMode bool
	// RimbraWebhookSecret verifies Rimbra WhatsApp webhooks (whsec_…).
	RimbraWebhookSecret string
	CORSOrigin          string
	WebDir              string // exported website to serve at /, if set
	Log                 *slog.Logger
	Hub                 *Hub
}

// rng returns a fresh generator; math/rand/v2's top-level functions are
// randomly seeded and safe for concurrent use.
func (s *Server) rng() *mrand.Rand { return mrand.New(mrand.NewPCG(mrand.Uint64(), mrand.Uint64())) }

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := s.Store.Pool.Ping(r.Context()); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("GET /webhook/whatsapp", s.verifyWebhook)
	mux.HandleFunc("POST /webhook/whatsapp", s.receiveWebhook)
	mux.HandleFunc("POST /webhook/rimbra", s.receiveRimbra)
	mux.HandleFunc("GET /api/decks", s.listDecks)
	mux.HandleFunc("GET /api/config", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"simulator": s.DevSimulator, "bot_number": s.Cfg.BotNumber, "numbered": s.TextMode})
	})
	mux.HandleFunc("GET /api/rooms/{code}", s.getRoom)
	mux.HandleFunc("GET /api/rooms/{code}/events", s.roomEvents)
	if s.DevSimulator {
		mux.HandleFunc("POST /api/dev/inbound", s.devInbound)
		mux.HandleFunc("GET /api/dev/messages", s.devMessages)
	}
	mux.Handle("GET /", siteHandler(s.WebDir))
	return s.cors(mux)
}

func (s *Server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.CORSOrigin != "" && strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Access-Control-Allow-Origin", s.CORSOrigin)
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// verifyWebhook answers Meta's subscription check.
func (s *Server) verifyWebhook(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if q.Get("hub.mode") == "subscribe" && s.VerifyToken != "" && q.Get("hub.verify_token") == s.VerifyToken {
		w.Write([]byte(q.Get("hub.challenge")))
		return
	}
	http.Error(w, "forbidden", http.StatusForbidden)
}

func (s *Server) receiveWebhook(w http.ResponseWriter, r *http.Request) {
	at := time.Now()
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		http.Error(w, "bad body", http.StatusBadRequest)
		return
	}
	if !wa.ValidSignature(s.AppSecret, body, r.Header.Get("X-Hub-Signature-256")) {
		http.Error(w, "bad signature", http.StatusUnauthorized)
		return
	}
	var hook wa.Webhook
	if err := json.Unmarshal(body, &hook); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	ins, sts := hook.Parse()
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	failed := false
	for _, st := range sts {
		if err := s.handleStatus(ctx, st, at); err != nil {
			s.Log.Error("status", "err", err)
		}
	}
	for _, in := range ins {
		if err := s.handleInbound(ctx, in, at); err != nil {
			s.Log.Error("inbound", "err", err)
			failed = true
		}
	}
	if failed {
		// Ask WhatsApp to retry; handled messages are skipped by their ID.
		http.Error(w, "retry", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// receiveRimbra handles Rimbra WhatsApp webhooks: incoming messages, and
// message.sent receipts (used to start Snap timers).
func (s *Server) receiveRimbra(w http.ResponseWriter, r *http.Request) {
	at := time.Now()
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		http.Error(w, "bad body", http.StatusBadRequest)
		return
	}
	if !wa.ValidRimbraSignature(s.RimbraWebhookSecret, body, r.Header.Get("X-Rimbra-Timestamp"), r.Header.Get("X-Rimbra-Signature"), at) {
		http.Error(w, "bad signature", http.StatusUnauthorized)
		return
	}
	var ev wa.RimbraEvent
	if err := json.Unmarshal(body, &ev); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	// Answer at once and do the work afterwards: Rimbra gives up on slow
	// webhooks, and cancelling mid-move would lose it. Duplicates from its
	// retries are skipped by message ID.
	w.WriteHeader(http.StatusOK)
	go s.processRimbra(ev, r.Header.Get("X-Rimbra-Timestamp"), at)
}

func (s *Server) processRimbra(ev wa.RimbraEvent, timestamp string, at time.Time) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	switch ev.Event {
	case "message.received":
		in, ok := ev.Inbound()
		if !ok {
			s.Log.Warn("rimbra message without a sender", "fields", ev.Keys())
			return
		}
		if in.ID == "" {
			in.ID = "rimbra-" + timestamp + "-" + in.From
		}
		start := time.Now()
		if err := s.handleInbound(ctx, in, at); err != nil {
			s.Log.Error("inbound", "err", err, "took_ms", time.Since(start).Milliseconds())
			return
		}
		s.Log.Info("inbound handled", "took_ms", time.Since(start).Milliseconds())
	case "message.sent":
		if id := ev.MessageID(); id != "" {
			if err := s.handleStatus(ctx, wa.Status{MessageID: id, Status: "delivered"}, at); err != nil {
				s.Log.Error("status", "err", err)
			}
		}
	case "message.failed":
		s.Log.Warn("rimbra could not send a message", "id", ev.MessageID(), "error", ev.Data["error"])
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func (s *Server) listDecks(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, game.Decks())
}

func (s *Server) getRoom(w http.ResponseWriter, r *http.Request) {
	room, err := s.Store.Room(r.Context(), strings.ToUpper(r.PathValue("code")))
	if errors.Is(err, store.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "room not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not load room"})
		return
	}
	writeJSON(w, http.StatusOK, NewView(room))
}

// roomEvents streams the room view over Server-Sent Events.
func (s *Server) roomEvents(w http.ResponseWriter, r *http.Request) {
	code := strings.ToUpper(r.PathValue("code"))
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	ch := s.Hub.Subscribe(code)
	defer s.Hub.Unsubscribe(code, ch)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	push := func() bool {
		room, err := s.Store.Room(r.Context(), code)
		if err != nil {
			return !errors.Is(err, store.ErrNotFound)
		}
		raw, _ := json.Marshal(NewView(room))
		if _, err := w.Write([]byte("event: room\ndata: " + string(raw) + "\n\n")); err != nil {
			return false
		}
		flusher.Flush()
		return true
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

// ---- dev simulator ----

type devIn struct {
	Phone      string `json:"phone"`
	Name       string `json:"name"`
	Text       string `json:"text"`
	ReplyID    string `json:"reply_id"`
	ReplyTitle string `json:"reply_title"`
}

func (s *Server) devInbound(w http.ResponseWriter, r *http.Request) {
	at := time.Now()
	var in devIn
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&in); err != nil || in.Phone == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "phone is required"})
		return
	}
	text := in.Text
	if in.ReplyID != "" {
		text = in.ReplyTitle
	}
	var id [8]byte
	_, _ = rand.Read(id[:])
	msg := wa.Inbound{ID: "dev-in-" + hex.EncodeToString(id[:]), From: in.Phone, Name: in.Name, Text: text, ReplyID: in.ReplyID}
	if err := s.Store.DevLog(r.Context(), in.Phone, "in", map[string]string{"body": text}); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if err := s.handleInbound(r.Context(), msg, at); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) devMessages(w http.ResponseWriter, r *http.Request) {
	after, _ := strconv.ParseInt(r.URL.Query().Get("after"), 10, 64)
	msgs, err := s.Store.DevMessages(r.Context(), r.URL.Query().Get("phone"), after)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, msgs)
}
