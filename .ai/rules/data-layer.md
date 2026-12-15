---
paths:
  - "internal/db/**"
  - "internal/service/**"
---

<!-- harrisonclewis/skills:start -->
# Data layer

Load `backend/database`; also `backend/api-lists` for list queries, `security/privacy` for personal data, `backend/domain-events` for a change that must be recorded.

- Values are bound parameters; sort columns and other identifiers come from fixed maps.
- Every query runs under the request's deadline; the data layer never reads the request.
- Rechecks and quotas run inside the transaction under a lock, in the global lock order.
<!-- harrisonclewis/skills:end -->

## Lewbox conventions

- Primary keys and public IDs are app-generated UUIDv7, not prefixed IDs; there is no separate internal numeric ID.
