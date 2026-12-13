# 01 · Foundation

Status: **draft 2026-12-13**
Needs: none. Part of: [runtime](../README.md).

## Overview

The empty branch becomes a Go project that builds, tests and releases `lewbox`. It has three roles that do nothing yet but start, report health and stop, and a real `install.sh` that installs it on a fresh server with one line. Every later phase adds behaviour behind this skeleton without changing how it's installed.

## Why

The end goal is a one-line install. If the installer, the release signing and the systemd units come last, every phase is tested through a dev shortcut, and the install line gets bolted on at the end. Building it first means each phase's Goals run through the real install.

## Features

1. A Go module with one binary, `lewbox`, and the commands `lewbox serve` (dashboard), `lewbox controller`, `lewbox node`, `lewbox install` and `lewbox version`.
2. `lewbox install` picks its mode from the flags (the table in the [README](../README.md#the-end-goal)): `--headless`, `--dashboard-only`, `--new-cluster=<name>` or `--cluster=<name>`, and a single node when none is given. It writes one systemd unit, `lewbox.service`, running that mode's roles in one process, and starts it. `/healthz` answers on the default port. `--new-cluster` and `--cluster` check their flags here and say they arrive in phase 03.
3. `install.sh` detects the OS and architecture, downloads the release binary and `SHA256SUMS` plus its signature, verifies both, and runs `lewbox install` with the flags it was given.
4. **The installer form:** with no flags at all and a terminal, `lewbox install` asks what to set up (each mode with a one-line description, **Single node** selected), then only the questions that mode needs, shows a summary of what it will change, and asks to confirm. It reads from `/dev/tty`, so it works through `curl | sh`. It ends by printing the equivalent one-line command. Flags skip their questions. `--yes`, or no terminal, skips the form.
5. Releases are built by CI for linux/amd64 and linux/arm64, with `SHA256SUMS` signed by the release key.
6. Running the install line again is safe: same version does nothing, a newer one replaces the binary and restarts the service.
7. `lewbox install --uninstall` stops and removes the unit and the binary, and keeps data unless `--purge` is given.
8. `make`, `make test` and `make check` work as they do on `main` (gofmt, vet, tests with `-race`).

## MVP

Features 1–8. Done when the one-line install on a fresh Ubuntu VM, through the form or with flags, leaves `lewbox` running with a healthy `/healthz`.

## Optional

None; this is the skeleton every later phase needs.

## Future features

- `lewbox update` with rollback: [phase 10](10-release.md).
- Install from a mirror (`--from`), as on `main`: phase 10 if wanted.

## Design

- **Layout** (per the `structure` skill): `cmd/lewbox/` for the CLI, `internal/service/` for logic, `internal/httpapi/` for HTTP, `internal/machine/` for host work (sudo runner, preflight, systemd), `internal/release/` for downloads and verification. `scripts/install.sh` is the only shell script that ships.
- **`install.sh`:** POSIX `sh`, under 150 lines, no `bash`-isms. It never pipes a download into a shell. It writes the binary to a temp directory, verifies the signature of `SHA256SUMS` with `ssh-keygen -Y verify` against the public key pinned in the script, checks the binary's hash, then runs `./lewbox install "$@"`.
- **Root:** `install.sh` runs as a normal user. `lewbox install` runs each privileged step as one printed `sudo` command, as on `main`. If it's run as root it refuses unless `LEWBOX_ALLOW_ROOT=1`.
- **Paths:** the binary at `/usr/local/bin/lewbox`, config at `/etc/lewbox/`, data at `/var/lib/lewbox/`, and the unit at `/etc/systemd/system/lewbox.service`. Lewbox runs as a `lewbox` system user, with only the extra privileges each role needs added in later phases.
- **Roles in one process:** `lewbox.service` runs `lewbox run --roles=…`. A single node gets all three roles, `--dashboard-only` the dashboard, `--headless` and `--new-cluster` the controller and node, and `--cluster` the node.
- **The form** (`internal/installer/`): the standard library only, no TUI dependency. Numbered choices with a default (Enter accepts it), hidden input for tokens, and each answer validated as it's typed (a URL must be `https://`, a cluster name a valid slug, a token must start with `lbj_`). The form and the flags fill the same `InstallOptions` struct, so they can't drift apart, and the printed command is built from that struct.

## API and data changes

- `GET /healthz`: `{"status":"ok","version":"…","roles":[…]}`, public.
- No database yet.
- Config: `/etc/lewbox/lewbox.env` (port, data directory, roles).

## Security

### The user's notes

None given.

### Risks and how they're avoided

| Risk | Control |
| --- | --- |
| A tampered binary from a mirror or a compromised download host | Signed `SHA256SUMS`, verified with a key pinned in `install.sh`. A hash mismatch stops the install |
| Someone runs a modified `install.sh` | The docs give the download, read and run path. The script is short enough to read |
| Running everything as root | `lewbox` refuses root, runs as its own user, and prints each `sudo` step |
| Secrets in install logs | The sudo runner masks values passed as secrets (the pattern from `main`'s `internal/machine`) |

## Tests

- Unit: flag parsing (including conflicting modes, such as `--headless --dashboard-only`), preflight, the systemd unit text, the sudo runner with a fake (secrets masked).
- The form, driven by scripted input: each mode's questions, defaults on Enter, re-asking after an invalid answer, flags skipping their questions, the printed command giving the same `InstallOptions`, a token never echoed or printed, and no form with `--yes` or without a terminal.
- `install.sh` against a local file server: a good release installs; a bad hash, a bad signature or a missing signature each stop the install with a clear message.
- A fresh-VM test (a disposable VM or a systemd container, like `main`'s dev cluster): the one-line install, then again (no change), then a newer version (upgrade), then `--uninstall`.

## Docs

- Root `README.md` (written now as the target; kept true as phases land).
- `AGENTS.md`: layout, commands and the machine rules.
- `docs/platform/install.md`: the install line, the three-step alternative, and what it changes on the machine.

## Decisions

| # | Question | Recommendation |
| --- | --- | --- |
| **1** | **How releases are signed** | **An SSH ed25519 key, checked with `ssh-keygen -Y verify`.** It's on almost every Linux host already, so `install.sh` needs no extra tool. (Alternatives: minisign or cosign, both extra downloads) |
| 2 | Where `install.sh` and releases are published | GitHub Releases for the binaries and the script. From phase 03 the dashboard also serves `/install.sh` |
| 3 | One systemd unit for all roles, or one per role? | One unit, with the roles as a flag. Fewer things to install and restart |
| 4 | Default port | 8080 for the HTTP API and console, changeable with `--port` |
| 5 | A TUI library for the form (for example `charmbracelet/huh`)? | No: numbered prompts with the standard library. Fewer dependencies, and it works on any terminal |

## Not included

- Any sandbox, cluster or account behaviour: phases 02 and 03.
- Packages (`.deb`, `.rpm`), Homebrew or container images: the install line is the one way in for 1.0.
- Windows or macOS hosts: Linux only.

## Goals

The phase is done when all of these pass:

- [ ] `make test` passes, and `gofmt -l .` prints nothing.
- [ ] CI publishes a release for linux/amd64 and linux/arm64 with a signed `SHA256SUMS`.
- [ ] On a fresh Ubuntu 24.04 VM, `curl -fsSL {url}/install.sh | sh -s -- --yes` finishes with no prompts, and `curl localhost:8080/healthz` answers `ok` with the release version and all three roles.
- [ ] `curl -fsSL {url}/install.sh | sh` in a terminal shows the form. Pressing Enter through it gives the same single node, and its last line is a command that repeats the install with no questions.
- [ ] Without a terminal (cloud-init), the same line installs a single node with no prompts.
- [ ] `--headless` and `--dashboard-only` each start only their roles, as `/healthz` shows. Two modes at once are refused before anything is installed.
- [ ] A token typed into the form never appears on screen, in the printed command (shown as `--cluster-token=<your token>`) or in any log.
- [ ] Running the same line again changes nothing and says so. A newer release upgrades and restarts.
- [ ] A tampered binary, a tampered `SHA256SUMS` and a missing signature each stop the install before anything is written to `/usr/local/bin`.
- [ ] Every privileged step appears in the output as one `sudo` line, and running as root without `LEWBOX_ALLOW_ROOT=1` refuses.
- [ ] `lewbox install --uninstall` leaves no unit and no binary, and keeps `/var/lib/lewbox` unless `--purge`.
