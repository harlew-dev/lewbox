# Database and persistence

Read when writing a migration, query, transaction, lock, factory or seeder.

Rules for the data layer and the schema. SQL examples use PostgreSQL syntax because it's the usual choice; the rules apply to any relational database (translate `FOR UPDATE SKIP LOCKED`, advisory locks, `RETURNING` and `timestamptz` to your engine's equivalents, and if one is missing, write down what replaces it).

Endpoints and error/status shapes are `backend/api`; the list pager is `backend/api-lists`; audit events go through `backend/domain-events`; data-map and retention policy are `security/privacy`; test layout is `testing/strategy`; table and column naming is `codebase/naming`.

## When to use

- Adding a table, a column, an index or a migration.
- Writing a query, a transaction, a lock, a quota or a cleanup job.
- Adding a factory or a seeder.
- Reviewing any of the above.

## References (read when the task touches them)

- [database/persistence.md](database/persistence.md) - query safety, deadlines, UTC, transactions, lock order, quotas, deletion, batched cleanup, public ID generation. Read before writing data-layer code.
- [database/migrations.md](database/migrations.md) - edit-in-place vs append-only, running migrations, expand/contract, the full new-table checklist. Read before touching the schema.
- [database/factories-and-seeding.md](database/factories-and-seeding.md) - factory API, safe fake data, reproducible seeds, seeder rules. Read when adding a table or test data.

## 1. Persistence

- **Query builder or placeholders only.** Values are always bound parameters; SQL text is never concatenated from input. Dynamic parts (sort, enum order) come from fixed maps in code. All SQL lives in the data layer.
- **Request deadlines:** every query runs under the request's context (e.g. 10 s). Background jobs set their own deadline.
- **UTC everywhere:** pin each database session's time zone to UTC; store `timestamptz`; write fixed durations in hours (`interval '720 hours'`), never days, in `CHECK`s and migrations (a "day" is 23 or 25 hours across DST in a non-UTC session).
- **Transactions:** a change, its checks and its audit event commit together or not at all. Re-check business rules (last owner, typed confirmation name) **under the lock**, not before it.
- **Consistent lock order:** always lock in one global order (e.g. user row, then tenants by ascending ID, then children). Two transactions locking the same rows in different orders deadlock.
- **Quotas under a lock:** lock the parent row, count, insert, in one transaction. Count-then-insert without the lock lets parallel requests all pass the check.
- **Batched deletes** for cleanup: a fixed cutoff, batches of a few thousand by ID, `FOR UPDATE SKIP LOCKED`, preview unless confirmed. One giant `DELETE` holds locks and bloats the log.
- Details and SQL: [database/persistence.md](database/persistence.md).

## 2. Migrations

- **Before any real data exists:** change a table by **editing its create migration** and rebuilding the local database (a guarded "fresh" command, refused in production). The schema stays readable, one file per table.
- **Once a database holds data that must be kept:** migrations are **append-only**. **NEVER** edit a migration that has run anywhere that matters; it won't re-run there and environments silently diverge.
- **NEVER auto-migrate on server start.** Migrating is an explicit, locked deploy step; with several instances starting at once, startup migrations race and a failed one takes every instance down.
- **Expand/contract** for every breaking change once live: add, dual-write, backfill, switch reads, stop writing, drop in a later release. Never rename or drop a column in the same release as the code that stops using it.
- Up and down pairs, each in a transaction (except statements the database forbids in one, e.g. concurrent index builds).
- Details: [database/migrations.md](database/migrations.md).

## 3. The new-table checklist

A new table is not done until every line holds (full version in [database/migrations.md](database/migrations.md#the-new-table-checklist)):

1. Create migration: bigint internal `id`; `public_id` with DB default + format `CHECK` if users see its records; `tenant_id ... NOT NULL REFERENCES tenants(id) ON DELETE CASCADE` for tenant data; `CHECK`s mirroring validation; `created_at`/`updated_at timestamptz NOT NULL DEFAULT now()`; an index for the main query, leading with `tenant_id`.
2. Model: public ID read back from the DB, internal ID never serialised.
3. Queries taking the tenant's internal ID; lists through the shared pager.
4. A factory (a test fails without one) and seeder updates.
5. Audit events for its changes.
6. A data-map entry: what personal data it holds, why, how long, who sees it, and its retention rule (cleanup job, prune target, or deleted with its owner). See `security/privacy`.
7. Integration tests including another tenant's access (404) - see `testing/strategy`.

## 4. Factories and seeders

- **Every table has a factory**, enforced by a test that lists the schema's tables. Each factory's output is inserted into a freshly migrated schema in tests, so a new required column breaks the build, not a teammate's afternoon.
- **Factory output passes API validation** (a test runs the API's validators over it). Fake data the API would reject hides bugs in screens and tests.
- **Reproducible randomness:** values are random per run; the seed is logged (by a failing test, by every seeder) and an environment variable (e.g. `FAKER_SEED=N`) replays it.
- **Safe defaults:** emails at `example.test`, IPs from documentation ranges, credentials revoked/unusable by default, no admins, no fake errors or metrics. A seeded database must never send real mail or grant real access.
- **Seeders:** one transaction each, idempotent where they create named demo data (skip if present), never delete or truncate, bounded counts, and **refused in production before connecting**. The server binary does not include factories or seeders.
- Details: [database/factories-and-seeding.md](database/factories-and-seeding.md).

## Pre-merge checklist

Data
- [ ] All SQL in the data layer, bound parameters only, under the request deadline.
- [ ] Read-check-write runs in one transaction under a lock taken in the global order; quotas counted under the lock.
- [ ] Times in UTC; fixed durations in hours.
- [ ] Migration edited in place (pre-data) or appended (post-data), with expand/contract for breaking changes; no auto-migrate.
- [ ] New table: every line of the new-table checklist, factory included; model, factory and seeders updated in the same change as the migration.
