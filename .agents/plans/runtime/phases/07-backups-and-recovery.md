# 07 · Backups and crash recovery

Status: **draft 2026-12-13**
Needs: [06](06-snapshots.md). Part of: [runtime](../README.md).

## Overview

A sandbox can have optional automatic backups. If its node crashes, the cluster brings it back on another node from its latest backup on its own. The controller backs up its own database too, so losing the controller's machine doesn't lose the cluster.

## Why

The user's words: "so if a server crashes we dont lose everything". Without backups, a node crash loses every sandbox on it, and losing the controller's machine loses the cluster's catalog.

## Features

1. **Backup policy per sandbox:** off, or `{interval, keep}` (for example every 15 minutes, keep 4). Plans cap the interval and how many are kept.
2. **A backup** is disk-only and crash-consistent: the agent freezes the filesystem for a moment, the node copies the disk, unfreezes, then uploads only the changed chunks.
3. **Crash recovery:** a node silent for 60 s is unreachable. Its sandboxes become `lost` and are fenced. Each one with a backup is restored on another node from its latest backup (cold boot).
4. The API, portal and console say which backup each recovered sandbox came from, and which sandboxes were lost with no backup.
5. **Controller backup:** the controller's SQLite file is streamed to the bucket continuously.
6. **Controller restore:** `lewbox install --restore-controller` with the cluster token on a new machine restores the database from the bucket and takes over as controller; nodes reconnect.
7. **Catalog rebuild** from the bucket's manifests, as a last resort if the database backup is lost.

## MVP

Features 1–7. Done when killing a node and, separately, the controller's machine loses only work since the last backup.

## Optional

None.

## Future features

- Controller high availability: after 1.0.
- Memory backups (keeping processes across a crash): not planned; too large and slow to take often.

## Design

- **Backup step:** `fsfreeze -f /`, a reflink copy of the disk image (or a plain copy when the filesystem can't), `fsfreeze -u`, then chunk and upload the copy as a `backup` snapshot. The freeze is held only for the copy.
- **Retention:** the newest `keep` backups per sandbox stay; older manifests are deleted and their chunks collected.
- **Fencing:** a restored sandbox gets a new placement generation; the crashed node, if it returns, kills its stale copy before serving anything.
- **Controller backup:** WAL-based streaming of the SQLite file to `controller/` in the bucket (as Litestream does), restored to a point in time.

## API and data changes

- Sandbox create option and update: `backup: {interval, keep}`.
- Sandbox fields: `recovered_from` (backup ID and time).
- Events: `node.unreachable`, `sandbox.recovered`, `sandbox.lost`.
- Plan limits: minimum backup interval, maximum backups kept.

## Security

### The user's notes

None given.

### Risks and how they're avoided

| Risk | Control |
| --- | --- |
| A sandbox running twice after recovery | Generation-based fencing; tested with a partitioned node that comes back |
| Credentials kept in backups after being deleted (AENV-004) | Environment secrets never touch disk images. The docs say that files written to the disk are in its backups, and the agent offers a scratch volume that's never backed up |
| A restored controller taking over a cluster it shouldn't | Restore needs a valid cluster token, and the dashboard moves the cluster's identity to the new machine, revoking the old one |
| A false "node dead" restoring a sandbox that's still running | Fencing makes the old copy stop as soon as its node reconnects |

## Tests

- Kill a node mid-run (power off the VM): sandboxes with backups run elsewhere within 2 minutes, data up to their last backup; sandboxes without backups show as lost.
- Kill a node mid-backup: the previous backup still restores.
- Partition a node past 60 s and bring it back: its copies are killed, never served.
- Destroy the controller's machine: restore on a new machine from the bucket; nodes reconnect; nothing in the catalog is lost beyond the last few seconds.
- Catalog rebuild from manifests after deleting the database backup.

## Docs

- `docs/consumer/backups.md`: turning backups on, what a recovered sandbox has and hasn't kept.
- `docs/platform/recovery.md`: node and controller failures, restoring a controller, rebuilding the catalog.

## Decisions

| # | Question | Recommendation |
| --- | --- | --- |
| **1** | **Backups: disk-only or with memory?** | **Disk-only.** Small and quick; a recovered sandbox cold boots |
| 2 | Crash recovery: automatic or by hand? | Automatic after 60 s, with fencing |
| 3 | Default backup policy | Off; a workspace or plan can turn it on by default |
| 4 | How the controller's database is backed up | Continuous streaming to the bucket, written in Go as part of the controller (not a separate Litestream install) |

## Not included

- Keeping processes across a crash.
- Several controllers at once.

## Goals

The phase is done when all of these pass:

- [ ] A sandbox with `backup: {interval: 5m, keep: 3}` has at most 3 backups at any time, and each backup's freeze is under 1 s.
- [ ] Power off a node: within 2 minutes every sandbox on it with a backup is running on another node with its last backup's data, keeping its ID and URL. The portal shows when each backup was taken.
- [ ] The powered-off node, started again, kills its old copies, and none is reachable.
- [ ] Destroy the controller's machine, run the restore install line on a new one: the cluster comes back with its catalog, and running sandboxes on other nodes keep running throughout.
- [ ] With the database backup deleted, the catalog is rebuilt from the bucket's manifests.
