# Lewbox

Self-hosted sandboxes for AI agents and untrusted code, compatible with the E2B SDK. One binary, Docker or Firecracker, installed with one line.

> **In development.** This branch is being built phase by phase; this README describes where it's going. The plan is in [`.agents/plans/runtime/`](.agents/plans/runtime/README.md).

## Install

```bash
# One server: the dashboard and a cluster (in a terminal, a short form asks first)
curl -fsSL {url}/install.sh | sh

# One server with no dashboard, driven by the CLI and the API
curl -fsSL {url}/install.sh | sh -s -- --headless

# Just the dashboard, for example on a VPS
curl -fsSL {url}/install.sh | sh -s -- --dashboard-only

# A new cluster, or a server joining one (copy these from the dashboard)
curl -fsSL {url}/install.sh | sh -s -- \
  --dashboard-url=https://lewbox.example.com --new-cluster=eu-west --cluster-token=lbj_…
curl -fsSL {url}/install.sh | sh -s -- \
  --dashboard-url=https://lewbox.example.com --cluster=eu-west --cluster-token=lbj_…
```

Add `--runtime=docker` or `--runtime=firecracker` to choose how sandboxes run; by default it uses Firecracker when the server has KVM, and Docker otherwise. A joining server shows as online in the dashboard within a minute. Run the same line again to upgrade or repair. `install.sh` verifies the signed release before running anything. To read it first: download it, read it, then run `sh install.sh` with the same flags.

## Use

```python
from e2b import Sandbox  # E2B_DOMAIN and E2B_API_KEY point at your cluster

with Sandbox() as sandbox:
    print(sandbox.commands.run("echo hello").stdout)
```

## How it fits together

```
 dashboard                        on-site or off-site
        ▲  outbound link
 ┌──────┴──────── cluster (a region) ───────────┐
 │ controller ◀── node ── node ── node           │ ◀── E2B SDK
 │                Docker or Firecracker sandboxes │
 └──────────────── bucket: snapshots, backups ───┘
```

- **Dashboard:** accounts, workspaces, plans, keys and every cluster in one place, with its web console and management API. Never in the path of sandbox traffic.
- **Controller:** one per cluster. Serves the E2B API, places sandboxes and keeps the cluster running when the dashboard is unreachable.
- **Node:** every server. Runs sandboxes and snapshots them to the cluster's bucket.

## What you get

- **The E2B SDKs,** unchanged.
- **Docker or Firecracker** on each server.
- **Pause and resume on any server,** with the same sandbox ID.
- **Optional backups:** a crashed server's sandboxes come back elsewhere.
- **Per-second usage** and E2B-style limits per plan.
- **Ports over HTTPS** on your own domain.
- **One dashboard** for one server or many clusters.

## Requirements

- Linux (Ubuntu 24.04 or 26.04, or Debian 13), amd64 or arm64.
- Docker, or `/dev/kvm` for Firecracker. The installer sets up whichever fits.
- An S3-compatible bucket for snapshots across servers and for backups (optional on a single server).
