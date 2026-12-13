# Our own sandbox runtime: replace AerolVM

Status: **draft 2026-12-13**, decisions to confirm
Starts after: the open AerolVM-era work is closed (plan 09 and the v0.7.7 pin). Follows: [08-dns-storage-archive](../08-dns-storage-archive.md), [03c-snapshots](../03c-snapshots.md). Absorbs: [aerolvm-push-on-stop-request](../aerolvm-push-on-stop-request.md) (this plan is that spec, built ourselves). Evidence: the `experiments/agentenv` branch (`experiments/agentenv/README.md`, `PROBLEMS.md`).

## Overview

The user's words (2026-12-13):

> "ideally for more control of the sandboxing as aerolvm is causing us some issues with snapshots, slow resolution times, etc. we want barebones for sandboxing we can build on top of."

> "if we build this ourselves: support Docker, Firecracker. Snapshotting support. AerolVM currently we have to: Snapshot sandbox to registry, Delete sandbox, reinstate sandbox from snapshot. If we built this ourselves, we can have full control. We can always include a DNS registry support, exposing ports, etc. and use both agentenv and aerolvm for inspiration on the code."

> "we also need auto-backups of sandboxes optionally, so if a server crashes we dont lose everything. and ensure that any sandbox can be started from any node on a cluster while keeping all its settings, also potentially move a sandbox to another cluster in the future if there are multiple and they both have the same setup/os, etc. we also can support better limits like E2B where we charge per-second, instead of overall totals."

> "we also want a main orchestrator hosted off-site ideally, so we can manage all clusters, etc. even if a cluster goes down, manage sandboxes, users, api keys, etc. across many clusters. we also want to support no cluster and just single-nodes with same management dashboard. so you can either host the orchestrator on-prem or off-prem"

Restated: Lewbox stops installing AerolVM and runs its own sandbox runtime, written in Go, in the same repository and binary. A **cluster** (a region) is one **controller** plus **nodes**. Nodes run sandboxes in **Docker** or **Firecracker**. The controller is the only source of truth for sandboxes and snapshots in its cluster. Every sandbox's settings and disk live in the cluster's bucket under a versioned **manifest**, so:
- any node can start any sandbox, with the same ID and settings;
- optional **auto-backups** survive a node crash;
- a later version can move a sandbox to another cluster.

Usage is metered **per second** from lifecycle events, and limits work as they do on E2B: concurrency, per-sandbox size, lifetime and an optional allowance. Customers keep talking to their region directly through an E2B-compatible API; the Lewbox orchestrator stays out of that path (D6).

The **orchestrator** is the one management plane for every cluster: users, workspaces, keys, plans and sandboxes across all of them. It can run on-site or off-site (a small VPS). Each controller **dials out** to the orchestrator, so on-site clusters need no inbound management port. A cluster keeps serving its customers while the orchestrator is unreachable, and the orchestrator keeps working, showing last-known state, while a cluster is down. **A single server is a cluster of one,** with the controller and node in one process, managed from the same dashboard. A second machine joins with `node add`.

## Why

What AerolVM costs us today, with examples:

- **Snapshots are a three-step workaround.** Archiving a stopped sandbox is snapshot → push to the registry → delete, and restoring makes a **new** sandbox with a new ID, URL and ports, without its environment (D36, [aerolvm-push-on-stop-request](../aerolvm-push-on-stop-request.md)). The request to fix this upstream has not shipped.
- **The snapshot list depends on which node answers.** `GET /v1/snapshots` lists only the snapshots recorded on that node ([aerol-ai/microvm#1498](https://github.com/aerol-ai/microvm/issues/1498), open since 2026-11-28). Lewbox works around it by minting viewer tokens and fanning out to every member ([03c](../03c-snapshots.md)). Customers using the SDK against the cluster URL still see partial lists.
- **A stopped sandbox is pinned to its node.** Its disk stays where it ran, so small nodes fill up and a node crash loses everything on it.
- **Raft costs more than it gives us.** Token writes return 503 for 1–3 s after a start, before a leader exists. `internal/aerolvm/upgrade.go` drives a start/stop/resume/rollback/finalize upgrade protocol, plus leadership transfer.
- **"Slow resolution times"** were reported by the user and need pinning down before building (see Decisions). Whatever their cause, we can't fix them inside AerolVM.
- **Metering is sampled.** The sync loop samples usage every 15 s and rolls it up hourly (`vcpu_seconds` in `00008_sync.sql`). It can't give exact per-second usage.
- **We can't change the sandbox model.** Ports, DNS, egress policy, backups and limits are whatever AerolVM ships.

**AgentENV was evaluated and is not a fit as a dependency** (experiments branch, v0.2.4). Its engine works on one host, but:
- it has one shared API key and no teams, quotas or scoped tokens;
- its scheduler takes a static node list and needs a restart to change it;
- it runs on Firecracker only;
- it's a 0.x release;
- its own snapshot path has 17 open problems (AENV-001 to AENV-017): RAM always captured, deleted credentials still in the disk layers, no automatic upload, files left in the bucket, a remote-resize failure, unknown version stamps.

It stays reference material, along with AerolVM, E2B's open-source infra (Go, Firecracker) and Incus (Go, Apache-2.0: containers and VMs behind one API, scheduled snapshots, evacuation and healing, projects with limits, copying between servers; see Decision 26).

**Done looks like:** an operator installs a cluster with `lewbox install`. Customers use the E2B SDK against it. A sandbox can be paused and resumed on any node with the same ID. A node can be pulled out mid-run and every sandbox with backups comes back on another node from its last backup. Lewbox shows exact per-second usage, and the controller enforces limits without calling Lewbox.

## Features

1. A node agent runs sandboxes in **Docker** (any Linux host) or **Firecracker** (hosts with `/dev/kvm`). Each node declares which it supports.
2. Each sandbox has an **in-sandbox agent** for exec, a PTY, files, process signals, metrics and filesystem freeze. The binary is injected; images don't need to install it.
3. An **E2B-compatible API** on each cluster: create, list, get, kill, pause, resume, set timeout, metadata, snapshot, and template build from a Dockerfile. The E2B Python and TypeScript SDKs work unchanged with `E2B_DOMAIN` and `E2B_API_KEY`.
4. A **controller** per cluster holds the sandbox records, snapshot catalog, node list, cached tenants, quotas and keys, and usage. Listing anything is one query and can't depend on which node answers.
5. **Placement** picks a node by free CPU, RAM and disk, runtime, labels, whether a copy of the snapshot is already there, and compatibility.
6. **Snapshots in one step:** pause → capture → keep a local copy → upload to the bucket in the background. The sandbox keeps its ID. Snapshots are stored by content hash, and only changed chunks are uploaded.
7. **Start on any node:** a paused or stopped sandbox resumes on any node that can take it, with the same ID, settings, hostnames and exposed ports. A memory snapshot needs a compatible node, otherwise the sandbox cold boots from its disk and the API response says so.
8. **Optional auto-backups** per sandbox: off, every N minutes, or on pause, keeping the last K. They are disk-only and crash-consistent (`fsfreeze`).
9. **Crash recovery:** when a node stops reporting, its sandboxes are marked `lost`. Those with a backup are restored automatically on another node from the latest backup (cold boot). Those without stay `lost`.
10. **Exposed ports and DNS:** `<port>-<sandbox id>.<cluster domain>` reaches that port through an edge proxy, over HTTPS with a wildcard certificate issued through the cluster's DNS profile (D34).
11. **Per-second usage:** nodes record every lifecycle change with a timestamp and size. Lewbox pulls exact vCPU-seconds, GiB-seconds and storage bytes per workspace.
12. **E2B-style limits,** enforced by the controller: concurrent sandboxes, maximum vCPU, RAM and disk per sandbox, maximum lifetime, snapshot and backup storage, and an optional usage allowance per period.
13. **Join, drain and remove nodes** without consensus. Draining pauses and moves each sandbox to another node.
14. **Controller backup:** the controller's SQLite file streams to the bucket continuously. The catalog can be rebuilt from the bucket's manifests as a last resort.
15. **Lewbox integration:**
    - clusters of kind `lewbox` sit beside kind `aerolvm`;
    - Lewbox pushes workspaces, plans and keys to the controller and pulls usage;
    - `install`, `node add`, `update`, monitoring and DNS records work for both kinds during the migration.
16. *(Future)* **Move a sandbox to another cluster** whose nodes are compatible, keeping its ID.
17. **The orchestrator runs on-site or off-site.** Each controller keeps one outbound, mutually authenticated connection to it (the **link**), and reconnects with backoff. The orchestrator never needs to reach a cluster's network.
18. **Clusters work without the orchestrator.** Sandboxes, keys, limits, backups and crash recovery carry on from the controller's cached state. Usage buffers on the controller and is pulled when the link returns. Management changes made meanwhile (a new key, a plan change, a revocation) are queued per cluster and applied in order on reconnect. The console shows them as **pending**.
19. **The orchestrator works without a cluster.** The console and portal show each cluster's last-known sandboxes, usage and health, marked **stale** with the time the link dropped. Actions on that cluster's sandboxes are refused with a clear error. Everything else (users, workspaces, other clusters) works normally.
20. **Cross-cluster management:** one sandbox list, one key list and one usage view across every cluster, for the operator and per workspace. Sandbox actions (kill, pause, resume) go to the owning controller over the link.
21. **Single-node installs:** `lewbox install --single` puts the controller and node in one process on one machine (a cluster of one). The dashboard treats it like any cluster, and a later `node add` grows it. The bucket is optional here; without one, snapshots stay on the machine and there are no backups or crash recovery, and the console says so.
22. **All-in-one:** the orchestrator, controller and node can all run on one machine (today's local mode, D48), for a homelab or a trial.

## MVP

The MVP is **Features 1–15 and 17–22**, built in phases. Each phase is its own numbered plan when it's next, and each is reviewed and committed on its own:

| Phase | Builds | Done when |
| --- | --- | --- |
| R1 | Node agent and in-sandbox agent, Docker runtime, single node as a cluster of one, E2B-compatible API (Features 1–3 Docker only, 21) | The E2B SDK suite creates a sandbox, runs a command, writes and reads a file and kills it on a `--single` Docker install |
| R2 | Firecracker runtime: rootfs from OCI images, networking, jailer, cgroups (Feature 1, Firecracker) | The same SDK suite passes on a Firecracker node, and the isolation tests pass |
| R3 | Snapshots: chunked store, manifests, pause and resume, local cache and retention (Features 6, 7 single-node) | Pause → wipe the local copy → resume restores the same ID and data from the bucket |
| R4 | Controller, placement, many nodes, edge proxy and DNS (Features 4, 5, 7, 10, 13, 14) | A sandbox paused on node A resumes on node B with the same ID and hostnames. The snapshot list is the same whichever node or URL answers (the #1498 scenario as a test) |
| R5 | Auto-backups and crash recovery (Features 8, 9) | Kill a node during a run: every sandbox with backups is running on another node within the recovery target, with data up to its last backup |
| R6 | Lewbox integration over the link, per-second usage and limits, offline behaviour both ways, cross-cluster views, migration tooling (Features 11, 12, 15, 17–20, 22) | An off-site orchestrator manages an on-site cluster that has no inbound port open, alongside an AerolVM cluster. Cut the link: customers' sandboxes keep working, the console shows the cluster stale, a key revoked meanwhile is revoked on reconnect, and no usage is lost or double-counted |

One-sentence test for the whole MVP: **`scripts/region-smoke.sh`, with an E2B-SDK mode added, passes on a Lewbox-runtime region with both runtimes, and a pulled node loses only work done since the last backup.**

## Optional

Each is built only if a Decision row says so.

1. **gVisor (`runsc`) for the Docker runtime,** for stronger isolation on hosts without KVM.
2. **Network egress policy per sandbox** (allow or deny lists), beyond the default rule that blocks private ranges.
3. **Private ports:** ports that need the sandbox's access token at the edge proxy, beside public ones.
4. **Template builds on the cluster** from a Dockerfile, rather than from a pushed image only.

## Future features

Each becomes its own `future/` plan when wanted:

- **Moving a sandbox to another cluster** (Feature 16): export the manifest and chunks, import them into the other controller, then delete at the source. It needs a workspace in more than one region (changes D31). The manifest and content-addressed chunks are designed for it now.
- **Controller high availability:** Postgres or embedded Raft, once a single controller is shown to be the bottleneck.
- **Lazy restore:** boot before the whole disk and memory have downloaded, using `userfaultfd` for memory and a block layer for disk. A custom block layer may be the one part worth writing in Rust.
- **Live migration** between nodes without a pause.
- **Charging for usage** (prices, invoices), if D24 changes.
- **GPU sandboxes.**

## Design

### Components

All of them live in the `lewbox` binary, in new packages under `internal/runtime/` (exact layout per the `structure` skill when phase R1 is planned).

| Component | Runs as | Does |
| --- | --- | --- |
| Orchestrator | `lewbox serve` (today) | Accounts, workspaces, plans, keys, the portal and console. Pushes tenants, plans and keys to each controller, and pulls usage. **Not** in the sandbox request path |
| Controller | `lewbox controller`, one per cluster | E2B-compatible API, auth with keys, limits, placement, the sandbox and snapshot catalog, metering. Its own SQLite database |
| Node agent | `lewbox node`, on every node | Runs sandboxes through a `Runtime` interface (Docker, Firecracker), the local snapshot cache, chunk upload and download, and heartbeats with capacity |
| Edge proxy | inside the node agent (every node can be an ingress) | Routes `<port>-<sandbox id>.<domain>` and the in-sandbox agent's traffic to the owning node, terminating TLS |
| In-sandbox agent | a static binary injected into each sandbox | Exec, PTY, files, signals, metrics, `fsfreeze`. It speaks E2B's `envd` protocol so the SDKs work |

The controller and a node can run on the same machine, so a one-machine cluster stays one install.

### Runtime interface

```go
type Runtime interface {
    Create(ctx, spec SandboxSpec, disk DiskSource) (Handle, error)
    Pause(ctx, h Handle) error
    Resume(ctx, h Handle) error
    Snapshot(ctx, h Handle, mode SnapshotMode) (LocalSnapshot, error) // mode: Memory | DiskOnly
    Restore(ctx, snap LocalSnapshot, spec SandboxSpec) (Handle, error)
    Kill(ctx, h Handle) error
    Stats(ctx, h Handle) (Usage, error)
}
```

| | Docker | Firecracker |
| --- | --- | --- |
| Host needs | Docker Engine | `/dev/kvm`, pinned Firecracker, jailer and guest kernel |
| Snapshot modes | DiskOnly (the container's changes since its image) | Memory (VM state, memory file and disk) or DiskOnly |
| Pause | `docker pause` (frozen in place; not portable) | VM pause, then a memory snapshot (portable to compatible nodes) |
| Disk size limit | overlay2 on XFS with project quotas (preflight refuses otherwise), see Decisions | Size of the sandbox's ext4 image |
| Isolation | Namespaces, seccomp and user namespaces; gVisor optional | KVM, the jailer, a per-VM cgroup and its own user |

A Docker sandbox restores only on Docker nodes, and a Firecracker sandbox only on Firecracker nodes.

### Sandbox record and manifest (the portable unit)

**Sandbox record**, in the controller database:
- ID (UUIDv7) and workspace;
- template, runtime, vCPU, RAM and disk;
- environment, with secrets sealed by the cluster keyring (`internal/secrets`);
- metadata, timeout, exposed ports, egress policy and backup policy;
- current snapshot, owning node and state.

**Manifest**, in the bucket at `manifests/<sandbox id>/<snapshot id>.json`, written **last**, after every chunk it names is uploaded and verified:

```json
{"version": 1, "sandbox": {…record without secrets…}, "kind": "pause|backup|user",
 "mode": "memory|disk", "runtime": "firecracker",
 "compat": {"firecracker": "1.15.1", "kernel": "6.1.175", "cpu_model": "…", "arch": "x86_64"},
 "disk": {"size_bytes": 21474836480, "chunks": ["sha256:…", …]},
 "memory": {"size_bytes": 1073741824, "chunks": [...]},
 "parent": "<snapshot id or null>", "created_at": "…"}
```

- Disk and memory images are split into fixed 4 MiB chunks, stored at `chunks/sha256/<hash>` with zstd compression. Chunks that are all zeros aren't stored. Unchanged chunks are never uploaded twice, so backups are incremental without a custom block layer.
- Secrets live only in the controller database, never in the manifest or any chunk.
- The `version` field and the compatibility block are what make a later cross-cluster move possible.

### Sandbox states

`creating → running ⇄ paused → (resuming) → running`, plus `lost` and `killed`. A paused sandbox has no node until it resumes. Its snapshot is `local` (on one node, fast to resume there) or `durable` (in the bucket, resumable anywhere compatible).

Snapshot states are `capturing → local → uploading → durable`, plus `failed` (kept locally and retried) and `deleting`. **A local copy is only evicted once its snapshot is durable.** The per-cluster retention setting (D37: `instant`, `1h`, `1d`, `7d`, `never`) decides how long a durable local copy is kept.

### Pause and resume (replaces snapshot → push → delete → restore)

1. The controller marks the sandbox `pausing` and tells its node.
2. The node snapshots it (memory on Firecracker, disk-only on Docker), frees the CPU and RAM, and reports `local`. The sandbox is now `paused`.
3. The node uploads the changed chunks, verifies them, then writes the manifest and reports `durable`.
4. On resume, the controller places the sandbox, preferring the node holding the local copy. Otherwise it picks a compatible node, which pulls the missing chunks and restores. The ID, hostnames and ports don't change.
5. If no compatible node can take a memory snapshot, a disk-only restore (cold boot) is used, and the response says `"restored_from": "disk"`.

### Auto-backups and crash recovery

- **Policy per sandbox:** `backup: {interval: "15m", keep: 4}`, or off. Plans can cap the interval and how many are kept.
- **A backup:** the in-sandbox agent runs `fsfreeze -f` on the root filesystem, the node copies the disk with a reflink (falling back to a copy) and unfreezes it. The freeze lasts milliseconds, and upload happens afterwards from the copy.
- **Node health:** a node that misses heartbeats for the grace period (a decision) is `unreachable`. Its sandboxes become `lost` and are fenced: the node agent kills any sandbox the controller no longer assigns to it once it reconnects, so a sandbox never runs twice. Each lost sandbox with a durable backup is restored on another node from its latest backup.
- **What's lost:** work since the last backup, and running processes. The API and portal say which backup each sandbox came back from.

### Clusters, placement and routing

- **Joining.** `lewbox node add` gets a join token from the controller. The node gets a client certificate, and the controller and node use mutual TLS. This reuses the `internal/machine` rules: one printed `sudo` per step, a verified download, and secrets masked.
- **Placement.** From the node's reported free CPU, RAM and disk, minus reservations: matching runtime and compatibility, then labels, then a local copy of the snapshot, then the least loaded node. Reservations are taken in the same database transaction as the placement decision.
- **Drain.** The node gets no new placements. Each sandbox is paused, resumed elsewhere, and then the node is removed.
- **Routing.** Wildcard DNS `*.<domain>` points at the ingress nodes (D34 already manages these records). The edge proxy finds the owning node from a sandbox-to-node map pushed by the controller, so routing still works while the controller is briefly down. TLS uses a wildcard certificate issued through ACME DNS-01 with the cluster's DNS profile.

### Metering and limits

- Nodes append lifecycle records (`started`, `paused`, `resumed`, `resized`, `killed`) with UTC timestamps (ms), vCPU, RAM and disk. The controller turns them into per-second usage rows. Lewbox pulls them with a cursor (idempotent, never double-counted).
- Snapshot and backup storage is metered in byte-seconds from the chunks each workspace references.
- The controller checks limits on create and resume with no call to Lewbox, from the plan Lewbox pushed. An exhausted allowance pauses the workspace's sandboxes; it doesn't kill them.

### Where things run

| Setup | Orchestrator | Clusters | For |
| --- | --- | --- | --- |
| All-in-one | Same machine | One cluster of one, in the same process | A homelab, a trial, local mode (D48) |
| On-site | A machine on the LAN | Any number, on the LAN or elsewhere | An operator with everything in one place |
| Off-site | A VPS or cloud host | Any number, anywhere, behind NAT is fine | Managing several sites, surviving the loss of one |

The binary and the dashboard are the same in every setup. Only `lewbox serve`'s address and each controller's link target change.

### The link between controller and orchestrator

- **Direction: the controller dials out** over HTTPS to the orchestrator's public URL and keeps one long-lived connection (a WebSocket carrying request and response frames both ways). No inbound management port on the cluster. This replaces today's model, where Lewbox calls each cluster's `admin_url` and so must be able to reach it.
- **Enrollment:** `lewbox cluster create` on the orchestrator issues a single-use enrollment token. `lewbox install` (or `--single`) on the first machine uses it, generates the controller's key pair on the machine, and registers its public key. From then on the link authenticates with that key (mutual TLS, or a signed handshake if the orchestrator sits behind a TLS-terminating proxy, a decision). A cluster's identity can be revoked from the console.
- **What flows down** (orchestrator to controller): workspaces, plans and limits, key hashes and revocations, sandbox actions, and settings (DNS profile, storage profile, retention). Each change carries a per-cluster sequence number. The controller applies them in order and acknowledges, so a reconnect resumes exactly where it stopped.
- **What flows up** (controller to orchestrator): node health and capacity, sandbox and snapshot changes (so the orchestrator mirrors without polling), usage records with a cursor, and events.
- **While the link is down:** the controller runs on cached state. **A key revoked during the outage stays valid on that cluster until the link returns** (see Decisions). Changes for the cluster wait in the orchestrator's queue, shown as pending.
- **Data stays where it is:** sandbox disks, memory, files and secrets in environments never cross the link. The orchestrator holds accounts, workspaces, key hashes, plans, usage, sandbox metadata and events.

### What the orchestrator needs when it's off-site

- **A public HTTPS address,** with TLS (a reverse proxy, or a certificate from its own ACME client). The existing rules for trusted proxies and client IPs (D15) already cover running behind one.
- **Its own backups:** it's now the management plane for every site. The SQLite file is backed up off the machine (for example streamed to a bucket), with a tested restore. Losing it doesn't stop sandboxes, but it loses accounts and history.
- **Hardening for the internet:** sign-in rate limits, CSRF and fresh proof already exist (D43, D45, D46). The link endpoint gets its own rate limit and accepts only enrolled clusters.
- **No new state for customers' sandboxes:** customers still reach each cluster directly, so **every cluster still needs its own public ingress for customers** (the edge proxy and DNS records, D34). The link only removes the inbound *management* port.

### Single node: a cluster of one

There is no separate single-node mode. A single server runs `lewbox controller` and `lewbox node` in one process, with the same database, API and link as a large cluster. That avoids AerolVM's two code paths (cluster mode and `cluster: not enabled on this node`). Growing it is `lewbox node add` from a second machine. Without a bucket, it keeps snapshots on its own disk and has no backups. Adding a storage profile turns those on.

### Lewbox integration and migration

- `clusters.kind` (`aerolvm` | `lewbox`). The service layer talks to clusters through an interface with two implementations: `internal/aerolvm` (today's) and a client for the controller.
- Keys: the controller mints sandbox API keys bound to a workspace, as AerolVM mints runner tokens today (D6), and stores only their hashes.
- A Lewbox-runtime cluster serves only the E2B-compatible API. **Customers on the AerolVM SDK must move to the E2B SDK** (see Decisions).
- No in-place conversion of AerolVM clusters: the operator adds a Lewbox-runtime cluster and moves customers region by region. AerolVM support is removed in a later plan, once no cluster uses it.

## API and data changes

Sketch only. Each phase's plan settles exact routes with the `naming` and `api` skills.

- **Controller, public:** the E2B API surface (`/sandboxes`, `/sandboxes/{id}/pause`, `/resume`, `/timeout`, `/snapshots`, `/templates`) plus the `envd` protocol through the edge proxy. Auth with a workspace key.
- **The link (controller dials the orchestrator):** one WebSocket endpoint on the orchestrator, for example `GET /v0/link`, authenticated with the cluster's enrolled key. Frames carry the admin operations below, sequence numbers and acknowledgements. Plus an enrollment endpoint that takes the single-use token.
- **Controller admin operations (over the link):** workspace plan and limits, keys (create, list, revoke), usage after a cursor, snapshots for a workspace (one query), nodes (list, drain, remove), health.
- **Controller to node (mutual TLS):** create, pause, resume, snapshot, kill, evict, and heartbeats with capacity.
- **Controller database (new, its own migrations):** `nodes`, `workspaces`, `keys` (hash only), `sandboxes`, `snapshots`, `chunks_refs`, `placements`, `usage_events`, `usage_seconds`. Retention: usage 400 days, snapshots per policy.
- **Lewbox database:** `clusters.kind`, the cluster's enrolled public key and last-seen time, a per-cluster outbound change queue with sequence numbers, a usage cursor per cluster, and per-second usage columns (the hourly rollups stay for charts). Migration numbers are reserved when phase R6 is planned.
- **Events (D44):** `cluster.created` already exists. New ones include `sandbox.restored_from_backup` and `node.unreachable` (named with `naming`).
- **Config:** the controller's bucket (a storage profile, D35), its DNS profile (D34), the heartbeat grace period, and default backup policy limits.

### Changes to existing code

As of 2026-12-13. Recheck before each phase.

| Where | Now | After |
| --- | --- | --- |
| `internal/aerolvm` | The only cluster client | One of two cluster implementations behind an interface |
| `internal/service/clusters.go` | A cluster is an `admin_url` Lewbox dials | AerolVM clusters keep `admin_url`. Lewbox-runtime clusters are enrolled and reached over the link |
| `internal/service/sync.go` | Mirror, hourly metering and quota pushes, all AerolVM | Per kind. Lewbox-runtime clusters push to the controller and pull per-second usage |
| `internal/service/snapshots.go` and archive | Viewer-token fan-out, archive = snapshot, push, delete | Lewbox-runtime clusters ask the controller once. Archiving becomes pause |
| `cmd/lewbox/{install,nodeadd,update,machine}.go`, `internal/machine` | Install AerolVM with its verified `install.sh` | Also install `lewbox controller` and `lewbox node` and their pinned host dependencies (Firecracker, jailer, kernel) |
| Monitoring (D11) | Reads AerolVM's member heartbeat | Reads the controller's node heartbeats. D11's "no node agent" no longer holds for these clusters |
| `deploy/dev-cluster` | Docker-in-Docker AerolVM nodes | Also Lewbox-runtime nodes (Docker runtime in Docker-in-Docker; Firecracker on a KVM host) |

## Security

### The user's notes

None given.

### Risks and how they're avoided

| Risk | Control |
| --- | --- |
| Escaping a sandbox to the host or other tenants | Firecracker: jailer, chroot, a per-VM user and cgroup, seccomp (AENV-015 showed this isn't automatic). Docker: user namespaces, the default seccomp profile, no privileged mode or host mounts; gVisor optional. Isolation tests in R1 and R2 |
| A sandbox reaching node, controller or cloud metadata APIs, or private networks | Default egress rules drop private, link-local and metadata ranges and the node's own addresses. The node API listens only on the cluster network with mutual TLS |
| A memory snapshot restored for the wrong workspace | Restore checks that the snapshot's workspace matches the caller's. Snapshot IDs are unguessable and scoped (404 across workspaces) |
| Secrets in backups or the bucket (AENV-004: deleted files stay in disk layers) | Environment secrets live only in the controller database, sealed. Imported credentials go on a separate in-sandbox volume that is never captured. Chunks can be encrypted at rest per cluster (a decision) |
| Stolen sandbox API keys | Only hashes are stored. Keys are revocable from Lewbox and scoped to one workspace in one cluster (D6) |
| A rogue node joining | Single-use join tokens with an expiry, a client certificate per node, and revocation on removal |
| A stolen enrollment token, or a fake cluster connecting to the orchestrator | Single-use tokens with a short expiry. The key pair is made on the machine and only its public key is registered. Revocation from the console drops the link at once |
| A compromised orchestrator taking over every site | The link carries management operations only: no shell, no file reads, no host commands. Node installs and upgrades run on the machine (`lewbox install`, `update`), never pushed from the orchestrator |
| A compromised cluster attacking the orchestrator or other clusters | Each link is scoped to its own cluster: it can report only its own nodes, sandboxes and usage, and the orchestrator checks every reported workspace and sandbox belongs to that cluster |
| A revocation not reaching a cluster during an outage | Shown in the console as pending with the time. Optional short key lifetimes bound the window (Decisions) |
| A sandbox running twice after a partition | Fencing: an assignment generation number. A node kills a sandbox whose generation is stale |
| Path traversal and symlink tricks in the file API | The in-sandbox agent resolves paths inside the sandbox only, and the host never reads guest paths |
| Untrusted version strings and downloads | Pinned hashes for Firecracker, the kernel and the jailer. Version strings are checked with the release-tag regex (AGENTS.md rules) |
| Exhausting a node's disk or memory | Reservations at placement, disk quotas per runtime, and a node reserve. An upload needs headroom before capture (AENV-011) |

## Tests

- **Runtime conformance suite:** one set of tests run against every `Runtime` (fake, Docker, Firecracker): lifecycle, exec, files, snapshot and restore, data checksums, ownership, permissions and symlinks.
- **E2B SDK compatibility:** the official Python and TypeScript SDKs run in CI against a one-node Docker cluster, plus a Firecracker run on a KVM runner.
- **Regression for #1498:** create snapshots through node A, list through node B and the cluster URL, and the lists match.
- **Faults:** kill a node mid-backup, cut the bucket mid-upload (one chunk accepted, then 500s), and fill the disk during capture, reusing ideas from AgentENV's `faults.py` and `pressure.py`. The previous durable snapshot must still restore.
- **Fencing:** a partitioned node returns and its stale sandbox is killed, never served.
- **Metering:** a known schedule of create, pause, resume and kill produces exact vCPU-seconds, and pulling twice doesn't double-count.
- **The link:** an on-site cluster with no inbound port enrolls with an off-site orchestrator. Cut the link mid-change: changes queue, apply once and in order on reconnect, and usage is neither lost nor double-counted. A revoked cluster identity is refused. A cluster reporting another cluster's sandboxes is refused.
- **Offline behaviour:** with the orchestrator stopped, SDK calls, backups and crash recovery keep working. With a cluster stopped, the console shows it stale and refuses its sandbox actions while other clusters work.
- **Single node:** `--single` install, then `node add` a second machine, and a paused sandbox resumes on the new node.
- **Isolation:** a sandbox can't reach the node API, the metadata IP, private ranges or another sandbox.
- Existing suites stay green throughout: `make test`, `make e2e-web`, `make docker-test`, and `e2e.sh` for AerolVM clusters until AerolVM is removed.
- Screenshots when R6 changes the portal and console (per-second usage, backup policy, restored-from-backup badges).

## Docs

- `docs/platform/`: new pages for installing a Lewbox-runtime cluster, nodes and runtimes, backups and recovery, and moving off AerolVM. Update the cluster, snapshot and archive pages, and `reference/cli.md`.
- `docs/consumer/`: the E2B SDK becomes the main path. Add pages for backups, pause and resume, and per-second usage. The AerolVM SDK page is marked for AerolVM regions only.
- `docs/design/runtime.md`: the manifest format, snapshot states, fencing and compatibility rules.
- `AGENTS.md`: the layout, commands and runtime rules. The "AerolVM facts" section stays until AerolVM is removed.
- `DECISIONS.md`: new entries for every confirmed row below, and notes on D11, D24, D31 and D36.

## Decisions

| # | Question | Recommendation |
| --- | --- | --- |
| **1** | **Build our own runtime, or adopt AgentENV?** | **Build our own.** AgentENV has no tenancy, a static scheduler and its own snapshot problems (AENV-001 to 017). Use it, AerolVM and E2B infra as reference; copy code only after checking its licence |
| **2** | **Language** | **Go**, in this repository and binary. It shares types, tests and the release with Lewbox, and Firecracker and Docker are both driven over their APIs. Revisit Rust only for a future lazy-restore block layer |
| **3** | **Customer API** | **E2B-compatible only** (the REST API plus the `envd` protocol). Customers on the AerolVM SDK must switch to the E2B SDK when their region moves. Supporting both doubles the API surface |
| 4 | Where the cluster's state lives | One controller per cluster with its own SQLite database (same reasoning as D2). The orchestrator stays out of the request path (D6) |
| 5 | Controller high availability in the MVP | No. Single controller, its SQLite streamed to the bucket, and a catalog that can be rebuilt from manifests. Running sandboxes and routing keep working while it's down |
| **6** | **Docker runtime: Docker Engine API, or containerd and runc directly?** | **Docker Engine** (what you asked for, and what the dev cluster already uses). Disk limits need overlay2 on XFS with project quotas, and preflight refuses hosts without them. Docker snapshots are disk-only. (The alternative, runc with an ext4 rootfs, shares one disk format with Firecracker but is more to build) |
| 7 | Snapshot storage format | Fixed 4 MiB content-addressed chunks with zstd, and a manifest written last. No custom block layer in the MVP: restore downloads the whole image first |
| **8** | **Backups: disk-only or memory?** | **Disk-only, crash-consistent with `fsfreeze`.** Cheap and short; after a crash the sandbox cold boots. Memory snapshots only for pause |
| 9 | Crash recovery: automatic or by hand? | Automatic for sandboxes with backups, after the heartbeat grace period (**60 s** recommended), with fencing |
| 10 | Encrypt chunks at rest with a per-cluster key? | Yes, with AES-GCM from the cluster keyring. Bucket credentials alone can't read sandbox disks |
| **11** | **D24 (no billing).** Per-second metering fits it. Do you also want charging? | **Keep D24 for now.** Build per-second metering and E2B-style limits. Charging gets its own plan (05-billing has the ledger design) |
| 12 | D31 (a workspace is in one region) | Keep it for the MVP. Moving between clusters (Future) is the point to change it |
| 13 | D36 (restore makes a new ID) | Replaced on Lewbox-runtime clusters: resume keeps the ID. D36 stays for AerolVM clusters |
| 14 | Migrating from AerolVM | Side by side: a new cluster kind, with customers moved region by region. No in-place conversion |
| 15 | Build Optional 1 (gVisor)? | No. Use Firecracker for untrusted workloads; Docker nodes are for hosts without KVM and for development |
| 16 | Build Optional 2–4 (egress lists, private ports, on-cluster builds)? | Private ports yes (E2B SDKs expect them). Egress lists and builds go to Future |
| **17** | **"Slow resolution times": what exactly is slow?** | Pin it down before R1. Measure today's sandbox create, URL/DNS resolution and resume on AerolVM, so each phase can show it's faster |
| **18** | **Which side opens the management connection?** | **The controller dials out to the orchestrator.** Works behind NAT and firewalls with no inbound port, which is what makes an off-site orchestrator practical. Customers still need each cluster's public ingress |
| 19 | Link transport | One WebSocket over HTTPS. It passes through ordinary reverse proxies and needs no extra port. gRPC streams would need HTTP/2 end to end |
| 20 | Link authentication | A key pair made on the controller at enrollment. Mutual TLS when the orchestrator terminates TLS itself; a signed handshake when it sits behind a proxy that terminates TLS |
| **21** | **Key revocations while a cluster is offline** | **Accept the gap and show it as pending.** Short-lived keys would close it but break customers' long-running apps. Revisit with optional key expiry per workspace |
| 22 | Sandbox actions on a cluster the orchestrator can't reach | Refuse with 503 and the stale time, rather than queueing a kill or pause the customer can't see happen |
| **23** | **Single node: its own mode, or a cluster of one?** | **A cluster of one,** same code path. Avoids AerolVM's split between cluster and single-node modes, and growing is just `node add` |
| 24 | Orchestrator backups | Required for an off-site setup: stream the SQLite file to a bucket, and document and test the restore. The platform docs get a page for it |
| 25 | Moving AerolVM clusters onto the link | No. AerolVM clusters keep today's `admin_url` model until they're removed |
| **26** | **Use Incus as the runtime, or only as a reference?** | **Reference only.** Its VMs are QEMU (slower to boot, heavier than Firecracker), its projects and clustering overlap with our controller, and it's far from barebones. Borrow its snapshot schedule settings (`schedule`, `expiry`, `pattern`), its evacuation modes (migrate, live-migrate, stop), project limits, join tokens and placement scriptlets. Don't copy dqlite: losing quorum stops writes, as Raft does in AerolVM |

## Not included

- **Charging, invoices and payment:** D24 stands (Decision 11).
- **Kubernetes as a runtime or deployment target:** it adds a whole platform. Nodes are plain Linux hosts.
- **Windows or macOS guests:** Linux only.
- **Several operators on one instance:** D1.
- **Relaying customers' sandbox traffic through the orchestrator:** it would put the orchestrator in the request path (D6). A cluster behind NAT exposes its ingress some other way, such as a Cloudflare Tunnel, which could be a future plan.
- **Several orchestrators managing one cluster, or orchestrator high availability:** one orchestrator per cluster; its backups cover loss.
- **Converting AerolVM clusters in place:** side by side only (Decision 14).
- **The AerolVM SDK API on Lewbox-runtime clusters:** Decision 3.
