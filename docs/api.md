# API Documentation

## `GET /services`

Returns the current service inventory, including status and latest observed metrics.

## `GET /metrics`

Returns the latest collector summary and per-service snapshot list.

## `GET /health`

Returns control-plane health for the API layer.

## `GET /alerts`

Returns active alerts from the registry.

## `GET /latency`

Returns latency percentiles calculated from the latest collected snapshots.

## `POST /register-service`

Registers or updates a service entry in the registry.

Example request:

```json
{
  "id": "svc-001",
  "name": "checkout",
  "namespace": "default",
  "version": "1.0.0",
  "endpoint": "http://checkout:8080",
  "health_url": "http://checkout:8080/health",
  "metrics_url": "http://checkout:8080/metrics"
}
```

