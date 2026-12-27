# Releasing Lewbox

Every release follows the generic `release` skill in `.agents/skills/release` (copied from [harrisonclewis/skills](https://github.com/harrisonclewis/skills); `/release` in Claude Code), with the facts below. Never publish by hand.

## What a release is

A release is what `lewbox update` and the VPS deploy tool (`ship deploy lewbox`) download, so a bad one reaches every server. v0.3.5 went out with a one-line description, a commit subject as its tag message, and none of the notes' sections. Don't repeat that.

## Checks

These are the checks AGENTS.md and CI require, plus the end-to-end runs a production release needs. Run them in this order.

| Command | What it proves | Record |
|---|---|---|
| `make test` | gofmt, vet, `go test -race ./...`, web typecheck, lint and tests | the web test count (`Tests  N passed`) and any new tests worth naming |
| `make e2e-web` | Playwright smoke tests against the built server | pass/fail |
| `make docker-test` | the Go checks and web tests inside the image | pass/fail |
| `make e2e` | the dashboard image builds and starts | pass/fail |
| `cd deploy/dev-cluster && LEWBOX_DEV_DNS="1.1.1.1 8.8.8.8" ./e2e.sh` | real AerolVM on Docker nodes, including `customers.sh` (~6-10 min, needs privileged containers) | `All N steps passed` and the number of checks |
| `… ./e2e.sh --runtime firecracker` | the same on Firecracker | conditional: only if `/dev/kvm` exists **and** the release touches sandboxes, archiving or the node runtime |
| `make e2b-compat` | every E2B row for Docker and Firecracker against a fresh dev cluster, regenerating `docs/platform/reference/e2b-compatibility.md` (~10 min, `/dev/kvm` for the Firecracker pass) | the release heading and any new `❌` |

`e2e.sh` cleans up after itself. If it doesn't, use `./dev.sh down`. **Never** use `docker volume prune` or other host-wide cleanup.

Run `make e2b-compat` when the AerolVM pin or the E2B SDK version changes, and commit the regenerated page with the release. `LEWBOX_VERSION=vX.Y make e2b-compat` names the table's release (the script defaults to `v0.6`). `make test` also fails when the newest table names a different AerolVM version than `internal/aerolvm/release.go`, so a pin bump cannot go out with a stale table. Every `❌` in the table is AerolVM's to fix; mention it in the release notes rather than changing Lewbox for it.

## Moving the AerolVM pin

Use `scripts/aerolvm-update.sh`; do not edit the pin by hand.

```bash
scripts/aerolvm-update.sh --check     # UPDATE AVAILABLE vA -> vB, exit 3, changes nothing
scripts/aerolvm-update.sh             # latest release
scripts/aerolvm-update.sh --version v0.7.7 --firecracker
```

It resolves the target (or takes `--version`), refuses a downgrade, and validates the tag before using it. It downloads the release's `checksums.txt`, `install.sh` and `release.json` over HTTPS, checks `install.sh` and `release.json` against their lines, and checks `release.json` names the tag; anything missing or mismatched fails before a file is edited. It then rewrites `PinnedVersion` and `PinnedChecksumsSHA256` in `internal/aerolvm/release.go`, `PinnedInstallSHA256` in `internal/machine/source.go`, the default-version line in `docs/platform/setup/requirements.md`, and the pinned version and installer SHA-256 in `docs/platform/reference/configuration.md`, failing if a pattern does not match exactly once. Other docs pages that name the old version in prose are not rewritten: `make test` (`TestDocsNameThePinnedAerolVM`) fails until they name the new pin, so fix those by hand.

On a bump the page cannot stay stale, so it then runs `deploy/dev-cluster/e2b-compat.sh` (both runtimes; needs `/dev/kvm`), which regenerates `docs/platform/reference/e2b-compatibility.md`, then `make test`, then the dev-cluster e2e on the new pin (Docker) and once more with `LEWBOX_DEV_AEROLVM_VERSION=<old pin> LEWBOX_DEV_UPGRADE_VERSION=<new pin>`, the rolling upgrade operators will take. `--quick` skips the e2e runs but not the E2B page; `--e2b` forces the page when already up to date; `--firecracker` adds a Firecracker e2e. It stops at the first failing step; later steps show `SKIP`. Logs land in `deploy/dev-cluster/.cache/aerolvm-update/<timestamp>/`.

The summary ends in `UPDATED AerolVM vA → vB · all checks PASS` or `FAIL <step> (log: …)`. On failure it keeps the bump for debugging and lists the changed files unless `--revert-on-fail` is given, which restores the backed-up files. Exit codes: 0 updated/up to date, 1 failure, 2 usage, 3 update available (`--check`). The pin change makes the next Lewbox release a minor one (see Versioning) and gets the usual upgrade note, always last (see Upgrade notes).

## CI

Workflow name: `CI` (`.github/workflows/ci.yml`). The `test`, `e2e-web` and `docker` jobs must all pass on the release commit. CI doesn't run the dev-cluster e2e (it needs privileged containers and KVM), so that comes from the local run.

## First run

`.github/workflows/first-run.yml` runs `scripts/first-run.sh` on a clean Ubuntu 24.04 runner for every published release, weekly, and on demand. It extracts the commands from the quickstart, times each step, fails if the sandbox does not print `hello` or the total is over 5 minutes, writes the step table to the run summary, and attaches `first-run.json` to the release. That asset is the measured "clean install to first sandbox" time the release notes and docs quote; it is attached by the workflow, not passed to `gh release create`. A Firecracker run happens only on a runner with `/dev/kvm`; otherwise the summary says `firecracker: not measured`.

A tag push and its release both trigger the workflow; the release event cancels the tag run. If the assets are not published within five minutes of the tag, the tag run fails after waiting for them.

## Versioning

Lewbox is pre-1.0:

- **Patch** (`v0.3.4` → `v0.3.5`): fixes and small UI or docs changes only, with no migration and no new commands or flags.
- **Minor** (`v0.3.x` → `v0.4.0`): any new feature, command, flag, endpoint or migration, an AerolVM pin change, or anything an operator must do on upgrade.
- **Release candidate** (`v0.4.0-rc.1`): when the user asks for one.

## Facts

```bash
git diff --name-only "$prev"..HEAD -- internal/db/migrations    # migrations in this release
git diff "$prev"..HEAD -- internal/aerolvm/release.go | grep PinnedVersion   # AerolVM pin change
git diff --name-only "$prev"..HEAD -- docs/ cmd/ internal/machine/ deploy/
```

User-visible behavior lives in the CLI, the API, the dashboard and node-side work. When a behavior, flag or message changes, its page under `docs/` and `docs/platform/reference/cli.md` must change in the same release.

Doc links are pinned to the tag: `https://github.com/harlew-dev/lewbox/blob/vX.Y.Z/docs/platform/….md#anchor`.

The model for the notes is the v0.3.4 release (`gh release view v0.3.4`), which the skill also carries as its example.

## Upgrade notes

In this order:

1. The migrations line, always first: `**No database migrations.**`, or name each new migration and say what it changes. The VPS deploy backs up first, migrations don't roll back, and rolling back means restoring the `pre-<tag>` backup.
2. What to update: the dashboard (`lewbox update` or `ship deploy lewbox`), the CLI on nodes, and `lewbox node configure` when node-side files changed.
3. What to do if the bug already happened, and anything transient the operator may still see (caches, the next check).
4. The AerolVM pin, always last: `AerolVM stays pinned at <pin>.` or `AerolVM moves from vA to vB: run lewbox update --aerolvm on a one-node cluster, or lewbox cluster upgrade <slug> for a cluster of several nodes, one cluster at a time.`, plus any known AerolVM upgrade bug for that range.

### Next release (v0.8.0)

Copy these into the v0.8.0 notes, then empty this section once v0.8.0 is published.

- `lewbox orchestrator` is renamed `lewbox dashboard` (`lewbox serve` still works). The old command still works as a hidden alias, with a warning, until v0.10.0.
- Startup log messages changed: `orchestrator listening` is now `dashboard listening`, and `web console ready` / `web console not built` are now `dashboard UI ready` / `dashboard UI not built`. Update any log-based alerts.
- Two documentation pages moved: `docs/platform/setup/run-the-orchestrator.md` is now `run-the-dashboard.md`, and `docs/platform/getting-started/web-console.md` is now `use-the-dashboard.md`. There are no redirects.
- The dev cluster's compose service, Dockerfile target and volume are renamed `dashboard`, `dashboard` and `dashboard-data`. Contributors' existing data stays in the old volume: run `./dev.sh down`, then up and re-seed.
- AerolVM moves from v0.7.11 to v0.7.14, a security release: upgrade every cluster soon. It fixes [GHSA-99jw-gq77-qrp8](https://github.com/aerol-ai/microvm/security/advisories/GHSA-99jw-gq77-qrp8) (a team key, such as a customer's sandbox key, that can reach a server node's port 21212 directly could create a sandbox with a node's own powers; clusters on v0.7.0 to v0.7.13) and [GHSA-x955-w24h-hjw7](https://github.com/aerol-ai/microvm/security/advisories/GHSA-x955-w24h-hjw7) (on nodes with a domain, anyone could reach the node's internal ports without logging in; v0.6.0 to v0.7.13). Run `lewbox update --aerolvm` on a one-node cluster, or `lewbox cluster upgrade <slug>` for a cluster of several nodes, one cluster at a time.

In **Tested**, the dev cluster runs in IP mode, so domain mode is covered only by the unit tests unless the user says they checked a real node.

## Build

```bash
make release VERSION=vX.Y.Z      # builds web/dist, then release/: both binaries, install.sh, release.json, checksums.txt
cat release/release.json         # {"version":"vX.Y.Z","aerolvm_version":"<PinnedVersion>"}
(cd release && sha256sum -c checksums.txt)
./release/lewbox_linux_amd64 version    # must print vX.Y.Z
ls release                       # exactly: checksums.txt install.sh lewbox_linux_amd64 lewbox_linux_arm64 release.json
```

`make release` deletes `release/`, so keep the notes file elsewhere.

## Publish

GitHub release assets, exactly these five:

```bash
release/lewbox_linux_amd64 release/lewbox_linux_arm64 release/install.sh release/release.json release/checksums.txt
```

`release/install.sh` is the repo's `install.sh` with `LEWBOX_VERSION` defaulting to this release, listed in `checksums.txt`. It lets an operator pin the installer script itself: `https://github.com/harlew-dev/lewbox/releases/download/vX.Y.Z/install.sh`.

No registry: the GitHub release is the only place Lewbox is published.

`install.sh` at the repo root is served from `main` (`https://raw.githubusercontent.com/harlew-dev/lewbox/main/install.sh`). It downloads `lewbox_linux_<arch>` and `checksums.txt` from the release, so those asset names are part of the contract: rename them and every one-liner already in the docs and the dashboard's web UI breaks.

## After publishing

```bash
d=$(mktemp -d) && gh release download vX.Y.Z -D "$d" && (cd "$d" && sha256sum -c checksums.txt && cat release.json)
XDG_CONFIG_HOME="$d/cfg" XDG_CACHE_HOME="$d/cache" ./release/lewbox_linux_amd64 update --check   # "latest":"vX.Y.Z"

# The one-liner from main installs the new tag, in a temp HOME.
i=$(mktemp -d) && mkdir -p "$i/home"
HOME="$i/home" LEWBOX_INSTALL_DIR="$i/bin" sh -c 'curl -fsSL https://raw.githubusercontent.com/harlew-dev/lewbox/main/install.sh | LEWBOX_VERSION=vX.Y.Z sh'
"$i/bin/lewbox" version   # must print vX.Y.Z
```

## Deploying

Only when the user asks: `ship deploy lewbox vX.Y.Z` from `~/dev/deploy` for the dashboard (see that repo's README), then `lewbox update` (and `lewbox node configure` or `lewbox update --aerolvm` if the upgrade notes say so) on each node.
