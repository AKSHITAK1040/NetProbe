# Architecture

NetProbe is organized as a small control plane plus a set of simulated workloads.

## Control plane

- `service-registry` stores service inventory, heartbeats, and alert history
- `health-check` probes all registered services and refreshes health state
- `metrics-collector` scrapes per-service metrics and publishes summaries
- `alert-manager` evaluates threshold-based and persistence-aware alert rules
- `api` aggregates operational data into a single REST surface
- `dashboard` renders an operator-friendly web view

## Data flow

```mermaid
flowchart LR
  SIM[Simulated Services] -->|/health,/metrics| HC[Health Check]
  SIM -->|/metrics| MC[Metrics Collector]
  HC -->|/register-service| REG[Registry]
  MC -->|/metrics| REG
  AM[Alert Manager] -->|/alerts| REG
  API[API Service] --> REG
  API --> MC
  DASH[Dashboard] --> API
  REG --> PG[(PostgreSQL)]
  AM --> RD[(Redis)]
  PROM[Prometheus] --> HC
  PROM --> MC
  PROM --> API
  GRAF[Grafana] --> PROM
```

## Reliability model

- Stateless services can be horizontally scaled with multiple replicas
- The registry persists state in PostgreSQL when configured
- Redis provides optional alert deduplication
- Health checks and metrics scrapes are re-run continuously to reduce blind spots
- Kubernetes probes and deployments keep pods self-healing

