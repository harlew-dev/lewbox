# 04 · Clusters: many nodes, placement and ingress

Status: **draft 2026-12-13**
Needs: [03](03-dashboard.md). Part of: [runtime](../README.md).

## Overview

A cluster grows past one machine: the same "Add server" line run on more machines adds nodes. The controller places sandboxes across them, an edge proxy on every node routes sandbox traffic and ports to the right node over HTTPS, and nodes can be drained and removed.

## Why

One machine is a toy for a resold service. This is the step from "a server" to "a region", and the step where the controller and node get a network boundary between them. It's also where the cluster's public address, DNS and certificates come in.

## Features

1. Later machines joining a cluster become nodes, with `--cluster` through a dashboard, or for a `--headless` cluster, `--headless --controller-url=… --cluster-token=…` with a token from `lewbox cluster token create` on the controller. Nodes dial the controller over mutual TLS with a certificate issued at enrollment.
2. Nodes report capacity (CPU, memory, disk, runtimes, labels) every 5 s.
3. **Placement:** matching runtime, then labels, then the least loaded node that fits, with resources reserved in the same transaction as the decision.
4. **Edge proxy** on every node, serving the [endpoints](../README.md#endpoints): `api.<cluster>.<API base domain>` is forwarded to the controller, and `<port>-<sandbox id>.<cluster>.<sandbox base domain>` (ports and the agent's `envd` traffic) to the node that owns the sandbox, from a sandbox-to-node map the controller pushes. Port settings travel with the map, so every node enforces them.
5. **DNS and TLS:** every node answers DNS for the cluster's zones (`<cluster>.lewbox.internal` by default for both), pointing at healthy ingress nodes, and serves the cluster CA's certificates. With public base domains and DNS profiles (Cloudflare, Route 53, DigitalOcean or Hetzner, README Decision 21), the controller instead keeps `api.<cluster>.<API base>` and `*.<cluster>.<sandbox base>` in public DNS, each through its own domain's profile, and gets certificates through ACME: HTTP-01 or DNS-01 for the API name, DNS-01 for the sandbox wildcard. The API returns the cluster's sandbox domain as `sandbox_domain`.
6. **Drain:** no new placements on the node. Its running sandboxes are listed, and the operator kills them or waits (moving them needs phase 06).
7. **Remove:** a drained node leaves the cluster, and its certificate is revoked.
8. The console shows each node's health, capacity and sandboxes, as `main`'s Servers pages do.

## MVP

Features 1–8. Done when a three-node cluster serves sandboxes on every node, reached through any node's address over HTTPS.

## Optional

None.

## Future features

- Moving sandboxes off a draining node: [phase 06](06-snapshots.md), with pause and resume.
- Placement preferring a node that holds a snapshot locally: phase 06.
- Placement scripts (like Incus's): after 1.0, if labels aren't enough.

## Design

- **Node connection:** the node dials `controller:7443` (cluster-internal) over mutual TLS and keeps a stream open; the controller sends commands down it. Nodes in a cluster must reach the controller and each other on the cluster network (the proxy forwards node to node).
- **Controller address:** the controller reports its cluster-internal address over the link; the dashboard gives it to joining nodes.
- **Placement** is one SQL transaction: choose the node, insert the reservation, set the sandbox's node.
- **Edge proxy:** in the node process. TLS ends there with the wildcard certificate, which the controller distributes to nodes over the stream.
- **Fencing starts here:** each placement has a generation number. A node runs only what the controller currently assigns it at that generation, and kills anything else it finds after a reconnect.

## API and data changes

- Controller tables: `nodes` (id, name, address, cert serial, runtimes, labels, capacity, last_seen, state), `reservations`. `sandboxes` gains node and generation.
- Dashboard: node list, drain and remove actions, sent down the link.
- CLI: `lewbox node list|drain|remove`.
- Config: the instance's API and sandbox base domains (README Decision 23), each with its DNS profile, and per-cluster overrides, set in the console.
- DNS profiles: a `dns.Provider` interface (list, upsert and delete records; the DNS-01 TXT challenge), with Cloudflare, Route 53, DigitalOcean and Hetzner implementations and a fake for tests. Each profile is tested on save, as on `main` (write and delete a TXT record).

## Security

### The user's notes

None given.

### Risks and how they're avoided

| Risk | Control |
| --- | --- |
| A rogue machine joining as a node | Cluster tokens (phase 03), then a per-node certificate. Removal revokes it |
| A sandbox reaching the controller's or another node's internal port | Egress rules drop the cluster network for sandboxes; the internal port accepts only node certificates |
| Traffic for one workspace's sandbox reaching another's | The proxy routes by sandbox ID, and private ports check the sandbox's access token |
| DNS records pointing at a removed node | The controller rewrites records on every membership change, and deletes only records it created |
| A sandbox running on two nodes after a partition | Generation-based fencing |

## Tests

- Placement: fills nodes by free resources, honours runtime and labels, never over-reserves under concurrent creates.
- Proxy: a request to any node reaches the owning node's sandbox; a killed sandbox answers 404 from every node.
- Fencing: a partitioned node that comes back kills its stale sandboxes.
- DNS with the Cloudflare fake: records follow joins, drains and removals.
- A three-node cluster built with the real install line in the dev test bed.

## Docs

- `docs/platform/clusters.md`: adding servers, the cluster network, domains and DNS profiles, draining and removing.

## Decisions

| # | Question | Recommendation |
| --- | --- | --- |
| 1 | Heartbeat interval and when a node counts as unreachable | Every 5 s; unreachable after 60 s (the same window phase 07's crash recovery uses) |
| 2 | Is every node an ingress? | Yes by default; a node label `ingress=false` takes it out of DNS |
| 3 | Without a DNS profile | The built-in DNS and cluster CA (README Decision 15). With a public domain but no DNS profile, the operator manages the records and supplies a certificate |

## Not included

- Moving running sandboxes between nodes: phase 06 (pause and resume) is the mechanism.
- Controller high availability (README Decision 5).

## Goals

The phase is done when all of these pass:

- [ ] Running the console's "Add server" line on two more fresh VMs gives a three-node cluster, all healthy within 60 s of each command.
- [ ] A `--headless` cluster grows to two nodes with `--controller-url` and a token from `lewbox cluster token create`, with no dashboard anywhere.
- [ ] 30 sandboxes created through the SDK spread across all three nodes, and none is over-reserved.
- [ ] With a DNS profile for each of the four providers, records follow joins and removals, and `https://<port>-<id>.<domain>` reaches a web server inside a sandbox with a valid certificate, through any node.
- [ ] With the API base domain and the sandbox base domain on different domains (and different DNS providers), the E2B SDK with only `E2B_DOMAIN=<cluster>.<API base>` reaches `api.` there and its sandbox ports under `<cluster>.<sandbox base>`.
- [ ] A port's visibility set through one node is enforced by every node, and still holds after the sandbox is paused and resumed on another node.
- [ ] `https://api.<domain>` answers through every node, including nodes that aren't the controller.
- [ ] Stop the controller: running sandboxes stay reachable through every node, and creates fail with a clear error until it's back.
- [ ] Stop an ingress node: it's out of DNS within 60 s, and SDK calls keep working.
- [ ] On a network with no internet access, a three-node cluster with no domain serves the SDK on another machine after one conditional-forward line and trusting the cluster CA.
- [ ] Draining a node stops new placements on it; removing it takes it out of DNS and revokes its certificate.
- [ ] Partition a node for 90 s and bring it back: its sandboxes are fenced, and none runs twice.
- [ ] The console shows every node's health, capacity and sandboxes.
