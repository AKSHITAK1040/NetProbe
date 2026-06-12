package tests

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"netprobe/internal/alerts"
	"netprobe/internal/collector"
	"netprobe/internal/model"
	"netprobe/internal/registry"
)

func TestMemoryRegistryLifecycle(t *testing.T) {
	repo := registry.NewMemoryRepository()
	svc := model.Service{
		ID:          "svc-a",
		Name:        "orders",
		Namespace:   "default",
		Version:     "1.0.0",
		Endpoint:    "http://orders:8080",
		HealthURL:   "http://orders:8080/health",
		MetricsURL:  "http://orders:8080/metrics",
		Status:      "healthy",
		StartedAt:   time.Now().Add(-5 * time.Minute).UTC(),
		Labels:      map[string]string{"team": "payments"},
	}
	if err := repo.RegisterService(context.Background(), svc); err != nil {
		t.Fatalf("register: %v", err)
	}
	list, err := repo.ListServices(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 1 || list[0].ID != "svc-a" {
		t.Fatalf("unexpected services: %+v", list)
	}
}

func TestCollectorScrapeAndPersist(t *testing.T) {
	repo := registry.NewMemoryRepository()
	svc := model.Service{
		ID:        "svc-b",
		Name:      "checkout",
		MetricsURL: "",
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(model.MetricSnapshot{
			AvgLatencyMs:    42.5,
			P95LatencyMs:    88.1,
			ErrorRatePct:    0.5,
			ThroughputRPS:   120,
			AvailabilityPct: 99.95,
			CPUPercent:      34,
			MemoryMB:        256,
			Timestamp:       time.Now().UTC(),
		})
	}))
	defer server.Close()
	svc.MetricsURL = server.URL
	svc.HealthURL = server.URL
	if err := repo.RegisterService(context.Background(), svc); err != nil {
		t.Fatalf("register: %v", err)
	}
	c := collector.New(repo)
	snaps, err := c.Scrape(context.Background(), []model.Service{svc})
	if err != nil {
		t.Fatalf("scrape: %v", err)
	}
	if len(snaps) != 1 {
		t.Fatalf("expected one snapshot, got %d", len(snaps))
	}
	if snaps[0].P95LatencyMs != 88.1 {
		t.Fatalf("unexpected snapshot: %+v", snaps[0])
	}
}

func TestAlertEvaluation(t *testing.T) {
	repo := registry.NewMemoryRepository()
	manager := alerts.New(repo, "")
	svc := model.Service{
		ID:            "svc-c",
		Name:          "billing",
		Status:        "healthy",
		StartedAt:     time.Now().Add(-time.Hour),
		AvailabilityPct: 98.1,
		P95LatencyMs:  500,
		ErrorRatePct:  4.2,
		CPUPercent:    91,
		MemoryMB:      5120,
	}
	alertsOut, err := manager.Evaluate(context.Background(), svc, model.MetricSnapshot{
		ServiceID:       svc.ID,
		ServiceName:     svc.Name,
		P95LatencyMs:    svc.P95LatencyMs,
		ErrorRatePct:    svc.ErrorRatePct,
		AvailabilityPct: svc.AvailabilityPct,
		CPUPercent:      svc.CPUPercent,
		MemoryMB:        svc.MemoryMB,
	})
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if len(alertsOut) == 0 {
		t.Fatal("expected alerts")
	}
}

