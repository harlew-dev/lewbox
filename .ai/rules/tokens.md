---
paths:
  - "internal/service/access_tokens*.go"
  - "internal/service/sandbox_keys*.go"
  - "internal/service/admin_keys.go"
  - "internal/service/cluster_admin_token*.go"
  - "internal/httpapi/access_tokens.go"
  - "internal/httpapi/sandbox_keys.go"
  - "internal/httpapi/admin_keys.go"
  - "internal/httpapi/join_tokens.go"
  - "cmd/lewbox/tokencmds.go"
  - "internal/secrets/**"
  - "web/src/lib/next.ts"
  - "web/src/pages/access-tokens.tsx"
---

<!-- harrisonclewis/skills:start -->
# Tokens and API keys

Load `accounts/tokens`; also `frontend/ui-secrets` where a secret is shown.

- Tokens are 256-bit CSPRNG values; bearer secrets are stored as SHA-256 digests, short codes as HMACs, compared in constant time.
- Tokens travel in the body, never the URL; `?next=` goes through an allowlist.
<!-- harrisonclewis/skills:end -->
