---
paths:
  - "cmd/lewbox/serve.go"
  - "internal/cliconfig/**"
  - "internal/service/settings.go"
  - "internal/service/*_settings*.go"
  - "internal/machine/settings.go"
---

<!-- harrisonclewis/skills:start -->
# Configuration and env files

Load `production/config`; also `production/env-files` when touching `.env*` files.

- Production refuses to start on an insecure value and names the setting.
- Secrets come from the environment or a secret store, never the repo, and are never logged.
- Every new variable goes in `.env.example`.
<!-- harrisonclewis/skills:end -->
