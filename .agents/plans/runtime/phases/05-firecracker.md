# 05 · Firecracker runtime

Status: **draft 2026-12-13**
Needs: [04](04-clusters.md). Part of: [runtime](../README.md).

## Overview

Nodes with `/dev/kvm` run sandboxes as Firecracker microVMs, built from the same OCI images, with the same API and SDK behaviour as Docker. The installer sets up the host (pinned Firecracker, jailer and guest kernel) on its own.

## Why

Docker shares the host kernel, so it isn't strong enough isolation for strangers' code. Firecracker gives each sandbox its own kernel behind KVM, and it's what makes memory snapshots possible in phase 06.

## Features

1. The `Runtime` interface gets a Firecracker implementation: create from an OCI image, exec, files, PTY and kill through the same in-sandbox agent.
2. Root filesystems are built from OCI images into ext4 images sized to the sandbox's disk, cached per image digest on the node.
3. Each VM runs under the jailer, as its own user, in its own cgroup and chroot.
4. Networking: a tap device per VM, with the same egress rules as Docker.
5. `lewbox install` on a KVM host downloads the pinned Firecracker, jailer and guest kernel, verifies their hashes and installs them. `--runtime=docker|firecracker|auto` (default `auto`: Firecracker when `/dev/kvm` works, else Docker).
6. A node reports its runtimes, Firecracker and kernel versions, and CPU model, for placement and (in phase 06) snapshot compatibility.

## MVP

Features 1–6. Done when the E2B SDK suite and the isolation tests pass on a Firecracker node.

## Optional

None.

## Future features

- Memory snapshots: [phase 06](06-snapshots.md).
- PVM (Firecracker without nested KVM): after 1.0, if cloud hosts without `/dev/kvm` matter.

## Design

- **Image to rootfs:** pull the image's layers (a registry client, verifying digests), unpack them into an ext4 image with `mkfs.ext4 -d`, sized to the request. Cached by digest and size.
- **Boot:** the pinned guest kernel, the rootfs as a virtio block device, the agent started as the guest's init helper, and the image's command and environment run on boot (AgentENV's cold path missed this, AENV-007).
- **Pinning:** Firecracker, the jailer and the kernel are pinned by version and SHA-256 in the source, as `main` pins AerolVM's installer.
- **Host prerequisites:** checked by preflight with a clear message for each (KVM access, cgroup v2, `ip`, `nft`, `mkfs.ext4`).

## API and data changes

- No new API. Sandboxes gain `runtime` (`docker` | `firecracker`), chosen by the template or a create option, defaulting to the cluster's default.
- Nodes report `firecracker_version`, `kernel_version`, `cpu_model`, `arch`.

## Security

### The user's notes

None given.

### Risks and how they're avoided

| Risk | Control |
| --- | --- |
| A VM escaping to the host | KVM, the jailer, chroot, a per-VM user and cgroup, seccomp. AgentENV's lab ran without the jailer (AENV-015); a test checks each of these on a running VM |
| A tampered Firecracker or kernel | Pinned SHA-256 hashes; a mismatch stops the install |
| Untrusted version strings | Checked with the release-tag regex before any path or command |
| A malicious image filling the host while unpacking | Unpacking is bounded by the requested disk size and runs as an unprivileged user |

## Tests

- The runtime conformance suite passes on Firecracker.
- The E2B SDK suite on a Firecracker node.
- Isolation: the same tests as Docker, plus a check that each VM process runs as its own user, in its own cgroup, under seccomp.
- Install on a KVM host and on a host without KVM (`auto` picks Docker).

## Docs

- `docs/platform/runtimes.md`: Docker vs Firecracker, when to use which, host requirements.

## Decisions

| # | Question | Recommendation |
| --- | --- | --- |
| 1 | Which Firecracker and kernel to pin | The newest Firecracker release and its recommended guest kernel at phase start, updated through a script like `main`'s `aerolvm-update.sh` |
| 2 | One cluster with both runtimes, or one runtime per cluster? | Both allowed; a sandbox stays on its runtime |
| 3 | gVisor for Docker nodes | No: Firecracker is the strong-isolation runtime |

## Not included

- QEMU, Cloud Hypervisor or other VMMs.
- GPU passthrough.

## Goals

The phase is done when all of these pass:

- [ ] The same install line on a fresh KVM host gives a Firecracker node, with Firecracker, jailer and kernel verified and installed.
- [ ] The E2B SDK suite passes on a Firecracker sandbox, including the image's start command running on boot.
- [ ] The isolation tests pass, and every VM runs jailed as its own user in its own cgroup.
- [ ] A cold create from a cached image takes under 3 s to an answering agent, recorded beside the Docker and AerolVM numbers.
- [ ] A host without `/dev/kvm` gets Docker under `auto`, and refuses `--runtime=firecracker` with a clear message.
