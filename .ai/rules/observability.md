---
paths:
  - "internal/logsafe/**"
  - "internal/service/monitoring*.go"
  - "internal/httpapi/health.go"
  - "internal/httpapi/logging_test.go"
---

<!-- harrisonclewis/skills:start -->
# Logging, metrics and alerts

Load `production/observability`; also `production/alerting` for alerts, uptime checks, integrity checks or webhooks.

- Structured logs with route patterns and scrubbed errors; never request contents.
- Metric labels are fixed sets with series caps; never IDs, IPs or paths.
- Liveness never touches the database; readiness does.
<!-- harrisonclewis/skills:end -->
