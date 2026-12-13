# 06 · Snapshots, background sync and resume on any node

Status: **draft 2026-12-13**
Needs: [05](05-firecracker.md). Part of: [runtime](../README.md).

## Overview

A sandbox can be paused and resumed on **any** compatible node with the **same ID**, settings, hostnames and ports. A running sandbox's disk is synced in the background, about **once a minute**, without pausing it and without holding its data in memory. That makes pause fast: only the last minute's changes are left to send. Snapshots live in a **tiered store**:
- the node's own cache;
- copies on other nodes in the cluster;
- optionally an S3 or R2 bucket.

So a node with little disk can still run sandboxes, and a cluster with no bucket still works. This replaces AerolVM's snapshot, push, delete and restore-as-a-new-sandbox routine.

The user's words (2026-12-13):

> "i was thinking s3/r2 registry/uploading snapshot support as its cheap and easy, but has high latency for some nodes probably. what other approach can we use for when the sandbox server has low storage space."

> "i quite like the idea of background snapshot uploading, like agentenv, where in the background it uploads every say 1 minute, one running per-sandbox at a time, resets once sandbox is done. but it shouldnt impact performance of the sandbox [...] ideally the uploading doesn't use the RAM memory, but the disk and an actual snapshot may take ram if supported."

## Why

On AerolVM:
- a stopped sandbox is pinned to its node;
- archiving takes three steps;
- restoring gives a new ID without its environment;
- the snapshot list depends on which node answers (#1498).

Pulling a whole disk from a bucket on every resume is also slow for distant nodes. A full snapshot at pause time makes pause slow. This phase fixes all of these, and its chunks and manifests are the base for crash recovery (phase 07) and, later, moving between clusters.

## Features

1. **Background sync:** every running sandbox's disk is synced on an interval (default 1 minute). There's **one sync job per sandbox at a time**: if one is still running when the next is due, that tick is skipped and the next run picks up everything since. The loop stops when the sandbox pauses, stops or is killed.
2. **No effect on the sandbox:** no pause or guest freeze, a small fixed memory buffer, no page-cache churn, low CPU and I/O priority, and a per-node bandwidth cap.
3. **Pause:** a final sync of what changed since the last run, then (on Firecracker) a memory snapshot, then the sandbox's CPU and memory are freed. The E2B SDK's pause works unchanged.
4. **Resume** on the node holding the most of the sandbox's chunks; otherwise on any compatible node, which fetches what it lacks. Same ID, hostnames and ports.
5. **Firecracker** pauses with memory (processes keep running after resume). **Docker** pauses disk-only (a cold start on resume, said in the response).
6. A memory snapshot that no compatible node can take falls back to its disk, with `"restored_from": "disk"`.
7. **Tiered store:** each node has a capped local cache. Each chunk is kept on **R nodes** in the cluster (default 2). Optionally there's a bucket (S3, R2, MinIO) as the off-site copy. Reads try local, then a peer, then the bucket.
8. **Low-storage nodes** run with a small cache. Nodes with big disks hold most of the copies. A node labelled `sandboxes=false` only stores.
9. **Re-replication:** when a node leaves or dies, the controller copies any chunk below R copies to other nodes.
10. **Named snapshots:** `sandbox.snapshot()` makes one; new sandboxes can start from it.
11. **One snapshot list** per workspace from the controller's catalog.
12. **Collection:** chunks nothing references are deleted after a grace period, from every tier.
13. `lewbox node drain --move` empties a node by pausing each sandbox and resuming it elsewhere.

## MVP

Features 1–13. Done when a sandbox paused on one node resumes on another with the same ID and data, the sync costs the sandbox nothing measurable, and the #1498 scenario can't happen.

## Optional

None.

## Future features

- **Lazy restore:** boot before every chunk has arrived, fetching on demand. The next big cut in resume time; possibly a Rust block layer.
- **Periodic memory snapshots** (keeping processes across a crash): not planned. Each one pauses the VM.
- Moving a sandbox to another cluster: the manifest's `version` and compatibility block are designed for it.

## Design

### Background sync, without touching the sandbox

Firecracker sandboxes:
1. **Point-in-time copy:** the node makes a reflink copy of the sandbox's disk image (`ioctl(FICLONE)` on XFS or btrfs). It's a metadata operation of milliseconds: no data copied, no VM pause, no guest freeze. XFS holds the file's I/O lock for the clone, so the copy is a consistent point in time, like a power cut, which ext4's journal recovers from.
2. **What changed:** compare the new copy's extent map with the previous copy's (`ioctl(FIEMAP)`). Extents that still share the same physical blocks haven't changed. Only the 4 MiB chunks touching changed extents are read, so nothing scans the whole disk.
3. **Read gently:** open with `O_DIRECT` (or `posix_fadvise(DONTNEED)` after each read) so the sandbox's cached files aren't pushed out of memory. Chunks stream through a fixed buffer pool (16 MiB per node by default), never a whole image in memory.
4. **Send:** hash, compress (zstd), encrypt (AES-256-GCM), push to R peers, then to the bucket if one is set. Small chunks are packed into larger objects (up to 64 MiB) for the bucket, to cut per-PUT costs on R2 and S3.
5. **Commit:** the manifest is written last, the previous sync copy is deleted, and the new one is kept as the base for the next comparison.

Docker sandboxes have no single disk file. Their sync is **file-level**: changed files in the container's writable layer (found by modification time since the last run) are packed into chunks the same way. It isn't point-in-time across files, which the docs say (Decision 6).

**Priority:** sync workers run in their own cgroup with low `cpu.weight` and `io.weight`, a per-node bandwidth cap (default 25% of the link), and at most 2 sandboxes syncing at once per node, in a fair queue. The only cost the guest sees is copy-on-write the first time it writes to an extent shared with the last copy.

**Requirement:** the node's data directory is on XFS (with reflink, the `mkfs.xfs` default) or btrfs. Preflight checks it. `lewbox install --data-device=/dev/sdX` formats a spare disk as XFS. Without reflink, sync falls back to a throttled full read and hash, and the console says so.

### Pause and resume

- **Pause:** run a final sync. On Firecracker, also take a memory snapshot (Firecracker's diff snapshot, so only dirty pages are written), sent through the same chunk path. Then free the CPU and memory. Because the disk was synced a minute ago, pause sends only that minute.
- **Resume:** placement scores nodes by how many of the sandbox's chunks they hold locally, then by free room, on a compatible node. The node fetches the missing chunks from the peers the controller names, or from the bucket, then restores.

### The tiered store

- **Chunk locations** live in the controller (`chunk_copies`: chunk, node or bucket). "Durable" means **R copies on peers, or one in the bucket**, per cluster policy.
- **Peers serve chunks** to each other over the cluster network with mutual TLS. This is built into the node process: no new daemon or port beyond the node's own.
- **The local cache** is capped (`--cache-size`, default 20% of the data disk) and evicts least recently used chunks. Replica copies count separately and are never evicted while they're needed for R.
- **Re-replication** runs when a node leaves or is unreachable past the grace period, copying under-replicated chunks to nodes with space.

### Manifest and chunks

```json
{"version": 1, "sandbox": {…settings, no secrets…}, "kind": "sync|pause|user",
 "mode": "memory|disk", "runtime": "firecracker",
 "compat": {"firecracker": "…", "kernel": "…", "cpu_model": "…", "arch": "x86_64"},
 "disk": {"size_bytes": …, "chunks": ["sha256:…"]},
 "memory": {"size_bytes": …, "chunks": ["sha256:…"]},
 "parent": "<previous manifest or null>", "created_at": "…"}
```

Chunks are fixed 4 MiB pieces, content-addressed, compressed and encrypted with the cluster key. All-zero chunks aren't stored. Secrets never appear in manifests or chunks.

## API and data changes

- E2B: pause, resume (connect), snapshot create, list and delete, create-from-snapshot.
- Sandbox options: `sync: {interval: "1m"}` or `sync: off`. Plans set the minimum interval.
- Controller tables: `snapshots` (id, sandbox, workspace, kind, mode, state, compat, size, created_at), `chunk_refs` (snapshot, chunk), `chunk_copies` (chunk, location, created_at), and per-sandbox sync state (last run, last base, lag).
- Cluster settings: replicas `R`, bucket (a storage profile), node cache size, sync bandwidth cap.
- Dashboard: the snapshot list per workspace over the link, each sandbox's sync lag, and storage settings.

## Security

### The user's notes

None given.

### Risks and how they're avoided

| Risk | Control |
| --- | --- |
| Reading sandbox disks from the bucket or another node's disk | Chunks are encrypted with the cluster key; a peer or bucket holds only ciphertext |
| A node fetching chunks it shouldn't | Peers serve chunks only to nodes with a valid cluster certificate, and only chunks the controller has named for that node's placements |
| Restoring another workspace's snapshot | The controller checks the snapshot's workspace against the caller's; other workspaces get 404 |
| Secrets in synced disks | Environment secrets live only in the controller database. Files a sandbox writes to its disk are in its syncs; the docs say so, and offer a scratch path that's never synced |
| A half-sent sync treated as good | The manifest is written last, after every chunk reaches its copies. A failed run keeps the previous manifest |
| Collection deleting a chunk still needed | Only chunks unreferenced for 24 h, decided in one transaction from the catalog |

## Tests

- **Sync cost:** a sandbox running `fio` (random 4k writes) and a CPU benchmark keeps its throughput within 5% with sync every minute vs sync off. The node's memory use for sync stays inside the buffer pool, and the sandbox's page cache isn't evicted.
- **Incremental:** after writing 8 MiB, the next sync reads and sends about 8 MiB, not the disk. With nothing written, a run sends nothing.
- **One job at a time:** a sync slower than the interval never overlaps itself; the next run covers everything since.
- **Point in time:** after a sync, kill the VM; restoring from that sync gives a filesystem that mounts cleanly, with every file written before the sync.
- **Any node:** pause on A, wipe A, resume on B with the same ID, files and (Firecracker) running process. Repeat with no bucket (peers only) and with peers gone (bucket only).
- **Low storage:** a node with a 2 GiB cache runs and resumes sandboxes with 20 GiB disks.
- **Re-replication:** remove a node; every chunk is back to R copies.
- **Faults:** a peer or the bucket fails mid-sync; the previous manifest still restores and the next run completes.
- **#1498 as a test:** the snapshot list is identical through every node and the cluster URL.

## Docs

- `docs/consumer/pause-and-snapshots.md`: pause, resume, named snapshots, background sync, and what survives (memory on Firecracker, disk on Docker).
- `docs/platform/storage.md`: the data disk (XFS), cache size, replicas, the optional bucket, bandwidth caps, collection.

## Decisions

| # | Question | Recommendation |
| --- | --- | --- |
| **1** | **Where snapshots live** | **Tiered: local cache, R peer copies (default 2), optional bucket.** LAN speed for resume, no hard dependency on S3, and small nodes stay usable. (Bundling MinIO or Garage, or Ceph or NFS, adds a service to run or a single point of failure) |
| **2** | **How background sync finds changes** | **Reflink copies plus extent comparison** on XFS or btrfs. No guest agent, no pause, no full read. A custom block layer with dirty tracking would be more precise but is far more to build |
| **3** | **Sync interval and default** | **1 minute, on by default** for every sandbox; a plan sets the minimum and a sandbox can turn it off |
| 4 | Require XFS or btrfs for the data directory? | Yes, checked by preflight, with `--data-device` to format a spare disk. Without it, a throttled full-read fallback and a console warning |
| 5 | Docker pause: disk-only, or `docker pause` in place? | Disk-only, so it can move nodes and free resources |
| **6** | **Docker sync is file-level, not point-in-time across files. Accept?** | **Yes for 1.0,** documented. Firecracker is the runtime for strict consistency |
| 7 | Chunk format | Fixed 4 MiB, content-addressed, zstd, AES-256-GCM; packed up to 64 MiB for the bucket |
| 8 | Sync's share of the node | Low cgroup weights, 25% of the link, 2 sandboxes at once per node; all settable per cluster |
| 9 | Grace period before collecting unreferenced chunks | 24 hours |

## Not included

- Moving sandboxes between clusters: after 1.0.
- CRIU for Docker memory snapshots: fragile across kernels.
- Memory in background syncs: each memory snapshot pauses the VM.

## Goals

The phase is done when all of these pass:

- [ ] With sync every minute, a sandbox's `fio` and CPU benchmarks stay within 5% of sync off, and sync's memory stays within its buffer pool.
- [ ] After writing 8 MiB, the next sync sends about 8 MiB; after writing nothing, it sends nothing. No two syncs of one sandbox ever overlap.
- [ ] Pause a Firecracker sandbox on node A, wipe A's cache, resume: it comes back on node B with the same ID, URL, files (checksums match) and a still-running background process.
- [ ] The same works with no bucket configured (peers only), and with every peer copy gone (bucket only).
- [ ] Pause takes under 2 s for a sandbox synced within the last minute, recorded beside AerolVM's snapshot, push, delete and restore time.
- [ ] A node with a 2 GiB cache runs and resumes sandboxes with 20 GiB disks.
- [ ] Removing a node brings every chunk back to R copies.
- [ ] The snapshot list matches through every node and the cluster URL, every time.
- [ ] `lewbox node drain --move` empties a node with every sandbox resumed elsewhere.
