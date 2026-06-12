package model

import "time"

type Service struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	Namespace       string            `json:"namespace"`
	Version         string            `json:"version"`
	Endpoint        string            `json:"endpoint"`
	HealthURL       string            `json:"health_url"`
	MetricsURL      string            `json:"metrics_url"`
	Status          string            `json:"status"`
	LastHeartbeat   time.Time         `json:"last_heartbeat"`
	StartedAt       time.Time         `json:"started_at"`
	AvailabilityPct float64           `json:"availability_pct"`
	UptimeSeconds   int64             `json:"uptime_seconds"`
	AvgLatencyMs    float64           `json:"avg_latency_ms"`
	P95LatencyMs    float64           `json:"p95_latency_ms"`
	ErrorRatePct    float64           `json:"error_rate_pct"`
	ThroughputRPS   float64           `json:"throughput_rps"`
	CPUPercent      float64           `json:"cpu_percent"`
	MemoryMB        float64           `json:"memory_mb"`
	Labels          map[string]string `json:"labels,omitempty"`
}

type HealthCheck struct {
	ServiceID string    `json:"service_id"`
	Status    string    `json:"status"`
	LatencyMs float64   `json:"latency_ms"`
	CheckedAt time.Time `json:"checked_at"`
	Error     string    `json:"error,omitempty"`
}

type MetricSnapshot struct {
	ServiceID       string    `json:"service_id"`
	ServiceName     string    `json:"service_name"`
	Timestamp       time.Time `json:"timestamp"`
	RequestCount    uint64    `json:"request_count"`
	ErrorCount      uint64    `json:"error_count"`
	AvgLatencyMs    float64   `json:"avg_latency_ms"`
	P95LatencyMs    float64   `json:"p95_latency_ms"`
	P99LatencyMs    float64   `json:"p99_latency_ms"`
	ErrorRatePct    float64   `json:"error_rate_pct"`
	ThroughputRPS   float64   `json:"throughput_rps"`
	AvailabilityPct float64   `json:"availability_pct"`
	UptimeSeconds   int64     `json:"uptime_seconds"`
	CPUPercent      float64   `json:"cpu_percent"`
	MemoryMB        float64   `json:"memory_mb"`
}

type Alert struct {
	ID        string    `json:"id"`
	ServiceID string    `json:"service_id"`
	Rule      string    `json:"rule"`
	Severity  string    `json:"severity"`
	Status    string    `json:"status"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
	ResolvedAt time.Time `json:"resolved_at,omitempty"`
}

type FaultInjection struct {
	ServiceName   string `json:"service_name"`
	Crash         bool   `json:"crash"`
	LatencySpikeMs int    `json:"latency_spike_ms"`
	ErrorRatePct   int    `json:"error_rate_pct"`
	DurationSec    int    `json:"duration_sec"`
}

