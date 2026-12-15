---
paths:
  - "internal/service/auth.go"
  - "internal/service/organizations*.go"
  - "internal/httpapi/members.go"
---

<!-- harrisonclewis/skills:start -->
# Permissions and roles

Load `security/authorisation` and `codebase/naming`.

- One grants table maps roles to permissions; unknown roles grant nothing.
- Every mutation route names its `<resource>.<action>` permission at registration, and boot fails if one doesn't.
<!-- harrisonclewis/skills:end -->
