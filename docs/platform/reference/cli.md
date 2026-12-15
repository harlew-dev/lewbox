---
title: CLI reference
description: Every lewbox command, its flags, and what it does.
order: 1
section: Reference
---

`lewbox <noun> <verb> [args] [flags]`. Nouns also work in the plural (`nodes`, `clusters`, `users`, `tokens`, `orgs`, `members`, `admin-keys`, `keys`, `plans`, `subscriptions`, `regions`), and `list` has the alias `ls`; `remove` has `rm` and `delete`. Commands that take an `ID|NAME` accept either.

***

## Global flags

These work on every command.

| Flag | Env | |
|---|---|---|
| `--context NAME` | `LEWBOX_CONTEXT` | Use this saved sign-in |
| `--api-url URL` | `LEWBOX_API_URL` | Talk to this dashboard (token from `LEWBOX_TOKEN` or a saved context) |
| `--org ID\|SLUG` | `LEWBOX_ORG` | The organization `member`, `admin-key` and `key` commands act on. Default: the context's, from `lewbox org use`; with an API key, its own |
| `--json` | `LEWBOX_OUTPUT=json` | Print JSON, byte-identical to the API. On automatically when output isn't a terminal |
| `-y`, `--yes` | | Skip confirmations. Required outside a terminal for commands that ask: `install`, `update`, and every `remove`/`disable` |
| `--db PATH` | `LEWBOX_DB` | The dashboard database, in local mode. Default `~/.local/share/lewbox/lewbox.db` |
| `--keyring PATH` | `LEWBOX_KEYRING_FILE` | The keyring, in local mode. Default `keyring.key` next to the database |

How a command picks its dashboard: [Sign in](../accounts/sign-in.md#which-dashboard-a-command-uses).

Commands that delete, remove or revoke print one confirmation line in text mode, built from the name you typed, such as `Deleted sandbox key ci-runner.`, `Removed node node-a.`, `Revoked access token ci.` or `Enabled user alice@example.com.`. With `--json` they print nothing at all, matching the API's empty `204` body.

***

## List flags

The `list` commands that grow (accounts, organizations, members, keys, tokens, setup links, nodes, sandboxes and snapshots) take these flags. They are the API's `page`, `per_page`, `q` and `sort`, and `--json` is byte-identical to the API body.

| Flag | |
|---|---|
| `--search Q` | Case-insensitive search of the columns the list documents. `%`, `_` and `\` are literal; at most 100 characters |
| `--sort KEY` | One of the list's sort keys; `-` reverses it, such as `--sort -created` |
| `--page N` | The page to show, 1–10 000. Default 1 |
| `--per-page N` | Rows per page, 1–100. Default 20 |

Every filter flag (`--status`, `--region`, `--role`, `--kind`, `--plan`, `--organization`) takes a comma list, such as `--status started,stopped`; at most 50 values. An unknown value is an error naming the flag.

In text mode the last line is the page summary, written to stderr: `Page 2 of 7 · 131 sandboxes`. `--json` never prints it. The sort keys, search columns and filter values for each list are in the [HTTP API reference](http-api.md#lists).

***

## Getting started

### `lewbox version`

Prints the CLI version: the release tag for a downloaded release or `go install …@<tag>`, and `dev` for a build from a checkout that didn't set `VERSION`.

### `lewbox status [--check]`

Shows the context, mode (local or remote), API URL, health, signed-in account and version. `--check` exits 1 when the dashboard isn't healthy or, in remote mode, you aren't signed in. Use it in scripts.

### `lewbox health`

Calls `GET /v0/health`. It reports ready only when the database answers too, so it fails while the dashboard can't reach its data.

### `lewbox completion bash|zsh|fish|powershell`

Prints a shell completion script.

***

## Sign-in

### `lewbox login [URL]`

Signs in and saves a context, then makes it current. Prompts for email and password on a terminal.

| Flag | |
|---|---|
| `--email EMAIL` | The account's email |
| `--password-stdin` | Read the password from stdin |
| `--token` | Save a token instead of signing in: an [access token](../accounts/access-tokens.md) (`lbp_…`) or an organization's API key (`lba_…`). On its own it reads the token from stdin, or asks for it without echo on a terminal. `--token=TOKEN` also works, with a warning that it stays in your shell history; `--token TOKEN` with a space is refused (exit 2). With an API key, its organization becomes the context's default. `--key-stdin` is an older name for `--token` on its own |
| `--context-name NAME` | Save it under this name. Default: the URL's host |

The URL defaults to `--api-url`. The output never contains the token. `--token` can't be combined with `--email` or `--password-stdin`.

### `lewbox logout [--all]`

Ends the session on the server and deletes the saved token, for the current context or (with `--all`) every context. A context saved with `--token` has no session: `logout` only deletes the saved token and says that the token still works until it expires or is revoked.

### `lewbox whoami`

The signed-in account, how you're signed in (`session`, `access_token`, `admin_key` or `local`), and the context. With an access token it also shows the token.

### `lewbox token create NAME [--expires-in DUR | --never-expires] [--user EMAIL] [--current-password-file PATH]`

Creates an [access token](../accounts/access-tokens.md) and prints its `lbp_…` token, once. The token acts as the account, with its rights: an instance admin's token can run every operator command. `--expires-in` takes `30d`, `720h` and so on, from 1 hour to 3650 days; the default is `90d`. Any account can create its own tokens, but not while signed in with a token. A remote dashboard also asks for your **current password**: the CLI prompts without echo on a terminal, or reads its first line from `--current-password-file`. Local mode needs none. `--user` names another account (instance admins only); it is required in local mode, which has no account. Aliases: `tokens`, `access-token`, `access-tokens`.

### `lewbox token list [--user EMAIL] [--status LIST]` · `lewbox token revoke ID|NAME [--user EMAIL]`

Lists the account's tokens, revoked ones included, with their status and last use; or revokes one at once. `--user` works as for `create`; `--status` keeps `active`, `expired` or `revoked` ones. Takes the [list flags](#list-flags); sort by `-created`, `name` or `expires`.

### `lewbox context list|use NAME|remove NAME`

Lists saved contexts (the current one is marked `*`), switches to one, or forgets one and its token. The built-in `local` context can't be removed.

***

## Dashboard

### `lewbox dashboard serve`

Runs the dashboard in the foreground. `lewbox serve` is a shortcut for this command. Bare `lewbox dashboard` prints its help. `lewbox orchestrator` still works as an alias, with a warning, until v0.10.0 (see the [Lewbox releases](https://github.com/harlew-dev/lewbox/releases)).

| Flag | Env | Default | |
|---|---|---|---|
| `--port N` | `LEWBOX_PORT` | `8080` | Listen on every interface on this port |
| `--listen ADDR` | `LEWBOX_LISTEN` | `127.0.0.1:8080` | The whole listen address, such as `:8080` for every interface. Not with `--port` |
| `--check-interval D` | `LEWBOX_CHECK_INTERVAL` | `1m` | How often to check every cluster. `0` turns it off |
| `--sync-interval D` | `LEWBOX_SYNC_INTERVAL` | `15s` | How often to mirror sandboxes, meter usage and push quotas. `0` turns it off; also caps the gap charged after an outage at twice this value |
| `--archive-interval D` | `LEWBOX_ARCHIVE_INTERVAL` | `5s` | How often to archive stopped sandboxes on archive clusters and advance their pushes. `0` turns it off |
| `--audit-retention D` | `LEWBOX_AUDIT_RETENTION` | `90d` | How long the audit trail is kept: `90d`, `12h`, or `forever`/`0` for every event |
| `--limit-workspaces-per-hour N` | `LEWBOX_LIMIT_WORKSPACES_PER_HOUR` | `5` | How many workspaces one account may create per hour. Instance admins and local mode are exempt. `0` turns it off |
| `--limit-sandbox-keys-per-hour N` | `LEWBOX_LIMIT_SANDBOX_KEYS_PER_HOUR` | `100` | How many sandbox keys one workspace may create per hour. `0` turns it off |
| `--limit-admin-keys-per-hour N` | `LEWBOX_LIMIT_ADMIN_KEYS_PER_HOUR` | `100` | How many management (admin) keys one workspace may create per hour. `0` turns it off |
| `--cookie-secure MODE` | `LEWBOX_COOKIE_SECURE` | `auto` | `auto` or `always`. `always` marks browser session cookies `Secure`, for a TLS proxy that does not set `X-Forwarded-Proto` |
| `--trusted-origin ORIGIN` | `LEWBOX_TRUSTED_ORIGINS` | | Extra origin the CSRF check accepts, repeatable (env: comma-separated) |
| `--trusted-proxy CIDR` | `LEWBOX_TRUSTED_PROXIES` | | Trust `X-Forwarded-For` from this proxy network for the client IP, repeatable (env: comma-separated). Behind Caddy on the same host: `127.0.0.1/32` |

With none of `--port`, `--listen`, `LEWBOX_PORT` or `LEWBOX_LISTEN`, it listens on `127.0.0.1:8080` only. On any other address it prints `Warning: serving plain HTTP on …` at startup, unless `--trusted-proxy` is set.

`LEWBOX_BOOTSTRAP_ADMIN_EMAIL` with `LEWBOX_BOOTSTRAP_ADMIN_PASSWORD` (or `…_PASSWORD_FILE`) creates the first instance admin when there are no accounts. See [Run the dashboard](../setup/run-the-dashboard.md).

### `lewbox dashboard status`

Checks the dashboard on this machine (same `--port`/`--listen` as `serve`) and prints whether it's listening, healthy, and its version.

***

## On a machine

These change the machine they run on. They refuse to run as root and use `sudo` for each privileged step, printing it first. [What Lewbox changes on a machine](what-lewbox-changes.md) lists every step.

### `lewbox install`

Checks the machine and installs AerolVM with its own installer, verified by checksum. Asks to confirm before installing, `[Y/n]`: Enter installs (`--yes` skips the question, and is required outside a terminal).

```bash
lewbox install                                   # local mode
lewbox install --public-host 10.0.0.5            # IP mode, no TLS
lewbox install --domain eu.api.example.com --dns-profile cf-prod
lewbox install --domain eu.api.example.com --dns-api-token-stdin < token
lewbox install --public-host 10.0.0.5 --dry-run  # print, change nothing
lewbox install --public-host 10.0.0.5 -- --lb-health-port 8081   # pass flags to install.sh
```

| Flag | Default | |
|---|---|---|
| `--mode local\|public-host\|domain` | `local`, unless `--domain` or `--public-host` is set | How the node is reached |
| `--public-host HOST` | | IP mode: customers reach `http://HOST:21212` |
| `--domain DOMAIN` | | Domain mode with wildcard TLS through Cloudflare DNS |
| `--dns-profile NAME` | | Domain mode: use this [DNS profile](../clusters/dns-profiles.md)'s token and ACME email. Must contain `--domain` |
| `--dns-api-token-stdin` | | Read the Cloudflare token from stdin. One of this and `--dns-profile` is required with `--domain` |
| `--acme-email EMAIL` | | Let's Encrypt contact for domain mode |
| `--runtime docker\|firecracker` | `docker` | Firecracker needs `/dev/kvm` and a non-local mode. For one machine, use `--public-host 127.0.0.1` |
| `--name NAME` | short hostname | The node name |
| `--aerolvm-version TAG` | [the pinned version](configuration.md#pinned-aerolvm-version) | Another AerolVM version (warns: untested). `latest` for the newest |
| `--from DIR` | `LEWBOX_AEROLVM_FROM` | Use AerolVM release files from `DIR/<tag>/` instead of GitHub |
| `--dry-run` | | Run the checks and print every command, changing nothing |

Outside local mode, AerolVM is installed but **not started**: `lewbox node add` starts or joins a cluster.

In local mode, or with a public host of `127.0.0.1`, `::1` or `localhost`, Lewbox binds AerolVM's API, SSH gateway and cluster ports to `127.0.0.1`. Such a cluster can't take other nodes. On WSL, the checks add a `wsl` check; see [Run on Windows (WSL2)](../setup/run-on-wsl.md).

### `lewbox node add [NAME]`

Run on a machine after `lewbox install`.

```bash
lewbox node add node-1 --new-cluster eu-west   # start a new cluster here
lewbox node add node-2 --cluster eu-west       # join a cluster (slug or any node's name)
lewbox node add                                # local mode: register this machine as a one-node cluster
lewbox node add eu-1 --url https://eu-1:8443   # only record a node by URL; changes no machine
```

| Flag | Default | |
|---|---|---|
| `--new-cluster SLUG` | the node name | Start a new cluster with this slug |
| `--cluster REF` | | Join this cluster: its slug, or the name of one of its nodes. `cluster/x` or `node/x` when a name is ambiguous |
| `--role mixed\|server\|worker\|ingress` | `mixed` | The node's role in the cluster |
| `--advertise IP` | the public host's IP | The address other nodes use for this one |
| `--admin-url URL` | this machine's AerolVM URL | Where the dashboard reaches the new cluster. Left at its default in domain mode, Lewbox also sends this node's public IP, which the dashboard uses while the domain doesn't resolve yet, and then creates the domain's records from the DNS profile |
| `--endpoint-url URL` | `--admin-url` | What customers use |
| `--storage-profile NAME` | | New cluster only: the storage profile for snapshots |
| `--stop-policy keep\|archive` | `keep` | New cluster only: what happens to a stopped sandbox. `archive` needs `--storage-profile` |
| `--archive-local-retention instant\|1h\|1d\|7d\|never` | `instant` | New cluster only: how long nodes keep local copies of archived sandboxes |
| `--archive-snapshot-name id\|name` | `id` | New cluster only: name archive snapshots `archive-<id>` or `archive-<name>-<id>` |
| `--docker-timeout D` | `15m` | New cluster only: sandboxd's HTTP client timeout, 1m–2h |
| `--max-sandbox-cpu N` | no cap | New cluster only: the most CPUs one sandbox may have, at least 1 |
| `--max-sandbox-memory-mb N` | no cap | New cluster only: the most memory one sandbox may have, at least 1024 |
| `--max-sandbox-disk-gb N` | no cap | New cluster only: the most disk one sandbox may have, at least 10 |
| `--idle-stop-minutes N` | off | New cluster only: stop a sandbox idle this long |
| `--destroy-if-idle-for D` | off | New cluster only: delete a sandbox idle this long, at most 720h |
| `--max-age D` | off | New cluster only: delete a sandbox this old, at most 720h |
| `--firecracker-vm-slots N` | 256 | New cluster only: Firecracker TAP pool size, 256–1024 |
| `--firecracker-handshake-timeout D` | AerolVM's 5s | New cluster only: how long a new Firecracker sandbox waits for its guest agent, 1s–2m |
| `--block-private-egress` | `true` | New cluster only: keep sandboxes off [private networks](../clusters/advanced-settings.md#private-networks). `--block-private-egress=false` allows them |
| `--url URL` | | Record a node by URL only |

`NAME` defaults to the name given to `install`. Both forms register things with the dashboard, so when signed in they need an instance admin. Running it again is safe. After it registers the node, `node add` applies the cluster's node settings, the same steps as `lewbox node configure`. On a loopback install it then lists the TCP ports still listening on every interface and suggests `lewbox firewall enable`. See [Start a cluster](../clusters/start-a-cluster.md) and [Add nodes](../clusters/add-nodes.md).

### `lewbox update`

```bash
lewbox update --check
lewbox update
lewbox update --aerolvm
```

Asks to confirm before replacing anything (`--yes` skips).

| Flag | |
|---|---|
| `--check` | Show what would change, change nothing |
| `--version TAG` | A specific Lewbox release. Default: the latest |
| `--aerolvm` | Also update AerolVM on this machine (refused on a multi-node cluster) |
| `--aerolvm-version TAG` | The AerolVM version to move to. Default: the one the release was tested with |
| `--release-from DIR` | `LEWBOX_RELEASE_FROM`: read the Lewbox release from a folder |
| `--from DIR` | `LEWBOX_AEROLVM_FROM`: read AerolVM's files from a mirror |

See [Update](../operations/update.md).

### `lewbox firewall enable`

Run on a node after `lewbox node add`. Turns on ufw with the ports this node needs: SSH, its install mode's ports, the cluster ports from the private network only, and AerolVM's sandbox rules. If ufw has other rules, it asks `Do you want to reset your firewall? [Y/n]`: yes resets ufw to Lewbox's rules only, no keeps them.

```bash
lewbox firewall enable
lewbox firewall enable --peers 10.0.0.0/16 --allow 8080/tcp
lewbox firewall enable --reset=false --dry-run
```

| Flag | Default | |
|---|---|---|
| `--peers CIDR` | the private network of this node's cluster address | Where cluster ports are open from. Repeatable. Refused if a current node falls outside it |
| `--allow PORT[/PROTO]` | | Also open this port, or `START:END` range, to anyone. `tcp` unless `/udp`. Repeatable |
| `--reset` | ask | `--reset` resets without asking, `--reset=false` keeps other rules. Needed outside a terminal when there are other rules, unless `--yes` (which resets) |
| `--dry-run` | | Read everything, print every command, change nothing |

See [Turn on the firewall](../operations/firewall.md).

***

## Clusters

### `lewbox cluster add SLUG`

Registers a cluster that already exists, after checking it. See [Register an existing cluster](../clusters/register-an-existing-cluster.md).

| Flag | |
|---|---|
| `--admin-url URL` | Required. Where the dashboard reaches it |
| `--admin-token-stdin` | Required. Read the `avm_…` admin token from stdin |
| `--endpoint-url URL` | What customers use. Default: `--admin-url` |
| `--runtime docker\|firecracker` | Default `docker` |
| `--name NAME` | Display name. Default: the slug |
| `--docker-timeout 15m` | sandboxd's HTTP client timeout, 1m–2h. Default `15m` |
| `--max-sandbox-cpu 4` | The most CPUs one sandbox may have. At least 1. Default: no cap |
| `--max-sandbox-memory-mb 8192` | The most memory one sandbox may have. At least 1024. Default: no cap |
| `--max-sandbox-disk-gb 50` | The most disk one sandbox may have. At least 10. Default: no cap |
| `--idle-stop-minutes 30` | Stop a sandbox idle this long. Default: off |
| `--destroy-if-idle-for 24h` | Delete a sandbox idle this long, at most 720h. Default: off |
| `--max-age 168h` | Delete a sandbox this old, at most 720h. Default: off |
| `--firecracker-vm-slots 512` | Firecracker TAP pool size, 256–1024. Firecracker only, raise only. Default 256 |
| `--firecracker-handshake-timeout 30s` | How long a new Firecracker sandbox waits for its guest agent, 1s–2m. Firecracker only. Default: AerolVM's 5s |
| `--block-private-egress=false` | Let sandboxes reach [private networks](../clusters/advanced-settings.md#private-networks). Default: blocked |

### `lewbox cluster list`

Every cluster with its runtime, status, node count, version and endpoint.

### `lewbox cluster get ID|SLUG`

One cluster: its fields, the last check results, and its nodes. Doesn't contact the cluster.

### `lewbox cluster check ID|SLUG`

Runs every check now and syncs the node list. See [Health and checks](../clusters/health-and-checks.md).

### `lewbox cluster set ID|SLUG [--domain D] [--dns-profile NAME|none] [--dns-records auto|off] [--storage-profile NAME|none] [--stop-policy keep|archive] [--archive-local-retention instant|1h|1d|7d|never] [--archive-snapshot-name id|name] [--docker-timeout D|none] [--max-sandbox-cpu N|none] [--max-sandbox-memory-mb N|none] [--max-sandbox-disk-gb N|none] [--idle-stop-minutes N|none] [--destroy-if-idle-for D|none] [--max-age D|none] [--firecracker-vm-slots N] [--firecracker-handshake-timeout D|none] [--block-private-egress=true|false] [--admin-token-stdin]`

Changes the cluster's DNS and storage settings, its [advanced AerolVM settings](../clusters/advanced-settings.md), and its admin token. `--domain ""` clears the domain; `--dns-profile none` and `--storage-profile none` clear those profiles. A profile needs a domain in its zone. `--dns-records off` stops Lewbox keeping records, for a domain pointed at a load balancer. `--stop-policy archive` archives stopped sandboxes to the storage profile's bucket; it needs a profile and refuses to be set while the profile is being cleared. `--archive-local-retention` sets how long nodes keep their local copies of archived sandboxes (`instant` by default; `never` installs no cleanup timer), and `--archive-snapshot-name name` names new archive snapshots `archive-<name>-<id>` instead of `archive-<id>`. `none` clears an advanced setting; `--docker-timeout none` restores 15m. `--firecracker-vm-slots` only raises a Firecracker pool, because AerolVM keeps the pool it first seeded. `--firecracker-handshake-timeout` is how long a new Firecracker sandbox waits for its guest agent, 1s–2m; `none` restores AerolVM's 5s. `--block-private-egress=false` lets sandboxes reach private networks, and `--block-private-egress` blocks them again. `--admin-token-stdin` replaces the stored admin token with one read from stdin, for one that was revoked or lost: it must pass the registration checks (an admin token for team `*` that works at the admin URL), and the old token is revoked when it still works. The next check reconciles the DNS records, and `lewbox node configure` applies the settings on each node. See [DNS profiles](../clusters/dns-profiles.md#the-records-lewbox-keeps) and [Storage profiles](../clusters/storage-profiles.md#using-a-profile-on-a-cluster).

### `lewbox cluster node-settings ID|SLUG`

Prints what every node of the cluster must apply: the cluster ID, stop policy, archive retention, the advanced AerolVM settings, the storage profile's bucket and registry root, and the DNS profile's zone, domain and token. It is mostly for debugging. The text form masks the bucket secret and the DNS token with `******`; `--json` shows them. Instance admins only, because it returns secrets.

### `lewbox cluster health ID|SLUG [--days 30]`

A 30-day uptime bar for the cluster and each node, and the percentage. `--days` is 1–31.

### `lewbox cluster metrics ID|SLUG [--range 24h]`

Each node's sandboxes, reserved vCPUs and memory, averaged into buckets. `--range` is `24h` (15-minute buckets), `7d` (hourly) or `30d` (6-hourly).

### `lewbox overview`

The fleet: customer counts, running sandboxes, capacity, per-cluster uptime and the month's busiest customers.

### `lewbox cluster join-command ID|SLUG`

Prints a command that joins a machine without the Lewbox CLI, with a fresh single-use join token.

| Flag | Default | |
|---|---|---|
| `--role ROLE` | `mixed` | The new node's role |
| `--ttl DURATION` | `15m` | How long the token is valid |

### `lewbox cluster upgrade ID|SLUG [--version TAG] [--batch N|N%] [--pause-after N] [--hold] [--allow-downtime] [--check] [--yes]`

Rolling AerolVM upgrade of every node, driven through the cluster's admin token. It fetches and prints the plan first, then confirms and starts one node or worker batch at a time. Running sandboxes keep running; each node's API is down for a few seconds. On a cluster with one or two Raft voters the API has no majority while a server restarts, so AerolVM needs `--allow-downtime`. The default version is the AerolVM release this Lewbox release was tested with; any other release tag works with an "untested" warning, and `latest` is refused. Before starting, Lewbox reads the release's `checksums.txt` and `release.json` over HTTPS, checks `release.json` against its checksum, and refuses when the plan cannot be read or the version jump is not allowed.

| Flag | |
|---|---|
| `--version TAG` | The AerolVM release to move to (default: the tested one) |
| `--batch N\|N%` | Worker nodes per batch (default 10%) |
| `--pause-after N` | Pause after the first N workers |
| `--hold` | Stop at `done`, before finalize, so a rollback stays possible |
| `--allow-downtime` | Accept the API being down while one of one or two Raft voters restarts |
| `--check` | Show the plan and change nothing |

### `lewbox cluster upgrade status ID|SLUG`

The current rollout: its phase, direction, target and previous versions, and each node's role, from/to version, state, order and error. A cluster that never upgraded answers `not_found`.

### `lewbox cluster upgrade stop|resume|rollback|finalize ID|SLUG`

`stop` finishes the nodes in progress and starts no more; `resume` goes on after a pause; `rollback` puts every node back on the previous release; `finalize` turns the new release on for good. Rollback works while the rollout is `paused`, `stopped` or `failed`, and at `done` after `--hold`. It asks to confirm for `rollback` and `finalize`.

### `lewbox cluster repair [SLUG]`

Run on a node of the cluster when its `admin_token` check fails, for example with a 401. It reads the node's operator token, mints a new admin token `lewbox-<slug>` over `127.0.0.1` (revoking the earlier one of that name), stores it with the same checks as `--admin-token-stdin`, then checks the cluster and prints it. Sandbox keys keep working. `SLUG` defaults to this machine's cluster, and must match it. It needs `sudo`, and an instance admin when signed in. For a cluster registered by URL, mint a token yourself and use `lewbox cluster set SLUG --admin-token-stdin`.

```bash
lewbox cluster repair
printf '%s' "$TOKEN" | lewbox cluster set lab --admin-token-stdin
```

### `lewbox cluster remove ID|SLUG [--force]`

Stops managing the cluster: revokes Lewbox's admin token and the organization keys on it, then forgets it and its nodes. The cluster keeps running. If the keys cannot all be revoked it refuses, so no live token is left behind; `--force` removes it anyway. Asks to confirm.

***

## Nodes

### `lewbox node list [--cluster REF[,REF]] [--role ROLE[,ROLE]] [--alive true|false]`

Every node, or those in the named clusters, roles and liveness, with its cluster, role, version, whether it's alive, and its URL. `--alive true` keeps nodes that answered and `--alive false` those that did not. Takes the [list flags](#list-flags); sort by `cluster` or `name`.

### `lewbox node get ID|NAME`

One node.

### `lewbox node remove ID|NAME`

Drains the node, removes it from its cluster in AerolVM, and forgets it. When the node is its cluster's Raft leader, Lewbox first hands leadership to another voter and waits until that node reports it is the leader. For a node AerolVM already removed, it only forgets it: Lewbox never forgets a node on its own. Asks to confirm. `--force` removes a node that still owns sandboxes. Refuses a cluster's last node, the node behind its admin URL, and a leader with no other voter to take over (or when the leadership cannot be moved and confirmed); a refusal changes nothing. See [Remove nodes and clusters](../clusters/remove-nodes-and-clusters.md).

### `lewbox node configure [--dry-run]`

Run on a node. Fetches the cluster's node settings and applies them here: writes `/etc/sandboxd/lewbox-create-policy.yaml` (allowing only the cluster's runtime), writes `/etc/sandboxd/lewbox.env` (with `SB_CREATE_POLICY_FILE`, the longer `SB_HTTP_CLIENT_TIMEOUT`, and, when the cluster has storage, the snapshot push lines), installs or removes the snapshot registry and its archive cleanup timer (set to the cluster's `archive_local_retention`; no timer for `never`), and re-runs the verified installer with a changed DNS profile's token. Then it reports the policy runtime, profile versions and retention it applied, so an out-of-date node stops being flagged. Run it on every node whose cluster changed a profile, and on a node that was configured before the create policy existed. It refuses to run as root. `--dry-run` prints what would change, changing nothing. See [Storage profiles](../clusters/storage-profiles.md#using-a-profile-on-a-cluster).

### `lewbox node cleanup [--older-than DURATION]`

Removes this node's local copies of snapshots already archived in the cluster's bucket. `--older-than 24h` removes only copies at least that old (a snapshot's copy is aged from the snapshot, a pulled one from the pull) and lists younger ones under `young`; without it every copy goes. The `lewbox-archive-cleanup.timer` runs the same command as root every five minutes on a cluster with storage, with `--older-than` from the cluster's `archive_local_retention`. It needs no dashboard; it talks to this machine's AerolVM over `127.0.0.1` with the operator token. As root it runs its commands without `sudo`; as another user it uses `sudo`.

***

## Accounts

### `lewbox user create EMAIL [--instance-admin] [--password-stdin]`

Creates an account. Prompts for the password twice on a terminal.

### `lewbox user list [--status LIST] [--role LIST]` · `lewbox user get ID|EMAIL`

Lists accounts (admins only), or shows one (admins, or the account itself). `--status` keeps `active` or `disabled` accounts and `--role` keeps `admin` or `user` ones. Takes the [list flags](#list-flags); sort by `email`, `-created` or `status`.

### `lewbox user set-password ID|EMAIL [--password-stdin] [--current-password-file PATH]`

Sets a password: admins for anyone, anyone for themselves. A remote dashboard also asks for **your own** current password (the admin's, when an admin sets someone else's): the CLI prompts without echo on a terminal, or reads its first line from `--current-password-file`. Local mode needs none. Ends that account's other sessions.

### `lewbox user disable ID|EMAIL` · `lewbox user enable ID|EMAIL`

Blocks sign-in and ends every session, or allows sign-in again. `disable` asks to confirm.

### `lewbox user remove ID|EMAIL`

Deletes the account, its sessions and its memberships. Asks to confirm. The last enabled instance admin can't be disabled or removed.

***

## Organizations

See [Organizations and API keys](../accounts/organizations-and-api-keys.md).

### `lewbox org create [SLUG] [--name NAME] [--owner EMAIL] [--setup-token TOKEN]`

Creates an organization. Anyone may create their own while sign-up is `open` (active) or `approval` (pending), or with a setup link's `--setup-token` in any mode (active, on the link's plan and region). An instance admin may create one for another owner; `--owner` is for instance admins. The slug is generated from `--name` when it is left out, so `--name` is then required. A workspace created by its owner gets the default plan in the default region, if both are set; one created with a setup link gets the link's plan in its region instead. An instance admin's workspace has no plan unless it uses a setup token.

### `lewbox org list [--user ID|EMAIL] [--status LIST] [--region LIST] [--plan LIST]` · `lewbox org get [ID|SLUG]`

Lists the organizations you can see (instance admins: all of them), or one. `--user` lists that account's organizations and its role in each; `--status` keeps `pending`, `active` or `suspended` ones; `--region` and `--plan` keep the organizations subscribed there or on those plans. Takes the [list flags](#list-flags); sort by `name`, `-created` or `status`. `get` with no argument shows `--org`, the context's default, or an API key's own.

### `lewbox org update ID|SLUG [--name NAME]`

Renames an organization. Owners, admins and instance admins. Its plan and limits are set in its region with `lewbox subscription set`.

### `lewbox org suspend ID|SLUG` · `lewbox org restore ID|SLUG` · `lewbox org approve ID|SLUG`

Instance admins only. Suspending stops the organization's API keys and leaves its members read-only; restoring and approving make it `active` again. `suspend` asks to confirm.

### `lewbox org use ID|SLUG`

Makes it the current context's default organization for `member`, `admin-key` and `key`. Not available in local mode: pass `--org` there.

### `lewbox member list [--role LIST]` · `add EMAIL [--role ROLE]` · `set-role EMAIL|ID ROLE` · `remove EMAIL|ID`

The organization's members. Roles are `owner`, `admin`, `member` (default) and `viewer`; `list --role` keeps the named ones. The list takes the [list flags](#list-flags) and sorts by `email`, `role` or `-joined`. Owners and admins manage members; only owners manage owners; anyone can remove themselves. The last owner stays. `remove` asks to confirm.

### `lewbox admin-key create NAME [--expires-in DUR | --never-expires] [--current-password-file PATH]`

Creates an API key and prints its `lba_…` token, once. `--expires-in` takes `30d`, `720h` and so on, from 1 hour to 3650 days; the default is `90d`. A remote dashboard also asks for your **current password**: the CLI prompts without echo on a terminal, or reads its first line from `--current-password-file`. Local mode needs none. Owners and admins.

### `lewbox admin-key list [--status LIST]` · `lewbox admin-key revoke ID|NAME`

Lists the keys, revoked ones included, with their status and last use; or revokes one at once. `--status` keeps `active`, `expired` or `revoked` keys. Takes the [list flags](#list-flags); sort by `-created`, `name` or `expires`. Revoke asks to confirm.

### `lewbox key create NAME [--region SLUG] [--expires-in DUR | --never-expires]`

Creates a sandbox key for the organization's team and prints its `avm_…` token, once, with `SB_API_URL`/`SB_API_TOKEN` and, in a `docker` region, the E2B settings. `--region` defaults to the organization's region (a workspace has one); without a plan there the key is refused with `409`, and a pending or suspended workspace with `403`. `--expires-in` defaults to `90d` and takes the same durations as `admin-key`. Owners, admins and members.

In **local mode**, the first `key create` with no `--org` and exactly one region is also the first workspace: Lewbox creates a workspace named `default` on an unlimited plan named `default` in that region, creates the key in it, and prints what it did. Every later call needs `--org` (or `LEWBOX_ORG`), and against a remote dashboard nothing changes: choose a workspace with `--org`, and give it a plan in its region.

### `lewbox key list [--status LIST]` · `lewbox key revoke ID|NAME`

Lists the keys, newest first and revoked ones included; or revokes one, which stops working within a few seconds. `--status` keeps `active`, `expired` or `revoked` keys. Takes the [list flags](#list-flags); sort by `-created`, `name` or `expires`. A member can revoke only the keys they created; owners and admins can revoke any. Revoke asks to confirm.

***

## Customers

See [Customers, plans and limits](../accounts/customers-and-plans.md).

### `lewbox region list [--org SLUG]`

The regions a caller can use. Instance admins see every ready or degraded cluster; everyone else sees the regions their organization is subscribed to, with the plan and limits there. Any signed-in account or API key.

### `lewbox sandbox list [--region LIST] [--status LIST] [--organization LIST] [--all]`

Sandboxes Lewbox has mirrored from every region, newest first. Members see their organization's; instance admins see the whole fleet with `--all` (or with no organization chosen). `--status` is `creating`, `started`, `stopped`, `destroyed` or `error`; `--organization` keeps the named workspaces (instance admins). Takes the [list flags](#list-flags); sort by `-created`, `status`, `region` or `workspace`.

### `lewbox sandbox stop ID [--region SLUG]` · `lewbox sandbox delete ID [--region SLUG] [--yes]`

Stops or deletes the sandbox on its cluster, then updates Lewbox's mirror. `--region` picks the cluster when the same ID exists more than once. Delete asks to confirm.

### `lewbox snapshot list [--region LIST] [--organization LIST] [--kind LIST] [--status LIST] [--summary]` · `lewbox snapshot delete NAME [--region SLUG] [--yes]`

Your workspace's snapshots and archived sandboxes in one table, newest first, from every subscribed region (or the named regions). On a region running AerolVM v0.7.11 or later the snapshots are read once for the whole region; an older region is read node by node. Each row has a KIND column (`snapshot` or `archive`) and a STATUS column (`pending`, `pushing`, `active` or `error`; an empty status, for a region with no registry, prints `-`). `--kind` and `--status` keep the named kinds and states; `--organization` keeps the named workspaces (instance admins). Takes the [list flags](#list-flags) and sorts by `-created`, `name` or `size`. `--summary` adds a totals line over the whole filtered set (count, disk, memory, failed and workspaces). A node that did not answer is listed as partial; on a v0.7.11-or-later region the region slug is listed when a node did not answer. For delete, `--region` picks the region when the same name exists more than once; it asks to confirm. As an instance admin without `--org`, the list is every workspace's, with WORKSPACE and NODE columns; an archive has no node, and on a v0.7.11-or-later region a snapshot has no node either.

### `lewbox archive show ID` · `lewbox archive restore ID` · `lewbox archive delete ID [--yes]`

Archived sandboxes are listed by `lewbox snapshot list` (KIND `archive`); these commands act on one by its ID. `show` is a key/value view of the merged Snapshot shape, including the registry ref and tags. `--org` names a workspace whose archive it is; as an instance admin without `--org`, the ID is looked up across workspaces.

`restore` creates a **new** sandbox from the archive's registry ref, with the archived name, tags and size and the tag `lewbox.restored_from=<old ID>`, and prints the new ID and name. The archive is kept, so it can be restored again. `delete` removes the snapshot and its keys in the bucket and asks to confirm. Owners, admins, members and API keys can restore and delete; viewers can only list and show. See [Archived sandboxes](../../consumer/sandboxes/archived-sandboxes.md).

### `lewbox usage [--from DATE] [--to DATE] [--hourly]`

Metered usage, one bucket per day by default or per hour with `--hourly`. The default range is the last 30 days; buckets with no usage are shown with zeros. Members see their organization's; instance admins the whole fleet unless they choose one.

### `lewbox limits [--org SLUG]`

Each subscribed region's plan, limits and live use, and the quota Lewbox has pushed there, with the last push time and error.

### `lewbox settings` · `lewbox settings set [--name NAME] [--signup MODE] [--default-plan SLUG|none] [--default-region SLUG|none]`

Shows the instance settings, or changes them. Instance admins only. `--signup` is `open`, `approval` or `closed`; `--default-plan` is the plan a new workspace gets, or `none`; `--default-region` is the region it gets, or `none`.

### `lewbox setup-link create --plan SLUG --region SLUG [--expires DUR] [--note TEXT]`

Creates a single-use onboarding link for that plan in that region and prints its `lbs_…` token once, with the `/setup/<token>` path to send (prefixed by the context's server URL when known). Whoever opens it can register even while sign-up is `closed`, then create a workspace: it is active at once and subscribed to the link's plan and region. `--expires` defaults to `7d` and takes whole hours from `1h` to `720h`, such as `48h` or `30d`. Instance admins only.

### `lewbox setup-link list [--status LIST] [--plan LIST] [--region LIST]` · `lewbox setup-link revoke ID [--yes]`

Lists setup links, newest first, with their status (`unused`, `claimed`, `used` or `expired`), who claimed one and the workspace it created; never the token. The filters keep the named states, plans or regions. Takes the [list flags](#list-flags) and sorts by `-created` or `expires`. `revoke` deletes an unused link and asks to confirm. A used link cannot be revoked (`409`).

### `lewbox subscription list [--org SLUG]` · `lewbox subscription set REGION --plan SLUG [--max-sandboxes N|plan] [--max-vcpus N|plan] [--max-memory SIZE|plan] [--org SLUG]` · `lewbox subscription remove REGION [--force] [--org SLUG] [--yes]`

An organization's plan in its region. A workspace is in at most one region, so setting a different region is refused (`409`) until the current subscription is removed. Instance admins only; members may list them. `set` creates or changes the subscription and pushes its quota at once; an absent limit keeps the current override and `plan` clears it. `remove` revokes the organization's live keys in that region, blocks new sandboxes and stops its running ones; `--force` removes it even if a key revoke fails. `remove` asks to confirm.

### `lewbox plan list` · `lewbox plan show ID|SLUG`

Every plan with its limits, subscription count and whether it is the default, or one plan.

### `lewbox plan create SLUG [--name NAME] [--max-sandboxes N] [--max-vcpus N] [--max-memory SIZE]`

Creates a plan. A missing limit is unlimited; `unlimited` clears one.

### `lewbox plan update ID|SLUG [--name NAME] [--max-sandboxes N] [--max-vcpus N] [--max-memory SIZE]`

Changes a plan. `unlimited` clears a limit; `--max-memory` takes `4096`, `4096MB` or `4GB`. A limit is a positive number, or left out for no change.

### `lewbox plan delete ID|SLUG`

Deletes a plan no subscription uses and that is not the default. Asks to confirm.

### `lewbox events [--actor LIST] [--workspace LIST] [--action LIST] [--from TIME] [--to TIME] [--limit N] [--before ID]`

The audit trail, newest first: every state change made through Lewbox, with who made it, the public ID or name of what changed, the workspace when there is one, the client IP and the changed fields. Instance admins only. `--actor`, `--workspace` and `--action` take comma lists of account IDs or emails, workspace IDs or slugs, and event names such as `plan.updated`. `--from` and `--to` are RFC 3339 times (`to` is exclusive). `--limit` defaults to 50, at most 200. Page on with `--before` set to the `next` value the previous page printed (JSON) or showed as `next:` (text). See [Audit trail](../operations/audit-trail.md).

### `lewbox dns-profile list` · `lewbox dns-profile show ID|NAME`

Every saved Cloudflare profile with its zone, the token's last four characters, how many clusters use it and its last test result, or one profile. Instance admins only. The token is never shown, only `…abcd`.

### `lewbox dns-profile create NAME --zone ZONE --api-token-stdin [--acme-email EMAIL]`

Saves and tests a Cloudflare profile. The token is read from stdin, never from a flag. The test finds the zone, creates and deletes the TXT record `_lewbox-test.<zone>`, and a failure saves nothing: it exits with a precondition error whose details name the `zone` or `write` step. See [DNS profiles](../clusters/dns-profiles.md).

### `lewbox dns-profile update ID|NAME [--name NAME] [--zone ZONE] [--api-token-stdin] [--acme-email EMAIL]`

Changes only the flags given. A new zone or token is tested before it is saved; either changes the profile's `version`. `--acme-email ""` clears the address.

### `lewbox dns-profile test ID|NAME`

Runs the test again now. A failure is recorded in `test_error` and is not an error exit.

### `lewbox dns-profile credentials ID|NAME`

Prints the profile's name, zone, zone ID, ACME email, version and **API token**. It is the only command that returns the token, and it exists to configure a node. Instance admins only.

### `lewbox dns-profile delete ID|NAME [--yes]`

Deletes a profile no cluster uses. Asks to confirm; a profile in use is refused with `409`.

### `lewbox storage-profile list` · `lewbox storage-profile show ID|NAME`

Every saved S3-compatible profile with its bucket, endpoint (`aws` when the endpoint is empty), prefix, the secret's last four characters, how many clusters use it and its last test result, or one profile. Instance admins only. The secret is never shown, only `…abcd`.

### `lewbox storage-profile create NAME --bucket BUCKET [--endpoint URL] [--region R] [--prefix P] [--path-style=true|false] --access-key-id ID --secret-access-key-stdin`

Saves and tests an S3-compatible bucket. The secret access key is read from stdin, never from a flag. `--endpoint` is empty for AWS S3, `https://<account id>.r2.cloudflarestorage.com` for Cloudflare R2, or any S3-compatible URL. `--region` is required for AWS and defaults to `us-east-1` when an endpoint is set. `--path-style` defaults to true when an endpoint is set. The test puts, gets, lists and deletes a small object under `<prefix>/lewbox-test/`, and a failure saves nothing: it exits with a precondition error whose details name the `write`, `read`, `list` or `delete` step. See [Storage profiles](../clusters/storage-profiles.md).

### `lewbox storage-profile update ID|NAME [--name NAME] [--endpoint URL] [--region R] [--bucket B] [--prefix P] [--path-style=true|false] [--access-key-id ID] [--secret-access-key-stdin]`

Changes only the flags given. A changed endpoint, region, bucket, prefix, path style, key ID or secret is tested before it is saved, and bumps the profile's `version`. `--prefix ""` clears the prefix.

### `lewbox storage-profile test ID|NAME`

Runs the test again now. A failure is recorded in `test_error` and is not an error exit.

### `lewbox storage-profile credentials ID|NAME`

Prints the profile's name, provider, endpoint, region, bucket, prefix, path style, access key ID, **secret access key** and version. It is the only command that returns the secret, and it exists to configure a node. Instance admins only.

### `lewbox storage-profile delete ID|NAME [--yes]`

Deletes a profile no cluster uses. Asks to confirm; a profile in use is refused with `409`.
