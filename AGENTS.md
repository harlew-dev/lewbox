# AGENTS.md

Context for coding agents working in this repo. Read it before changing anything.

## What this is

**Lewbox** is one Go binary, `lewbox`, that is both a server (the **dashboard**, `lewbox serve`, HTTP API under `/v0`) and a CLI. It installs [AerolVM](https://github.com/aerol-ai/microvm) (a sandbox platform: `sandboxd`) on Linux machines, starts and joins AerolVM clusters, registers them with the dashboard, and checks them. It is a self-hosted sandbox cloud: one operator (the instance admins) resells their clusters' compute to customer **workspaces** (code: `organization`), each exactly one AerolVM team on a plan in one region (cluster), pushed as that team's quota. Customers' apps talk to the clusters directly; Lewbox is never in the sandbox request path. **`.agents/plans/` is the current spec** (start with `.agents/plans/README.md` and `.agents/plans/DECISIONS.md`). It is local and gitignored, so a fresh clone will not have it; the former `plans/`, `MVP.md` and `REVIEW.md` are legacy and have been removed.

**Built:** accounts, sessions, sign-up and setup links, access tokens (`lbp_…`, act as their account; D38); self-serve workspaces with members and API keys; plans, one subscription (region) per workspace; sandbox keys (AerolVM runner tokens); the sync loop (sandbox mirror, usage metering, quota pushes, suspension); snapshots; 30-day health, uptime and node metrics; the customer dashboard (`/`) and admin dashboard (`/admin`); clusters, nodes, `install`, `node add`, `node configure`, `update`, `firewall enable`; DNS profiles (Cloudflare) with managed DNS records, storage profiles (S3-compatible) with a registry on each node, and archiving stopped sandboxes to the bucket, with per-cluster local copy retention and snapshot names (D34–D37); an operator-only audit trail of every change, failed sign-in and rate-limit refusal (`lewbox events`, D44); a per-caller API budget and creation limits (D45); fresh proof for credential changes (D43) and a CSRF token for browser sessions (D46); text/JSON output. **Deliberately not built** (see `.agents/plans/DECISIONS.md`): billing (D24), per-member limits (D29), webhooks, email.

## Skills

Skills from [harrisonclewis/skills](https://github.com/harrisonclewis/skills) are installed in `.agents/skills/` and `.claude/skills/`, and the version is recorded in `.ai/skills.json`. `.ai/rules/` says which skills apply to which files; the managed block at the end of this file explains how to use it. They are the source of truth: where the code still differs from them, the code is out of date. Update them with `/update-skills`, not by editing them here.

**Releases** follow the `release` skill (`/release`), with Lewbox's checks, assets, version rules and upgrade notes in [`RELEASING.md`](RELEASING.md). Never publish by hand.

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
| `internal/webui/` | Top-level HTTP handler: the API, the built dashboard web UI, and one origin for both |
| `internal/docs/` | Parses the embedded markdown into nav and pages for `/v0/docs` (customer book) and `/v0/platform` (platform book) |
| `docs/embed.go` | Embeds the two documentation books into the binary |
| `web/` | React dashboard web UI (Vite, TypeScript). `web/dist` is embedded by the Go binary; see `web/README.md` |
| `Makefile` | One entry point: build, test, run, Docker and the UI library |
| `deploy/dev-cluster/` | Docker test bed (systemd + Docker-in-Docker nodes) and `e2e.sh` |
| `deploy/docker/` | Smoke test for the dashboard image (repo-root `Dockerfile`, `compose.yaml`) |
| `scripts/region-smoke.sh` | Live check of a region through a workspace's sandbox API key: lifecycle, exec, data persistence, snapshots, lifecycle timers, volumes, and each plan limit refusing with 429. Creates real sandboxes and deletes them, except a long-lived set kept with `--persist`; `--help` for options |
| `scripts/aerolvm-update.sh` | Moves the AerolVM pin to a newer release and proves it: verified download, rewrite, E2B page, `make test`, then the dev-cluster e2e on the new pin and along the upgrade path. `--check` just asks whether a newer release exists; `--help` for flags |
| `docs/` | Documentation books: `docs/consumer/` for customers, `docs/platform/` for operators (`docs/README.md` is the GitHub index). `docs/design/` holds design notes |

## Commands

```bash
# The Makefile is the entry point. `make` builds web/dist and then bin/lewbox.
make                        # build the dashboard's web UI and the binary (default)
make build-go               # Go only, after the dashboard's web UI is built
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

- **Service first, two entry points.** Logic lives in `internal/service`. HTTP and the CLI both call the same method. CLI `--json` output must be **byte-identical** to the API body; `cmd/lewbox/parity_test.go` and `internal/backend/backend_test.go` enforce it. A new operation means: a service method, a route, a Backend method on both implementations (local and client), a CLI command, and parity tests. The docs routes (`/v0/docs…`), `GET /v0/instance`, `POST /v0/auth/signup` and the static dashboard web UI are HTTP-only exceptions: they are public content or browser sign-up, so they have no Backend method or CLI command.
- **Errors** that users may see are `*service.Error{Code, Message, Details}` built with the helpers in `errors.go` (`badRequest` 400, `invalid`/`invalidField` 422, `unauthorized`, `forbidden`, `notFound`, `conflict`, `unavailable` 503; `precondition` only for CLI machine checks). Anything else is reported as `internal`, and its text is hidden.
- **Audit:** a service method that changes state records one event with `s.record` inside `s.withTx`, in the same transaction as the change. Keep slow work (password hashing, AerolVM, S3, Cloudflare) outside the transaction: SQLite holds its one write lock for the transaction's whole life. Never store secrets in an event, and never delete one (only the retention prune does).
- **Auth:** every service method starts with `requireUser(ctx)` or `requireAdmin(ctx)`, except the public `Health`, `Instance`, `Signup`, `Login` and `Authenticate`. Local mode uses `service.LocalPrincipal()` (instance admin).
- **JSON:** snake_case; lists are `{"data": [...]}` and never `null`; times are UTC, truncated to milliseconds. IDs are UUIDv7 (`import "uuid"`, Go 1.27 std). Names (node, cluster slug, email) are looked up like IDs and must never parse as a UUID.
- **DB:** never hand-edit generated `internal/db/*.sql.go`. Add a new numbered migration; don't edit applied ones. Invariants that must hold under concurrency go **in the SQL statement** (see the last-admin guard in `queries/users.sql`).
- **Output:** results go to stdout; progress (checks, `→ sudo …` lines, installer output) goes to stderr. Text rendering is in `render.go`; JSON is the default when stdout isn't a terminal.
- **Exit codes:** 0 ok (including a declined confirmation), 1 failure, 2 usage (`usagef`), 130 interrupted. Destructive commands call `a.confirm(...)` and need `--yes` outside a terminal.
- Go 1.27: use `errors.AsType`, std `uuid`. Passwords use Argon2id (`golang.org/x/crypto/argon2`); PBKDF2 stays only to verify older hashes. Prefer the standard library; ask before adding dependencies.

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

- There are two documentation books, one page per task, with front matter (`title`, `description`, `order`, `section`) and relative links: `docs/consumer/` for customers (served at `/v0/docs`) and `docs/platform/` for operators (served at `/v0/platform`). Each book's `_nav.md` is its nav, the only source of section and page order; its `README.md` is the home page. When behavior, flags or messages change, update the matching page in the right book and `docs/platform/reference/cli.md` in the same change. `docs/README.md` is the GitHub index for both books; add new pages to their book's `_nav.md`.
- The dashboard's web UI has its own contributor guide in `web/README.md`: how it is built and served, the auth and CSP rules, and how to add a page.
- Design notes and verified findings go in `docs/design/`.

## Working agreements

- Don't commit, push or create branches unless asked.
- Keep changes scoped. Update tests with behavior, and never weaken a test to make it pass.
- If gopls reports errors that `go build`/`go vet` don't, its snapshot is stale; trust the build.

<!-- harrisonclewis/skills:start -->
## Skills and rules

Skills from [harrisonclewis/skills](https://github.com/harrisonclewis/skills) hold the detail; `.ai/rules/` says which apply to which files.

### Before planning or editing

1. Open `.ai/rules/index.md`, read every rule file whose globs cover the files in scope, and load everything those rules name. `backend/database` means: load the `backend` skill and read its `references/database.md` in full. A task that spans areas loads each area's. Creating, moving or splitting a file also reads `codebase/structure`. A reference to a skill that isn't installed doesn't apply to this project and is skipped.
2. A rule's text below its managed block is this project's own convention and wins over a managed block and a skill's default. Between two rules, the narrower glob wins. When they conflict, follow the winner and say so.
3. Name the skills and references you loaded in your final report.

### Keep the rules true

- You add a folder no rule's `paths` covers: add its glob to the closest rule, or create `.ai/rules/<area>.md`, then rebuild the index.
- You move or rename a folder: update every glob that pointed at it.
- The user states a lasting convention ("always…", "never…"): add it below the matching rule's managed block, in a few lines. If unsure it should last, propose it in your report instead.
- Never edit a managed block (between the `harrisonclewis/skills` start and end comments); `map` replaces it.
- The index is rebuilt from the `paths:` frontmatter of every `.ai/rules/*.md` and `.ai/rules/boost/*.md` file, sorted by file path, in exactly this format:

  ```markdown
  # Project Rules Index

  Before planning or editing, find the row whose globs match the file's path and read that rule file.

  | Applies to | Rule file |
  | --- | --- |
  | app/Http/**, routes/** | .ai/rules/http.md |
  ```

### Always

- SQL values are bound parameters; varying identifiers (sort columns) come from fixed maps. `backend/database`
- Never cast output to raw HTML (`v-html`, `dangerouslySetInnerHTML`, `{!! !!}`, `|safe`). `security/defaults`
- Never log request paths, query strings, headers, bodies, tokens or raw errors; a 500 says only "Something went wrong" plus the request ID. `production/observability`
- Tokens come from a CSPRNG (256 bits); bearer secrets are stored as SHA-256 digests, short codes as HMACs, and compared in constant time. `accounts/tokens`
- Every mutation route names a permission; the tenant and user come from the authenticated context, never the request. `security/authorisation`
- Missing, malformed, another tenant's and not-a-member all get the same 404; 403 is only for a member who lacks a permission. `backend/api`
- A signed-out flow answers identically whether or not the account exists. `accounts/enumeration`
- Reject unknown JSON fields and malformed input; coerce nothing. `backend/api`
- A change, its rechecks and its audit event commit in one transaction, with rules rechecked under the lock. `backend/database`, `backend/domain-events`
- Once data matters, migrations are append-only; never migrate on server start. `backend/database`
- Production refuses to start on insecure config. `production/config`
- Never silence the type checker or regenerate a lockfile to dodge a conflict. `security/defaults`
- Tests use the real database and never mock your own code; a test must be able to fail; never skip, loosen or retry a test to make it pass. `testing/strategy`
- Update the docs your change makes untrue in the same change, public docs included; when a doc and the code disagree, stop and ask. `codebase/docs`, `codebase/public-docs`
- UI: keyboard and screen-reader usable, role-named tokens instead of raw colours, and every visible word in sentence case. `design/accessibility`, `design/design-system`, `design/ux-copy`
- Never stop processes you didn't start, and never push, deploy, delete data or act outside the machine without the user's say-so. `codebase/agent-etiquette`
- Don't claim a security feature exists until it is built and tested. `security/defaults`
<!-- harrisonclewis/skills:end -->
