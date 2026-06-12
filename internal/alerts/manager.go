package alerts

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
	"sync"

	"netprobe/internal/model"
	"netprobe/internal/registry"

	"github.com/redis/go-redis/v9"
)

type Thresholds struct {
	HighLatencyMs float64
	HighErrorPct  float64
	LowAvailPct   float64
	CPUThreshold  float64
	MemoryThreshold float64
	DowntimeGrace time.Duration
}

type Manager struct {
	Repo       registry.Repository
	Redis      *redis.Client
	Thresholds Thresholds
	Now        func() time.Time
	mu         sync.Mutex
	seen       map[string]time.Time
}

func New(repo registry.Repository, redisAddr string) *Manager {
	var client *redis.Client
	if redisAddr != "" {
		client = redis.NewClient(&redis.Options{Addr: redisAddr})
	}
	return &Manager{
		Repo: repo,
		Redis: client,
		Thresholds: Thresholds{
			HighLatencyMs: 250,
			HighErrorPct:  2,
			LowAvailPct:   99.0,
			CPUThreshold:  80,
			MemoryThreshold: 4096,
			DowntimeGrace: 60 * time.Second,
		},
		Now: func() time.Time { return time.Now().UTC() },
		seen: map[string]time.Time{},
	}
}

func (m *Manager) Evaluate(ctx context.Context, svc model.Service, snap model.MetricSnapshot) ([]model.Alert, error) {
	alerts := make([]model.Alert, 0, 4)
	rules := []struct {
		name     string
		severity string
		active   bool
		message  string
	}{
		{"high_latency", "warning", snap.P95LatencyMs >= m.Thresholds.HighLatencyMs, fmt.Sprintf("%s p95 latency %.2fms exceeded threshold %.2fms", svc.Name, snap.P95LatencyMs, m.Thresholds.HighLatencyMs)},
		{"error_spike", "critical", snap.ErrorRatePct >= m.Thresholds.HighErrorPct, fmt.Sprintf("%s error rate %.2f%% exceeded threshold %.2f%%", svc.Name, snap.ErrorRatePct, m.Thresholds.HighErrorPct)},
		{"availability_drop", "critical", snap.AvailabilityPct < m.Thresholds.LowAvailPct, fmt.Sprintf("%s availability %.2f%% dropped below %.2f%%", svc.Name, snap.AvailabilityPct, m.Thresholds.LowAvailPct)},
		{"resource_pressure", "warning", snap.CPUPercent >= m.Thresholds.CPUThreshold || snap.MemoryMB >= m.Thresholds.MemoryThreshold, fmt.Sprintf("%s resource pressure cpu %.2f%% memory %.2fMB", svc.Name, snap.CPUPercent, snap.MemoryMB)},
	}
	for _, rule := range rules {
		if !rule.active || !m.shouldEmit(ctx, svc.ID, rule.name) {
			continue
		}
		alert := model.Alert{
			ID:        randomID(),
			ServiceID: svc.ID,
			Rule:      rule.name,
			Severity:  rule.severity,
			Status:    "firing",
			Message:   rule.message,
			CreatedAt: m.Now(),
		}
		_ = m.Repo.StoreAlert(ctx, alert)
		alerts = append(alerts, alert)
	}
	return alerts, nil
}

func (m *Manager) shouldEmit(ctx context.Context, serviceID, rule string) bool {
	if m.Redis == nil {
		m.mu.Lock()
		defer m.mu.Unlock()
		key := serviceID + ":" + rule
		if ts, ok := m.seen[key]; ok && m.Now().Sub(ts) < 5*time.Minute {
			return false
		}
		m.seen[key] = m.Now()
		return true
	}
	key := fmt.Sprintf("netprobe:alert:%s:%s", serviceID, rule)
	ok, err := m.Redis.SetNX(ctx, key, "1", 5*time.Minute).Result()
	if err != nil {
		return true
	}
	return ok
}

func randomID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
