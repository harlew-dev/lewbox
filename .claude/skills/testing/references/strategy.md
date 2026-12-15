# Testing

Read when writing or reviewing tests, fixing a flaky test or deciding what to cover.

Tests show that the product behaves, that its security boundaries hold and that data really persists. A test that cannot fail, or that fails on every harmless change, costs maintenance and protects nothing. Skip a rule here and you get a production bug that a green suite never saw.

## When to use

- Writing or reviewing any test, or setting up a test harness for a new stack.
- Adding an endpoint, permission, role, event, rate limit, table, column or page. Each comes with required tests (the skills below).
- Fixing a bug: write the failing regression test first.
- Fixing a flaky test. Flakiness is a bug in the test or the code, never something to retry away.
- Before claiming a change is done ([Before claiming done](#before-claiming-done)).

## Where each kind of test lives

| Skill | Covers |
| --- | --- |
| `testing/api-tests` | Backend integration tests on the real database, factories and seeders, the ten cases every endpoint needs, the permission and API-key matrices, contract drift |
| `testing/security-tests` | Locks and concurrency, enumeration, secret leaks, metric cardinality, rate limits |
| `testing/ui-tests` | Components, pages and hooks with an API stub table, browser runs of real user flows |
| `codebase/agent-etiquette` | Running suites on a machine other people and agents share |

## Philosophy

- **ALWAYS test behaviour, security boundaries and real persistence.** Test what a user or attacker can observe: status codes, bodies, what is stored, what is sent, what is logged.
- **NEVER write tests that mirror trivial code.** Asserting a CSS class, that a constant equals itself, that a getter returns its field, or that a mock got the arguments you passed it re-states the code. It breaks on every refactor and catches no bug.
- **A test MUST be able to fail.** Before you trust a test, make the bug it guards against happen (remove the lock, drop the permission check, return the internal ID) and watch it go red. A check that has never failed may be checking nothing.
- **A refactor adds no tests and changes no assertions.** The existing suite, the permission matrix above all, must stay green unchanged. If you had to edit an assertion, either the behaviour changed (so it was not a refactor) or the test was tied to the implementation (fix the test first, in a separate change).
- **A refactor that moves code proves no test was lost.** Record the list of test names before and after (e.g. `go test -list '.*'`, `vitest list`, `pytest --collect-only -q`): the same names (apart from paths), the same count passing, none skipped. Break each moved guard test (permission matrix, registry checks) once on purpose and watch it fail, because a guard whose file moved can silently stop finding the code it checks. Each step changes only names, locations and imports; logic edits wait for a separate change.
- **Bug fixes start with a regression test** that fails on the old code and passes on the fix.
- **Prefer** fewer, deeper tests through the real stack (HTTP → router → middleware → DB) over many shallow unit tests of glue code. Keep unit tests for pure logic: parsing, validation, pagination maths, formatting.

| Tier | What it proves | Real | Faked |
| --- | --- | --- | --- |
| Unit | Pure functions: parsers, validators, helpers (table-driven) | everything it touches | nothing |
| Backend integration | Endpoints end to end: auth, validation, persistence, events, limits | router, middleware, DB, queue/worker | SMTP, CAPTCHA, outbound HTTP |
| Frontend unit | Components and pages: states, roles, accessibility, requests sent | component tree, router, data layer | the HTTP API (stub table) |
| Contract drift | Client and server agree on allow-lists and names | both sources | nothing |
| End-to-end | User flows in a real browser against the built server | server binary, DB, mail catcher, browser | nothing except third parties you can't reach |
| Manual | It looks and feels right; failure screens work | everything | nothing |

## Fakes and golden files

Details, the boundary table and failure modes: [strategy/fakes-and-budgets.md](strategy/fakes-and-budgets.md).

- **Fake only at external boundaries:** SMTP (an in-memory mailbox driver, with the real queue and worker still running), CAPTCHA (a fake provider, plus one test against a local HTTP server pretending to be the provider), outbound HTTP (a local test server for timeouts, redirects, oversized and non-JSON bodies).
- **NEVER mock your own database, repository, service layer or framework.** A mocked store only proves the mock works.
- **Golden files** for byte-exact output: metrics exposition, email bodies (HTML and text), CSV exports, generated clients. Regenerate them only with an explicit flag (`UPDATE_GOLDEN=1`) and review the diff like code.

## Performance budgets

Details: [strategy/fakes-and-budgets.md#performance-budgets](strategy/fakes-and-budgets.md#performance-budgets).

- **Hot-path middleware gets a benchmark with a written budget** (e.g. "≤ 20 µs and ≤ 3 allocations per request"). A change that exceeds it needs a reason in review.
- **Queries that must stay fast get an `EXPLAIN` test** asserting they use their index (with sequential scans discouraged, so a small test table plans like a big one).
- **Volume tests:** seed realistic volume (e.g. 1M rows) into a dev DB, `EXPLAIN ANALYZE` the real queries, and record the timings with date and engine version in the docs against a budget (e.g. every query < 2 s). A query over budget gets an index or a rollup, not a slower page.
- Anything that grows (in-memory groups, queues, label sets) has a cap, and a test proves the cap.

## Architecture and naming checks

Naming and layout rules (routes, permissions, events, rate limits, file and page names, doc links) are **ordinary tests** that fail the suite. `codebase/convention-checks` owns them. When one fails, **rename your code, never loosen the check**. Never add an exception, skip or delete a check without the user's agreement. The usual shape: a pure function, a table of names it must accept and refuse, a run on the real code that fails if it finds suspiciously few names, and exceptions listed in the test with reasons.

## Organisation

- **Test names are descriptive sentences** about the behaviour: `TestTwoOwnersDemotingEachOtherLeaveOneOwner`, `it("keeps the typed email when the save fails")`. Never `TestHandler2` or `it("works")`. A failure should read as a bug report.
- **Prefer** putting backend integration tests beside the code they cover, and tests that span areas in the core's folder. Frontend tests sit beside their component (`thing.<ext>` → `thing.test.<ext>`).
- **One shared test-helpers module** (`apitest`, `test/`) holds the request helper, `signedIn`, `ownedTenant`, lookups by public ID, event assertions and the API stub. **Only tests may import it** (an architecture test enforces this), and it must not import the server's composition root, so any package's tests can use it. A helper used by one package's tests stays in that package.
- Tests never share state through module variables. Each test creates what it needs.

## Manual demo and failure checks

Keep a numbered manual demo script and a failure-check list in the docs, and walk them for user-visible changes. See [strategy/manual-checks.md](strategy/manual-checks.md).

## Before claiming done

- Run **every relevant suite**: unit and integration (with the DB up), the checks (lint, types, format, naming and link checks), e2e for user flows, the production build for build or composition changes, and the dependency audit for dependency or auth changes.
- **Report failures honestly:** name the failing test and the error. NEVER skip, delete, loosen or `.only` a test, add a retry, or raise a timeout to turn it green. NEVER say "tests pass" for a suite you didn't run. List what you didn't run and why.
- A failure unrelated to your change is still reported, with your evidence that it's unrelated (e.g. it fails on the base commit too).
- On a machine others share, check what's running before a heavy run (`codebase/agent-etiquette`).

## Pre-merge checklist

- [ ] Refactor: no tests added, no assertions changed, everything green. Code moves: test-name list identical before and after, each moved guard broken once on purpose.
- [ ] Every relevant suite run. Failures reported, nothing skipped or loosened.
