# Lewbox runtime

Status: **draft 2026-12-13**, decisions to confirm. Absorbs the former `future/own-runtime.md` (same decisions, now split into phases).

Lewbox on its own sandbox runtime: a self-hosted E2B that installs with one line. This folder is the spec for the `runtime` branch. Each phase in [`phases/`](phases/) is its own plan, built, reviewed and committed on its own (the `delivery` skill), and ends with **Goals** that say when it is done and how to test it.

## Overview

The user's words (2026-12-13):

> "ideally for more control of the sandboxing as aerolvm is causing us some issues with snapshots, slow resolution times, etc. we want barebones for sandboxing we can build on top of."

> "support Docker, Firecracker. Snapshotting support. AerolVM currently we have to: Snapshot sandbox to registry, Delete sandbox, reinstate sandbox from snapshot. If we built this ourselves, we can have full control. We can always include a DNS registry support, exposing ports, etc. and use both agentenv and aerolvm for inspiration on the code."

> "we also need auto-backups of sandboxes optionally, so if a server crashes we dont lose everything. and ensure that any sandbox can be started from any node on a cluster while keeping all its settings, also potentially move a sandbox to another cluster in the future [...] we also can support better limits like E2B where we charge per-second, instead of overall totals."

> "we also want a main orchestrator hosted off-site ideally, so we can manage all clusters, etc. even if a cluster goes down [...] we also want to support no cluster and just single-nodes with same management dashboard. so you can either host the orchestrator on-prem or off-prem"

> "there should also be a runtime install, also a --new-cluster for making a new cluster or --single-node, if no settings are passed there should be an installer form like select options, etc."

Then: no flag for a single node ("if you just dont pass a cluster"), and "keep --runtime and change to --headless": `--runtime` picks Docker or Firecracker, and the install with no dashboard is `--headless`.

Then: "maybe also rename 'orchestrator' to 'dashboard'", and how endpoint URLs work: the [Endpoints](#endpoints) section.

Then: "we shouldn't be dependant on sslip.io, for local development or closed-network", and background syncing "every say 1 minute, one running per-sandbox at a time [...] it shouldnt impact performance of the sandbox [...] ideally the uploading doesn't use the RAM memory": the [Endpoints](#endpoints) section and [phase 06](phases/06-snapshots.md).

Then: "for production/online servers, the requirements are domain with DNS via API support, and for local development (offline/internal networks) we can use the offline mode": the [Requirements by setup](#requirements-by-setup) section.

Then: separate domains for the API and sandboxes ("cluster-1.api.{domain} and the sandboxes use a seperate domain if available [...] e.g. api domain: lewbox.com, sandbox domain: on-compute.run"), and "similar to aerolvm we should have public/private port forwards": the [Endpoints](#endpoints) and [Ports](#ports-public-private-and-token-links) sections.

Then: "tcp ports, tls ports would be useful for game servers, which may be a use case of this. the per-sandbox custom domains are nice too": [phase 09](phases/09-ports-and-domains.md).

Then: "would it be possible to just have {sandbox_domain}:{port}, and the user can assign a custom domain from the sandbox domain [...] and also allow them to assign their own domain to it", and "we should add a dedicated ip pool support too and allow assigning to sandboxes": sandbox names in [phase 09](phases/09-ports-and-domains.md), dedicated IPs in [phase 11](phases/11-dedicated-ips.md).

> "the end goal of the application is: 1 line install: {url}/install.sh (with optional auto-join a cluster or orchestrator) --orchestrator-url={x} --cluster={name} --cluster-token={token} so you run it, joins cluster, and its online. [...] easier to install. kept simple and minimalistic."

Restated: one Go binary, `lewbox`, plays three roles. A machine can run any of them, or all three.

| Role | One per | Does |
| --- | --- | --- |
| **Dashboard** (called the orchestrator on `main`) | Instance (on-site or off-site) | Accounts, workspaces, plans, keys, the portal and console, across every cluster. Never in the sandbox request path |
| **Controller** | Cluster (a region) | The E2B-compatible API, keys, limits, placement, and the catalog of sandboxes and snapshots. Dials out to the dashboard |
| **Node** | Machine | Runs sandboxes in **Docker** or **Firecracker**, snapshots them to the cluster's bucket, and routes their ports |

## The end goal

Every phase moves toward this, and [phase 10](phases/10-release.md) proves it on fresh machines.

```bash
# Single node: the dashboard and a one-machine cluster (in a terminal, the form asks first)
curl -fsSL {url}/install.sh | sh

# Headless: a one-machine cluster with no dashboard, driven by the CLI and the API
curl -fsSL {url}/install.sh | sh -s -- --headless

# Dashboard only: no cluster, for example on an off-site VPS
curl -fsSL {url}/install.sh | sh -s -- --dashboard-only

# New cluster: this server becomes the first server of a new cluster on a dashboard
curl -fsSL {url}/install.sh | sh -s -- \
  --dashboard-url=https://lewbox.example.com --new-cluster=eu-west --cluster-token=lbj_…

# Join a cluster: copied from the console's "Add server" button
curl -fsSL {url}/install.sh | sh -s -- \
  --dashboard-url=https://lewbox.example.com --cluster=eu-west --cluster-token=lbj_…
```

| Mode | Flag | Roles on this machine | Managed with |
| --- | --- | --- | --- |
| Single node | none of the mode flags | dashboard, controller, node | The dashboard on this machine |
| Headless | `--headless` | controller, node | The `lewbox` CLI and the HTTP API. It can join a dashboard later with `lewbox connect` |
| Dashboard only | `--dashboard-only` | dashboard | Itself; clusters join it |
| New cluster | `--new-cluster=<name>` | controller, node | The dashboard at `--dashboard-url` |
| Join | `--cluster=<name>` | node | The dashboard at `--dashboard-url` |

**`--runtime=docker|firecracker|auto`** picks how sandboxes run on this machine and combines with any mode except `--dashboard-only`. `auto`, the default, picks Firecracker when `/dev/kvm` works and Docker otherwise.

- **A cluster token** comes from the console: **New cluster** makes one for a cluster that doesn't exist yet, and **Add server** makes one for an existing cluster. The token is bound to that cluster name. `--new-cluster` refuses if the cluster already has a server, and `--cluster` refuses if it has none, so a pasted line can't land a machine in the wrong place.
- **No mode flag means a single node.** A single node is a cluster of one, so a second machine can still join it later.
- **The installer form.** With no flags at all and a terminal (it reads from `/dev/tty`, so it works through `curl | sh`), `lewbox install` asks:
  1. What to set up: the five modes above, each with a one-line description, with **Single node** selected so Enter accepts it.
  2. Only what that mode needs: dashboard URL, cluster name and token (typed hidden), Docker or Firecracker (what it detected, with a recommended choice), port, and whether to install Docker if it's missing.
  3. A summary of what it will change on the machine, then **Install? [Y/n]**.

  It ends by printing the same install as a one-line command with flags, so it can be repeated on other machines. Any flag given on the command line skips its question. With `--yes`, or with **no terminal** (CI, cloud-init), there's no form: it installs whatever the flags say, which with no flags is a single node.
- **"Online"** means: within a minute of the command finishing, the server shows as healthy in the console, and a sandbox can be placed on it.
- **`{url}`** is wherever the release is published. The dashboard also serves the same `install.sh` at `/install.sh`, so the console's commands point at it.
- **Running it twice is safe.** It upgrades or repairs in place, and never joins twice.
- **`install.sh` stays tiny.** It finds the OS and architecture, downloads `lewbox` with the signed checksum file, verifies both, and runs `lewbox install` with the same flags. All the real work (preflight, Docker or Firecracker, systemd units, joining) is in Go, where it's tested. For anyone who'd rather not pipe a script into a shell, the docs give the same thing in three steps: download, read, run.

## Endpoints

Customers never call the dashboard for sandboxes. **Each cluster has an API domain and a sandbox domain, and any node in the cluster answers for both.** They can be the same domain, but a separate one for sandboxes is recommended (Decision 24).

| URL | Example | What it is | Served by |
| --- | --- | --- | --- |
| Dashboard | `https://lewbox.com` | Portal, console, management API (`/v0`), `/install.sh`, the link | The dashboard |
| `https://api.<cluster>.<API base domain>` | `https://api.cluster-1.lewbox.com` | The E2B REST API: create, list, kill, pause, resume | Any node, which forwards it to the controller |
| `https://<port>-<sandbox id>.<cluster>.<sandbox base domain>` | `https://8080-<id>.cluster-1.on-compute.run` | Sandbox ports and the in-sandbox agent (commands, files) | Any node, which forwards it to the node running that sandbox |

- **How the SDK finds them:** a customer sets `E2B_DOMAIN=cluster-1.lewbox.com`, and the SDK calls `https://api.cluster-1.lewbox.com`. Create and connect responses return `sandbox_domain: "cluster-1.on-compute.run"`, and the SDK builds sandbox URLs from that (checked in the SDK's `sandbox_sync/main.py`). So the API hostname is always `api.<cluster>.<base>`; a form like `cluster-1.api.lewbox.com` would need the deprecated `E2B_API_URL`.
- **Settings:** an **API base domain** and a **sandbox base domain**, set once per instance. Each cluster gets `<cluster>.<base>` on both, and either can be overridden per cluster. Each base domain has its own DNS profile, so they can be on different DNS providers. Set both to the same domain if you only have one.
- **Why a separate sandbox domain:** sandbox pages are customer-controlled and untrusted. On another registrable domain they can't read or set the dashboard's cookies, and phishing reports or blocklists against them don't hit your brand domain (the reason GitHub serves user content from `githubusercontent.com`). The docs also recommend adding the sandbox base domain to the **Public Suffix List** (`*.on-compute.run`), so each sandbox hostname counts as its own site and one sandbox can't set cookies for its neighbours.

- **Spreading requests: DNS round robin.** The controller keeps `api.<cluster>.<API base domain>` and `*.<cluster>.<sandbox base domain>` pointed at every healthy ingress node through the DNS profiles, with a 60 s TTL, and removes a node within a minute of it going unhealthy. HTTP clients try the next address when one doesn't answer. A load balancer or Cloudflare's proxy can sit in front instead; nodes don't care which.
- **Every node runs the edge proxy.** It terminates TLS with two certificates: one for the API hostname (a single name, so ordinary HTTP-01 ACME works) and a wildcard for the sandbox domain (ACME DNS-01 through its DNS profile). It forwards over the cluster network: `api.` to the controller, `<port>-<id>.` to the owning node, or locally when that's itself.
- **Sandboxes aren't balanced per request.** A sandbox lives on one node, so its traffic always ends there. Balancing happens at placement, when the controller picks the least loaded node.
- **When something is down:**
  - controller down: create, list and pause fail, but traffic to running sandboxes keeps flowing, because every node holds the sandbox-to-node map;
  - dashboard down: customers notice nothing;
  - a node down: DNS drops it, the rest keep serving, and its sandboxes come back from backups (phase 07).
- **No domain set** (local development, closed networks): both domains are `<cluster>.lewbox.internal` (`.internal` is reserved for private networks). Every node answers DNS for that zone, and the cluster's **own certificate authority** issues its wildcard certificate (Decisions 15 and 18). On the machine itself, the installer adds a systemd-resolved drop-in that sends `~lewbox.internal` to Lewbox, so the SDK works there with no setup. Other machines add one conditional-forward line to their LAN DNS (router, Pi-hole, dnsmasq, Windows DNS) or `/etc/resolver/lewbox.internal` on macOS, and trust the CA (`lewbox ca export`, then `SSL_CERT_FILE` or `NODE_EXTRA_CA_CERTS`). Nothing depends on a third-party service, and it works fully offline.
- **Why HTTPS even on a LAN:** the E2B SDK always uses `https://api.<domain>` and `https://<port>-<id>.<domain>` for a custom domain (checked in `e2b/connection_config.py`). Its `E2B_API_URL` and `E2B_SANDBOX_URL` overrides are marked deprecated, so Lewbox doesn't rely on them, though the proxy also accepts the SDK's `E2b-Sandbox-Id` and `E2b-Sandbox-Port` headers.
- **Clusters behind NAT:** the link means the dashboard never needs to reach them, but customers do. Ingress nodes need a port forward, or later a tunnel.

### Ports: public, private and token links

Learned from AerolVM's public URLs (its `public-urls` docs), and kept compatible with the E2B SDK:

| Setting | Who can open `<port>-<id>.<sandbox domain>` | How it's set |
| --- | --- | --- |
| **public** | Anyone with the URL | The default, as on E2B |
| **private** | Only requests carrying the sandbox's traffic token (the `E2b-Traffic-Access-Token` header the E2B SDK sends) | E2B's `allowPublicTraffic: false` on create makes every port private |
| **token** | Anyone with a **share link**: a token for that one port, with an expiry, as on AerolVM | Lewbox's port API, CLI or portal |
| **closed** | Nobody: the proxy refuses it | Lewbox's port API; a sandbox can start with every port closed until opened (`ports.default: "closed"`) |

- **Per port, per sandbox.** The setting lives in the controller's sandbox record, so every node's proxy enforces it, and it survives pause, resume and moving nodes. (AerolVM keeps it per node, so an older node can forget it and reopen the port.)
- **Share links:** `https://<port>-<id>.<domain>/?token=…` On the first visit the proxy checks the token (sandbox, port, expiry, not revoked), sets a cookie on that exact hostname (`__Host-` prefix, `HttpOnly`, `Secure`, `SameSite=Lax`) and redirects to the same URL without the token, so it leaves the address bar and history. The proxy strips the cookie and token before the request reaches the app. **Revoke** ends every token and cookie for a sandbox at once.
- **The in-sandbox agent's port** always needs the sandbox's agent token, whatever the setting.
- **Host header:** `maskRequestHost` (per sandbox) rewrites `Host` to a value like `localhost` for dev servers that reject unknown names (Vite, Django's `ALLOWED_HOSTS`).
- **Plans and operators** can set the default (for example, every port private on a cluster for internal tools) and forbid `public`.
- **TCP, UDP and TLS ports, sandbox names and custom domains** are [phase 09](phases/09-ports-and-domains.md). **A dedicated IP per sandbox**, so every port works at its own number (`play.acme.com:25565`), is [phase 11](phases/11-dedicated-ips.md): TCP and UDP carry no hostname, so on shared addresses raw ports need allocated numbers.

## Requirements by setup

| Setup | Domains | DNS | Certificates | For |
| --- | --- | --- | --- | --- |
| **Public, automatic** (recommended) | An API base domain and a sandbox base domain (can be the same), e.g. `lewbox.com` and `on-compute.run` | A DNS profile (provider API) for each: Lewbox keeps `api.<cluster>` and `*.<cluster>` pointed at healthy nodes | Let's Encrypt, issued and renewed automatically (a wildcard for the sandbox domain) | Online production |
| **Public, managed by you** | Your domains | You create the `api.<cluster>` and `*.<cluster>` records, pointing at the ingress nodes or a load balancer | You supply them, or run your own ACME client | A DNS host Lewbox has no API for, or DNS managed centrally |
| **Internal** | `<cluster>.lewbox.internal` for both, or your own internal domains | The nodes answer DNS themselves; your network forwards the zone to them | The cluster's own certificate authority, which clients trust | Local development, homelabs, closed or air-gapped networks, internal production |

- **Why online production needs DNS API access:** the SDK needs a wildcard certificate for `*.<cluster>.<sandbox base domain>`, which Let's Encrypt only issues through DNS-01 challenges, and those write DNS records. The same access lets the controller drop a dead node from DNS within a minute. Without it, both are manual.
- **The dashboard is separate:** one hostname (`lewbox.example.com`) with a plain A record and no wildcard. It gets its certificate through ordinary HTTP-01 ACME, or sits behind an existing reverse proxy, so it never needs a DNS API. An internal dashboard can use the internal CA.
- **Ingress nodes** need public IPs on port 443, or a port forward. Behind NAT, management still works through the link, but customers can't reach sandboxes.
- **DNS providers for 1.0:** Cloudflare, Route 53, DigitalOcean and Hetzner (Decision 21), behind one interface so more can be added.

## Phases

| # | Plan | Adds | Needs | Status |
| --- | --- | --- | --- | --- |
| 01 | [foundation](phases/01-foundation.md) | Go module, `lewbox` with its three roles, `make test`, CI, signed releases, `install.sh` and the installer form | none | draft |
| 02 | [docker-sandboxes](phases/02-docker-sandboxes.md) | Docker runtime, in-sandbox agent, E2B-compatible API: the `--headless` install | 01 | draft |
| 03 | [dashboard](phases/03-dashboard.md) | The dashboard from `main` (accounts, workspaces, plans, keys, portal, console), the link, cluster tokens, the single-node install, `--dashboard-only`, `--new-cluster`, `lewbox connect` | 02 | draft |
| 04 | [clusters](phases/04-clusters.md) | Many nodes, placement, the edge proxy, DNS and TLS, drain and remove; joining with `--cluster`, or `--controller-url` for headless clusters | 03 | draft |
| 05 | [firecracker](phases/05-firecracker.md) | Firecracker runtime with jailer, cgroups and networking, pinned and verified | 04 | draft |
| 06 | [snapshots](phases/06-snapshots.md) | Background disk sync every minute, pause and resume on any node with the same ID, the tiered store (cache, peer copies, optional bucket) | 05 | draft |
| 07 | [backups-and-recovery](phases/07-backups-and-recovery.md) | Crash recovery from the latest sync with fencing, backups and rollback, controller backup | 06 | draft |
| 08 | [usage-and-limits](phases/08-usage-and-limits.md) | Per-second usage, E2B-style limits, allowances | 07 | draft |
| 09 | [ports-and-domains](phases/09-ports-and-domains.md) | TCP and UDP ports (game servers, databases) with stable addresses, TLS ports on 443, source allowlists, sandbox names with SRV records, and custom domains for a port or a whole sandbox | 08 | draft |
| 10 | [release](phases/10-release.md) | The end goal on fresh machines, `lewbox update`, import from a `main` instance, docs, 1.0 | 09 | draft |
| 11 | [dedicated-ips](phases/11-dedicated-ips.md) | IP pools per cluster; workspaces claim addresses and assign them to sandboxes, so every port works at its own number, inbound and outbound, and follows the sandbox across nodes | 10 | draft |

**Next:** confirm the decisions below and in phases 01 and 02. Before 02 starts, measure what's slow on AerolVM today (Decision 9).

## Rules every phase keeps

1. **The install line works at the end of every phase.** Each phase extends `lewbox install`, and its Goals run on a fresh VM with the real `install.sh`, not a dev shortcut.
2. **Service first, two entry points.** Logic lives in service methods. The HTTP API and the CLI call the same method, and the CLI's `--json` output is byte-identical to the API body (the rule from `main`).
3. **The controller is the only source of truth for its cluster.** A list never depends on which node answers ([aerol-ai/microvm#1498](https://github.com/aerol-ai/microvm/issues/1498) must be impossible by design).
4. **Everything outbound.** Nodes dial their controller, and controllers dial the dashboard. Only customer ingress (the edge proxy) is inbound.
5. **Clusters run without the dashboard.** Nothing a customer does in a cluster waits on the dashboard.
6. **Machine rules from `main`:**
   - refuse to run as root;
   - each privileged step is one printed `sudo` command;
   - verify every download against a pinned hash or signed checksums, and run the verified copy;
   - mask secrets in every log line;
   - treat version strings as untrusted;
   - fail closed.
7. **Secrets never reach the bucket or the link.** Environment secrets live sealed in the controller database.
8. **Plain data:** UUIDv7 IDs, UTC times to the millisecond, snake_case JSON, `{"data": [...]}` lists, and the `{"error":{"code","message","details"}}` body.
9. **Standard library first.** Each new dependency is named in its phase's Decisions.
10. **Minimal.** Fewer flags, fewer roles, fewer moving parts. A feature that needs a new daemon or a new port has to say why in its phase.

## What it answers and what it can't

- **It answers:** running E2B-SDK sandboxes on your own servers, from one machine to many clusters; surviving a node crash with backups; managing it all from one dashboard that can live elsewhere.
- **It can't:** keep a sandbox's running processes after a crash (recovery is from the latest disk sync, about a minute old); keep a cluster working if its controller's machine dies before phase 07's controller backup is restored (no high availability, Decision 5); reach a cluster's sandboxes without public ingress to that cluster.

## Decisions that span every phase

| # | Question | Recommendation |
| --- | --- | --- |
| **1** | **Build our own runtime, or adopt AgentENV?** | **Build our own.** AgentENV has one shared API key, a static scheduler, Firecracker only, and 17 open problems in its snapshot path (AENV-001 to 017 on the `experiments/agentenv` branch). AgentENV, AerolVM, E2B's open-source infra and Incus are references. Copy code only after checking its licence |
| **2** | **Language** | **Go** for all three roles. Rust only if the in-sandbox agent misses its memory budget (phase 02) or for a future lazy-restore block layer |
| **3** | **Customer API** | **E2B-compatible only** (the REST API plus the `envd` protocol). Customers on the AerolVM SDK switch to the E2B SDK |
| **4** | **Bring the dashboard over from `main`, or rewrite it?** | **Bring it over** in phase 03 (accounts, sessions, workspaces, plans, keys, events, portal, console, the docs server), minus everything AerolVM. It's built, reviewed and tested. **No AerolVM support on this branch** (replaces the earlier side-by-side idea) |
| 5 | Controller high availability | Not in 1.0. One controller per cluster, its SQLite streamed to the bucket, and a catalog that can be rebuilt from manifests (phase 07) |
| 6 | **A single server: its own mode, or a cluster of one?** | **A cluster of one.** Same code path; growing it is the same install line on a second machine |
| 7 | D24 (no billing) | Keep it. Per-second usage and limits, no charging (phase 08) |
| 8 | D31 (a workspace is in one region) | Keep it for 1.0. Moving a sandbox between clusters is a future plan |
| **9** | **"Slow resolution times": what exactly is slow on AerolVM?** | Measure it before phase 02: sandbox create, URL and DNS resolution, resume. Each phase's Goals then show the new number beside the old one |
| 10 | Use Incus as the runtime? | Reference only. Borrow its snapshot schedule settings, evacuation modes, project limits and join tokens. Don't copy dqlite: losing quorum stops writes |
| 11 | Supported hosts for 1.0 | Ubuntu 24.04 and 26.04 LTS and Debian 13, on amd64 and arm64. Firecracker needs `/dev/kvm`, and Docker works anywhere |
| **12** | **Flag names** | **`--runtime`** means Docker or Firecracker (`docker`, `firecracker` or `auto`). The cluster with no dashboard is **`--headless`**. Mode flags: `--headless`, `--dashboard-only`, `--new-cluster`, `--cluster`; with none of them, a single node (your call, 2026-12-13) |
| **13** | **No flags and no terminal** | **Install a single node.** It's the smallest setup, and it's what "no cluster passed" means. With a terminal and no flags, the form asks first (your call, 2026-12-13) |
| 14 | Can a headless cluster grow without a dashboard? | Yes: `--headless --controller-url=… --cluster-token=…` joins it directly, with a token from `lewbox cluster token create` on the controller (phase 04). A dashboard is the same join, relayed |
| **15** | **Names and certificates when no domain is set** | **`<cluster>.lewbox.internal`, answered by the nodes' own DNS, with a certificate from the cluster's own CA.** Works offline and on closed networks with no third party. (Replaces the earlier `sslip.io` idea: the SDK needs HTTPS for a custom domain, and `sslip.io` is a third party.) A public `--domain` with a DNS profile uses ACME instead |
| 16 | How requests are spread across nodes | DNS round robin over healthy ingress nodes with a 60 s TTL. An external load balancer is supported, not required |
| **17** | **Call the orchestrator the dashboard?** | **Yes,** everywhere on this branch: the role, the flags (`--dashboard-only`, `--dashboard-url`), the docs and the code. `main` keeps "orchestrator", and porting its code in phase 03 renames it (your call, 2026-12-13) |
| 18 | Built-in DNS: standard library or `miekg/dns`? | **Standard library.** It answers only A, AAAA and SOA for its own zone (about 200 lines), so a dependency isn't worth it |
| **19** | **Where snapshots live** | **Tiered: each node's cache, R copies on other nodes (default 2), and an optional bucket** (phase 06). Resume at LAN speed, no hard dependency on S3, and nodes with little disk still work |
| **20** | **Background sync** | **Every minute, one job per sandbox, disk only,** using reflink copies on XFS or btrfs so the sandbox isn't paused or slowed; memory only on pause (phase 06, your call, 2026-12-13) |
| **21** | **DNS providers for 1.0** | **Cloudflare, Route 53, DigitalOcean and Hetzner,** behind one `dns.Provider` interface (records plus the DNS-01 TXT challenge) with a fake for tests, so "DNS via API" isn't "Cloudflare only". More are added on request |
| 22 | Dashboard certificate | HTTP-01 ACME on its own hostname by default, or `--no-tls` behind an existing reverse proxy; no DNS API needed |
| **23** | **API and sandbox domains** | **Two instance settings, an API base domain and a sandbox base domain,** giving `api.<cluster>.<API base>` and `<port>-<id>.<cluster>.<sandbox base>`, each with its own DNS profile and either overridable per cluster. The SDK takes the sandbox domain from `sandbox_domain` in API responses (your call, 2026-12-13) |
| **24** | **A separate sandbox domain: required or recommended?** | **Recommended, not required.** The docs explain the cookie and reputation reasons and the Public Suffix List entry; one domain for both still works |
| **25** | **Ports: which default?** | **Public, as on E2B,** so the E2B SDK's previews work unchanged. `allowPublicTraffic: false` makes every port private. Per-port `token` share links and `closed`, from AerolVM, come through Lewbox's port API. Plans and clusters can change the default and forbid `public` |
| 26 | Where the port settings live | In the controller's sandbox record, enforced by every node's proxy, kept across pause, resume and moves |
| **27** | **TCP, UDP and TLS ports, and custom domains, in 1.0?** | **Yes, as phase 09,** before the release. Game servers are a use case, and they need UDP and addresses that survive moving nodes (your call, 2026-12-13) |
| **28** | **Sandbox names and whole-sandbox custom domains** | **Yes, in phase 09:** `<name>.<cluster>.<sandbox base>` covers web, TLS and allocated TCP and UDP ports, with SRV records; a customer's domain can CNAME to the name. Every port at its own number needs Decision 29 (your call, 2026-12-13) |
| **29** | **Dedicated IP pools** | **Yes, as phase 11, after the 1.0 release:** operators add pools through IP profiles (provider floating IPs, LAN, anchored, routed IPv6); workspaces claim addresses and assign them to sandboxes (your call, 2026-12-13) |

## End state

An operator runs one line on a VPS and gets a dashboard. They run the console's "Add server" line on each machine, and each one is online within a minute. Customers sign in, make a key and point the E2B SDK at their region. Sandboxes pause and resume on any node, backups survive a crash, usage is exact to the second, and the dashboard keeps working when a cluster is down.

## Later, not planned yet

- **Moving a sandbox to another cluster:** needs D31 to change. The manifest format is designed for it from phase 06.
- **Controller high availability:** once one controller is shown to be the bottleneck.
- **Lazy restore** (`userfaultfd` and a block layer), possibly in Rust.
- **Exposing a cluster behind NAT** without public ingress, for example through a Cloudflare Tunnel.
- **Charging for usage,** if D24 changes.
- **GPU sandboxes.**

## When these ship

Each phase moves to `phases/implemented/` with its **As built** section. `AGENTS.md` grows a layout, commands and rules section in phase 01, and the platform and customer docs books arrive with phase 03.
