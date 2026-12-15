---
paths:
  - "cmd/**"
  - "internal/service/**"
  - "internal/backend/**"
  - "internal/client/**"
  - "internal/cliconfig/**"
  - "internal/aerolvm/**"
  - "internal/machine/**"
  - "internal/dns/**"
  - "internal/objstore/**"
  - "internal/secrets/**"
  - "internal/docs/**"
  - "web/src/lib/**"
  - "web/src/types/**"
  - "go.mod"
---

<!-- harrisonclewis/skills:start -->
# Core code

Load `codebase/structure` and `testing/strategy`; also `security/defaults` for code that handles input, secrets, files, shell commands or the network, `production/observability` for logging and errors, `production/config` for settings, `codebase/naming` for new public names.

- New code goes where `codebase/structure` says; extend an existing module before adding one.
- Never build shell commands, SQL or paths from input by concatenation.
- Errors are scrubbed before they are logged; never log secrets.
<!-- harrisonclewis/skills:end -->
