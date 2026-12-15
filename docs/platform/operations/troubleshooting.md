---
title: Troubleshooting
description: Common errors from lewbox install, node add and cluster checks, and how to fix them.
order: 6
section: Operations
---

Start here:

```bash
lewbox status                   # which orchestrator, healthy, signed in
lewbox cluster check <slug>     # every check, and how to fix each failure
sudo journalctl -u sandboxd -e  # AerolVM's own log, on a node
```

Every error Lewbox prints says what failed. Add `--json` to get the machine-readable code ([Output and errors](../reference/output-and-errors.md)).

## Signing in

**`sign in first: lewbox login`**: you're in remote mode without a session. Run `lewbox login <url>`, or `lewbox context use local` on the orchestrator's own machine.

**`session expired or invalid`**: the session ran out (30 days), was ended by a password change, or the account was disabled. Sign in again.

**`only an instance admin can do this`**: your account can view but not change things. Ask an admin, or see [Manage accounts](../accounts/manage-accounts.md).

## Installing

**`lewbox: command not found` after you reconnect**: the binary is still in `~/.local/bin`, but that folder isn't on your `PATH` in the new shell. An `export PATH=…` typed in a terminal only lasts for that session. Add it to your shell's startup files once, then open a new shell:

```bash
LINE='export PATH="$HOME/.local/bin:$PATH"'
for f in ~/.profile ~/.bashrc; do grep -qxF "$LINE" "$f" 2>/dev/null || echo "$LINE" >> "$f"; done
source ~/.profile && which lewbox && lewbox version
```

If `which` still finds nothing, check that the binary exists with `ls -l ~/.local/bin/lewbox`. If it doesn't, you installed it as another user (often root, in `/root/.local/bin`): [install it again](../setup/install-the-cli.md) as this user.

**`running as root is not supported`**: run `lewbox` as a normal user that can use `sudo`. It uses `sudo` for the steps that need root. On a server that only has `root`, [create a user](../setup/install-the-cli.md#first-a-normal-user-with-sudo), log in as it, and install `lewbox` there. To override, the variable must be on the same command: `LEWBOX_ALLOW_ROOT=1 lewbox install …`, not `LEWBOX_ALLOW_ROOT=1 && lewbox …`.

**``sudo -n true` failed``**: outside a terminal, `sudo` can't prompt for a password. Run `sudo -v` in a terminal first, or allow passwordless `sudo` for this user.

**`wsl` fails**: see [Run on Windows (WSL2)](../setup/run-on-wsl.md).

**`ports … are in use`**: something else listens on 21212, 443 or 7000–7003. Ports held by this machine's own `sandboxd` (on a re-run) are fine. Find the process with `sudo ss -ltnp 'sport = :443'` (or the port named). Lewbox can't bind 443 as a normal user, so for that port it looks in `/proc/net/tcp` for a listener; if it can't read that, it reports the port as in use.

**`macOS isn't supported by lewbox install yet`**: use a Linux machine or VM for nodes. Only nodes need Linux and systemd.

**`install.sh … sha256 is …, want …`**: the downloaded installer doesn't match the hash this Lewbox release expects. Don't work around it: check your network, proxy or mirror.

## Joining

**`a local-mode install can't join a cluster`**, **runtime mismatch**, **`cannot reach …:7003`**: see [Add nodes](../clusters/add-nodes.md#when-it-cant-join).

**The node joined but stays not alive**: on the new machine, check `systemctl status sandboxd` and that UDP 7001 is open between the nodes (gossip uses it).

## Cluster checks

**`admin_token` fails with 401**: one of two causes.

- Identity mode is off on at least one node. Every node needs `SB_IDENTITY_ENABLED=true` ([Register an existing cluster](../clusters/register-an-existing-cluster.md#1-prepare-the-cluster)).
- Identity mode is on everywhere, so the stored admin token was revoked or lost. Run `lewbox cluster repair` on a node of the cluster. It mints a new `lewbox-<slug>` token with that node's operator token, gives it to the orchestrator, and checks the cluster again. Sandbox keys keep working. For a cluster registered by URL, mint an admin token for team `*` yourself and run `printf '%s' "$TOKEN" | lewbox cluster set <slug> --admin-token-stdin`.

**`node settings` fails with `block_private_egress is on; this node applied none`**: the cluster was registered before Lewbox [blocked private networks](../clusters/advanced-settings.md#private-networks) by default. Run `lewbox node configure` on each node it names.

**`private_egress` fails**: a member runs AerolVM older than v0.7.0, which doesn't enforce the private-network block. [Update AerolVM](update.md) on the members it names.

**`unreachable`**: the orchestrator can't reach the admin URL. Check `sandboxd` on that node, the URL, and the firewall between them.

**`token_ttl` fails**: set `SB_TOKEN_MAX_TTL=876000h` on every node, or keys you create will expire.

## Firecracker

**HTTP 500 `firecracker runtime: vsock handshake: the guest agent did not answer within 5s: raise SB_FIRECRACKER_HANDSHAKE_TIMEOUT for slow hosts…`**: the host is too slow to boot a Firecracker VM in AerolVM's default 5s, usually because it is itself a VM with nested KVM. Raise [`firecracker_handshake_timeout`](../clusters/advanced-settings.md#firecracker-boot-wait) (`lewbox cluster set <slug> --firecracker-handshake-timeout 30s`), then run `lewbox node configure` on each node. On a cluster, keep it well below 2m.

**`sandboxd` refuses to start, and its log names `SB_FIRECRACKER_HANDSHAKE_TIMEOUT`**: someone set it by hand (Lewbox only writes values from 1s to 2m) to something that is not a duration or is outside that range. sandboxd checks it on every node, even non-Firecracker ones. Remove the line from the file it was added to, set the value with `lewbox cluster set` instead, and run `lewbox node configure`.

## Snapshots

**`commit snapshot: … Client.Timeout exceeded while awaiting headers`**: sandboxd's Docker client gave up before a large container's snapshot commit finished. Its default timeout is 180 seconds. Lewbox's `/etc/sandboxd/lewbox.env` sets `SB_HTTP_CLIENT_TIMEOUT=15m`; a node without that line, or configured before it was added, needs `lewbox node configure` there (it restarts sandboxd when the file changes).

## Removing

**`node "x" serves cluster "y"'s admin URL`**: the orchestrator reaches the cluster through that node. Register the cluster through another node first, then remove it.

**`node "x" is the Raft leader of cluster "y" and no other voter is alive to take over`**: add a server node (or bring one back), then remove again. Lewbox hands leadership to another voter first; with nowhere to put it, it changes nothing.

**`no Raft leader is reported`**, or a leadership transfer that could not be confirmed: the cluster is mid-election or unhealthy. Check `lewbox cluster check <slug>` and the nodes' `sudo journalctl -u sandboxd`, then try again.

**AerolVM refuses to delete the node**: it still owns sandboxes. Stop them, or pass `--force`.

**`503` and `cluster: not raft leader` after a node removal**: the surviving node kept the removed machine in its Raft configuration, so it can never get a majority again. Repair the cluster: stop `sandboxd` on the survivors, then run `sudo sandboxd recover-quorum --start` on the one you keep. See [A cluster left without a leader after a removal](../clusters/remove-nodes-and-clusters.md#a-cluster-left-without-a-leader-after-a-removal).

## Could not resolve 'archive.ubuntu.com' in the dev cluster

AerolVM's installer runs `apt-get`. The dev cluster's containers resolve outside names through your host's resolver, and some home routers fail on some names. Send their lookups elsewhere, then start again:

```bash
export LEWBOX_DEV_DNS="1.1.1.1 8.8.8.8"
cd deploy/dev-cluster && ./dev.sh down && ./dev.sh up && ./dev.sh cluster
```

## Next

- [Health and checks](../clusters/health-and-checks.md)
- [Output and errors](../reference/output-and-errors.md)
