package dashboard

import (
	"fmt"
	"strings"

	"netprobe/internal/model"
)

func RenderIndex(services []model.Service, alerts []model.Alert) string {
	var b strings.Builder
	b.WriteString("<!doctype html><html><head><meta charset='utf-8'><title>NetProbe</title>")
	b.WriteString("<style>body{font-family:Arial,sans-serif;background:#07111f;color:#e5eefc;margin:0;padding:24px}.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(260px,1fr));gap:16px}.card{background:#0f1b31;border:1px solid #1f335d;border-radius:16px;padding:16px}h1,h2{margin-top:0}.ok{color:#6de2a6}.warn{color:#f7c948}.crit{color:#ff7b72}.muted{color:#92a4c3}</style></head><body>")
	b.WriteString("<h1>NetProbe Operations Console</h1><p class='muted'>Distributed traffic monitoring and service health overview.</p>")
	b.WriteString("<div class='grid'>")
	for _, svc := range services {
		statusClass := "ok"
		switch svc.Status {
		case "degraded":
			statusClass = "warn"
		case "down":
			statusClass = "crit"
		}
		b.WriteString("<div class='card'>")
		b.WriteString(fmt.Sprintf("<h2>%s</h2>", svc.Name))
		b.WriteString(fmt.Sprintf("<div class='%s'>%s</div>", statusClass, svc.Status))
		b.WriteString(fmt.Sprintf("<div>Latency p95: %.1f ms</div>", svc.P95LatencyMs))
		b.WriteString(fmt.Sprintf("<div>Error rate: %.2f%%</div>", svc.ErrorRatePct))
		b.WriteString(fmt.Sprintf("<div>Availability: %.2f%%</div>", svc.AvailabilityPct))
		b.WriteString("</div>")
	}
	b.WriteString("</div>")
	b.WriteString("<h2>Active Alerts</h2><div class='grid'>")
	for _, a := range alerts {
		b.WriteString("<div class='card'>")
		b.WriteString(fmt.Sprintf("<strong class='crit'>%s</strong><div>%s</div><div class='muted'>%s</div>", a.Severity, a.Rule, a.Message))
		b.WriteString("</div>")
	}
	b.WriteString("</div></body></html>")
	return b.String()
}

