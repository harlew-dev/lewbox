# 02 · Docker sandboxes on one machine

Status: **draft 2026-12-13**
Needs: [01](01-foundation.md). Part of: [runtime](../README.md).

## Overview

A single machine runs sandboxes in Docker, and the official E2B SDKs drive them. The controller and node roles run in one process, as a **cluster of one**: this is the **`--headless`** install. A key made with the CLI is enough to use it; accounts and the dashboard arrive in phase 03.

## Why

This is the core of the product: a sandbox the E2B SDK can create, run commands in, read and write files in, and kill. Docker comes first because it runs on any Linux host (including the dev machine and CI) and exercises the whole API before Firecracker's host setup.

## Features

1. The node runs sandboxes through a `Runtime` interface. The Docker implementation uses the Docker Engine API.
2. An in-sandbox agent (a static binary mounted into each sandbox, so images don't need it) serves exec, PTY, files, process signals and metrics over E2B's `envd` protocol.
3. The controller serves the E2B-compatible REST API: create, list, get, kill, set timeout, metadata.
4. Each sandbox has a CPU, memory and disk size, enforced by Docker.
5. Sandbox timeouts: a sandbox is killed when its timeout passes, unless it's extended.
6. `lewbox key create` (CLI, local only) makes an API key. Only its hash is stored.
7. `lewbox install --headless` checks for Docker and offers to install the distribution's Docker package (`--yes` to accept without asking). `--runtime=docker` is the only runtime until phase 05.
8. Endpoints on one machine, as in the [README](../README.md#endpoints): `api.<domain>` and `<port>-<sandbox id>.<domain>` through the node's proxy, over HTTPS. With no domain set, the domain is `<cluster>.lewbox.internal`, answered by the node's built-in DNS, with a certificate from the cluster's own CA. The installer points this machine's systemd-resolved at it, so the SDK works here with no setup.
9. `lewbox ca export` prints the cluster CA, for other machines to trust.
10. **Port settings** (the [Ports](../README.md#ports-public-private-and-token-links) section): `public`, `private`, `token` and `closed` per port, with E2B's `allowPublicTraffic` and traffic token, share links exchanged for a `__Host-` cookie, revoking every token at once, and `maskRequestHost`.

## MVP

Features 1–10. Done when the E2B SDK suite passes against a one-line install.

## Optional

None; private ports were optional and are now Feature 10.

## Future features

- Template builds from a Dockerfile on the cluster: after 1.0. Sandboxes start from any OCI image reference until then.
- Pause and resume: [phase 06](06-snapshots.md). Firecracker: [phase 05](05-firecracker.md).

## Design

- **The `Runtime` interface** (`internal/runtime/`): `Create`, `Kill`, `Stats` now; `Pause`, `Resume`, `Snapshot` and `Restore` are added in phases 05 and 06. A fake implementation backs the unit tests; the Docker implementation backs the conformance suite.
- **Docker sandboxes:**
  - no privileged mode, no host mounts except the agent binary (read-only);
  - the default seccomp profile, user namespaces on, `no-new-privileges`;
  - CPU and memory through cgroups;
  - disk size through overlay2 on XFS with project quotas. Preflight refuses a Docker data root that can't enforce it, and says how to fix it.
- **Networking:** each sandbox on a Lewbox bridge. Default egress allows the internet and drops private, link-local and metadata ranges and the host's own addresses.
- **In-sandbox agent:** in this repo, `cmd/lewbox-agent`, built static. Its memory budget is **15 MB resident when idle**; the conformance suite measures it.
- **Controller database:** SQLite at `/var/lib/lewbox/controller.db`, with migrations run on start: `sandboxes`, `keys`.
- **One process:** the controller calls the node in-process here. Phase 04 puts a network boundary between them without changing the service methods.

## API and data changes

- The E2B REST surface (`POST /sandboxes`, `GET /sandboxes`, `GET /sandboxes/{id}`, `DELETE /sandboxes/{id}`, `POST /sandboxes/{id}/timeout`), at the versions the current SDKs use. Exact routes come from the SDKs' OpenAPI spec.
- `envd` endpoints on the agent, reached through the node proxy.
- Tables: `sandboxes` (id, template, cpu, memory_mib, disk_mib, env (sealed), metadata, timeout_at, state, allow_public_traffic, mask_request_host, created_at), `sandbox_ports` (sandbox, port, visibility), `port_tokens` (id, sandbox, port, hash, expires_at, revoked_at), `keys` (id, name, hash, created_at, revoked_at).
- Lewbox port API, beside the E2B surface: `GET` and `PUT /sandboxes/{id}/ports/{port}` (visibility), `POST /sandboxes/{id}/ports/{port}/links` (a share link with an expiry), `POST /sandboxes/{id}/ports/revoke`.
- CLI: `lewbox key create|list|revoke`, `lewbox sandbox list|kill`, `lewbox port set <sandbox> <port> public|private|token|closed`, `lewbox port link <sandbox> <port> --expires 1h`, `lewbox port revoke <sandbox>`.

## Security

### The user's notes

None given.

### Risks and how they're avoided

| Risk | Control |
| --- | --- |
| A sandbox escaping to the host | No privileged mode or host mounts, user namespaces, seccomp, `no-new-privileges`. Firecracker (phase 05) is the answer for untrusted code; the docs say so |
| A sandbox reaching the host, the cloud metadata service or the LAN | Egress rules drop private, link-local and metadata ranges and the host's addresses. A test tries each |
| One sandbox filling the disk or memory | Disk quotas (preflight refuses hosts that can't enforce them) and memory limits |
| A stolen key | Only hashes are stored. Keys can be revoked, and are checked on every request |
| Path tricks in the file API | The agent resolves paths inside the sandbox only. The host never reads guest paths |
| Environment secrets at rest | Sealed with the controller's keyring (AES-256-GCM, as `main`'s `internal/secrets`) |

## Tests

- Runtime conformance suite (fake and Docker): create, exec with exit codes and separate stdout and stderr, PTY, file round trip with checksum, ownership and mode, kill, timeout.
- E2B SDK compatibility: the official Python and TypeScript SDKs' core tests, in CI against a one-machine install.
- Isolation: from inside a sandbox, the host, metadata IP, private ranges and another sandbox are unreachable; writing past the disk size fails with ENOSPC.
- Ports: each visibility answers as the table says (public 200; private 401 without the traffic token; token 401 without a link, 403 for another port's or sandbox's link, 401 `expired` and 401 `revoked`; closed 403). A share link sets a `__Host-` cookie and redirects without the token, and the app never sees the token or the cookie.
- Agent memory budget measured in the conformance run.

## Docs

- `docs/consumer/quickstart.md`: make a key, set `E2B_DOMAIN` and `E2B_API_KEY`, run the SDK.
- `docs/platform/install.md`: Docker requirements and the XFS quota preflight.
- `README.md`: the SDK example becomes real.

## Decisions

| # | Question | Recommendation |
| --- | --- | --- |
| **1** | **Docker Engine API, or containerd and runc directly?** | **Docker Engine.** It's what you asked for and what most hosts have. (runc with an ext4 rootfs would share Firecracker's disk format but is more to build) |
| **2** | **In-sandbox agent language** | **Go first**, with a 15 MB idle budget measured in CI. Rewrite in Rust only if it misses the budget; its protocol is its only interface |
| 3 | Which E2B SDK versions to support | The current major versions of the Python and TypeScript SDKs, pinned in CI and moved forward deliberately |
| 4 | Port default | Public, as on E2B (README Decision 25); `token` and `closed` through Lewbox's port API |
| 5 | Names before phase 04 | `<cluster>.lewbox.internal` with the built-in DNS and the cluster CA (README Decision 15), or `--domain` with your own wildcard record and certificate |

## Not included

- Accounts, workspaces and the dashboard: [phase 03](03-dashboard.md).
- gVisor: not planned. Firecracker is the strong-isolation runtime.
- Template builds: after 1.0.

## Goals

The phase is done when all of these pass:

- [ ] `curl -fsSL {url}/install.sh | sh -s -- --headless` on a fresh Ubuntu VM installs Docker (with consent) and Lewbox, and `lewbox key create` prints a key.
- [ ] With only `E2B_DOMAIN` and `E2B_API_KEY` set, the official E2B Python and TypeScript SDKs create a sandbox, run `echo hi`, write and read back a 1 MiB file with a matching checksum, and kill it.
- [ ] The runtime conformance suite passes on the fake and on Docker.
- [ ] The isolation tests pass: no route to the host, the metadata IP, private ranges or other sandboxes; ENOSPC past the disk size; the memory limit holds.
- [ ] A sandbox past its timeout is gone within 5 s of it.
- [ ] With no domain set, the SDK on the same machine works over HTTPS with no setup, and on a second machine after one resolver line and trusting `lewbox ca export`, with no internet access.
- [ ] A port set to `token` opens only through a share link, the link leaves the address bar after the first visit, and revoking ends every link and cookie at once. `allowPublicTraffic: false` from the E2B SDK makes every port need the traffic token.
- [ ] The in-sandbox agent uses under 15 MB resident when idle.
- [ ] Sandbox create time is recorded and compared with AerolVM's (README Decision 9).
