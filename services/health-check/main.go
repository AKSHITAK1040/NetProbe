package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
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

func main() {
	cfg := config.Load()
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	observability.MustRegister(prometheus.DefaultRegisterer)
	registry := client.NewRegistry(cfg.RegistryURL)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	mux := chi.NewRouter()
	mux.Use(observability.Middleware("health-check"))
	mux.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"service": "health-check", "status": "ok"})
	})
	mux.Handle("/prometheus", promhttp.Handler())

	server := httpx.New(cfg.HTTPAddr, mux, log)

	go runLoop(ctx, log, registry, cfg.PollInterval)
	go func() {
		log.Info("health-check listening", "addr", cfg.HTTPAddr)
		if err := server.ListenAndServe(); err != nil {
			log.Error("health-check server stopped", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownCtx)
}

func runLoop(ctx context.Context, log *slog.Logger, registry *client.RegistryClient, interval time.Duration) {
	if interval <= 0 {
		interval = 5 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := reconcile(ctx, registry); err != nil {
			log.Warn("health-check reconcile failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func reconcile(ctx context.Context, registry *client.RegistryClient) error {
	services, err := registry.ListServices(ctx)
	if err != nil {
		return err
	}
	var wg sync.WaitGroup
	errCh := make(chan error, len(services)*2)
	for _, svc := range services {
		svc := svc
		wg.Add(1)
		go func() {
			defer wg.Done()
			start := time.Now()
			status := "healthy"
			availability := 100.0
			avgLatency := 0.0
			p95 := 0.0
			if err := probe(ctx, svc.HealthURL); err != nil {
				status = "down"
				availability = 0
				errCh <- err
			} else {
				elapsed := time.Since(start).Seconds() * 1000
				avgLatency = elapsed
				p95 = elapsed * 1.15
			}
			svc.Status = status
			svc.LastHeartbeat = time.Now().UTC()
			svc.AvailabilityPct = availability
			svc.AvgLatencyMs = avgLatency
			svc.P95LatencyMs = p95
			if svc.StartedAt.IsZero() {
				svc.StartedAt = time.Now().UTC()
			}
			svc.UptimeSeconds = int64(time.Since(svc.StartedAt).Seconds())
			if err := registry.RegisterService(ctx, svc); err != nil {
				errCh <- err
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			return err
		}
	}
	return nil
}

func probe(ctx context.Context, url string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("health probe failed: %s", resp.Status)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
