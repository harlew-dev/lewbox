# 10 · Release 1.0: the end goal on fresh machines

Status: **draft 2026-12-13**
Needs: [09](09-ports-and-domains.md). Part of: [runtime](../README.md).

## Overview

Prove the end goal from the [README](../README.md#the-end-goal) on fresh machines, end to end, and make it maintainable: upgrades with `lewbox update`, importing a `main` instance's accounts, complete docs, and a 1.0 release through the `release` skill.

## Why

Each phase proved its own part. This one proves the whole promise: run one line, the machine joins and it's online. It also has to keep working the next month, which means upgrades, and give existing `main` operators a way across.

## Features

1. **End-to-end on fresh VMs:** every install mode and the form, a two-cluster setup with an off-site dashboard, with Docker and Firecracker nodes.
2. **`lewbox update`:** upgrades a machine to a newer release (verified as on install), one node at a time. Controllers and nodes accept the previous minor version's link and node protocol, so a cluster can be upgraded node by node. Rollback restores the previous binary.
3. **Console "Update" for a cluster** shows which machines are behind and the line to run on each. Upgrades still run on the machine, never pushed (phase 03's rule).
4. **Import from a `main` instance:** `lewbox import --from=<main lewbox.db>` brings accounts, workspaces, members, plans and events. AerolVM keys and sandboxes can't move; customers make new keys, and the import says so.
5. **Docs** complete for both books, checked against the running product.
6. A **1.0 release** through the `release` skill.

## MVP

Features 1–6. Done when the Goals below pass on fresh machines with the published 1.0 artifacts.

## Optional

None.

## Future features

- Upgrades pushed from the console (with the machine's consent): not planned; it breaks the "management only over the link" rule.

## Design

- **Protocol versions:** the link and node streams carry a protocol version. A controller supports its own and the previous minor version, so mixed versions work during an upgrade. Anything else is refused with a message naming the version to install.
- **Update:** the same download and verification as `install.sh`, the old binary kept for rollback, a health check after restart, automatic rollback when it fails.
- **Import:** reads `main`'s SQLite file read-only, maps its tables, and skips AerolVM-bound rows (keys, sandboxes, snapshots, archives) with a report of what was skipped.

## API and data changes

- `lewbox update [--version]`, `lewbox update --rollback`, `lewbox import --from`.
- Nodes and controllers report their version; the console shows who's behind.

## Security

### The user's notes

None given.

### Risks and how they're avoided

| Risk | Control |
| --- | --- |
| A tampered update | Same signed-checksum verification as the install |
| A bad release taking a cluster down | One node at a time, a health check after each, automatic rollback |
| An import leaking AerolVM secrets | AerolVM tokens and admin secrets are never imported |

## Tests

- The full end-goal run on fresh VMs, in CI where it can be (Docker nodes) and on a KVM host for Firecracker.
- Upgrade a mixed cluster from the previous release node by node with sandboxes running; roll one back.
- Import a copy of a real `main` database (with personal data removed) and sign in as an imported user.

## Docs

- Both books complete and reviewed against the product: install, clusters, runtimes, storage, backups and recovery, plans and limits, off-site dashboard, upgrades, moving from `main`.
- `README.md` drops its "in development" note.

## Decisions

| # | Question | Recommendation |
| --- | --- | --- |
| 1 | Version compatibility window | The current and previous minor version |
| 2 | What the import brings | Accounts, workspaces, members, plans, settings, events. Not keys, sandboxes or snapshots |

## Not included

- Pushed or automatic upgrades.
- Migrating sandboxes from AerolVM clusters.

## Goals

The 1.0 end goal is met when all of these pass on fresh machines with the published release:

- [ ] `curl -fsSL {url}/install.sh | sh -s -- --dashboard-only` on a fresh VPS gives a console over HTTPS.
- [ ] For two clusters, the console's "Add server" line run on 3 fresh machines each (one cluster Firecracker, one Docker, all behind NAT with no inbound management port) has every machine online in the console within 60 s of its command finishing.
- [ ] A customer signs up, makes a key, and the E2B SDK runs, pauses and resumes a sandbox in each region, with the same ID after resume on another node.
- [ ] A game server in a sandbox keeps its `udp://` and `tcp://` addresses, and a web app its custom domain, across a pause and resume on another node.
- [ ] Powering off a node loses only about a minute of work: each sandbox comes back from its latest background sync.
- [ ] Stopping the dashboard doesn't interrupt any customer; restarting it shows every second of usage.
- [ ] `curl -fsSL {url}/install.sh | sh` on one fresh machine, accepting the form's defaults, gives a single node, and the E2B SDK works against it within 5 minutes of starting.
- [ ] `curl -fsSL {url}/install.sh | sh -s -- --headless` gives a cluster with no dashboard that the CLI and the E2B SDK drive.
- [ ] `lewbox update` moves every machine to a newer release with sandboxes running and no customer errors.
- [ ] Create, URL resolution and resume times are recorded beside AerolVM's (README Decision 9) and are faster.
- [ ] The release follows the `release` skill, and the docs books match the product.
