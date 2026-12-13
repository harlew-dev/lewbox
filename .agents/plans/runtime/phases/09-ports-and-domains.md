# 09 · TCP, UDP and TLS ports, and custom domains

Status: **draft 2026-12-13**
Needs: [08](08-usage-and-limits.md) (and the edge proxy from [04](04-clusters.md), moves from [06](06-snapshots.md)). Part of: [runtime](../README.md).

## Overview

Sandboxes can serve more than websites. A **TCP** or **UDP** port gives a game server, database or MQTT broker a stable `host:port` address. A **TLS** port shares 443 and is routed by name. A **custom domain** puts a sandbox's web app on a name the customer owns, such as `play.acme.com`, with a certificate issued for them. All of it keeps working when a sandbox is paused and resumed on another node.

The user's words (2026-12-13):

> "tcp ports, tls ports would be useful for game servers, which may be a use case of this. the per-sandbox custom domains are nice too"

Learned from AerolVM's `tcp-ports` and `custom-domains` docs. Added beyond it: UDP (most real-time games use it), addresses that survive moving nodes, and source-address allowlists.

## Why

The HTTP ports from phases 02 and 04 cover web apps. Game servers (UDP or TCP), databases, SSH, MQTT and gRPC without HTTP need raw ports. On AerolVM:
- a TCP port is tied to one server's host port;
- there's no UDP;
- custom domains and TCP or TLS ports can't be combined on one sandbox.

## Features

1. **TCP ports:** a sandbox port gets a cluster address `tcp://<cluster>.<sandbox base domain>:<public port>`. The public port comes from the cluster's range (default 20000–29999) and **stays the same when the sandbox moves nodes**.
2. **UDP ports:** the same, for `udp://`. Game servers, voice and QUIC work.
3. **TLS ports:** `tls://<port>-<id>.<cluster>.<sandbox base domain>:443`, routed by the name the client sends (SNI). TLS ends at the proxy with the cluster's certificate, and the service gets plain TCP. For clients that start with TLS from the first byte.
4. **Source allowlists** per TCP, UDP or TLS port: a list of addresses or ranges (for example, only your matchmaker, or your office). Everything else is dropped before it reaches the sandbox.
5. **Direct addresses (optional per port):** `tcp://` or `udp://` straight to the owning node's public address, for the lowest latency. The address changes if the sandbox moves; the API and an event say so.
6. **Custom domains:** attach `play.acme.com` to a sandbox port. Ownership is proven with a TXT record (`_lewbox-verify.play.acme.com`, with a value unique to the workspace). The name points at the cluster with a CNAME (or A records for a root domain). The certificate is issued when the domain is attached, not on the first visit.
7. **Custom domains move with the sandbox:** the certificate and route are held by the controller and served by every ingress node, so pause, resume and moving nodes don't break them.
8. **Limits:** plans cap TCP, UDP and TLS ports per sandbox and per workspace, and custom domains per workspace. Operators can turn each feature off per cluster.
9. **Usage:** bytes in and out per TCP, UDP and TLS port are recorded with the per-second usage from phase 08.
10. Ports and domains show in the portal per sandbox, with their addresses, allowlists, verification state and certificate expiry.

## MVP

Features 1–10. Done when a game server in a sandbox keeps its `udp://` and `tcp://` addresses across a move to another node, and a custom domain serves HTTPS from the moment it's attached.

## Optional

1. **Port-range reservations per workspace** (a workspace always gets the same public ports). Recommended no: a future feature if game hosts ask for it.

## Future features

- A wildcard custom domain per workspace (`*.acme.com`), which needs the customer to delegate DNS.
- Protocol-aware game features (player counts, query ports): out of scope for a sandbox platform.

## Design

### TCP and UDP: one address for the whole cluster

- **Allocation:** the controller gives each TCP or UDP port a free public port from the cluster's range, in the same transaction as recording it. The number belongs to the sandbox for its whole life, through pauses and moves.
- **Forwarding in the kernel:** every ingress node has an nftables rule for each allocated port that forwards (DNAT) to the owning node, and the owning node forwards on to the sandbox. Conntrack handles UDP flows and TCP connections. No user-space copying, so latency and throughput stay close to native. Rules travel with the controller's sandbox map (phase 04), so a move rewrites them on every node within seconds.
- **The address:** `<cluster>.<sandbox base domain>` resolves to the healthy ingress nodes (DNS round robin), and the port is the allocated one. An existing connection survives as long as its ingress node stays up. A new connection after a move reaches the new node.
- **Direct mode:** the address is the owning node's public IP and the same port, one hop fewer, for latency-sensitive games. It changes when the sandbox moves.
- **Allowlists** are nftables sets checked before forwarding, so blocked traffic never reaches the cluster network.

### TLS ports

The edge proxy (phase 04) already terminates TLS on 443 for HTTP. For a port marked `tls`, it forwards the decrypted byte stream instead of parsing HTTP. One protocol per port: a port is `http`, `tls`, `tcp` or `udp`. Client certificates (mutual TLS) end at the proxy, so services that need them use a TCP port.

### Custom domains

1. **Verify:** the customer adds `_lewbox-verify.<name>` TXT `lewbox-verify=<workspace token>`. The controller checks it through public DNS. The record belongs to the workspace, so it can be reused across sandboxes, and no other workspace can claim the name.
2. **Point:** a CNAME to `ingress.<cluster>.<sandbox base domain>`, which follows the healthy ingress nodes. A root domain needs A records for the ingress addresses (or the DNS provider's ALIAS or flattening). The console warns that A records go stale when nodes change.
3. **Attach:** `PUT /sandboxes/{id}/domains/{name}` with a target port. The controller issues the certificate with ACME HTTP-01 (any node answers the challenge, from tokens the controller pushes) before reporting the domain as ready.
4. **Serve:** every ingress node gets the certificate and route with the sandbox map. The port's visibility still applies: a `token` or `private` port behind a custom domain still needs its token.
5. **Renew** 30 days before expiry. **Remove** on detach or when the sandbox is deleted.
6. **Uniqueness:** a name is attached to one sandbox in one cluster at a time. The dashboard enforces this across clusters over the link.

## API and data changes

- Ports: `PUT /sandboxes/{id}/ports/{port}` gains `protocol` (`http`, `tls`, `tcp`, `udp`), `allow` (CIDRs) and `direct` (bool), and returns the address. CLI: `lewbox port set … --protocol udp --allow 203.0.113.0/24`.
- Domains: `GET /domains/verification` (the workspace's TXT value), `PUT /sandboxes/{id}/domains/{name}` (with a port), `GET` and `DELETE` the same, and `GET /domains/target` (the CNAME target). CLI: `lewbox domain add|list|remove`.
- Controller tables: `sandbox_ports` gains protocol, public port, allowlist and direct; `port_allocations` (cluster port, sandbox, protocol), `custom_domains` (name, workspace, sandbox, port, state, cert expiry).
- Cluster settings: the TCP and UDP port range, whether TCP, UDP, TLS and custom domains are enabled.
- Plan limits: raw ports per sandbox and per workspace, custom domains per workspace.
- Events: `port.opened`, `port.closed`, `domain.attached`, `domain.removed`, `domain.cert_failed`.
- Installer: opens the cluster's port range in the host firewall on ingress nodes (one printed `sudo` step), and preflight checks it isn't in use.

## Security

### The user's notes

None given.

### Risks and how they're avoided

| Risk | Control |
| --- | --- |
| Raw ports are open to the whole internet | Off by default per cluster, capped by plan, and every port can have an allowlist. The docs say the service must protect itself |
| UDP reflection and amplification attacks from sandboxes | Egress UDP rate limits per sandbox; spoofed sources are dropped (reverse-path filtering on the sandbox interfaces) |
| Floods against a game server hurting other sandboxes | Per-port connection and packet-rate limits in nftables; a port can be closed instantly |
| Claiming someone else's domain | The TXT record carries a value unique to the workspace; a name is held by one sandbox at a time; a lost verification detaches the domain after a grace period |
| Abusing ACME (issuing certificates for names that don't point here) | Certificates are only requested after verification and after the name resolves to the cluster; per-workspace issuance limits |
| Port numbers colliding after a move | Ports are allocated cluster-wide by the controller in one transaction; a node never picks its own |
| Stale forwarding rules sending traffic to a sandbox's old node | Rules carry the placement generation; a node drops rules for a generation it no longer owns (phase 04 fencing) |

## Tests

- TCP: a Postgres in a sandbox, reached with `psql` at its cluster address through every ingress node; same address after pausing and resuming on another node.
- UDP: a UDP echo server and a real game server (for example a Minecraft Bedrock server) reached at the cluster address; packet loss and added latency under load measured against direct mode.
- TLS: `openssl s_client -servername …` reaches a plain-TCP service; a client without SNI is refused.
- Allowlists: an address outside the list gets no response; one inside connects.
- Custom domains: a test domain verified, attached and serving HTTPS immediately; still serving after a move; refused for another workspace; detached on sandbox delete; renewal with a short-lived test certificate.
- Limits: each cap refuses with 429 at its value.

## Docs

- `docs/consumer/tcp-udp-tls-ports.md`: which protocol to pick, addresses, allowlists, direct mode, game-server examples.
- `docs/consumer/custom-domains.md`: verify, point, attach, root domains, troubleshooting.
- `docs/platform/ports-and-domains.md`: the port range, firewall, turning features on, limits, abuse handling.

## Decisions

| # | Question | Recommendation |
| --- | --- | --- |
| **1** | **TCP and UDP addresses: through any ingress node, or straight to the owning node?** | **Through any ingress node by default,** with the same port kept across moves; **direct mode per port** for the lowest latency, documented as changing on moves |
| **2** | **UDP in 1.0?** | **Yes.** Most game servers need it, and the kernel forwarding handles it the same way as TCP |
| 3 | How traffic is forwarded | nftables DNAT in the kernel, not a user-space proxy |
| 4 | Default port range | 20000–29999 per cluster, settable |
| **5** | **Raw ports and custom domains on by default?** | **Off per cluster** until the operator turns them on; plans then cap them |
| 6 | When a custom domain's certificate is issued | At attach time after verification, so the first visitor never waits and names that don't point here never get one |
| 7 | Custom domains in internal setups | Supported with the cluster CA, skipping public verification; clients must trust the CA |
| 8 | Build Optional 1 (port reservations per workspace)? | No: future, if game hosts ask |

## Not included

- Load balancing one public port across several sandboxes: a sandbox port maps to one sandbox.
- Game-specific features (matchmaking, player queries).
- Wildcard custom domains: future.

## Goals

The phase is done when all of these pass:

- [ ] A game server in a sandbox is reachable at `udp://<cluster>.<sandbox base>:<port>` and `tcp://…:<port>` through every ingress node, and keeps **the same address** after the sandbox is paused and resumed on another node.
- [ ] Through an ingress node, UDP adds under 1 ms of latency on the cluster network compared with direct mode, and a 1 Gbit/s stream loses no packets.
- [ ] A TLS port on 443 serves a plain-TCP service to `openssl s_client -servername <name>`.
- [ ] An address outside a port's allowlist gets nothing back; an address inside connects.
- [ ] A custom domain goes from TXT record to serving HTTPS with a valid certificate without the first visitor waiting, still serves after the sandbox moves nodes, and can't be attached by another workspace.
- [ ] With the feature off on a cluster, raw ports and custom domains are refused with a clear error, and plan caps refuse with 429 at their values.
- [ ] Bytes in and out per raw port show in the workspace's usage.
