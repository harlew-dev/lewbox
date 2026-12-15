---
paths:
  - "internal/service/auth*.go"
  - "internal/service/password*.go"
  - "internal/service/signup*.go"
  - "internal/service/users*.go"
  - "internal/service/setup_links*.go"
  - "internal/service/session*.go"
  - "internal/service/fresh_proof*.go"
  - "internal/httpapi/sessions.go"
  - "internal/httpapi/signups.go"
  - "internal/httpapi/users.go"
  - "internal/httpapi/setup_links.go"
  - "internal/httpapi/profile.go"
  - "cmd/lewbox/authcmds.go"
  - "cmd/lewbox/setupcmds*.go"
  - "web/src/lib/auth.tsx"
  - "web/src/pages/login*"
  - "web/src/pages/signup*"
  - "web/src/pages/setup*"
  - "web/src/pages/account*"
---

<!-- harrisonclewis/skills:start -->
# Accounts and sign-in

Load `accounts/enumeration` and `security/defaults`; also `accounts/sign-in` for sessions, MFA or the account lock, `accounts/sign-up` for registration and verification, `accounts/account-changes` for password or email change, reset and deletion, `accounts/invitations` for invites, `accounts/tokens` for emailed codes and links, `security/rate-limits` for every limit here.

- Every signed-out step answers the same for a new, taken, blocked or suspended address; branching happens in a listener after the response.
- Validate from the body alone before any lookup or limit.
- Sensitive changes need fresh proof in the same request and notify the account owner afterwards.
<!-- harrisonclewis/skills:end -->

## Lewbox conventions

- No email (D4). Email verification, emailed reset and unlock links, invitations by email, email blocks, the mail outbox and CAPTCHA don't apply. Sign-up approval, setup links and rate limits take their place. Enumeration resistance still applies to every signed-out flow.
