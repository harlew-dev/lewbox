---
name: security
description: "Use before any endpoint or flow change, or when adding a role, permission, limit, personal data or admin action. Covers defaults, CSRF, authorisation, limits, privacy and admin."
---

# Security

The security rules every line follows, and the controls each request passes through. Each reference below is one job: read every one the task touches, in full, before the first edit. `.ai/rules/` names them as `security/<reference>`.

## References

| Reference | Read when |
| --- | --- |
| [defaults](references/defaults.md) | Before any endpoint or flow change |
| [csrf-and-headers](references/csrf-and-headers.md) | Writing security middleware, client CSRF handling, headers, CSP or request caps |
| [authorisation](references/authorisation.md) | Adding a role, permission, tenant-scoped route or privileged action |
| [rate-limits](references/rate-limits.md) | Adding an endpoint that creates rows, sends mail or checks a secret, or changing any limit or quota |
| [privacy](references/privacy.md) | Adding personal data, a retention rule, an export or erasure path, a cookie or a third-party script |
| [admin-console](references/admin-console.md) | Adding anything staff can see or do about other users |

## Always

- Never log request contents, tokens or raw errors; never cast output to raw HTML.
- Every mutation checks Origin and the CSRF token, and names a permission; tenant and user come from the authenticated context.
- Every route that creates rows, sends mail, checks a secret or costs money has a limit.
- Personal data is in the data map with a retention age, and every copy follows the original's access and deletion rules.
- Don't claim a security feature exists until it is built and tested.
