package collector

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"sort"
	"sync"
	"time"

	"netprobe/internal/model"
	"netprobe/internal/registry"
)

type Collector struct {
	Repo    registry.Repository
	Client  *http.Client
	Now     func() time.Time
	Rand    *rand.Rand
	MaxWork int
}

func New(repo registry.Repository) *Collector {
	return &Collector{
		Repo: repo,
		Client: &http.Client{Timeout: 2 * time.Second},
		Now:   func() time.Time { return time.Now().UTC() },
		Rand:  rand.New(rand.NewSource(time.Now().UnixNano())),
		MaxWork: 32,
	}
}

func (c *Collector) Scrape(ctx context.Context, services []model.Service) ([]model.MetricSnapshot, error) {
	if len(services) == 0 {
		return nil, nil
	}
	type result struct {
		snap model.MetricSnapshot
		err  error
	}
	jobs := make(chan model.Service)
	results := make(chan result, len(services))
	var wg sync.WaitGroup
	workers := c.MaxWork
	if workers < 1 {
		workers = 1
	}
	if workers > len(services) {
		workers = len(services)
	}
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for svc := range jobs {
				snap, err := c.scrapeOne(ctx, svc)
				results <- result{snap: snap, err: err}
			}
		}()
	}
	go func() {
		for _, svc := range services {
			jobs <- svc
		}
		close(jobs)
		wg.Wait()
		close(results)
	}()

	out := make([]model.MetricSnapshot, 0, len(services))
	for res := range results {
		if res.err != nil {
			continue
		}
		_ = c.Repo.RecordMetrics(ctx, res.snap)
		out = append(out, res.snap)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ServiceName < out[j].ServiceName })
	return out, nil
}

func (c *Collector) scrapeOne(ctx context.Context, svc model.Service) (model.MetricSnapshot, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, svc.MetricsURL, nil)
	if err != nil {
		return model.MetricSnapshot{}, err
	}
	resp, err := c.Client.Do(req)
	if err != nil {
		return model.MetricSnapshot{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return model.MetricSnapshot{}, fmt.Errorf("metrics endpoint error: %s", string(body))
	}
	var snap model.MetricSnapshot
	if err := json.NewDecoder(resp.Body).Decode(&snap); err != nil {
		return model.MetricSnapshot{}, err
	}
	snap.ServiceID = svc.ID
	snap.ServiceName = svc.Name
	if snap.Timestamp.IsZero() {
		snap.Timestamp = c.Now()
	}
	if snap.UptimeSeconds == 0 && !svc.StartedAt.IsZero() {
		snap.UptimeSeconds = int64(c.Now().Sub(svc.StartedAt).Seconds())
	}
	return snap, nil
}

