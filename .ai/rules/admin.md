---
paths:
  - "web/src/pages/admin/**"
  - "internal/service/admin_ip.go"
  - "internal/service/admin_keys.go"
  - "internal/httpapi/admin_keys.go"
---

<!-- harrisonclewis/skills:start -->
# Admin console

Load `security/admin-console` and `security/authorisation`.

- Staff actions need step-up with a reason and are audited, reads included.
- The admin entrance answers exactly like an unknown route to anyone not allowed in.
<!-- harrisonclewis/skills:end -->

## Lewbox conventions

- The operator console is `/admin` in the same web build (D13): no hidden path key and no separate admin bundle. Instance admin is an account role, not a separate kind of account. Admin sign-in uses the ordinary account sign-in, with no extra MFA requirement. The rest of `security/admin-console` still applies.
