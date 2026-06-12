package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"
	"syscall"

	"netprobe/internal/dashboard"
	"netprobe/internal/model"
	"netprobe/internal/platform/client"
	"netprobe/internal/platform/config"
	"netprobe/internal/platform/httpx"
	"netprobe/internal/platform/observability"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	cfg := config.Load()
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	observability.MustRegister(prometheus.DefaultRegisterer)
	registry := client.NewRegistry(cfg.RegistryURL)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	mux := chi.NewRouter()
	mux.Use(observability.Middleware("dashboard"))
	mux.Get("/", func(w http.ResponseWriter, r *http.Request) {
		services, _ := registry.ListServices(r.Context())
		alerts := fetchAlerts(r.Context(), registry)
		html := dashboard.RenderIndex(services, alerts)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(html))
	})
	mux.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"service": "dashboard", "status": "ok"})
	})
	mux.Get("/api/summary", func(w http.ResponseWriter, r *http.Request) {
		services, _ := registry.ListServices(r.Context())
		alerts := fetchAlerts(r.Context(), registry)
		writeJSON(w, http.StatusOK, map[string]any{"services": services, "alerts": alerts})
	})
	mux.Handle("/prometheus", promhttp.Handler())

	server := httpx.New(cfg.HTTPAddr, mux, log)
	go func() {
		log.Info("dashboard listening", "addr", cfg.HTTPAddr)
		if err := server.ListenAndServe(); err != nil {
			log.Error("dashboard server stopped", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownCtx)
}

func fetchAlerts(ctx context.Context, registry *client.RegistryClient) []model.Alert {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, registry.BaseURL+"/alerts", nil)
	if err != nil {
		return nil
	}
	resp, err := registry.Client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil
	}
	var out []model.Alert
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil
	}
	return out
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
