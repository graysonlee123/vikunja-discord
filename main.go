// Command vikunja-discord receives Vikunja webhooks and forwards them to a
// Discord webhook as formatted messages.
//
// Configuration (environment):
//
//	DISCORD_WEBHOOK_URL     required, Discord webhook URL
//	VIKUNJA_URL             optional, Vikunja frontend base URL, used for task links
//	VIKUNJA_WEBHOOK_SECRET  optional, verifies X-Vikunja-Signature (HMAC-SHA256)
//	LISTEN_ADDR             optional, default 127.0.0.1:8090
package main

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

const maxBody = 1 << 20

type config struct {
	discordURL string
	vikunjaURL string
	secret     string
	listen     string
}

type server struct {
	cfg    config
	client *http.Client
}

func main() {
	cfg := config{
		discordURL: os.Getenv("DISCORD_WEBHOOK_URL"),
		vikunjaURL: strings.TrimRight(os.Getenv("VIKUNJA_URL"), "/"),
		secret:     os.Getenv("VIKUNJA_WEBHOOK_SECRET"),
		listen:     os.Getenv("LISTEN_ADDR"),
	}
	if cfg.discordURL == "" {
		slog.Error("DISCORD_WEBHOOK_URL is required")
		os.Exit(1)
	}
	if cfg.listen == "" {
		cfg.listen = "127.0.0.1:8090"
	}

	s := &server{cfg: cfg, client: &http.Client{Timeout: 15 * time.Second}}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /", s.handleWebhook)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	srv := &http.Server{
		Addr:              cfg.listen,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		slog.Info("listening", "addr", cfg.listen)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server failed", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}

func (s *server) handleWebhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxBody))
	if err != nil {
		http.Error(w, "read error", http.StatusBadRequest)
		return
	}

	if s.cfg.secret != "" && !validSignature(body, r.Header.Get("X-Vikunja-Signature"), s.cfg.secret) {
		slog.Warn("rejected webhook with invalid signature", "remote", r.RemoteAddr)
		http.Error(w, "invalid signature", http.StatusUnauthorized)
		return
	}

	var p payload
	if err := json.Unmarshal(body, &p); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	msg := render(p, s.cfg.vikunjaURL)
	if err := s.send(r.Context(), msg); err != nil {
		slog.Error("discord delivery failed", "event", p.EventName, "err", err)
		// Non-2xx makes Vikunja retry.
		http.Error(w, "discord delivery failed", http.StatusBadGateway)
		return
	}

	slog.Info("forwarded", "event", p.EventName)
	w.WriteHeader(http.StatusNoContent)
}

func validSignature(body []byte, got, secret string) bool {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	want := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(want), []byte(strings.ToLower(got)))
}

func (s *server) send(ctx context.Context, msg discordMessage) error {
	b, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.discordURL, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("status %d: %s", resp.StatusCode, respBody)
	}
	return nil
}
