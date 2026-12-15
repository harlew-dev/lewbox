# Test databases

Read when setting up test databases or debugging a port clash.

One database container per machine, shared by everyone, with a separate *database* for each job inside it. The rules here exist because the alternative has already happened: two e2e runs wiped each other's data mid-run, and a `DROP SCHEMA` aimed at the dev database because a variable was edited.

## When to use

- Setting up the test databases for a new project.
- Writing or changing the e2e preflight, port lock or e2e server script.
- Wiring the e2e runner's web-server config.
- Debugging "port in use", "refusing to rebuild" or a run that wiped another run's data.

The tests themselves are `testing/api-tests`'s (the schema-per-test harness) and `testing/ui-tests`'s (waiting, mail, flow assertions).

## References

| File | Read when |
| --- | --- |
| [test-databases/test-databases-and-parallel-e2e.md](test-databases/test-databases-and-parallel-e2e.md) | The layout, the guard's code, the e2e run step by step, the port lock, the e2e server script, troubleshooting |

## 1. Test databases

| Database | Used by | Created by | Rebuilt |
| --- | --- | --- | --- |
| `app` | development | `make db` (the image's `POSTGRES_DB`) | only by you, `make migrate-fresh CONFIRM=1` |
| `app_test` | backend integration tests, **each in its own throwaway schema** | `make db`, idempotently | never; each test drops only its own schema |
| `app_test_<port>` | one e2e run on that port | the e2e server script, on first use | at every e2e server start |

- **MUST refuse any non-local host:** only `127.0.0.1`, `::1`, `localhost` and the compose service name (for running inside a container). `E2E_PORT` changes a port and a name suffix, never the host.
- **MUST refuse any database name that isn't a test database:** `*_test` or `*_test_<digits>` for the integration harness; **only** `^[a-z0-9_]+_test_[0-9]+$` for anything that drops and rebuilds (the e2e server). The guard runs in the harness, in the e2e server script, and in the `.env.testing` test. An edited file can then never aim `DROP SCHEMA` or `migrate fresh` at real data.
- **A missing or unreachable database fails the run** with the fix ("start it with `make db`"). NEVER skip: a skipped integration suite is green and tests nothing.
- Old `app_test_<port>` databases stay until that port is used again; they hold only throwaway data.

The per-test schema harness itself is `testing/api-tests`'s. Details: [test-databases/test-databases-and-parallel-e2e.md](test-databases/test-databases-and-parallel-e2e.md).

## 2. Parallel e2e runs

Agents and people start e2e while another run is going. Each run gets **its own port, its own server and its own database from one variable**, and learns within a second, before anything is built, if it can't have them.

- **A preflight runs first:** it checks the database and mail catcher answer and the needed tools exist (each with an install hint), then **reserves the port with an exclusive lock** (`flock -n` on `/tmp/<app>-e2e-<port>.lock`), held until the run ends or crashes, and checks nothing is listening.
- **`E2E_PORT=auto`** takes the first port in a range (e.g. 3101–3199) whose lock it gets and where nothing listens. Taking the lock *is* the reservation, so two runs starting together get different ports. Agents always use `auto`.
- **A clash stops at once** with a free port worked out: `Port 3100 is in use … make test-e2e E2E_PORT=3104, or E2E_PORT=auto`.
- **Why a lock and not only a port check:** the build takes minutes and the server rebuilds its database before binding the port. Two runs both pass a port check, and the second's rebuild wipes the first's database mid-run.
- **The lock path is machine-wide** (`/tmp`, not `$TMPDIR`, which differs per session) so it works across checkouts and worktrees. Make it world-writable so another user can take a released port.
- **One database per port** (`app_test_<port>`), rebuilt from scratch at every server start. **The e2e server refuses to rebuild a database whose name doesn't match `*_test_<port>` or whose host isn't local.**
- **The run prints what it took** (`E2E run: app http://localhost:3104 · database app_test_3104`). Use those values; never guess.
- **Shared on purpose:** the database container (a database per run) and the mail catcher (runs find their mail by unique recipients).
- **Not supported: two runs in one checkout.** They share build output; one build replaces the other's mid-run. Give each agent its own worktree.

Details (lock hand-off to the child, second ports, reuse mode): [test-databases/test-databases-and-parallel-e2e.md](test-databases/test-databases-and-parallel-e2e.md).

## Pre-merge checklist

- [ ] Anything that drops or rebuilds a database checks for a local host and a `*_test` / `*_test_<port>` name.
- [ ] E2E run on `E2E_PORT=auto`, using the URLs and database the run reports.
