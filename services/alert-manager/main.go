package main

import (
	"context"
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"netprobe/internal/alerts"
	"netprobe/internal/model"
	"netprobe/internal/platform/client"
	"netprobe/internal/platform/config"
	"netprobe/internal/platform/httpx"
	"netprobe/internal/platform/observability"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type inMemoryAlertRepo struct {
	mu     sync.Mutex
	alerts []model.Alert
}

func (r *inMemoryAlertRepo) RegisterService(context.Context, model.Service) error { return nil }
func (r *inMemoryAlertRepo) RecordHeartbeat(context.Context, string, time.Time) error { return nil }
func (r *inMemoryAlertRepo) RecordMetrics(context.Context, model.MetricSnapshot) error { return nil }
func (r *inMemoryAlertRepo) ListServices(context.Context) ([]model.Service, error) { return nil, nil }
func (r *inMemoryAlertRepo) GetService(context.Context, string) (model.Service, error) { return model.Service{}, fmt.Errorf("not used") }
func (r *inMemoryAlertRepo) StoreAlert(_ context.Context, a model.Alert) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.alerts = append(r.alerts, a)
	return nil
}
func (r *inMemoryAlertRepo) ListAlerts(_ context.Context) ([]model.Alert, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]model.Alert, len(r.alerts))
	copy(out, r.alerts)
	return out, nil
}

func main() {
	cfg := config.Load()
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	observability.MustRegister(prometheus.DefaultRegisterer)
	registry := client.NewRegistry(cfg.RegistryURL)
	repo := &inMemoryAlertRepo{}
	manager := alerts.New(repo, cfg.RedisAddr)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	mux := chi.NewRouter()
	mux.Use(observability.Middleware("alert-manager"))
	mux.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"service": "alert-manager", "status": "ok"})
	})
	mux.Get("/alerts", func(w http.ResponseWriter, r *http.Request) {
		alerts, err := registryAlerts(r.Context(), registry)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, alerts)
	})
	mux.Handle("/prometheus", promhttp.Handler())

	server := httpx.New(cfg.HTTPAddr, mux, log)
	go run(ctx, log, registry, manager)
	go func() {
		log.Info("alert-manager listening", "addr", cfg.HTTPAddr)
		if err := server.ListenAndServe(); err != nil {
			log.Error("alert manager stopped", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownCtx)
}

func run(ctx context.Context, log *slog.Logger, registry *client.RegistryClient, manager *alerts.Manager) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		if err := evaluate(ctx, registry, manager); err != nil {
			log.Warn("alert evaluation failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func evaluate(ctx context.Context, registry *client.RegistryClient, manager *alerts.Manager) error {
	services, err := registry.ListServices(ctx)
	if err != nil {
		return err
	}
	for _, svc := range services {
		snap := model.MetricSnapshot{
			ServiceID:       svc.ID,
			ServiceName:     svc.Name,
			AvgLatencyMs:    svc.AvgLatencyMs,
			P95LatencyMs:    svc.P95LatencyMs,
			ErrorRatePct:    svc.ErrorRatePct,
			AvailabilityPct: svc.AvailabilityPct,
			ThroughputRPS:   svc.ThroughputRPS,
			UptimeSeconds:   svc.UptimeSeconds,
			CPUPercent:      svc.CPUPercent,
			MemoryMB:        svc.MemoryMB,
			Timestamp:       time.Now().UTC(),
		}
		alerts, _ := manager.Evaluate(ctx, svc, snap)
		for _, alert := range alerts {
			_ = postAlert(ctx, registry, alert)
		}
	}
	return nil
}

func registryAlerts(ctx context.Context, registry *client.RegistryClient) ([]model.Alert, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, registry.BaseURL+"/alerts", nil)
	if err != nil {
		return nil, err
	}
	resp, err := registry.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("alerts status %s", resp.Status)
	}
	var out []model.Alert
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out, nil
}

func postAlert(ctx context.Context, registry *client.RegistryClient, alert model.Alert) error {
	body, _ := json.Marshal(alert)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, registry.BaseURL+"/alerts", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := registry.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("post alert: %s", resp.Status)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
