package simulator

import (
	"encoding/json"
	"math/rand"
	"net/http"
	"strconv"
	"sync"
	"time"

	"netprobe/internal/model"
)

type Service struct {
	ID        string
	Name      string
	Version   string
	Namespace string
	StartTime time.Time
	healthy   bool
	mu        sync.RWMutex
	rand      *rand.Rand
}

func New(id, name, version, namespace string) *Service {
	return &Service{
		ID:        id,
		Name:      name,
		Version:   version,
		Namespace: namespace,
		StartTime: time.Now().UTC(),
		healthy:   true,
		rand:      rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (s *Service) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.healthHandler)
	mux.HandleFunc("/ready", s.readyHandler)
	mux.HandleFunc("/metrics", s.metricsHandler)
	mux.HandleFunc("/faults", s.faultHandler)
	return mux
}

func (s *Service) healthHandler(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	healthy := s.healthy
	s.mu.RUnlock()
	status := "healthy"
	code := http.StatusOK
	if !healthy {
		status = "unhealthy"
		code = http.StatusServiceUnavailable
	}
	writeJSON(w, code, map[string]any{"service": s.Name, "status": status, "timestamp": time.Now().UTC()})
}

func (s *Service) readyHandler(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"ready": true, "service": s.Name})
}

func (s *Service) metricsHandler(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	healthy := s.healthy
	s.mu.RUnlock()
	latency := 18.0 + s.rand.Float64()*120
	if burst := r.URL.Query().Get("burst"); burst != "" {
		if v, err := strconv.Atoi(burst); err == nil {
			latency += float64(v)
		}
	}
	if !healthy {
		latency += 250
	}
	requests := uint64(250 + s.rand.Intn(750))
	errRate := 0.2 + s.rand.Float64()*4
	if !healthy {
		errRate += 8
	}
	snapshot := model.MetricSnapshot{
		ServiceID:       s.ID,
		ServiceName:     s.Name,
		Timestamp:       time.Now().UTC(),
		RequestCount:    requests,
		ErrorCount:      uint64(float64(requests) * errRate / 100),
		AvgLatencyMs:    latency * 0.72,
		P95LatencyMs:    latency,
		P99LatencyMs:    latency * 1.15,
		ErrorRatePct:    errRate,
		ThroughputRPS:   25 + s.rand.Float64()*150,
		AvailabilityPct: 100 - errRate*0.12,
		UptimeSeconds:   int64(time.Since(s.StartTime).Seconds()),
		CPUPercent:      15 + s.rand.Float64()*70,
		MemoryMB:        150 + s.rand.Float64()*900,
	}
	writeJSON(w, http.StatusOK, snapshot)
}

func (s *Service) faultHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var payload model.FaultInjection
	_ = json.NewDecoder(r.Body).Decode(&payload)
	s.mu.Lock()
	if payload.Crash {
		s.healthy = false
	}
	if payload.DurationSec > 0 {
		duration := time.Duration(payload.DurationSec) * time.Second
		go func() {
			time.Sleep(duration)
			s.mu.Lock()
			s.healthy = true
			s.mu.Unlock()
		}()
	}
	s.mu.Unlock()
	writeJSON(w, http.StatusAccepted, map[string]any{"accepted": true, "service": s.Name})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

