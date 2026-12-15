---
paths:
  - "internal/service/events*.go"
  - "internal/service/sync*.go"
  - "internal/httpapi/events.go"
  - "cmd/lewbox/events.go"
  - "internal/db/queries/events.sql"
---

<!-- harrisonclewis/skills:start -->
# Events, listeners and jobs

Load `backend/domain-events`; also `production/email` for mail, `production/alerting` for outbound webhooks, `production/observability` for a background job.

- Events are recorded in the change's transaction; side effects run from the outbox.
- Listeners are idempotent: delivery is at least once.
- Payloads carry public IDs and never secrets.
<!-- harrisonclewis/skills:end -->
