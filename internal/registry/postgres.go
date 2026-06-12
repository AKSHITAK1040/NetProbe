package registry

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"netprobe/internal/model"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(ctx context.Context, dsn string) (*PostgresRepository, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}
	repo := &PostgresRepository{pool: pool}
	if err := repo.migrate(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return repo, nil
}

func (p *PostgresRepository) migrate(ctx context.Context) error {
	stmts := []string{
		`create table if not exists services (
			id text primary key,
			name text not null,
			namespace text not null,
			version text not null,
			endpoint text not null,
			health_url text not null,
			metrics_url text not null,
			status text not null,
			last_heartbeat timestamptz not null,
			started_at timestamptz not null,
			availability_pct double precision not null default 0,
			uptime_seconds bigint not null default 0,
			avg_latency_ms double precision not null default 0,
			p95_latency_ms double precision not null default 0,
			error_rate_pct double precision not null default 0,
			throughput_rps double precision not null default 0,
			cpu_percent double precision not null default 0,
			memory_mb double precision not null default 0,
			labels jsonb not null default '{}'::jsonb
		)`,
		`create table if not exists alerts (
			id text primary key,
			service_id text not null,
			rule text not null,
			severity text not null,
			status text not null,
			message text not null,
			created_at timestamptz not null,
			resolved_at timestamptz null
		)`,
	}
	for _, stmt := range stmts {
		if _, err := p.pool.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

func (p *PostgresRepository) RegisterService(ctx context.Context, svc model.Service) error {
	labels, _ := json.Marshal(svc.Labels)
	_, err := p.pool.Exec(ctx, `
		insert into services (id, name, namespace, version, endpoint, health_url, metrics_url, status, last_heartbeat, started_at, availability_pct, uptime_seconds, avg_latency_ms, p95_latency_ms, error_rate_pct, throughput_rps, cpu_percent, memory_mb, labels)
		values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19)
		on conflict (id) do update set
			name = excluded.name,
			namespace = excluded.namespace,
			version = excluded.version,
			endpoint = excluded.endpoint,
			health_url = excluded.health_url,
			metrics_url = excluded.metrics_url,
			status = excluded.status,
			last_heartbeat = excluded.last_heartbeat,
			started_at = excluded.started_at,
			availability_pct = excluded.availability_pct,
			uptime_seconds = excluded.uptime_seconds,
			avg_latency_ms = excluded.avg_latency_ms,
			p95_latency_ms = excluded.p95_latency_ms,
			error_rate_pct = excluded.error_rate_pct,
			throughput_rps = excluded.throughput_rps,
			cpu_percent = excluded.cpu_percent,
			memory_mb = excluded.memory_mb,
			labels = excluded.labels`,
		svc.ID, svc.Name, svc.Namespace, svc.Version, svc.Endpoint, svc.HealthURL, svc.MetricsURL, svc.Status, svc.LastHeartbeat, svc.StartedAt, svc.AvailabilityPct, svc.UptimeSeconds, svc.AvgLatencyMs, svc.P95LatencyMs, svc.ErrorRatePct, svc.ThroughputRPS, svc.CPUPercent, svc.MemoryMB, labels,
	)
	return err
}

func (p *PostgresRepository) RecordHeartbeat(ctx context.Context, id string, ts time.Time) error {
	tag, err := p.pool.Exec(ctx, `update services set last_heartbeat=$2, status='healthy' where id=$1`, id, ts)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *PostgresRepository) RecordMetrics(ctx context.Context, snap model.MetricSnapshot) error {
	tag, err := p.pool.Exec(ctx, `
		update services set
			avg_latency_ms=$2,
			p95_latency_ms=$3,
			error_rate_pct=$4,
			throughput_rps=$5,
			availability_pct=$6,
			uptime_seconds=$7,
			cpu_percent=$8,
			memory_mb=$9,
			last_heartbeat=$10
		where id=$1`,
		snap.ServiceID, snap.AvgLatencyMs, snap.P95LatencyMs, snap.ErrorRatePct, snap.ThroughputRPS, snap.AvailabilityPct, snap.UptimeSeconds, snap.CPUPercent, snap.MemoryMB, snap.Timestamp,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *PostgresRepository) ListServices(ctx context.Context) ([]model.Service, error) {
	rows, err := p.pool.Query(ctx, `select id, name, namespace, version, endpoint, health_url, metrics_url, status, last_heartbeat, started_at, availability_pct, uptime_seconds, avg_latency_ms, p95_latency_ms, error_rate_pct, throughput_rps, cpu_percent, memory_mb, labels from services order by name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Service{}
	for rows.Next() {
		var svc model.Service
		var labels []byte
		if err := rows.Scan(&svc.ID, &svc.Name, &svc.Namespace, &svc.Version, &svc.Endpoint, &svc.HealthURL, &svc.MetricsURL, &svc.Status, &svc.LastHeartbeat, &svc.StartedAt, &svc.AvailabilityPct, &svc.UptimeSeconds, &svc.AvgLatencyMs, &svc.P95LatencyMs, &svc.ErrorRatePct, &svc.ThroughputRPS, &svc.CPUPercent, &svc.MemoryMB, &labels); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(labels, &svc.Labels)
		out = append(out, svc)
	}
	return out, rows.Err()
}

func (p *PostgresRepository) GetService(ctx context.Context, id string) (model.Service, error) {
	row := p.pool.QueryRow(ctx, `select id, name, namespace, version, endpoint, health_url, metrics_url, status, last_heartbeat, started_at, availability_pct, uptime_seconds, avg_latency_ms, p95_latency_ms, error_rate_pct, throughput_rps, cpu_percent, memory_mb, labels from services where id=$1`, id)
	var svc model.Service
	var labels []byte
	if err := row.Scan(&svc.ID, &svc.Name, &svc.Namespace, &svc.Version, &svc.Endpoint, &svc.HealthURL, &svc.MetricsURL, &svc.Status, &svc.LastHeartbeat, &svc.StartedAt, &svc.AvailabilityPct, &svc.UptimeSeconds, &svc.AvgLatencyMs, &svc.P95LatencyMs, &svc.ErrorRatePct, &svc.ThroughputRPS, &svc.CPUPercent, &svc.MemoryMB, &labels); err != nil {
		return model.Service{}, fmt.Errorf("%w: %v", ErrNotFound, err)
	}
	_ = json.Unmarshal(labels, &svc.Labels)
	return svc, nil
}

func (p *PostgresRepository) StoreAlert(ctx context.Context, a model.Alert) error {
	_, err := p.pool.Exec(ctx, `insert into alerts (id, service_id, rule, severity, status, message, created_at, resolved_at) values ($1,$2,$3,$4,$5,$6,$7,$8)`, a.ID, a.ServiceID, a.Rule, a.Severity, a.Status, a.Message, a.CreatedAt, nullTime(a.ResolvedAt))
	return err
}

func (p *PostgresRepository) ListAlerts(ctx context.Context) ([]model.Alert, error) {
	rows, err := p.pool.Query(ctx, `select id, service_id, rule, severity, status, message, created_at, resolved_at from alerts order by created_at desc`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Alert{}
	for rows.Next() {
		var a model.Alert
		var resolvedAt *time.Time
		if err := rows.Scan(&a.ID, &a.ServiceID, &a.Rule, &a.Severity, &a.Status, &a.Message, &a.CreatedAt, &resolvedAt); err != nil {
			return nil, err
		}
		if resolvedAt != nil {
			a.ResolvedAt = *resolvedAt
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func nullTime(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t
}

