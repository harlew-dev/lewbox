---
title: Run on Windows (WSL2)
description: Run the orchestrator and a one-machine AerolVM cluster inside WSL 2 on Windows 11, with Docker or Firecracker.
order: 6
section: Set up
---

Lewbox runs inside WSL 2 like on any Linux machine, with a few settings first. It suits one machine: the orchestrator and a one-node cluster, for development or a small lab.

## What you need

- Windows 11 with WSL 2 and a Linux distribution such as Ubuntu 24.04.
- systemd turned on in WSL, because `sandboxd` is a systemd service.
- For Firecracker, nested virtualization, so WSL has `/dev/kvm`.

## 1. Turn on nested virtualization (Firecracker only)

In Windows, add this to `%UserProfile%\.wslconfig`:

```ini
[wsl2]
nestedVirtualization=true
```

## 2. Turn on systemd

In WSL, add this to `/etc/wsl.conf`:

```ini
[boot]
systemd=true
```

Then, in Windows, restart WSL and open it again:

```powershell
wsl --shutdown
```

Check it inside WSL: `ls /run/systemd/system` lists files, and for Firecracker `ls -l /dev/kvm` shows the device.

## 3. Install Lewbox

Install the CLI as a normal user with `sudo` ([Install the CLI](install-the-cli.md)), and start the orchestrator ([Quickstart](../getting-started/quickstart.md)).

WSL's `eth0` address changes every time WSL restarts, so don't advertise a cluster at it. Keep everything on loopback:

```bash
lewbox install                                                  # Docker, local mode
lewbox install --runtime firecracker --public-host 127.0.0.1    # Firecracker, a one-node cluster
lewbox node add
```

Firecracker can't use local mode, so `--public-host 127.0.0.1` starts a one-node cluster instead. Either way, Lewbox binds AerolVM's API, SSH gateway and cluster ports to `127.0.0.1`. Such a cluster can't take other nodes. Nested virtualization can make Firecracker boot slowly; if a create fails with a `vsock handshake` error, raise [`firecracker_handshake_timeout`](../clusters/advanced-settings.md#firecracker-boot-wait) (for example `30s`).

## What `lewbox install` checks on WSL

When `/proc` says the kernel is Microsoft's, `lewbox install` adds a `wsl` check:

| Result | Means |
|---|---|
| Fails: running without systemd | Do [step 2](#2-turn-on-systemd), then try again |
| Fails: WSL's network overlaps Firecracker's `172.16.0.0/20` | WSL picks its NAT subnet from `172.16.0.0/12` at boot. Run `wsl --shutdown` in Windows so it picks another, then try again |
| Passes, with a note about the changing address | You passed a `--public-host` other than loopback. It works until WSL restarts. For one machine, use `--public-host 127.0.0.1` |

## Reaching it from Windows

WSL forwards `localhost` to Windows by default (`localhostForwarding`, on unless you turn it off), so the console and API are at `http://localhost:8080/` in a Windows browser, and AerolVM at `http://127.0.0.1:21212`.

With mirrored networking (`networkingMode=mirrored` in `.wslconfig`), WSL shares Windows's network addresses. Then the orchestrator's address decides who reaches it: the default `127.0.0.1:8080` is this computer only, while `--listen :8080` opens it to your network. See [Run the orchestrator](run-the-orchestrator.md#start-it).

## DNS and the private-network block

By default a cluster [blocks private networks](../clusters/advanced-settings.md#private-networks) for its sandboxes, but leaves the node's own DNS server open so they keep DNS. On WSL that server is usually the Windows host, so sandboxes can reach the Windows host's address on any port.

If that matters, give WSL a public resolver instead. In `/etc/wsl.conf`:

```ini
[network]
generateResolvConf=false
```

Run `wsl --shutdown` in Windows and open WSL again. Then replace `/etc/resolv.conf` with your own:

```bash
sudo rm -f /etc/resolv.conf
echo 'nameserver 1.1.1.1' | sudo tee /etc/resolv.conf
lewbox node configure
```

Lewbox reads the resolvers when it applies settings, so `lewbox node configure` rewrites the block without the old address.

## Next

- [Quickstart](../getting-started/quickstart.md)
- [Turn on the firewall](../operations/firewall.md)
- [Troubleshooting](../operations/troubleshooting.md)
