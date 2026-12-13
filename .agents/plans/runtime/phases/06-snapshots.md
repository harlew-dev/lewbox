# 06 · Snapshots, pause and resume on any node

Status: **draft 2026-12-13**
Needs: [05](05-firecracker.md). Part of: [runtime](../README.md).

## Overview

A sandbox can be paused and resumed later on **any** compatible node with the **same ID**, settings, hostnames and ports. Snapshots are stored in the cluster's bucket as content-addressed chunks plus a manifest, so only what changed is uploaded. Customers can also take named snapshots and start new sandboxes from them. This replaces AerolVM's snapshot, push, delete and restore-as-a-new-sandbox routine.

## Why

On AerolVM:
- a stopped sandbox is pinned to its node;
- archiving it takes three steps;
- restoring it gives a new ID without its environment;
- the snapshot list depends on which node answers (#1498).

This phase fixes all four, and its manifest format is the base for backups (phase 07) and, later, moving between clusters.

## Features

1. **Pause:** capture the sandbox, free its CPU and memory, keep a local copy, upload to the bucket in the background. The E2B SDK's pause works unchanged.
2. **Resume** on the node with the local copy when it has room, otherwise on any compatible node, which downloads what it lacks. Same ID, hostnames and ports.
3. **Firecracker** pauses with memory (processes keep running after resume). **Docker** pauses disk-only (a cold start on resume, said in the response).
4. A memory snapshot that no compatible node can take falls back to its disk, with `"restored_from": "disk"`.
5. **Named snapshots:** `sandbox.snapshot()` makes one; new sandboxes can start from it.
6. **One snapshot list** per workspace from the controller's catalog.
7. **Storage profiles** (S3-compatible, as on `main`) set the cluster's bucket. A cluster without one keeps snapshots on the node that made them, and says so.
8. **Local copy retention** per cluster (`instant`, `1h`, `1d`, `7d`, `never`, as `main`'s D37). A local copy is only removed once its snapshot is durable.
9. Deleting a sandbox or snapshot removes its manifest; chunks nothing references are collected after a grace period.
10. `lewbox node drain --move` empties a node by pausing each sandbox and resuming it elsewhere.

## MVP

Features 1–10. Done when a sandbox paused on one node resumes on another with the same ID and data, and the #1498 scenario can't happen.

## Optional

None.

## Future features

- Moving a sandbox to another cluster: the manifest's `version` and compatibility block are designed for it.
- Lazy restore (boot before everything is downloaded).

## Design

- **Manifest**, at `manifests/<sandbox id>/<snapshot id>.json` in the bucket, written last, after every chunk is uploaded and verified:

  ```json
  {"version": 1, "sandbox": {…settings, no secrets…}, "kind": "pause|user|backup",
   "mode": "memory|disk", "runtime": "firecracker",
   "compat": {"firecracker": "…", "kernel": "…", "cpu_model": "…", "arch": "x86_64"},
   "disk": {"size_bytes": …, "chunks": ["sha256:…"]},
   "memory": {"size_bytes": …, "chunks": ["sha256:…"]},
   "parent": null, "created_at": "…"}
  ```
- **Chunks:** fixed 4 MiB pieces of the disk and memory images, zstd-compressed, encrypted with the cluster key (AES-256-GCM), stored at `chunks/<hash>`. All-zero chunks aren't stored. Unchanged chunks aren't uploaded twice.
- **States:** sandboxes `running ⇄ paused`, plus `pausing` and `resuming`. Snapshots `capturing → local → uploading → durable`, or `failed` (kept locally and retried).
- **Placement on resume:** a node with the local copy, then a compatible node with room. A Docker snapshot only on Docker nodes.
- **Collection:** the controller keeps every manifest's chunk list. A chunk no manifest references for 24 hours is deleted, including chunks from failed uploads.

## API and data changes

- E2B: pause, resume (connect), snapshot create, list and delete, create-from-snapshot.
- Controller tables: `snapshots` (id, sandbox, workspace, kind, mode, state, compat, size, created_at), `chunk_refs` (snapshot, chunk), `local_copies` (snapshot, node).
- Dashboard: snapshot list per workspace through the link (one query), the storage profile and retention settings.

## Security

### The user's notes

None given.

### Risks and how they're avoided

| Risk | Control |
| --- | --- |
| Reading sandbox disks from the bucket | Chunks are encrypted with the cluster key; bucket credentials alone don't reveal them |
| Restoring another workspace's snapshot | The controller checks the snapshot's workspace against the caller's. Other workspaces get 404 |
| Secrets in snapshots | Environment secrets live only in the controller database. Memory snapshots can hold what processes have in memory; the docs say so |
| A half-uploaded snapshot being treated as good | The manifest is written last, after every chunk is verified. A failed upload keeps the previous durable snapshot |
| Collection deleting a chunk still in use | Only chunks unreferenced for 24 h, counted from the catalog in one transaction |

## Tests

- Pause on A, wipe A's local copy, resume on B: same ID, files and checksums; on Firecracker, the same running process.
- Snapshot list: create snapshots through every node; the list is identical through every node and the cluster URL (#1498 as a test).
- Faults: the bucket fails mid-upload (some chunks accepted, then 500s); the previous durable snapshot still restores, and a retry completes.
- No compatible node for a memory snapshot: disk restore with `restored_from: disk`.
- Collection: chunks shared by two snapshots survive deleting one.

## Docs

- `docs/consumer/pause-and-snapshots.md`: pause, resume, named snapshots, what survives (memory on Firecracker, disk on Docker).
- `docs/platform/storage.md`: storage profiles, retention, the bucket layout, collection.

## Decisions

| # | Question | Recommendation |
| --- | --- | --- |
| 1 | Chunk format | Fixed 4 MiB, zstd, AES-256-GCM, content-addressed. No custom block layer in 1.0: restore downloads first |
| 2 | Encrypt chunks | Yes, with the cluster key |
| **3** | **Docker pause: disk-only (cold start on resume), or `docker pause` in place?** | **Disk-only,** so it can move nodes and free resources. In-place freezing pins it to its node |
| 4 | Grace period before collecting unreferenced chunks | 24 hours |

## Not included

- Moving sandboxes between clusters: after 1.0.
- CRIU for Docker memory snapshots: fragile across kernels.

## Goals

The phase is done when all of these pass:

- [ ] Pause a Firecracker sandbox on node A, delete A's local copy, resume it: it comes back on node B with the same ID, URL, files (checksums match) and a still-running background process.
- [ ] Pause and resume a Docker sandbox across nodes: same ID and files, cold start reported.
- [ ] A second pause after writing 8 MiB uploads about 8 MiB of new chunks, not the whole disk.
- [ ] The snapshot list matches through every node and the cluster URL, every time.
- [ ] Cut the bucket mid-upload: the sandbox's previous durable snapshot still resumes, and the retry finishes once the bucket is back.
- [ ] Resume time from the bucket is recorded beside AerolVM's snapshot, push, delete and restore time.
- [ ] `lewbox node drain --move` empties a node with every sandbox resumed elsewhere.
