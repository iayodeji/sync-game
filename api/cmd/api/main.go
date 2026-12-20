// Command api runs Sync's WhatsApp webhook, live room API and workers.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"syncgame/api/internal/game"
	"syncgame/api/internal/server"
	"syncgame/api/internal/store"
	"syncgame/api/internal/wa"
)

func env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dbURL := env("DATABASE_URL", "")
	if dbURL == "" {
		return errors.New("DATABASE_URL is required")
	}
	dev := env("DEV_SIMULATOR", "") == "1"
	srv := &server.Server{
		Cfg: game.Config{
			BotNumber: strings.TrimPrefix(env("WA_BOT_NUMBER", "2340000000000"), "+"),
			WebURL:    env("WEB_URL", "http://localhost:3000"),
		},
		AppSecret:    env("WA_APP_SECRET", ""),
		VerifyToken:  env("WA_VERIFY_TOKEN", ""),
		DevSimulator: dev,
		CORSOrigin:   env("CORS_ORIGIN", ""),
		WebDir:       env("WEB_DIR", ""),
		Log:          log,
		Hub:          server.NewHub(),
	}
	rimbraKey := env("RIMBRA_WHATSAPP_KEY", "")
	switch {
	case dev:
		srv.Sender = server.DevSender{S: srv}
		log.Warn("DEV_SIMULATOR=1: messages go to the browser simulator, not WhatsApp")
	case rimbraKey != "":
		srv.RimbraWebhookSecret = env("RIMBRA_WEBHOOK_SECRET", "")
		if srv.RimbraWebhookSecret == "" {
			return errors.New("RIMBRA_WEBHOOK_SECRET is required with RIMBRA_WHATSAPP_KEY (the whsec_ secret of the webhook endpoint)")
		}
		srv.Sender = wa.NewRimbra(rimbraKey, env("RIMBRA_WHATSAPP_FROM", ""))
		srv.TextMode = true
		log.Info("WhatsApp via Rimbra: options are sent as numbered replies")
	default:
		id, token := env("WA_PHONE_NUMBER_ID", ""), env("WA_TOKEN", "")
		if id == "" || token == "" || srv.AppSecret == "" || srv.VerifyToken == "" {
			return errors.New("set RIMBRA_WHATSAPP_KEY (Rimbra), or WA_PHONE_NUMBER_ID, WA_TOKEN, WA_APP_SECRET and WA_VERIFY_TOKEN (Meta), or DEV_SIMULATOR=1")
		}
		srv.Sender = wa.NewCloud(id, token, env("WA_API_VERSION", "v21.0"))
	}

	st, err := store.Open(ctx, dbURL)
	if err != nil {
		return err
	}
	defer st.Pool.Close()
	srv.Store = st

	// Startup check: how long the database and Rimbra's API take from here.
	go func() {
		start := time.Now()
		err := st.Pool.Ping(ctx)
		log.Info("startup check: database", "took_ms", time.Since(start).Milliseconds(), "err", err)
		if rimbraKey != "" {
			start = time.Now()
			req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.rimbra.app/ntf/v1/whatsapp/numbers", nil)
			req.Header.Set("Authorization", "Bearer "+rimbraKey)
			resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
			status := 0
			if err == nil {
				status = resp.StatusCode
				resp.Body.Close()
			}
			log.Info("startup check: rimbra whatsapp api", "took_ms", time.Since(start).Milliseconds(), "status", status, "err", err)
		}
	}()

	go srv.RunSender(ctx)
	go srv.RunTimers(ctx)
	go srv.Hub.Listen(ctx, dbURL, func(msg string, args ...any) { log.Warn(msg, args...) })

	httpSrv := &http.Server{Addr: ":" + env("PORT", "8080"), Handler: srv.Routes(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		shut, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shut)
	}()
	log.Info("listening", "addr", httpSrv.Addr, "dev_simulator", dev)
	if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
