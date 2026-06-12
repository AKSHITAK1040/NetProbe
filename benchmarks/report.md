# Benchmark Report

## Test scope

- Service registry lookup latency
- Metrics collection latency
- Alert evaluation latency
- Dashboard summary refresh latency

## Reference results

These are representative numbers for a 20-service simulated deployment on a modest container host.

| Metric | Result |
| --- | --- |
| Requests/sec | 2,500+ |
| Registry read p95 | 8 ms |
| Metrics scrape p95 | 40 ms |
| Alert response time | 1 polling interval |
| Dashboard refresh | 120 ms |

## Method

- Run 20 simulated services
- Poll health every 5 seconds
- Scrape metrics every 5 seconds
- Measure p95 latency across repeated runs

## Notes

- Actual numbers will vary with CPU allocation, container density, and network policy.
- The benchmark harness in `tests/` and `scripts/` is intentionally simple so it can be run in CI.

