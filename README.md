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
 └──────── snapshots: node caches, peer copies, optional bucket ┘
```

- **Dashboard:** accounts, workspaces, plans, keys and every cluster in one place, with its web console and management API. Never in the path of sandbox traffic.
- **Controller:** one per cluster. Serves the E2B API, places sandboxes and keeps the cluster running when the dashboard is unreachable.
- **Node:** every server. Runs sandboxes, syncs their disks in the background, and keeps copies of other nodes' snapshots.

## What you get

- **The E2B SDKs,** unchanged.
- **Docker or Firecracker** on each server.
- **Pause and resume on any server,** with the same sandbox ID.
- **Crash recovery:** a crashed server's sandboxes come back elsewhere from a sync about a minute old, plus optional backups to roll back to.
- **Per-second usage** and E2B-style limits per plan.
- **Ports over HTTPS** on your own domain: public, private, or opened with an expiring share link.
- **TCP and UDP ports** with addresses that stay the same when a sandbox moves, for game servers and databases, plus TLS ports, **sandbox names** (`myserver.cluster-1.on-compute.run`) and **custom domains** for a port or a whole sandbox.
- **Dedicated IPs** (after 1.0): add a pool of addresses, and assign one to a sandbox so every port works at its own number (`play.acme.com:25565`).
- **One dashboard** for one server or many clusters.

## Requirements

- Linux (Ubuntu 24.04 or 26.04, or Debian 13), amd64 or arm64.
- Docker, or `/dev/kvm` for Firecracker. The installer sets up whichever fits.
- The data directory on XFS or btrfs (for background sync); `--data-device` can format a spare disk.
- Optional: an S3-compatible bucket (S3, R2, MinIO) for an off-site copy. Without one, snapshots are copied between the cluster's own servers.

**Domains:** a cluster has an API domain and a sandbox domain, for example `api.cluster-1.lewbox.com` for the API and `8080-<id>.cluster-1.on-compute.run` for sandbox ports. They can be the same; a separate sandbox domain keeps untrusted sandbox pages away from your main domain. Customers set only `E2B_DOMAIN=cluster-1.lewbox.com`.

| Setup | DNS | Certificates | For |
| --- | --- | --- | --- |
| **Public, automatic** (recommended) | A DNS profile (Cloudflare, Route 53, DigitalOcean or Hetzner) for each domain | Let's Encrypt, automatic | Online production |
| **Public, managed by you** | You create the `api.<cluster>` and `*.<cluster>` records | You supply them | DNS Lewbox has no API for |
| **Internal** (`<cluster>.lewbox.internal`) | The servers answer DNS themselves | The cluster's own certificate authority | Local development, closed or offline networks |

Online production needs DNS API access because sandbox ports need a wildcard certificate, which Let's Encrypt only issues through DNS. The dashboard's own hostname needs only an ordinary A record.
