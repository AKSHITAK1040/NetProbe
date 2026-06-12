package tests

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"netprobe/internal/collector"
	"netprobe/internal/model"
	"netprobe/internal/registry"
)

func BenchmarkCollectorScrape(b *testing.B) {
	repo := registry.NewMemoryRepository()
	svc := model.Service{ID: "svc-bench", Name: "bench", MetricsURL: ""}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"avg_latency_ms":12.4,"p95_latency_ms":29.1,"error_rate_pct":0.1,"throughput_rps":140,"availability_pct":99.99,"cpu_percent":20,"memory_mb":128,"timestamp":"` + time.Now().UTC().Format(time.RFC3339) + `"}`))
	}))
	defer server.Close()
	svc.MetricsURL = server.URL
	_ = repo.RegisterService(context.Background(), svc)
	c := collector.New(repo)
	for i := 0; i < b.N; i++ {
		_, _ = c.Scrape(context.Background(), []model.Service{svc})
	}
}

