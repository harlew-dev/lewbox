# 08 · Per-second usage and limits

Status: **draft 2026-12-13**
Needs: [07](07-backups-and-recovery.md). Part of: [runtime](../README.md).

## Overview

Usage is metered to the second from what actually happened (create, pause, resume, resize, kill), not sampled. Limits work as they do on E2B: concurrency, size per sandbox, lifetime, storage and an optional allowance per period. Each controller enforces them on its own, so they hold with the dashboard offline.

## Why

The user's words: "better limits like E2B where we charge per-second, instead of overall totals." On `main`, usage is sampled every 15 s and rolled up hourly, and limits are totals (sandboxes, vCPUs, memory). Per-second records are exact, and they're what any later billing would need. Billing itself stays out (D24).

## Features

1. Nodes record every lifecycle change with a millisecond timestamp and the sandbox's vCPU, memory and disk.
2. The controller turns them into per-second usage per sandbox and workspace: vCPU-seconds, GiB-seconds of memory, sandbox-seconds.
3. Snapshot and backup storage is metered in GiB-seconds from the chunks each workspace references.
4. The dashboard pulls usage over the link with a cursor: never lost, never counted twice.
5. **Plan limits:** concurrent sandboxes, maximum vCPU, memory and disk per sandbox, maximum sandbox lifetime, snapshot and backup storage, minimum sync interval, maximum backups kept.
6. **Allowance (optional per plan):** for example 500 vCPU-hours a month. When it runs out, the workspace's running sandboxes are paused and new ones refused until the next period or a raise.
7. The portal and console show usage to the second, with charts as on `main`, and each limit as a meter.
8. A limit refused returns 429 with the limit's name and value.

## MVP

Features 1–8. Done when a known schedule of sandboxes produces exact usage, and every limit refuses at its value.

## Optional

1. CSV export of usage. Recommended no: a future plan if someone asks.

## Future features

- Charging (prices, invoices, credits): if D24 changes; `main`'s `05-billing.md` has a ledger design.

## Design

- **Events, not samples:** `usage_events` (sandbox, workspace, kind, at, vcpu, memory_mib, disk_mib) appended in the same transaction as the state change.
- **Aggregation:** the controller writes `usage_seconds` per workspace per hour from the events, recomputable at any time from the events.
- **Pulling:** the dashboard asks for events after its cursor over the link and stores them idempotently by event ID.
- **Enforcement:** limits are checked in the same transaction as placement. The allowance is checked against the controller's own totals, so it holds offline.
- **Clock:** node timestamps are corrected by the controller's clock on receipt; events are ordered per sandbox.

## API and data changes

- Controller tables: `usage_events`, `usage_seconds`, workspace allowance state.
- Dashboard: usage tables in seconds (replacing the hourly rollups ported from `main`), plan limit fields.
- Portal and console: usage pages and limit meters.

## Security

### The user's notes

None given.

### Risks and how they're avoided

| Risk | Control |
| --- | --- |
| Usage escaping metering after a crash | Events are written with the state change, in one transaction; recovery replays from the controller's database |
| Bypassing limits with concurrent creates | Checks and reservations in one SQL transaction (the invariant-in-SQL rule from `main`) |
| One workspace seeing another's usage | Usage is scoped by workspace in every query; tests check it |

## Tests

- A scripted schedule (create, 90 s, pause, 60 s, resume, 30 s, kill) gives exactly 120 sandbox-seconds and the matching vCPU and GiB-seconds.
- Pull twice, and with the link cut mid-pull: no duplicates, no gaps.
- Each limit refuses at its value with 429, including under 20 concurrent creates.
- An exhausted allowance pauses running sandboxes and refuses new ones; a raise lets them resume.

## Docs

- `docs/consumer/usage-and-limits.md`.
- `docs/platform/plans.md`: every limit and the allowance.

## Decisions

| # | Question | Recommendation |
| --- | --- | --- |
| **1** | **When an allowance runs out: pause, or kill?** | **Pause.** Nothing is lost, and raising the allowance resumes work |
| 2 | Paused sandboxes and usage | Paused sandboxes count only storage, as on E2B |
| 3 | Build Optional 1 (CSV export)? | No |

## Not included

- Prices, invoices and payment (D24).

## Goals

The phase is done when all of these pass:

- [ ] The scripted schedule produces exactly the expected vCPU-seconds, GiB-seconds and sandbox-seconds in the portal and the API.
- [ ] With the dashboard stopped for 10 minutes of activity, every second is there after it returns, and nothing is double-counted.
- [ ] Every plan limit refuses at its value with 429 naming the limit, including under 20 concurrent creates.
- [ ] An exhausted allowance pauses the workspace's sandboxes within 5 s and refuses new ones; raising it allows resume.
- [ ] Snapshot and backup storage shows in usage and counts against its limit.
