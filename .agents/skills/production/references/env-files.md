# Env files

Read when adding a config variable or touching env files.

A developer's `.env` holds their database URL, mail settings and proxy headers. If a test target can see it, the suite runs against whatever that file points at — and if `.env` ever points at a shared database, every integration test writes there. So the example file is committed, the test settings are committed, and the environment a test runs in is emptied and rebuilt from scratch.

## When to use

- Adding a config variable.
- Writing or changing `.env.example` or `.env.testing`, the test-env wrapper, or `app-key`.
- Touching `.gitignore` or `.dockerignore`.

Production config validation, what the server refuses at startup, and key rotation are `production/config`'s. The guard that refuses a non-test database is `testing/test-databases`'.

## References

| File | Read when |
| --- | --- |
| [env-files/env-files.md](env-files/env-files.md) | Writing `.env.example` or `.env.testing`, implementing `app-key`, writing `scripts/test-env.sh`, the ignore-file patterns |

## 1. Env files

- **`.env.example` is committed and documents every variable**, in grouped, commented blocks: what it does, its default, what production refuses, and a link to the doc section. Developers start with `cp .env.example .env`.
- **Its secret values are obviously local-only, and production refuses those exact values** (`production/config`). A copied example key in production is the same as no key.
- **`.env` is never committed.** `.gitignore`: `.env` and `.env.*`, then `!.env.example` and `!.env.testing`. `.dockerignore` excludes `.env*` and local scratch (`**/tmp`, which may hold a dev mailbox file with live reset links).
- **`make app-key` writes a fresh key into a `.env` that has none, and NEVER replaces an existing one.** Replacing the master key makes everything sealed with it unreadable: every account with two-factor authentication is locked out of the dev database.
- **`.env.testing` is committed** and holds **only local, throwaway values**: the local test database URL, the e2e base port, `RATE_LIMITS=off`, the mail catcher's address. **No per-run secrets**: the test runner generates the app key and similar per run.
- **A test asserts that nothing named like a secret has a value** in `.env.testing`: any key containing `PASSWORD`, `SECRET` or `TOKEN`, or ending in `KEY`, must be empty. The same test checks the file parses and its database URL passes the local-test-database guard (`testing/test-databases`). This stops "just for now" real credentials landing in git.
- **Plain `KEY=value` lines only** in `.env.testing`: no quotes, no spaces around `=`, no `export`, no `$` expansion, no repeated keys. Bash, Make, your backend and Node then all read the same values. A parser test refuses anything else.

Details and templates: [env-files/env-files.md](env-files/env-files.md).

## 2. Tests never see `.env`

- **Every test target runs in an emptied environment**, populated from `.env.testing` plus a short **allow-list** from the caller: what finds the tools (`PATH`, `HOME`, `USER`, `TMPDIR`, `TERM`, the toolchain's own variables such as `GO*`/`CC`), `CI`, the browser path, `FAKER_SEED`, the test runner's own settings (`PLAYWRIGHT_*`), and the run's own non-empty `E2E_*` values. Implementation: `env -i` in a small wrapper script (`scripts/test-env.sh <command>`).
- **Why:** a task runner that exports `.env` hands the developer's database URL, mail settings and proxy headers to every test. If `.env` ever points at a shared or staging database, the tests run against it. An allow-list fails closed; a deny-list misses the next variable someone adds.
- **Direct runs are covered too:** the backend test harness reads the database URL from `.env.testing` itself (never from the process environment), and the e2e config loads `.env.testing` over whatever is set. A bare `npx playwright test` or an IDE "run test" button is as safe as `make test`.
- **Only the e2e port may come from the caller.** Everything else is forced, so tests behave the same on every machine and in CI.
- NEVER add a `TEST_DATABASE_URL`, an `APP_ENV=testing` mode or a `.env.testing.local`. Tests use the same variable names the server uses, the server under test behaves like development, and personal overrides belong in `.env`.

## Pre-merge checklist

- [ ] New config variable: documented in `.env.example` (purpose, default, production behaviour, doc link); added to `.env.testing` only if tests need a non-default, and never with a secret value.
- [ ] `.gitignore`/`.dockerignore` still exclude `.env*` (except the example and testing files) and local scratch.
- [ ] Test targets run through the emptied-environment wrapper; the allow-list was not widened without a reason.
