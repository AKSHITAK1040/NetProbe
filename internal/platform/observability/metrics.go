package observability

import "github.com/prometheus/client_golang/prometheus"

var (
	HTTPRequests = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "netprobe_http_requests_total",
			Help: "Total HTTP requests served by NetProbe services.",
		},
		[]string{"service", "route", "method", "status"},
	)
	RequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "netprobe_http_request_duration_seconds",
			Help:    "HTTP request duration in seconds.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"service", "route", "method"},
	)
	ServiceHealth = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "netprobe_service_health",
			Help: "Service health where 1=healthy and 0=unhealthy.",
		},
		[]string{"service"},
	)
	ServiceLatency = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "netprobe_service_latency_ms",
			Help: "Last observed service latency in milliseconds.",
		},
		[]string{"service", "quantile"},
	)
	AlertsTriggered = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "netprobe_alerts_triggered_total",
			Help: "Total alerts triggered by rule and severity.",
		},
		[]string{"rule", "severity"},
	)
)

func MustRegister(reg prometheus.Registerer) {
	reg.MustRegister(HTTPRequests, RequestDuration, ServiceHealth, ServiceLatency, AlertsTriggered)
}

