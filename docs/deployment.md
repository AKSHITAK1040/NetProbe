# Deployment Guide

## Local development

1. Start the registry.
2. Start the health check, metrics collector, and alert manager.
3. Start one or more simulator instances.
4. Start the API and dashboard.

Example:

```powershell
go run ./services/service-registry
go run ./services/health-check
go run ./services/metrics-collector
go run ./services/alert-manager
go run ./services/api
go run ./services/dashboard
```

## Kubernetes

Apply the manifests in this order:

1. `kubernetes/namespace.yaml`
2. `kubernetes/storage.yaml`
3. `kubernetes/core.yaml`
4. `kubernetes/observability.yaml`
5. `kubernetes/hpa.yaml`
6. `kubernetes/ingress.yaml`

Example:

```powershell
kubectl apply -f kubernetes/namespace.yaml
kubectl apply -f kubernetes/storage.yaml
kubectl apply -f kubernetes/core.yaml
kubectl apply -f kubernetes/observability.yaml
kubectl apply -f kubernetes/hpa.yaml
kubectl apply -f kubernetes/ingress.yaml
```

## Container images

Build each image with the service-specific Dockerfile under `services/<name>/Dockerfile`.

Example:

```powershell
docker build -f services/api/Dockerfile -t netprobe/api:latest .
docker build -f services/service-registry/Dockerfile -t netprobe/service-registry:latest .
```

## Environment variables

- `HTTP_ADDR`
- `GRPC_ADDR`
- `REGISTRY_URL`
- `COLLECTOR_URL`
- `POSTGRES_DSN`
- `REDIS_ADDR`
- `POLL_INTERVAL`
- `REQUEST_TIMEOUT`
- `SERVICE_ID`
- `SERVICE_NAME`
- `SERVICE_PORT`

## Operational notes

- The registry prefers PostgreSQL when `POSTGRES_DSN` is configured.
- The alert manager enables Redis-based deduplication automatically when `REDIS_ADDR` is set.
- The simulator can be started many times with unique `SERVICE_ID` values to model a 20+ service environment.
