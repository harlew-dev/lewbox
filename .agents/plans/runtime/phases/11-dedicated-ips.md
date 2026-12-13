# 11 · Dedicated IP pools

Status: **draft 2026-12-13**
Needs: [10](10-release.md) (built on phase 09's ports and names). Part of: [runtime](../README.md).

## Overview

An operator gives a cluster a **pool of public IP addresses** (IPv4 and IPv6). A workspace can claim one and **assign it to a sandbox**. Every port then works at its own number on that address (`play.acme.com:25565`, not an allocated port), inbound and, optionally, outbound. The address stays with the sandbox through pause, resume and moving nodes, and with the workspace when it's moved to another sandbox.

The user's words (2026-12-13):

> "we should add a dedicated ip pool support too and allow assigning to sandboxes."

## Why

TCP and UDP carry no hostname, so on shared ingress addresses each sandbox's raw ports need allocated numbers (phase 09). Game servers, mail-like protocols, VoIP and anything that hard-codes its port need the real number, and some (game master-server lists, IP allowlists at the far end) also need outbound traffic to come from the same address. An address per sandbox is the only way to get both.

## Features

1. **IP pools** per cluster: the operator adds addresses or ranges (IPv4 and IPv6), and how they reach the nodes (an **IP profile**, see Design).
2. **Claiming:** a workspace claims an address from the pool (portal, API or CLI). It belongs to the workspace until released, like a cloud provider's reserved IP. Plans cap how many.
3. **Assigning** a claimed address to a sandbox, and moving it to another sandbox of the same workspace and cluster.
4. **Every port at its own number** on that address, inbound. What's open is still set per port (phase 09 protocols, visibility and allowlists), with an "all TCP and UDP ports" option that requires an allowlist or explicit consent.
5. **Outbound from the same address** (optional per sandbox): the sandbox's internet traffic leaves from its dedicated address.
6. **The address follows the sandbox:** pause, resume, moving nodes and crash recovery keep it working, with a gap of a few seconds while it moves.
7. **DNS:** the sandbox's name (phase 09) gets A and AAAA records for its dedicated address, so `myserver.<cluster>.<sandbox base>:25565` and a CNAMEd customer domain both reach the real port.
8. **Usage:** address-seconds held are metered with phase 08's per-second usage.
9. The console shows each pool, who holds each address and where it's currently attached; the portal shows a workspace's addresses.

## MVP

Features 1–9. Done when a Minecraft server on a dedicated address answers on `:25565` and keeps the address through a move to another node.

## Optional

None.

## Future features

- **BGP announcement** of a cluster's own address range, for operators with their own network and autonomous system number.
- **Reverse DNS (PTR)** per dedicated address, where the provider's API allows it.

## Design

### How an address reaches a node: IP profiles

An IP profile says how the cluster moves an address between nodes. Its credentials are sealed like DNS profiles.

| Kind | For | How an address moves |
| --- | --- | --- |
| **Provider floating IPs** | Hetzner floating IPs, DigitalOcean reserved IPs, AWS Elastic IPs, Vultr reserved IPs | The controller calls the provider's API to reassign the address to a node (seconds) |
| **Shared network (LAN)** | On-site servers on one network segment | The new node adds the address and announces it (gratuitous ARP for IPv4, unsolicited neighbour advertisement for IPv6) |
| **Anchored** | Additional addresses that a provider routes to one fixed server | The address stays on its anchor node, which forwards over the cluster network to wherever the sandbox runs (one extra hop) |
| **Routed IPv6 prefix** | A prefix routed to the cluster (or one per node) | Each sandbox gets an address from the prefix; a move reannounces it, or anchors it as above when the prefix is per node |

### Floating: the address follows the sandbox (preferred)

1. Placement prefers keeping a sandbox on the node that holds its address. When it must move, the controller reassigns the address to the new node through the IP profile, then starts the sandbox there.
2. On the node: the address is added to the host interface, and nftables forwards every allowed port (TCP and UDP) at its own number to the sandbox. Outbound, if enabled, SNATs the sandbox's traffic to the address.
3. No extra hop in either direction, so latency is the same as the node's own address.

### Anchored: the address stays put

The anchor node DNATs allowed ports to the owning node over the cluster network. Outbound from the dedicated address goes back through the anchor (policy routing over a tunnel between the two nodes). If the anchor node dies, its addresses are down until it returns, unless the provider can re-route them; the console says which addresses have no failover.

### Crash recovery

When a node is unreachable (phase 07), its floating addresses are moved to the nodes where its sandboxes are recovered, in the same step. Fencing (placement generations) stops the returning node from answering on an address it no longer holds: it drops addresses whose generation is stale before bringing its interface rules up.

## API and data changes

- Operator: `POST /v0/clusters/{cluster}/ip-pools` (addresses or ranges, the IP profile), `GET`, `DELETE` (refused while any address is claimed). IP profiles: create, test (move a test address and back), delete.
- Workspace: `POST /ips` (claim, from a cluster's pool, `ipv4` or `ipv6`), `GET /ips`, `DELETE /ips/{ip}` (release), `PUT /sandboxes/{id}/ip` (assign, with `egress: true|false`), `DELETE /sandboxes/{id}/ip` (unassign).
- Ports on a sandbox with a dedicated address: `PUT /sandboxes/{id}/ports/{port}` with `protocol: tcp|udp` opens that exact number; `ports.all: true` with `allow` opens every port.
- Controller tables: `ip_pools`, `ip_addresses` (address, pool, workspace, sandbox, holder node, generation, egress), `ip_profiles` (sealed credentials).
- Plan limits: dedicated IPv4 and IPv6 addresses per workspace.
- Events: `ip.claimed`, `ip.released`, `ip.assigned`, `ip.moved`, `ip.move_failed`.

## Security

### The user's notes

None given.

### Risks and how they're avoided

| Risk | Control |
| --- | --- |
| A sandbox's outbound traffic ruining an address's reputation (spam, scans), which then passes to the next workspace | Outbound port 25 blocked by default; egress rate limits; a released address is held for 7 days before reuse; operators can retire an address |
| Two nodes answering on the same address after a partition | The address carries the placement generation; a node drops stale addresses before configuring interfaces; LAN moves announce only after the old holder is fenced or unreachable past the grace period |
| Every port open to the internet by mistake | "All ports" requires an allowlist or explicit consent; the default is per-port opening as in phase 09 |
| IP profile credentials leaking | Sealed with the cluster keyring, never sent to nodes; only the controller calls the provider |
| Floods against a dedicated address | Per-address packet and connection limits in nftables; an address can be detached instantly |

## Tests

- Fakes for each provider API, and the LAN and anchored modes in the dev cluster.
- A Minecraft (TCP 25565) and a UDP game server on a dedicated IPv4 address: reachable at their own ports; reachable again within 10 s of a move to another node; outbound traffic seen from the dedicated address when egress is on.
- IPv6 from a routed prefix, the same checks.
- Crash: power off the holding node; the address moves with the recovered sandbox, and the old node never answers on it after returning.
- Anchored: traffic reaches a sandbox on another node; the console flags no failover.
- Claim, assign, move to another sandbox, release; plan caps refuse with 429; a released address isn't reissued for 7 days.

## Docs

- `docs/consumer/dedicated-ips.md`: claiming, assigning, opening ports, outbound, DNS.
- `docs/platform/ip-pools.md`: IP profiles per provider, LAN setups, anchored addresses, failover limits, abuse handling.

## Decisions

| # | Question | Recommendation |
| --- | --- | --- |
| **1** | **Who holds an address: the workspace or the sandbox?** | **The workspace,** like a cloud reserved IP: it survives deleting a sandbox and can move to another. Released addresses wait 7 days before reuse |
| **2** | **How addresses move** | **Floating where the provider supports it** (Hetzner, DigitalOcean, AWS, Vultr), LAN announcements on-site, anchored as the fallback, each through an IP profile |
| 3 | Outbound from the dedicated address | Optional per sandbox, off by default; port 25 blocked unless the operator allows it |
| 4 | "All ports" open | Allowed only with an allowlist or an explicit acknowledgement |
| 5 | Before or after the 1.0 release? | After (phase 11), so 1.0 isn't held up by provider integrations; phase 09's names and allocated ports cover most cases until then |
| 6 | Provider APIs for 1.0 of this phase | Hetzner, DigitalOcean, AWS and Vultr, behind one `ipprofile.Provider` interface with a fake |

## Not included

- BGP and running your own autonomous system: future.
- Load balancing one dedicated address across several sandboxes.
- Leasing addresses from a third party; the operator brings their own.

## Goals

The phase is done when all of these pass:

- [ ] An operator adds a pool through a provider IP profile; a workspace claims an address and assigns it to a sandbox from the portal.
- [ ] A Minecraft server answers on `<dedicated address>:25565` and on `myserver.<cluster>.<sandbox base>:25565`, and a UDP game server on its own port.
- [ ] Pause and resume the sandbox on another node: it's reachable on the same address and ports within 10 s.
- [ ] With outbound on, the sandbox's outbound connections come from its dedicated address.
- [ ] Power off the holding node: the address comes back with the recovered sandbox, and the old node never answers on it after returning.
- [ ] The same works with IPv6 from a routed prefix, and in LAN mode on the dev cluster; anchored addresses work and show "no failover".
- [ ] Plan caps refuse with 429; a released address isn't handed out again for 7 days.
