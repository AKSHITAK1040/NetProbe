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
	"sort"
	"sync"
	"syscall"
	"time"

	"netprobe/internal/model"
	"netprobe/internal/platform/client"
	"netprobe/internal/platform/config"
	"netprobe/internal/platform/httpx"
	"netprobe/internal/platform/observability"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type state struct {
	mu         sync.RWMutex
	snapshots  []model.MetricSnapshot
	lastScrape time.Time
}

func main() {
	cfg := config.Load()
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	observability.MustRegister(prometheus.DefaultRegisterer)
	registry := client.NewRegistry(cfg.RegistryURL)
	st := &state{snapshots: []model.MetricSnapshot{}}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	mux := chi.NewRouter()
	mux.Use(observability.Middleware("metrics-collector"))
	mux.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"service": "metrics-collector", "status": "ok", "last_scrape": st.last()})
	})
	mux.Get("/metrics", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, st.summary())
	})
	mux.Get("/latency", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, st.latency())
	})
	mux.Handle("/prometheus", promhttp.Handler())

	server := httpx.New(cfg.HTTPAddr, mux, log)
	go run(ctx, log, registry, st, cfg.PollInterval)
	go func() {
		log.Info("metrics-collector listening", "addr", cfg.HTTPAddr)
		if err := server.ListenAndServe(); err != nil {
			log.Error("metrics collector stopped", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownCtx)
}

func run(ctx context.Context, log *slog.Logger, registry *client.RegistryClient, st *state, interval time.Duration) {
	if interval <= 0 {
		interval = 5 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := scrapeAll(ctx, registry, st); err != nil {
			log.Warn("metrics scrape failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func scrapeAll(ctx context.Context, registry *client.RegistryClient, st *state) error {
	services, err := registry.ListServices(ctx)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	snaps := make([]model.MetricSnapshot, 0, len(services))
	for _, svc := range services {
		snap, err := scrapeOne(ctx, svc)
		if err != nil {
			continue
		}
		snap.Timestamp = now
		snap.ServiceID = svc.ID
		snap.ServiceName = svc.Name
		if err := registryMetrics(ctx, registry, snap); err == nil {
			snaps = append(snaps, snap)
		}
	}
	st.mu.Lock()
	st.snapshots = snaps
	st.lastScrape = now
	st.mu.Unlock()
	return nil
}

func scrapeOne(ctx context.Context, svc model.Service) (model.MetricSnapshot, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, svc.MetricsURL, nil)
	if err != nil {
		return model.MetricSnapshot{}, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return model.MetricSnapshot{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return model.MetricSnapshot{}, fmt.Errorf("metrics status %s", resp.Status)
	}
	var snap model.MetricSnapshot
	if err := json.NewDecoder(resp.Body).Decode(&snap); err != nil {
		return model.MetricSnapshot{}, err
	}
	return snap, nil
}

func registryMetrics(ctx context.Context, registry *client.RegistryClient, snap model.MetricSnapshot) error {
	body, _ := json.Marshal(snap)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, registry.BaseURL+"/metrics", bytes.NewReader(body))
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
		return fmt.Errorf("register metrics: %s", resp.Status)
	}
	return nil
}

func (s *state) last() time.Time {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lastScrape
}

func (s *state) summary() map[string]any {
	s.mu.RLock()
	defer s.mu.RUnlock()
	total := len(s.snapshots)
	var avgLatency, throughput, errorRate float64
	for _, snap := range s.snapshots {
		avgLatency += snap.AvgLatencyMs
		throughput += snap.ThroughputRPS
		errorRate += snap.ErrorRatePct
	}
	if total > 0 {
		avgLatency /= float64(total)
		throughput /= float64(total)
		errorRate /= float64(total)
	}
	return map[string]any{
		"service_count": total,
		"average_latency_ms": avgLatency,
		"average_throughput_rps": throughput,
		"average_error_rate_pct": errorRate,
		"last_scrape": s.lastScrape,
		"snapshots": s.snapshots,
	}
}

func (s *state) latency() map[string]any {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := make([]float64, 0, len(s.snapshots))
	for _, snap := range s.snapshots {
		values = append(values, snap.P95LatencyMs)
	}
	sort.Float64s(values)
	return map[string]any{
		"p50_ms": percentile(values, 50),
		"p95_ms": percentile(values, 95),
		"p99_ms": percentile(values, 99),
	}
}

func percentile(values []float64, pct float64) float64 {
	if len(values) == 0 {
		return 0
	}
	idx := int((pct / 100.0) * float64(len(values)-1))
	if idx < 0 {
		idx = 0
	}
	if idx >= len(values) {
		idx = len(values) - 1
	}
	return values[idx]
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
