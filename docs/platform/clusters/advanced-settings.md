---
title: Advanced AerolVM settings
description: Per-cluster private-network blocking, sandbox timeouts, size caps, lifecycle timers and the Firecracker pool and boot wait, applied on every node.
order: 4
section: Clusters
---

A cluster has a small set of AerolVM settings Lewbox manages for you. They are stored on the cluster and written into Lewbox's own files on every node by `lewbox node configure`. Their defaults are safe: private networks are blocked, and the Docker timeout is set to a value Lewbox needs.

Set them when you create a cluster, or change them later:

```bash
lewbox node add node-1 --new-cluster eu-west --max-sandbox-cpu 4 --max-age 168h
lewbox cluster add eu-west --admin-url https://eu-west.example.com:8443 --admin-token-stdin \
  --max-sandbox-cpu 4 --max-sandbox-memory-mb 8192 --max-age 168h

lewbox cluster set eu-west --idle-stop-minutes 30
lewbox cluster set eu-west --max-sandbox-cpu none
lewbox cluster set eu-west --block-private-egress=false
```

`none` (or an empty value) clears a setting on `lewbox cluster set`. The admin dashboard shows the same fields under **Advanced** in the register dialog and the cluster's **Settings** card. A change shows on its nodes as `outdated` until `lewbox node configure` runs there, and the cluster's `node settings` check names every setting that differs.

## The settings

| Setting | Flag | Where it goes | Default | Limits |
|---|---|---|---|---|
| `block_private_egress` | `--block-private-egress` | `SB_EGRESS_OPERATOR_FILE` and `/etc/sandboxd/lewbox-egress.yaml` | on | `true` or `false`. Needs AerolVM v0.7.0 or later |
| `docker_timeout` | `--docker-timeout` | `SB_HTTP_CLIENT_TIMEOUT` | `15m` | 1m–2h. Clearing restores 15m |
| `max_sandbox_cpu` | `--max-sandbox-cpu` | create policy `limits.max_cpu` | no cap | At least 1 |
| `max_sandbox_memory_mb` | `--max-sandbox-memory-mb` | create policy `limits.max_memory_mb` | no cap | At least 1024 |
| `max_sandbox_disk_gb` | `--max-sandbox-disk-gb` | create policy `limits.max_disk_gb` | no cap | At least 10 |
| `idle_stop_minutes` | `--idle-stop-minutes` | `SB_IDLE_TIMEOUT_MIN` | off | Whole minutes |
| `destroy_if_idle_for` | `--destroy-if-idle-for` | `SB_DEFAULT_DESTROY_IF_IDLE_FOR` | off | A duration, at most 720h |
| `max_age` | `--max-age` | `SB_MAX_AGE` | off | A duration, at most 720h |
| `firecracker_vm_slots` | `--firecracker-vm-slots` | `SB_FIRECRACKER_TAP_POOL_SIZE` | 256 | 256–1024, Firecracker clusters only, raise only |
| `firecracker_handshake_timeout` | `--firecracker-handshake-timeout` | `SB_FIRECRACKER_HANDSHAKE_TIMEOUT` | AerolVM's `5s` | 1s–2m, Firecracker clusters only. Needs AerolVM v0.7.11 or later |

## Private networks

With `block_private_egress` on, no sandbox can reach these IPv4 ranges:

| Range | What it is |
|---|---|
| `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16` | Private networks (RFC 1918) |
| `100.64.0.0/10` | Carrier-grade NAT, used by Tailscale and other overlays |
| `169.254.0.0/16` | Link-local, which holds the cloud metadata service |
| `224.0.0.0/4` | Multicast |

Each node writes them as a deny list to `/etc/sandboxd/lewbox-egress.yaml` and points AerolVM at it with `SB_EGRESS_OPERATOR_FILE` in `/etc/sandboxd/lewbox.env`. It is AerolVM's deny floor: it holds for every sandbox, whatever egress policy its create sets. A customer's `network_allow_out` cannot open it. The rest of the internet stays open as before.

The node's own DNS servers are cut out of the floor, so sandboxes keep DNS. Lewbox reads them from `/etc/resolv.conf` and `/run/systemd/resolve/resolv.conf`, and leaves open each IPv4 nameserver that isn't loopback and falls in a blocked range. Sandboxes can then reach that address on any port. If it is a machine you need to protect (on WSL it is often the Windows host), point the node at a public resolver instead. Lewbox reads the resolvers when it applies settings, so run `lewbox node configure` on the node after you change them.

Turn it off only when sandboxes must reach internal services:

```bash
lewbox cluster set eu-west --block-private-egress=false
lewbox node add node-1 --new-cluster eu-west --block-private-egress=false
```

The next `lewbox node configure` on each node removes the file and the env line. In the admin dashboard it is the **Block private networks** checkbox under **Advanced**, and the cluster's **Settings** card shows **Private networks: Blocked (default)** or **Allowed**. Over the API, `null` puts it back to on.

A cluster registered before this setting existed gets it on when the dashboard upgrades. Its nodes show as `outdated` in the `node settings` check (`block_private_egress is on; this node applied none`), and the cluster is degraded until `lewbox node configure` runs on each node. The `private_egress` check fails, naming them, while any member runs AerolVM older than v0.7.0, which doesn't enforce the floor.

## Sandbox size caps

The three size caps go into the same create-policy file as the runtime guard:

```yaml
version: 1
runtimes: [docker]
limits:
  max_cpu: 4
  max_memory_mb: 8192
  max_disk_gb: 50
```

They apply to the size a sandbox really gets. A create that leaves out `cpu`, `memoryMB` or `diskGB` gets AerolVM's default (1 CPU, 1024 MB, 10 GB), and that default is checked too. That is why a cap below the default is refused: it would refuse every create that leaves the size out. A refused create gets `403 create_policy_denied` naming the rule. Resizes are checked too; a new policy never changes a sandbox that already runs. See [Limit what users can create](https://github.com/aerol-ai/microvm/blob/v0.7.11/docs/src/content/docs/enterprise/create-policy.mdx) in AerolVM's documentation.

## Lifecycle timers

`idle_stop_minutes` stops a running sandbox that has been idle that long and set no lifecycle timer of its own. `destroy_if_idle_for` and `max_age` write a default delete timer into a new sandbox that sets none, so a crashed client cannot leak sandboxes. They do not reach sandboxes created before they were set. The idle stop is skipped when it would come after an idle delete.

## Firecracker VM slots

`firecracker_vm_slots` is the size of each node's TAP pool: the most Firecracker sandboxes it can run at once. With the default `172.16.0.0/20` CIDR the maximum is 1024.

AerolVM seeds the pool once and only ever adds slots. A lower value does not remove running sandboxes and does not remove the old slots: it silently leaves the node on the pool it already has. Lewbox therefore accepts only values at or above the cluster's current value. To return to a smaller pool, rebuild the node (or drop and reseed the pool there) — a later `lewbox node configure` will not do it.

## Firecracker boot wait

`firecracker_handshake_timeout` is how long sandboxd waits for the guest agent in a new Firecracker VM to answer. Left unset, AerolVM's default of `5s` applies. Raise it on a host that is itself a VM (nested KVM) or a slow VPS, where a create can otherwise fail with HTTP 500 and a `vsock handshake` error naming this setting. On a cluster, keep it well below `2m` — `30s` is a good value — because AerolVM holds each create's place for two minutes, including image pull and disk build.

The value must be a duration from `1s` to `2m` inclusive, such as `30s` or `1m30s`. Lewbox refuses anything else, because sandboxd refuses to start with it, on every node. It applies only to Firecracker clusters. It needs AerolVM v0.7.11 or later; older nodes ignore the variable.

```bash
lewbox cluster set eu-west --firecracker-handshake-timeout 30s
lewbox cluster set eu-west --firecracker-handshake-timeout none
```

`none` (or `null` over the API) removes the line and returns to AerolVM's `5s` default. In the admin dashboard it is **Firecracker boot wait** under **Advanced**, and the cluster's **Settings** card shows **5s (AerolVM default)** when unset.

## Next

- [Health and checks](health-and-checks.md): the `node settings` check and how to fix drift.
- [What Lewbox changes on a machine](../reference/what-lewbox-changes.md#lewboxs-settings): the files themselves.
