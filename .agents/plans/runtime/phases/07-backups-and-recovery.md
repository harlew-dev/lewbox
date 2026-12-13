# 07 · Backups and crash recovery

Status: **draft 2026-12-13**
Needs: [06](06-snapshots.md). Part of: [runtime](../README.md).

## Overview

If a node crashes, the cluster brings its sandboxes back on other nodes **on its own**, from each sandbox's latest background sync (phase 06), so about a minute of work is lost. Sandboxes can also keep **backups**: sync points saved for longer (for example hourly for a day) to roll back to. The controller backs up its own database too, so losing the controller's machine doesn't lose the cluster.

## Why

The user's words: "so if a server crashes we dont lose everything". Phase 06's background sync already keeps a recent copy of every disk on other nodes (and the bucket). This phase turns that copy into automatic recovery, adds longer-lived restore points, and covers the controller's own machine.

## Features

1. **Crash recovery:** a node silent for 60 s is unreachable. Its sandboxes become `lost` and are fenced. Each one is restored on another node from its latest durable sync (a cold boot: running processes are lost).
2. **Backups (optional per sandbox):** a policy keeps chosen sync points longer, for example `{every: "1h", keep: 24}`. Plans cap how many are kept. A sandbox can be restored to any of them as a new sandbox, or rolled back in place.
3. The API, portal and console say which sync or backup each recovered sandbox came from and how old it was, and which sandboxes couldn't be recovered (sync turned off).
4. **Controller backup:** the controller's SQLite file is streamed to the peers and the bucket continuously.
5. **Controller restore:** `lewbox install --restore-controller` with a cluster token on a new or existing machine restores the database and takes over as controller; nodes reconnect.
6. **Catalog rebuild** from the stored manifests, as a last resort if the database backup is lost.

## MVP

Features 1–6. Done when killing a node, and separately the controller's machine, loses only about a minute of work.

## Optional

None.

## Future features

- Controller high availability: after 1.0.
- Keeping processes across a crash (memory in backups): not planned. Each memory snapshot pauses the VM.

## Design

- **Recovery point:** the latest manifest of kind `sync` that's durable (R peer copies, or the bucket). Its age is the data lost, about the sync interval plus the time to send it.
- **Backups are kept syncs:** a backup policy marks some sync manifests `kind: backup` with an expiry, instead of letting the next sync replace them. No extra disk work, since the chunks are shared with later syncs.
- **Rollback:** restore a backup's manifest onto a new placement generation, with the same ID (in place) or a new one (as a copy).
- **Fencing:** a restored sandbox gets a new placement generation. The crashed node, if it returns, kills its stale copy before serving anything.
- **Controller backup:** WAL-based streaming of the SQLite file (as Litestream does), written in Go inside the controller, to R peers and the bucket, restorable to a point in time.

## API and data changes

- Sandbox option: `backup: {every, keep}`. Endpoints to list a sandbox's backups, restore one as a copy, or roll back.
- Sandbox field: `recovered_from` (manifest ID, kind and time).
- Events: `node.unreachable`, `sandbox.recovered`, `sandbox.lost`, `sandbox.rolled_back`.
- Plan limits: maximum backups kept, minimum backup interval.

## Security

### The user's notes

None given.

### Risks and how they're avoided

| Risk | Control |
| --- | --- |
| A sandbox running twice after recovery | Generation-based fencing; tested with a partitioned node that comes back |
| Credentials kept in backups after being deleted (AENV-004) | Environment secrets never touch disks. The docs say files written to the disk are in its syncs and backups, and a scratch path that's never synced is available |
| A restored controller taking over a cluster it shouldn't | Restore needs a valid cluster token, and the dashboard moves the cluster's identity to the new machine, revoking the old one |
| A false "node dead" restoring a sandbox that's still running | Fencing stops the old copy as soon as its node reconnects |
| Rolling back another workspace's sandbox | Backups are scoped to the sandbox's workspace; others get 404 |

## Tests

- Power off a node mid-run: every sandbox with sync on runs elsewhere within 2 minutes, with data from its last durable sync (no more than about 2 minutes old). Sandboxes with sync off show as lost.
- Power off a node mid-sync: the previous sync still restores.
- Partition a node past 60 s and bring it back: its copies are killed, never served.
- A backup policy keeps exactly its points; rollback in place and restore as a copy both match the backup's checksums.
- Destroy the controller's machine: restore from peers, then from the bucket; nodes reconnect; the catalog loses at most a few seconds.
- Catalog rebuild from manifests after deleting the database backup.

## Docs

- `docs/consumer/backups.md`: what's recovered after a crash, backups and rollback.
- `docs/platform/recovery.md`: node and controller failures, restoring a controller, rebuilding the catalog.

## Decisions

| # | Question | Recommendation |
| --- | --- | --- |
| **1** | **Recovery from the latest background sync (about a minute old), cold boot** | **Yes.** Memory isn't kept across a crash |
| 2 | Crash recovery: automatic or by hand? | Automatic after 60 s, with fencing |
| 3 | Default backup policy | None; sync alone gives crash recovery. A workspace or plan can turn backups on by default |
| 4 | Where the controller's database is backed up | R peers and the bucket, by the controller itself (not a separate Litestream install) |

## Not included

- Keeping processes across a crash.
- Several controllers at once.

## Goals

The phase is done when all of these pass:

- [ ] Power off a node: within 2 minutes every sandbox on it with sync on is running on another node with the same ID and URL, and its data is no more than 2 minutes old. The portal shows how old each one's recovery point was.
- [ ] The powered-off node, started again, kills its old copies, and none is reachable.
- [ ] A sandbox with `backup: {every: "1h", keep: 24}` has at most 24 backups; rolling back restores a backup's exact files.
- [ ] Destroy the controller's machine and run the restore install line on another: the cluster comes back with its catalog, and running sandboxes on other nodes keep running throughout.
- [ ] With the database backup deleted, the catalog is rebuilt from the stored manifests.
