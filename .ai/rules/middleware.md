---
paths:
  - "internal/httpapi/middleware.go"
  - "internal/httpapi/cookies.go"
  - "internal/service/csrf.go"
  - "internal/service/ratelimit*.go"
  - "internal/webui/**"
---

<!-- harrisonclewis/skills:start -->
# Request middleware

Load `security/csrf-and-headers` and `security/defaults`; also `production/observability` for request IDs and logging, `security/rate-limits` for limiters.

- Every mutation checks Origin, `Sec-Fetch-Site`, a JSON content type and the CSRF token.
- Only middleware puts the user, tenant and role on the request, through keys handlers can't forge.
- The request ID is generated here, never taken from the client.
<!-- harrisonclewis/skills:end -->
