# AGENTS.md

Context for coding agents working in this repo. Read it before changing anything.

## What this is

**Lewbox** is one Go binary, `lewbox`, that is both a server (the **orchestrator**, `lewbox serve`, HTTP API under `/v0`) and a CLI. It installs [AerolVM](https://github.com/aerol-ai/microvm) (a sandbox platform: `sandboxd`) on Linux machines, starts and joins AerolVM clusters, registers them with the orchestrator, and checks them. It is a self-hosted sandbox cloud: one operator (the instance admins) resells their clusters' compute to customer **workspaces** (code: `organization`), each exactly one AerolVM team on a plan in one region (cluster), pushed as that team's quota. Customers' apps talk to the clusters directly; Lewbox is never in the sandbox request path. **`.agents/plans/` is the current spec** (start with `.agents/plans/README.md` and `.agents/plans/DECISIONS.md`). It is local and gitignored, so a fresh clone will not have it; the former `plans/`, `MVP.md` and `REVIEW.md` are legacy and have been removed.

**Built:** accounts, sessions, sign-up and setup links, access tokens (`lbp_…`, act as their account; D38); self-serve workspaces with members and API keys; plans, one subscription (region) per workspace; sandbox keys (AerolVM runner tokens); the sync loop (sandbox mirror, usage metering, quota pushes, suspension); snapshots; 30-day health, uptime and node metrics; the customer portal (`/`) and operator console (`/admin`); clusters, nodes, `install`, `node add`, `node configure`, `update`, `firewall enable`; DNS profiles (Cloudflare) with managed DNS records, storage profiles (S3-compatible) with a registry on each node, and archiving stopped sandboxes to the bucket, with per-cluster local copy retention and snapshot names (D34–D37); an operator-only audit trail of every change, failed sign-in and rate-limit refusal (`lewbox events`, D44); a per-caller API budget and creation limits (D45); fresh proof for credential changes (D43) and a CSRF token for browser sessions (D46); text/JSON output. **Deliberately not built** (see `.agents/plans/DECISIONS.md`): billing (D24), per-member limits (D29), webhooks, email.

## Skills

Generic "how I build apps" skills live in `.agents/skills/` (committed, unlike the plans). Load the matching one before working in its area:

| Skill | Load it when |
|---|---|
| `api` | Adding or changing an endpoint, list, table, migration, seeder or event; reviewing API or data-layer code |
| `auth` | Any sign-up, sign-in, password, session, invitation, deletion or credential flow; any endpoint taking an unproven email, ID, token or key |
| `conventions` | Before starting any change (find and read the docs); adding a check, doc or plan; renaming; before saying "done" |
| `delivery` | The user hands over notes or an idea, asks for a plan or "build this"; orchestrating agents; closing a plan, committing, PR |
| `frontend` | Adding or changing a page, route, list, form, dialog, component, chart or UI text; reviewing frontend code |
| `naming` | Before adding or renaming a route, handler, page, client method, permission, event or rate limit |
| `ops` | An endpoint that creates rows or checks a secret; logging, metrics, alerts, admin features, config and secrets, a release or first deploy, an incident |
| `release` | Cutting, tagging or publishing a Lewbox release, with the facts in [`RELEASING.md`](RELEASING.md). Every release follows it; never publish by hand |
| `security` | Before adding or changing an endpoint, an auth flow, a permission, a token or secret, a cookie, a redirect, a log line, a template or a config variable |
| `structure` | Creating a file, package, module, component, page or endpoint; adding a dependency; deciding where code goes |
| `testing` | Writing or reviewing tests; adding an endpoint, page, table, permission, event or rate limit; before saying "done" |
| `tooling` | The Makefile, env files, compose, the dev server, running tests or e2e locally, CI |

The skills are copied from [harrisonclewis/skills](https://github.com/harrisonclewis/skills); update them by copying its `skills/` folder over `.agents/skills/`, not by editing them here. **Releases** follow the `release` skill (`/release` in Claude Code, via the `.claude/skills/release` symlink), with Lewbox's checks, assets, version rules and upgrade notes in [`RELEASING.md`](RELEASING.md). Never publish by hand.

**Where Lewbox deviates (recorded; these win over the skills):**

- The error body stays `{"error":{"code","message","details"}}` — the CLI's `--json` must be byte-identical to the API body. Status codes follow the api-design table; a field-level error names the field in `details`.
- `DELETE` answers 200 with the deleted record, not 204, for the same parity reason (D42).
- The workspace is chosen by the `Lewbox-Organization` header (CLI-first), not the URL path.
- One process, one SQLite file (D2): migrations run on start, after the deploy's backup. IDs are app-generated UUIDv7, and names/slugs are looked up like IDs, so no prefixed public IDs.
- No email (D4): email verification, account lock and unlock links, invitations (D18), email blocks, the mail outbox and CAPTCHA don't apply. Sign-up approval and rate limits are the abuse defence.
- One web build with `/admin` (D13): no hidden admin door, no separate admin bundle; instance admin is an account role.
- Passwords use PBKDF2-SHA256 (stdlib), not Argon2id.
- Plans live in `.agents/plans/` as phase briefs plus `DECISIONS.md`/`STATUS.md`; new plans follow the delivery skill's plan template.

## Layout

| Path | What |
|---|---|
| `cmd/lewbox/` | cobra CLI. `main.go` (root, app, backend choice, confirmations, exit codes), `authcmds.go`, `serve.go`, `install.go`, `nodeadd.go`, `update.go`, `machine.go` (host deps + helpers), `render.go` (text output) |
| `internal/service/` | **All business logic.** Methods `(ctx, req) (resp, error)`. Users/sessions/sign-up, workspaces (`organizations.go`), plans, subscriptions, sandbox keys, `sync.go` (mirror, metering, quotas), sandboxes, usage, snapshots, monitoring, clusters, nodes |
| `internal/httpapi/` | Exposes service over HTTP. `ErrorFrom` maps error codes to statuses; `Encode` writes one JSON line |
| `internal/backend/` | `Backend` interface: `Local` (service in-process, local principal) and remote (`internal/client`) |
| `internal/client/` | HTTP client implementing Backend; turns API error bodies back into `*service.Error` |
| `internal/cliconfig/` | Contexts and credentials (`~/.config/lewbox/`), backend selection precedence |
| `internal/db/` | SQLite (modernc), goose migrations in `migrations/`, sqlc queries in `queries/` → generated `*.sql.go` |
| `internal/aerolvm/` | AerolVM admin API client. `aerolvmtest/` is an in-memory fake cluster for tests. `testdata/` holds **real** v0.7.0 responses (see its README) |
| `internal/machine/` | Node-side work: `Runner` (sudo exec + secret masking), installer source/verification, checks, Lewbox settings, node state, releases. `machinetest/` is a fake runner |
| `internal/secrets/` | AES-256-GCM keyring for cluster admin tokens and profile secrets |
| `internal/dns/` | Cloudflare API client (`cloudflare/`) and an in-memory fake (`cloudflaretest/`), for DNS profiles and records |
| `internal/objstore/` | Standard-library S3 client (SigV4), for storage profiles and deleting archives; `objstoretest/` is a fake |
| `internal/webui/` | Top-level HTTP handler: the API, the built console, and one origin for both |
| `internal/docs/` | Parses the embedded markdown into nav and pages for `/v0/docs` (customer book) and `/v0/platform` (platform book) |
| `docs/embed.go` | Embeds the two documentation books into the binary |
| `web/` | React web console (Vite, TypeScript). `web/dist` is embedded by the Go binary; see `web/README.md` |
| `Makefile` | One entry point: build, test, run, Docker and the UI library |
| `deploy/dev-cluster/` | Docker test bed (systemd + Docker-in-Docker nodes) and `e2e.sh` |
| `deploy/docker/` | Smoke test for the orchestrator image (repo-root `Dockerfile`, `compose.yaml`) |
| `scripts/region-smoke.sh` | Live check of a region through a workspace's sandbox API key: lifecycle, exec, data persistence, snapshots, lifecycle timers, volumes, and each plan limit refusing with 429. Creates real sandboxes and deletes them, except a long-lived set kept with `--persist`; `--help` for options |
| `scripts/aerolvm-update.sh` | Moves the AerolVM pin to a newer release and proves it: verified download, rewrite, E2B page, `make test`, then the dev-cluster e2e on the new pin and along the upgrade path. `--check` just asks whether a newer release exists; `--help` for flags |
| `docs/` | Documentation books: `docs/consumer/` for customers, `docs/platform/` for operators (`docs/README.md` is the GitHub index). `docs/design/` holds design notes |

## Commands

```bash
# The Makefile is the entry point. `make` builds web/dist and then bin/lewbox.
make                        # build the console and the binary (default)
make build-go               # Go only, after the console is built
make test                   # gofmt, go vet, go test -race, web typecheck + tests
make check                  # static checks only: gofmt -l, go vet, web typecheck
make fmt                    # gofmt -w .
make docker                 # the runtime image, lewbox:local, via Compose
make docker-test            # the Go checks and web tests inside the image
make e2e                    # build and smoke-test the container
make e2e-web                # build bin/lewbox and run the Playwright smoke tests (needs `npx playwright install chromium` once)

# Move the AerolVM pin and prove it with the suite (see RELEASING.md)
scripts/aerolvm-update.sh --check    # is a newer release published? (exit 3 = yes)
scripts/aerolvm-update.sh            # bump to latest; --help for flags

# The same checks raw. `make test` runs all four plus the web checks.
gofmt -l .                  # must print nothing
go vet ./...
go test ./...               # unit + CLI/HTTP parity tests, ~20s, no network or Docker
go build ./...
go generate ./internal/db   # after editing migrations/ or queries/ (runs sqlc via go run)

# End to end against real AerolVM in Docker (~6 min, needs Docker and privileged containers)
cd deploy/dev-cluster && LEWBOX_DEV_DNS="1.1.1.1 8.8.8.8" ./e2e.sh
# The same on Firecracker nodes (needs /dev/kvm on the host)
cd deploy/dev-cluster && LEWBOX_DEV_DNS="1.1.1.1 8.8.8.8" ./e2e.sh --runtime firecracker
```

The four Go checks (or `make test`, which runs the tests under `-race` and adds the web checks; CI in `.github/workflows/ci.yml` runs `make test`, `make e2e-web` and `make docker-test`) must pass before you call a change done. Run `e2e.sh` for anything touching `internal/machine`, `cmd/lewbox/{install,nodeadd,update,machine}.go`, cluster checks or node sync. The unit tests use fakes and **have missed real bugs**: a wrong `sudo` argv, and running an unverified file.

## Rules of the code

- **Service first, two entry points.** Logic lives in `internal/service`. HTTP and the CLI both call the same method. CLI `--json` output must be **byte-identical** to the API body; `cmd/lewbox/parity_test.go` and `internal/backend/backend_test.go` enforce it. A new operation means: a service method, a route, a Backend method on both implementations (local and client), a CLI command, and parity tests. The docs routes (`/v0/docs…`), `GET /v0/instance`, `POST /v0/auth/signup` and the static web console are HTTP-only exceptions: they are public content or browser sign-up, so they have no Backend method or CLI command.
- **Errors** that users may see are `*service.Error{Code, Message, Details}` built with the helpers in `errors.go` (`badRequest` 400, `invalid`/`invalidField` 422, `unauthorized`, `forbidden`, `notFound`, `conflict`, `unavailable` 503; `precondition` only for CLI machine checks). Anything else is reported as `internal`, and its text is hidden.
- **Audit:** a service method that changes state records one event with `s.record` inside `s.withTx`, in the same transaction as the change. Keep slow work (password hashing, AerolVM, S3, Cloudflare) outside the transaction: SQLite holds its one write lock for the transaction's whole life. Never store secrets in an event, and never delete one (only the retention prune does).
- **Auth:** every service method starts with `requireUser(ctx)` or `requireAdmin(ctx)`, except the public `Health`, `Instance`, `Signup`, `Login` and `Authenticate`. Local mode uses `service.LocalPrincipal()` (instance admin).
- **JSON:** snake_case; lists are `{"data": [...]}` and never `null`; times are UTC, truncated to milliseconds. IDs are UUIDv7 (`import "uuid"`, Go 1.27 std). Names (node, cluster slug, email) are looked up like IDs and must never parse as a UUID.
- **DB:** never hand-edit generated `internal/db/*.sql.go`. Add a new numbered migration; don't edit applied ones. Invariants that must hold under concurrency go **in the SQL statement** (see the last-admin guard in `queries/users.sql`).
- **Output:** results go to stdout; progress (checks, `→ sudo …` lines, installer output) goes to stderr. Text rendering is in `render.go`; JSON is the default when stdout isn't a terminal.
- **Exit codes:** 0 ok (including a declined confirmation), 1 failure, 2 usage (`usagef`), 130 interrupted. Destructive commands call `a.confirm(...)` and need `--yes` outside a terminal.
- Go 1.27: use `errors.AsType`, std `uuid`, `crypto/pbkdf2`. Prefer the standard library; ask before adding dependencies.

## Rules for code that touches a machine

These came from running against real AerolVM. Don't regress them.

- The CLI **refuses to run as root** (`LEWBOX_ALLOW_ROOT=1` overrides). Each privileged step is **one `sudo` command**, printed (masked) before it runs; `sudo -n` when stdin isn't a terminal.
- **Never pipe a download into a shell.** Verify `install.sh` (pinned SHA-256 for the `PinnedVersion` release in `internal/machine/source.go`; otherwise the release's `checksums.txt`), write the verified bytes to the cache, and run **that copy**. A mirror (`--from`) is still held to the pinned hash.
- **Mask secrets everywhere.** The installer prints `PAT token: …`; `machine.MaskLine` rewrites it. Join tokens and DNS tokens go in `Cmd.Secrets`. The PAT is only read (`machine.LocalPAT`, via `Output`) and never printed or stored.
- **Lewbox's AerolVM settings go in Lewbox's own files**: `/etc/sandboxd/lewbox.env` and the drop-in `/etc/systemd/system/sandboxd.service.d/lewbox.conf`. Never edit the installer's `sandboxd.env`. Identity must be on **every** node, or that node answers 401.
- **Version strings are untrusted** (one comes from a cluster's `/health`). Validate them with the release-tag regex before using them in a path, URL or shell line.
- **Fail closed:** if you can't confirm something that guards a dangerous step (for example the cluster size before `update --aerolvm`), refuse.

## AerolVM facts (verified on v0.7.0; see `docs/design/aerolvm-integration.md`)

- Install with `--no-start`, then `install.sh … init` (new cluster) or `install.sh … join <url> --token --ca-cert-hash --node-id --role` on the same machine. Local mode (`--local`) can't join.
- Re-running the installer is safe, but **always pass `--version`**: without it, a re-run upgrades to the newest release.
- Right after a start, `/health` answers before Raft has a leader. Token writes then return **503** for 1–3 s: retry them. A 503 saying `cluster: not enabled on this node` means single-node mode: **don't** retry it.
- The PAT (`SB_PAT_TOKEN` in root-only `sandboxd.env`) only works over `127.0.0.1` with `--pat-scope host`. Lewbox uses it once to mint `lewbox-<slug>` (`--role admin --team '*' --expires-in 36500d`).
- A `mixed` node needs a `server` join token. `POST /v1/cluster/nodes/{id}/drain` returns 204 even for unknown nodes, so check membership first. Remove a member with `DELETE /v1/cluster/nodes/{id}[?force=true]`.
- New tokens take a few seconds to work on other nodes.

## Testing notes

- `aerolvmtest.New(t)` fakes a cluster: `SetMembers`, `SetClusterMode(false)`, `FailNext(path, status, body, n)`, `Stop()`. Give fake members distinct `APIURL`s. Only the node behind the cluster's admin URL may share it (removal refuses that node).
- CLI machine tests use a harness with a fake runner (`cmd/lewbox/machine_test.go`). Set `h.pat` to the fake's `AdminToken` when a test reaches the local AerolVM. `writeMirror` pins the fake installer's hash through `installerPin`.
- Tests must never write to the real `~/.cache` or `~/.config`: set `XDG_*` to temp dirs, or `Source.CacheDir`.
- Dev cluster: on this host's network, `archive.ubuntu.com` fails to resolve without `LEWBOX_DEV_DNS`. Clean up with `./dev.sh down` or `docker rm -v <your container>`. **Never** run `docker volume prune` or other host-wide Docker cleanup.

## Docs

- There are two documentation books, one page per task, with front matter (`title`, `description`) and relative links: `docs/consumer/` for customers (served at `/v0/docs`) and `docs/platform/` for operators (served at `/v0/platform`). Each book's `README.md` is its nav. When behavior, flags or messages change, update the matching page in the right book and `docs/platform/reference/cli.md` in the same change. `docs/README.md` is the GitHub index for both books; add new pages to their book's README.
- The web console has its own contributor guide in `web/README.md`: how it is built and served, the auth and CSP rules, and how to add a page.
- Design notes and verified findings go in `docs/design/`.

## Working agreements

- Don't commit, push or create branches unless asked.
- Keep changes scoped. Update tests with behavior, and never weaken a test to make it pass.
- If gopls reports errors that `go build`/`go vet` don't, its snapshot is stale; trust the build.
