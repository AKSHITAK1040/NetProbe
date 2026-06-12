# NetProbe

NetProbe is a cloud-native distributed traffic monitoring and observability platform written in Go.

It demonstrates:

- Service discovery and heartbeat tracking
- Distributed health checks across 20+ simulated services
- Traffic analytics with latency, p95, error rate, throughput, availability, and uptime
- Prometheus metrics exposure and scrape orchestration
- Real-time alert evaluation
- Kubernetes deployment patterns with HPA, rolling updates, and self-healing workloads
- gRPC and REST APIs
- Grafana-ready dashboard exports

## Architecture

```mermaid
flowchart LR
  S[Simulated Services] --> HC[Health Check Service]
  S --> MC[Metrics Collector]
  HC --> REG[Service Registry]
  MC --> REG
  API[API Service] --> REG
  API --> MC
  API --> AM[Alert Manager]
  AM --> REG
  DASH[Dashboard Service] --> REG
  DASH --> MC
  REG --> PG[(PostgreSQL)]
  AM --> RD[(Redis)]
  PROM[Prometheus] --> MC
  PROM --> HC
  GRAF[Grafana] --> PROM
```

## Services

- `services/api`
- `services/health-check`
- `services/metrics-collector`
- `services/alert-manager`
- `services/service-registry`
- `services/dashboard`
- `services/simulator`

## Quick start

```powershell
go run ./services/service-registry
go run ./services/health-check
go run ./services/metrics-collector
go run ./services/alert-manager
go run ./services/api
go run ./services/dashboard
```

For a larger simulation, launch 20 simulator pods or use [`scripts/spawn-simulators.ps1`](/scripts/spawn-simulators.ps1).

## Docs

- [Architecture](/docs/architecture.md)
- [API](/docs/api.md)
- [Deployment](/docs/deployment.md)
- [Fault tolerance](/docs/fault-tolerance.md)
- [Benchmark report](/benchmarks/report.md)
- [Grafana screenshots](/docs/grafana-screenshots.md)

## Repository layout

- `services/` microservice entrypoints
- `internal/` shared domain and infrastructure packages
- `kubernetes/` deployment manifests
- `monitoring/` Prometheus and alerting configuration
- `dashboards/` Grafana dashboard definitions
- `api/` API specifications
- `benchmarks/` benchmark reports
- `docs/` architecture and deployment guides
- `scripts/` local workflow helpers
- `tests/` integration and system tests
