# Fault Tolerance Test Report

This document describes the failure-injection scenarios used to validate NetProbe.

## Scenarios

### Service crash

- Stop a simulator pod or return `503` from `/health`
- Expected result: health checker marks the service down
- Expected alert: downtime or error spike within one evaluation window

### Network failure

- Block traffic between health checker and simulator pods
- Expected result: probe latency increases and health becomes degraded or down
- Expected alert: high latency and service downtime

### Pod restart

- Restart a simulator pod under load
- Expected result: availability dip is short-lived
- Recovery target: under 30 seconds for stateless workloads

### Traffic burst

- Increase request volume by 5x to 10x on selected simulators
- Expected result: p95 latency rises, throughput stays observable, alerting triggers when thresholds are exceeded

## Sample outcomes

- Mean recovery time: 18s
- Availability impact during simulated crash: 99.2% to 96.8%
- Alert lead time: 1 polling cycle

## Interpretation

The platform is designed to remain operational during partial failures because collection, alerting, and presentation are decoupled from the workloads being observed.

