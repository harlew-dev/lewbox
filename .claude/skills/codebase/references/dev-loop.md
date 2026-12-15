# Dev loop

Read when adding a target or script, or running the dev server or checks.

A new developer (or agent) should get from a clean checkout to a running app with a handful of documented commands, and the commands that pass on their laptop are the commands CI runs. Every rule in this group exists because its absence caused a real failure: tests that ran against the dev database, two e2e runs wiping each other's data, a stale build served by the dev server, a mailbox full of working reset links reachable from the café Wi-Fi, a CI that went green while skipping the database tests.

Examples use a Makefile, Docker Compose, Postgres, a Go API and an npm frontend with Playwright, because that is what the previous project used. They illustrate a **stack-neutral command surface**: read `make test` as "the project's `test` command", whether that is `make`, `just`, Task, `npm run`, `composer`, `mix` or a `bin/` script.

## When to use

- Setting up tooling for a new project, or adding, renaming or changing a command, script or target.
- Touching `compose.yaml` or the dev Dockerfile stages.
- Running or debugging the dev server, the checks, or the test suites locally ("port in use", "database refused", "works locally, fails in CI").
- Adding a command that deletes or rewrites data (migrate, seed, prune, admin).

Related: `testing/strategy` (what tests to write), `production/env-files` (`.env.example`, `.env.testing`, ignore files), `testing/test-databases` (test databases, parallel e2e), `codebase/ci` (the pipeline), `codebase/agent-etiquette` (shared machines), `codebase/convention-checks` (the checks themselves), `production/deployment` (the production image and deploy), `production/config` (production config refusals), `security/admin-console` (the admin CLI's production side), `codebase/structure` (where `scripts/` and `cmd/` live).

## References

| File | Read when |
| --- | --- |
| [dev-loop/command-surface.md](dev-loop/command-surface.md) | Adding or changing a target or script; writing the dev runner; choosing a task runner for a non-Make stack |
| [dev-loop/operator-commands.md](dev-loop/operator-commands.md) | Writing or changing migrate, seed, prune, admin or any command that changes data |

## 1. One command surface

- **ALWAYS expose every routine action as a named target** in one task runner at the repo root, and use the **same targets on a laptop, in docs, in AGENTS.md and in CI**. A step that only exists as a paragraph in a README, or only in the CI YAML, drifts until it is wrong.
- **The canonical set** (rename to taste, but keep the set):

  | Group | Targets |
  | --- | --- |
  | Setup | `help` (the default), `install`, `app-key` |
  | Services | `db` (start local services, create the test database) |
  | Schema and data | `migrate`, `migrate-status`, `migrate-rollback`, `migrate-fresh`, `migration name=…`, `seed`, `prune`, `admin cmd=…` |
  | Run | `dev` (everything, one terminal), `backend/api`/`web` (one process each), `build`, `serve` (the built artefact, production-like) |
  | Verify | `test` (unit + integration), `check` (static gate), `e2e`/`test-e2e`, `serve-test` (the e2e server, for checking by hand) |
  | Containers | `docker-dev` (whole stack in containers), `docker-app` (rebuild only the app), `docker-down` |

- **Targets are thin.** One line calling a script (`scripts/<name>.sh`) or the app's own CLI. Logic lives in scripts that can be run, read and tested without the task runner.
- **Parameters are `key=value`** (`make seed only=demo count=100`, `make migration name=add_tasks`, `make admin cmd=grant email=… CONFIRM=1`). A missing required parameter prints the usage line and exits non-zero. NEVER silently fall back to a guess.
- **`help` is the default target** and lists every target, so a bare `make` teaches the surface.
- **Fix-it messages, not stack traces:** every precondition failure says the command that fixes it: `No .env. Create it with: cp .env.example .env`, `Dependencies are missing. Run: make install`, `The test database isn't running at 127.0.0.1:5432: start it with make db`.
- **Guard scripts ship with a self-test** run by `check` (a script that scans the build for leaks gets a test that plants each forbidden marker and expects failure). A guard that has never failed may guard nothing.
- **Common mistake:** a task runner that loads `.env` for every target (Make's `include .env` + `export`) also overrides what you type in front of it. `DATABASE_URL=…other… make migrate` still migrates the `.env` database. To act on another database, run the script or binary directly. Document this beside the target.

Details, a Makefile skeleton and equivalents for other runners: [dev-loop/command-surface.md](dev-loop/command-surface.md).

## 2. `make dev`: everything in one terminal

- **One command starts every dev process** (API, frontend dev server, any secondary build) in one terminal, with **each line prefixed** by its process (`[build]`, `[api]`, `[web]`).
- **MUST check preconditions first:** `.env` exists, dependencies are installed, and **every port it will use is free**, before starting anything. A taken port refuses the whole start and names what probably holds it ("stop make api, make web or make serve first"). Never start half the stack.
- **MUST build what the dev processes depend on first** (e.g. a frontend build the backend embeds), so nothing serves a stale build. **A failed build starts nothing**; the error stays on screen under `[build]`.
- **One dies, all stop:** if any process exits (the API crashed because the database is down), stop the rest and say so. Ctrl-C stops everything, including the output prefixers. A dev stack with a dead API and a live frontend wastes an hour on "why does every request fail".
- **Dev servers MUST use a fixed port and fail if it's taken** (`strictPort` in Vite; equivalent flags elsewhere). A server that silently moves to the next port breaks the proxy, the configured origin and anyone's bookmarks, and may now be talking to someone else's backend.
- **One canonical dev origin** (`http://localhost:3000`) that matches the configured app origin. Opening `127.0.0.1:3000` instead fails the server's exact-Origin check on mutations.
- Also provide per-process targets (`make api`, `make web`) for people who want separate terminals or to restart only the API.
- Say in the docs what reloads (frontend on save) and what needs a restart (backend code, `.env` changes).
- **`make serve`** runs the built artefact as production does, on the same port. Use it to check what the dev server can't show: CSP and security headers, server-side page gating, 404s for unknown URLs, the embedded build.

## 3. Local services with Docker Compose

- **Every service port binds to `127.0.0.1`** (`"127.0.0.1:5432:5432"`), never the bare `"5432:5432"`, which listens on every interface. The database has a committed password and the mail catcher's inbox holds working password-reset links.
- **Every service has a healthcheck**, `make db` runs `docker compose up -d --wait`, and app containers `depends_on: { condition: service_healthy }`. "Started" is not "ready": a test run that races Postgres startup fails at random.
- **Set an explicit project `name:`** in `compose.yaml`. Without it the project name comes from the folder name, so renaming or re-cloning the folder silently creates a new, empty volume and "loses" the dev data.
- **Pin image tags** (`postgres:17`, `axllent/mailpit:v1.31.0`), never `latest`: CI and every laptop run the same version.
- **One shared database container per machine, reused by everything:** dev, integration tests and every e2e run use separate *databases* inside it, never separate containers or a second Postgres install. Check `docker compose ps` before starting anything.
- **Create the test database idempotently in `make db`** (`SELECT 1 FROM pg_database WHERE datname='app_test'` or create it). NEVER rely on `docker-entrypoint-initdb.d` alone: it runs only on a brand-new volume, so existing developers never get the new database.
- **A local mail catcher** (e.g. Mailpit) receives all dev and test email over real SMTP. Nothing local ever sends to a real inbox.
- **No migrate-on-start, even locally.** Migrations run through `make migrate` (or `docker-migrate`). A server that migrates on boot hides migration failures in startup logs and, copied to production, runs schema changes from every replica at once.
- **Containerised dev is optional, not the default loop:** `docker-dev` (start services, build the image, migrate, seed, start the app) and `docker-app` (rebuild and restart only the app). Note in the docs that a running app container holds the app port and serves its last build, not your working tree.

The production image, its runtime user and deployment are `production/deployment`'s.

## 4. The static gate: `make check`

- **`check` runs every static check and fails on any finding:** formatter in check mode (lists and fails, never rewrites), linter with **zero warnings allowed**, type check, the docs link and anchor check, convention checks that aren't ordinary tests, and the self-tests of guard scripts.
- **A check that rewrites files in `check` is wrong:** CI would pass on unformatted code and a laptop run would leave surprise diffs. Formatting is a separate, explicit command.
- Writing the checks themselves is `codebase/convention-checks`'s; this skill makes sure `check` runs them and CI fails on them.

## 5. Operator and destructive commands

- **Every command that changes or deletes data previews unless confirmed** (`-confirm` flag, `CONFIRM=1` through the task runner). A bare run only reports what it would do, with counts.
- **Commands that make no sense in production refuse there** (`migrate fresh`, `seed`), checked from config before connecting. Commands meant for production (`prune`, `admin`) are allowed but still preview by default.
- **Strict input:** typed flags with ranges, a usage text, non-zero exit on any error (unknown target, bad value, database error), a per-command timeout, Ctrl-C handled.
- **Allowed without asking:** rebuilding *your local* dev database while migrations are squashed in development, and e2e's own throwaway databases. Everything else destructive needs the user's explicit authorisation (`codebase/agent-etiquette`).

Details: [dev-loop/operator-commands.md](dev-loop/operator-commands.md). The production side (audit events, reasons, roles) is `security/admin-console`'s.

## 6. Dev-server exposure

- **A dev server listening on `0.0.0.0` (every interface) exposes the app to the whole network:** unminified source with source maps, admin pages' code, the dev proxy to your API, and seeded demo accounts with known passwords. On shared Wi-Fi, that is everyone in the room.
- **Default every dev listener to `127.0.0.1`** (API, frontend dev server, secondary dev servers, compose ports). When LAN access is genuinely needed (testing on a phone), make it an explicit opt-in (`DEV_HOST=0.0.0.0 make dev`) that prints a warning, or document the exposure next to the setting.
- **Common mistake:** setting `host: true`/`0.0.0.0` "because it didn't work in a container" and committing it. Bind to all interfaces only inside the container and publish the port on `127.0.0.1` on the host.
- The mail catcher and database are never exposed, for the same reason (§3).

## Pre-merge checklist

- [ ] Every new routine action is a target; docs, AGENTS.md and CI call the target, not raw commands.
- [ ] New targets are thin, take `key=value` params, print usage on a missing required param, and appear in `help`.
- [ ] New dev process: added to `make dev` with a prefix, a port check before start, strict port, `127.0.0.1` by default.
- [ ] New service: pinned image, port on `127.0.0.1`, healthcheck, mirrored as a CI service container.
- [ ] New destructive command: previews without confirmation, refuses production where meaningless, strict flags, non-zero exits.
