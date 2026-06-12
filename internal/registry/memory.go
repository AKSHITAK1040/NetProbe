package registry

import (
	"context"
	"sort"
	"sync"
	"time"

	"netprobe/internal/model"
)

type MemoryRepository struct {
	mu      sync.RWMutex
	services map[string]model.Service
	alerts   []model.Alert
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{services: map[string]model.Service{}, alerts: []model.Alert{}}
}

func (m *MemoryRepository) RegisterService(_ context.Context, svc model.Service) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if svc.StartedAt.IsZero() {
		svc.StartedAt = time.Now().UTC()
	}
	svc.LastHeartbeat = time.Now().UTC()
	m.services[svc.ID] = svc
	return nil
}

func (m *MemoryRepository) RecordHeartbeat(_ context.Context, id string, ts time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	svc, ok := m.services[id]
	if !ok {
		return ErrNotFound
	}
	svc.LastHeartbeat = ts.UTC()
	svc.Status = "healthy"
	if !svc.StartedAt.IsZero() {
		svc.UptimeSeconds = int64(ts.Sub(svc.StartedAt).Seconds())
	}
	m.services[id] = svc
	return nil
}

func (m *MemoryRepository) RecordMetrics(_ context.Context, snap model.MetricSnapshot) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	svc, ok := m.services[snap.ServiceID]
	if !ok {
		return ErrNotFound
	}
	svc.AvgLatencyMs = snap.AvgLatencyMs
	svc.P95LatencyMs = snap.P95LatencyMs
	svc.ErrorRatePct = snap.ErrorRatePct
	svc.ThroughputRPS = snap.ThroughputRPS
	svc.AvailabilityPct = snap.AvailabilityPct
	svc.UptimeSeconds = snap.UptimeSeconds
	svc.CPUPercent = snap.CPUPercent
	svc.MemoryMB = snap.MemoryMB
	svc.Status = "healthy"
	m.services[snap.ServiceID] = svc
	return nil
}

func (m *MemoryRepository) ListServices(_ context.Context) ([]model.Service, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]model.Service, 0, len(m.services))
	for _, svc := range m.services {
		out = append(out, svc)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func (m *MemoryRepository) GetService(_ context.Context, id string) (model.Service, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	svc, ok := m.services[id]
	if !ok {
		return model.Service{}, ErrNotFound
	}
	return svc, nil
}

func (m *MemoryRepository) StoreAlert(_ context.Context, a model.Alert) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.alerts = append(m.alerts, a)
	return nil
}

func (m *MemoryRepository) ListAlerts(_ context.Context) ([]model.Alert, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]model.Alert, len(m.alerts))
	copy(out, m.alerts)
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

