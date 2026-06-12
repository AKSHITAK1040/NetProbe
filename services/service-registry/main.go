package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"netprobe/internal/model"
	"netprobe/internal/platform/codec"
	"netprobe/internal/platform/config"
	"netprobe/internal/platform/httpx"
	"netprobe/internal/platform/observability"
	"netprobe/internal/registry"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"google.golang.org/grpc"
)

func main() {
	cfg := config.Load()
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	codec.Register()
	observability.MustRegister(prometheus.DefaultRegisterer)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	var repo registry.Repository = registry.NewMemoryRepository()
	if cfg.PostgresDSN != "" {
		if pg, err := registry.NewPostgresRepository(ctx, cfg.PostgresDSN); err == nil {
			repo = pg
			log.Info("using postgres repository")
		} else {
			log.Warn("postgres unavailable, falling back to memory", "error", err)
		}
	}

	httpMux := chi.NewRouter()
	httpMux.Use(observability.Middleware("service-registry"))
	httpMux.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"service": "service-registry", "status": "ok"})
	})
	httpMux.Get("/services", func(w http.ResponseWriter, r *http.Request) {
		services, err := repo.ListServices(r.Context())
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, services)
	})
	httpMux.Post("/register-service", func(w http.ResponseWriter, r *http.Request) {
		var svc model.Service
		if err := json.NewDecoder(r.Body).Decode(&svc); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		if err := repo.RegisterService(r.Context(), svc); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"registered": true})
	})
	httpMux.Post("/heartbeat", func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			ServiceID string    `json:"service_id"`
			At        time.Time `json:"at"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		if payload.At.IsZero() {
			payload.At = time.Now().UTC()
		}
		if err := repo.RecordHeartbeat(r.Context(), payload.ServiceID, payload.At); err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusAccepted, map[string]any{"accepted": true})
	})
	httpMux.Post("/metrics", func(w http.ResponseWriter, r *http.Request) {
		var snapshot model.MetricSnapshot
		if err := json.NewDecoder(r.Body).Decode(&snapshot); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		if snapshot.Timestamp.IsZero() {
			snapshot.Timestamp = time.Now().UTC()
		}
		if err := repo.RecordMetrics(r.Context(), snapshot); err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusAccepted, map[string]any{"accepted": true})
	})
	httpMux.Get("/alerts", func(w http.ResponseWriter, r *http.Request) {
		alerts, err := repo.ListAlerts(r.Context())
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, alerts)
	})
	httpMux.Post("/alerts", func(w http.ResponseWriter, r *http.Request) {
		var alert model.Alert
		if err := json.NewDecoder(r.Body).Decode(&alert); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		if err := repo.StoreAlert(r.Context(), alert); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"stored": true})
	})
	httpMux.Handle("/prometheus", promhttp.Handler())

	httpServer := httpx.New(cfg.HTTPAddr, httpMux, log)
	grpcServer := grpc.NewServer()
	registry.RegisterRegistryServer(grpcServer, registry.NewGRPCServer(repo))

	go func() {
		log.Info("service registry http listening", "addr", cfg.HTTPAddr)
		if err := httpServer.ListenAndServe(); err != nil {
			log.Error("registry http server stopped", "error", err)
			stop()
		}
	}()
	go func() {
		grpcAddr := cfg.GRPCAddr
		if grpcAddr == "" {
			return
		}
		lis, err := net.Listen("tcp", grpcAddr)
		if err != nil {
			log.Error("grpc listen failed", "error", err)
			stop()
			return
		}
		log.Info("service registry grpc listening", "addr", grpcAddr)
		if err := grpcServer.Serve(lis); err != nil {
			log.Error("registry grpc server stopped", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(shutdownCtx)
	grpcServer.GracefulStop()
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
