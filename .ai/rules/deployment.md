---
paths:
  - "Dockerfile"
  - ".dockerignore"
  - "compose.yaml"
  - "deploy/**"
  - "install.sh"
  - "RELEASING.md"
---

<!-- harrisonclewis/skills:start -->
# Deployment

Load `production/deployment` and `production/config`; also `production/web-delivery` for how the frontend is served.

- One immutable image; migrations are an explicit, locked deploy step.
- Breaking schema changes go expand/contract across releases.
- Destructive commands refuse to run against production.
<!-- harrisonclewis/skills:end -->

## Lewbox conventions

- The image migrates on start (`lewbox serve`), not in a separate step, while the database is SQLite (see the migrations rule). Operators back up the database volume before an upgrade whose release notes mention a migration.
