---
paths:
  - "internal/db/migrations/**"
---

<!-- harrisonclewis/skills:start -->
# Schema, migrations, factories and seeders

Load `backend/database`; also `security/privacy` for a column holding personal data, `production/deployment` for a change to a live schema.

- Change a table by editing its create migration only before real data exists; after that, migrations are append-only and breaking changes go expand/contract.
- Every new table follows the new-table checklist in `backend/database` and gets a factory.
- Times are stored in UTC, with a time-zone-aware type where the database has one; fixed durations are written in hours.
<!-- harrisonclewis/skills:end -->

## Lewbox conventions

- `lewbox serve` (and local CLI commands) migrate the database on start, so it is always up to date. This holds while Lewbox is one process on one SQLite file (D2): there is nothing to race. If Lewbox ever runs on a shared database or several instances, migrating becomes an explicit deploy step, as `backend/database` says. Migrations stay append-only once released.
