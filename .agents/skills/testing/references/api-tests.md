# API tests

Read when adding an endpoint, table, permission or event, or writing backend tests.

Backend integration tests are where a request meets the real router, middleware, database and worker. They are the tests that catch a missing permission, a half-written change, an internal ID in a response and a query that only worked on the developer's machine.

## When to use

- Adding or changing an endpoint, a permission, a role, an API-key scope or an event.
- Adding a table, a column, a factory or a seeder.
- Writing or reviewing an integration test, or setting up the harness for a new stack.
- A client and a server that each hold a copy of the same allow-list.

Read `testing/strategy` first for what is worth testing and how a test proves it can fail.

## References

| File | Read when |
| --- | --- |
| [api-tests/backend-integration.md](api-tests/backend-integration.md) | Setting up the harness, the throwaway schema per test, `server(t)` and the request helper, factories, seeders |
| [api-tests/endpoint-coverage.md](api-tests/endpoint-coverage.md) | Writing the tests for one endpoint, or the permission and API-key matrices |
| [api-tests/contract-drift.md](api-tests/contract-drift.md) | Adding a client-side copy of a server allow-list, or a test that reads the server's source |

## 1. Backend integration tests

- **MUST run against the real database engine** used in production, in a throwaway schema (or database) per test: unique name, migrated from scratch, `search_path` pinned to it, and only that schema dropped at cleanup. Fakes and in-memory substitutes skip constraints, locks, collations and query plans, and those are where the bugs are.
- **Test configuration is a committed file of throwaway values** (e.g. `.env.testing`). Tests read the DB URL from that file, **never from the process environment**, so a developer's dev or prod `DATABASE_URL` cannot be used by mistake. The harness MUST refuse any host that isn't local and any database whose name isn't `*_test` or `*_test_<port>`. A test asserts the committed file parses, points at a local test DB, and holds no value for anything named like a secret.
- **NEVER skip because a dependency is missing.** Fail, and say how to fix it: `database unreachable: start it with "make db"`. In CI a skipped suite looks green while it has stopped testing anything.
- **Prefer** building the real server and router in each test (`server(t)`) and sending real HTTP requests through a helper that sets the trusted Origin, JSON content type, CSRF token and cookie and fails on an unexpected status.
- Run backend tests with the race/concurrency detector where the language has one.

## 2. Test data: factories

- **ALWAYS build data with factories**, never hand-written `INSERT`s and never setup through API calls. The exception is the endpoint under test: test registration through registration, not through a factory.
- **Set only the fields the test asserts on** (`state`/`sequence` overrides). Leave the rest random. A test that sets every field hides which ones matter, and random data finds bugs that fixed fixtures never do.
- **Randomness MUST be reproducible:** each run takes a fresh seed, a failing test prints `fake data seed N`, and `FAKER_SEED=N` replays it exactly.
- **Every table has a factory.** A test lists the migrated tables and fails for any without one. It also inserts every factory's output into a fresh schema, so a new required column fails until the factory fills it.
- **Factory output MUST pass the API's own validation** (tested). Otherwise a test can "prove" behaviour on data no user could ever create.
- Factories default to the safe state: tokens unused but stored only as a digest (the raw one kept on the factory result for the test), keys revoked unless asked, emails at `example.test`, IPs from documentation ranges (`192.0.2.0/24`, `198.51.100.0/24`, `203.0.113.0/24`, `2001:db8::/32`).
- Production builds MUST NOT include factories or seeders. Seeders reuse factories and refuse to run in production.

## 3. Mandatory coverage per endpoint

Every endpoint MUST have integration tests for:

| # | Case | Assert |
| --- | --- | --- |
| 1 | Success | Status (`store` 201, `update` 200, `destroy` 204), body shape, type-prefixed public IDs |
| 2 | Validation | Table-driven: each bad value → 422 naming its `field`; unknown fields 400; wrong content type 415; hostile text (NUL, U+202E, U+200B); **nothing persisted** |
| 3 | 401 | No session, expired session, revoked session |
| 4 | 403 | No CSRF token; missing or foreign Origin; a role without the permission |
| 5 | 404 | A non-member on every tenant route; another tenant's record reached through your own tenant's path; unknown and already-deleted IDs. All give the same answer |
| 6 | No internal IDs | Walk the response JSON: no numeric `id` and no internal key anywhere |
| 7 | Persistence | Read back from the DB (or a fresh `show`), not just the response; `update` changed only what it should |
| 8 | Ordering and filters | Every sort across page boundaries, stable ties, combined filters, literal `%`/`_` in search, past the end, bad params 400 |
| 9 | Events | **Exactly one** event with the right name, actor, tenant, public IDs and request ID; **none** when the request was refused |
| 10 | Rate limit | 429 with `Retry-After` from a pre-filled counter; nothing created |

Case 10's own mechanics are `testing/security-tests`'; the skeletons for all ten are in [api-tests/endpoint-coverage.md](api-tests/endpoint-coverage.md).

## 4. Matrices

- **Role × route permission matrix:** one table lists every tenant route with the roles allowed. The test walks the router's **real registry** and fails when a registered route is missing from the table. Allowed roles succeed, other roles get 403, outsiders get 404. Rows that destroy their target build a fresh target per request. This is the test that stops a new route from shipping without authorization.
- **Every mutation declares a permission** (tested from the registry), and any exceptional set (e.g. routes open to unverified accounts) is asserted as an **exact** list, so adding one is a deliberate diff.
- **API keys × scope:** every key-reachable route × key kind (personal, tenant) × the owner's live role × the required scope present or absent. It fails on an unlisted route and checks that demoting the owner narrows the key at once.

Patterns: [api-tests/endpoint-coverage.md#matrices](api-tests/endpoint-coverage.md#matrices).

## 5. Contract drift

When client and server each hold a copy of an allow-list (sort keys, filter values, permission and role names, event types, route patterns), **a frontend test reads the server's source** (or its generated schema) and asserts the two are equal. It must also assert it found a minimum number of entries, so a moved file can't make it pass by finding nothing. For keys the client sends, also add the **other direction**: a server integration test sends every client key and expects 200. **Prefer** generating the client's types from the server's schema where the stack allows. Then this test only guards what generation can't.

The client-side test itself: `testing/ui-tests`. Full detail: [api-tests/contract-drift.md](api-tests/contract-drift.md).

## Pre-merge checklist

- [ ] New or changed endpoint: all 10 coverage cases, and its row in the permission matrix (and the API-key matrix if keys reach it).
- [ ] New table or required column: factory updated, the "every table has a factory" and "factories pass validation" tests green.
- [ ] Data built with factories, setting only asserted fields. Seed printed on failure.
- [ ] Client copy of a server allow-list: a contract-drift test.
