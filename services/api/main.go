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
	"time"
	"syscall"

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
	collector := client.NewRegistry(cfg.CollectorURL)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	mux := chi.NewRouter()
	mux.Use(observability.Middleware("api"))
	mux.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		services, _ := registry.ListServices(r.Context())
		writeJSON(w, http.StatusOK, map[string]any{"service": "api", "status": "ok", "services": len(services)})
	})
	mux.Get("/services", func(w http.ResponseWriter, r *http.Request) {
		services, err := registry.ListServices(r.Context())
		if err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, services)
	})
	mux.Get("/metrics", func(w http.ResponseWriter, r *http.Request) {
		resp, err := getJSON(r.Context(), collector.BaseURL+"/metrics", collector.Client)
		if err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, resp)
	})
	mux.Get("/latency", func(w http.ResponseWriter, r *http.Request) {
		resp, err := getJSON(r.Context(), collector.BaseURL+"/latency", collector.Client)
		if err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, resp)
	})
	mux.Get("/alerts", func(w http.ResponseWriter, r *http.Request) {
		resp, err := getJSON(r.Context(), registry.BaseURL+"/alerts", registry.Client)
		if err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, resp)
	})
	mux.Post("/register-service", func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		body, _ := json.Marshal(payload)
		req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, registry.BaseURL+"/register-service", bytes.NewReader(body))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := registry.Client.Do(req)
		if err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
			return
		}
		defer resp.Body.Close()
		writeJSON(w, resp.StatusCode, map[string]any{"proxied": true})
	})
	mux.Handle("/prometheus", promhttp.Handler())

	server := httpx.New(cfg.HTTPAddr, mux, log)
	go func() {
		log.Info("api listening", "addr", cfg.HTTPAddr)
		if err := server.ListenAndServe(); err != nil {
			log.Error("api server stopped", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownCtx)
}

func getJSON(ctx context.Context, url string, client *http.Client) (any, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("request failed: %s", resp.Status)
	}
	var out any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out, nil
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
