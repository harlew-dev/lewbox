# 03 · The dashboard, the link and the install line

Status: **draft 2026-12-13**
Needs: [02](02-docker-sandboxes.md). Part of: [runtime](../README.md).

## Overview

The dashboard comes over from `main` (where it is called the orchestrator), minus AerolVM: accounts, sessions, workspaces, plans, keys, events, the portal and the console. Controllers connect to it over the **link**, an outbound connection, so it can run on-site or off-site. This phase makes every install mode in the README real: the single node, `--dashboard-only`, `--new-cluster` and `--cluster` (for one-machine clusters here; more machines in phase 04).

## Why

The user wants one dashboard for every cluster, hosted wherever they like, and a cluster that joins with one line. `main`'s dashboard is built and tested, so it's brought over rather than rewritten (README Decision 4). What's new is how it reaches clusters: on `main`, Lewbox calls each cluster's `admin_url`, which an off-site dashboard can't do for clusters behind NAT.

## Features

1. The dashboard from `main`, without AerolVM: accounts, sign-up modes, setup links, access tokens, workspaces and members, plans, API keys, events (audit), rate limits, CSRF and fresh proof, the portal and console, the docs books.
2. **Cluster tokens:** the console's "Add server" (and `lewbox cluster token create <cluster>`) shows the full install line with a token bound to that cluster.
3. **New clusters and joining:** the console's **New cluster** shows `install.sh --dashboard-url=… --new-cluster=<name> --cluster-token=…`, which makes this machine the cluster's controller and a node. **Add server** shows the same with `--cluster=<name>`. `--new-cluster` refuses if the cluster already has a server; `--cluster` refuses if it has none.
4. **The link:** each controller keeps one outbound WebSocket to the dashboard, authenticated with a key made on the machine at enrollment, and reconnects with backoff.
5. **Down the link:** workspaces, plans and limits, key hashes and revocations, sandbox actions and settings, each with a per-cluster sequence number, applied in order and acknowledged.
6. **Up the link:** node health and capacity, sandbox changes and events. The dashboard mirrors them without polling.
7. **Offline both ways:** a cluster keeps serving with the dashboard down; changes queue and show as **pending**. With a cluster down, the console shows it **stale** and refuses its sandbox actions.
8. **Install modes:** no mode flag gives a single node (all three roles, one cluster called `local`); `--dashboard-only` gives the dashboard alone.
8a. **`lewbox connect`** attaches a `--headless` cluster to a dashboard later, with a New cluster token, keeping its sandboxes and keys.
9. **Keys** move from the CLI-only phase 02 version to workspace keys made in the portal, minted for the workspace's region and pushed to its controller.
10. The dashboard serves `/install.sh`, so the console's install lines point at it.
11. **Basic plan limits** from `main` (concurrent sandboxes, vCPUs, memory), enforced by the controller from the pushed plan.

## MVP

Features 1–11. Done when an off-site dashboard and an on-site one-machine cluster with no inbound management port work together through the install line.

## Optional

None; every feature is needed for the end goal.

## Future features

- Many nodes per cluster: [phase 04](04-clusters.md).
- Per-second usage and E2B-style limits: [phase 08](08-usage-and-limits.md).
- Importing a `main` instance's accounts: [phase 10](10-release.md).

## Design

- **What comes from `main`:** the service layer, HTTP API, CLI, web app, migrations and tests for the features above, copied at a named `main` commit. Removed: `internal/aerolvm`, archives, AerolVM install and update, region smoke scripts. Every copied area keeps its tests passing.
- **Enrollment flow:**
  1. The operator clicks **New cluster** (or **Add server** on an existing one) in the console, which makes a cluster token (prefix `lbj_`, expiring, revocable) bound to the cluster name.
  2. On the machine, `lewbox install` posts the token and a new public key to `POST /v0/link/enroll`.
  3. The dashboard checks the token, that the name matches, and that `--new-cluster` names a cluster with no server yet (or `--cluster` one that has a controller). It answers with the machine's role, and for a node, the controller's address.
  4. The controller opens the link at `GET /v0/link` (WebSocket), signing its handshake with its key.
- **Link frames:** `{seq, type, body}` down, `{ack}` and reports up. The dashboard stores a queue per cluster; the controller stores the last applied `seq`.
- **The dashboard's database** keeps `main`'s tables, with clusters gaining: public key, role assignments, last seen, last applied sequence and a change queue.

## API and data changes

- `POST /v0/link/enroll` (public, rate-limited, token in the body), `GET /v0/link` (enrolled clusters only).
- `POST /v0/clusters/{cluster}/tokens`, `GET` and `DELETE` (instance admin): cluster tokens.
- `GET /install.sh` (public).
- Tables: `cluster_tokens` (hash, cluster, expires_at, revoked_at, uses), `cluster_link_queue`, columns on `clusters`.
- Events: `cluster.token_created`, `cluster.enrolled`, `cluster.link_lost`, `cluster.link_restored` (named with `naming`).

## Security

### The user's notes

None given.

### Risks and how they're avoided

| Risk | Control |
| --- | --- |
| A leaked cluster token | Expiry (24 h default), revocation, one-line visibility of every join in the console and events. A joined node can be removed |
| A fake cluster connecting | Only enrolled public keys open the link. The console can revoke a cluster's identity, which drops the link at once |
| A compromised dashboard taking over every site | The link carries management operations only: no shell, no file access, no host commands. Installs and upgrades run on the machine |
| A compromised cluster attacking others | Each link is scoped to its cluster: reports about another cluster's workspaces or sandboxes are refused |
| A key revoked while a cluster is offline | Shown as pending with its time; applied first on reconnect (Decision 3) |
| Everything `main` already guards (sessions, CSRF, rate limits, enumeration) | Its tests come over with the code and must pass unchanged |

## Tests

- `main`'s dashboard tests, minus AerolVM, pass.
- Enrollment: right token and cluster joins; wrong cluster, expired, revoked or reused-after-limit tokens are refused.
- The link: cut it mid-change; changes apply once and in order on reconnect. A revoked identity is refused. A report about another cluster's sandbox is refused.
- Offline: with the dashboard stopped, SDK calls keep working; with the cluster stopped, the console shows it stale and refuses its sandbox actions.
- Screenshots: "Add server" dialog, stale and pending states (light, dark, desktop, phone).

## Docs

- The docs books come over from `main`, with AerolVM pages removed and the install pages rewritten around the install modes and the form.
- `docs/platform/off-site-dashboard.md`: public HTTPS, backups of its database, what happens when either side is down.

## Decisions

| # | Question | Recommendation |
| --- | --- | --- |
| **1** | **Cluster tokens: single-use or reusable?** | **Reusable until they expire (24 h default) or are revoked,** so one copied line adds many servers. Each join is listed and audited |
| 2 | Link transport | One WebSocket over HTTPS: works through ordinary reverse proxies with no extra port |
| 3 | **Key revocations while a cluster is offline** | **Accept the gap, show it as pending,** apply it first on reconnect. Short-lived keys would break long-running customer apps |
| 4 | Sandbox actions on an unreachable cluster | Refuse with 503 and the stale time; don't queue a kill the customer can't see happen |
| 5 | Link authentication | A signed handshake with the machine's ed25519 key. Works whether or not a proxy terminates TLS in front of the dashboard |
| 6 | Which `main` commit to copy from | The latest commit on `main` when the phase starts, recorded in As built |

## Not included

- AerolVM clusters on this branch (README Decision 4).
- Relaying customers' sandbox traffic through the dashboard: it would put it in the request path.
- Several dashboards per cluster.

## Goals

The phase is done when all of these pass:

- [ ] `main`'s ported tests pass, and `make test` and the web checks pass.
- [ ] `curl -fsSL {url}/install.sh | sh -s -- --dashboard-only` on a fresh VPS gives a working console at its address.
- [ ] The console's "Add server" line, run on a fresh VM behind NAT with **no inbound ports open**, prints the machine's role, and the cluster shows healthy in the console within 60 s.
- [ ] A customer signs in, makes a key in the portal, and the E2B SDK runs a sandbox on that cluster. The sandbox shows in the portal and the console.
- [ ] The plain `curl -fsSL {url}/install.sh | sh -s -- --yes` gives a single node: console, a cluster called `local`, and a working SDK key, on one machine.
- [ ] Stop the dashboard: the SDK keeps working. Revoke a key meanwhile: it shows pending, and the key stops working within 10 s of the dashboard coming back.
- [ ] Stop the cluster: the console shows it stale with the time, refuses its sandbox actions, and everything else works.
- [ ] A wrong `--cluster`, an expired token and a revoked token are each refused with a clear message, and nothing is installed as a service.
- [ ] The console's **New cluster** line on a fresh VM creates the cluster with that machine as its controller; running it on a second machine is refused (the cluster already has a server).
- [ ] `lewbox connect` attaches a `--headless` machine from phase 02 to the dashboard, and its existing sandboxes and keys show in the console.
