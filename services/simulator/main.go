package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"netprobe/internal/model"
	"netprobe/internal/platform/client"
	"netprobe/internal/platform/config"
	"netprobe/internal/platform/httpx"
	"netprobe/internal/platform/observability"
	"netprobe/internal/simulator"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	cfg := config.Load()
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	observability.MustRegister(prometheus.DefaultRegisterer)
	registry := client.NewRegistry(cfg.RegistryURL)

	id := getenv("SERVICE_ID", fmt.Sprintf("svc-%d", time.Now().UnixNano()))
	name := getenv("SERVICE_NAME", "simulated-service")
	version := getenv("SERVICE_VERSION", "1.0.0")
	namespace := getenv("SERVICE_NAMESPACE", "default")
	host := getenv("SERVICE_HOST", "localhost")
	port := getenv("SERVICE_PORT", "8088")
	addr := ":" + strings.TrimPrefix(port, ":")
	baseURL := "http://" + host + addr

	svc := simulator.New(id, name, version, namespace)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := registry.RegisterService(ctx, model.Service{
		ID:            id,
		Name:          name,
		Namespace:     namespace,
		Version:       version,
		Endpoint:      baseURL,
		HealthURL:     baseURL + "/health",
		MetricsURL:    baseURL + "/metrics",
		Status:        "healthy",
		LastHeartbeat: time.Now().UTC(),
		StartedAt:     time.Now().UTC(),
		Labels: map[string]string{
			"tier": "workload",
			"kind": "simulated",
		},
	}); err != nil {
		log.Warn("registry registration failed", "error", err)
	}

	mux := chi.NewRouter()
	mux.Use(observability.Middleware("simulator"))
	mux.Mount("/", svc.Routes())
	mux.Handle("/prometheus", promhttp.Handler())
	mux.Get("/healthz", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, http.StatusOK, map[string]any{"ok": true}) })

	server := httpx.New(addr, mux, log)
	go heartbeatLoop(ctx, registry, id, cfg.PollInterval)
	go func() {
		log.Info("simulator listening", "addr", addr, "service", name)
		if err := server.ListenAndServe(); err != nil {
			log.Error("simulator stopped", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownCtx)
}

func heartbeatLoop(ctx context.Context, registry *client.RegistryClient, id string, interval time.Duration) {
	if interval <= 0 {
		interval = 5 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		_ = registry.Heartbeat(ctx, id, time.Now().UTC())
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
