---
title: Quickstart
description: Run Lewbox, a working AerolVM node and your first sandbox on one Linux machine in about five minutes.
order: 1
section: Get started
---

Lewbox runs AerolVM sandbox clusters for you: it installs AerolVM on your machines, joins them into clusters, and keeps track of them from one server. This page gets you from nothing to a running node, then to a sandbox that prints `hello` and is cleaned up.

You need a Linux machine with systemd (a VM is fine), and a **normal user that can use `sudo`**: Lewbox refuses to run as root. If your server only gives you `root`, [create a user first](../setup/install-the-cli.md#first-a-normal-user-with-sudo). [Step 6](#6-run-your-first-sandbox) also needs **Node.js 20.18.1 or newer** (or 22+), the minimum of the E2B SDK it shows. See [Requirements](../setup/requirements.md) for the rest.

CI runs the commands on this page on a clean Ubuntu 24.04 machine on every release, from installing the CLI to the sandbox printing `hello`. The step-by-step time it took is in that release's `first-run.json` asset.

## 1. Install the CLI

<!-- first-run: install -->
```bash
curl -fsSL https://raw.githubusercontent.com/harlew-dev/lewbox/main/install.sh | sh
```

It downloads the latest release, checks it against the release's checksums and installs `lewbox` into `~/.local/bin`. If that folder isn't on your `PATH`, it adds it to `~/.profile` and `~/.bashrc` and prints the line to run in this shell. Run that line, or open a new terminal, before the next step. See [Install the CLI](../setup/install-the-cli.md) for a pinned version and the manual download.

The release includes the dashboard's web UI, which this machine needs because it runs the dashboard. Install it the same way on every node. `go install` also works on nodes, but only with Go 1.21 or later, which Ubuntu 22.04's `golang-go` isn't (see [Install the CLI](../setup/install-the-cli.md#with-go)).

## 2. Start the dashboard

The dashboard is the process `lewbox serve` runs. Start it in its own terminal and leave it running:

<!-- first-run: serve -->
```bash
lewbox serve
```

It listens on `127.0.0.1:8080` by default, so only this machine reaches it. On this machine the CLI talks to its data directly, so you don't need to sign in. [Run the dashboard](../setup/run-the-dashboard.md) covers the port, where its data lives, the first admin and the background checks.

In a browser, open [http://localhost:8080/](http://localhost:8080/) for the dashboard's web UI; see [Use the dashboard](use-the-dashboard.md).

Prefer Docker? See [Run with Docker](../setup/run-with-docker.md).

## 3. Install AerolVM

Back in your first terminal:

<!-- first-run: install-aerolvm -->
```bash
lewbox install
```

Lewbox checks the machine, asks you to confirm, then runs AerolVM's own installer with `sudo`. It prints each privileged command before running it, and masks any secrets. This takes a minute or two.

With no other flags, `install` uses **local mode**: AerolVM listens on `127.0.0.1:21212` only, with no TLS. That's right for trying things out. For machines other people reach, see [Start a cluster](../clusters/start-a-cluster.md).

For Firecracker microVMs instead of Docker containers, run `lewbox install --runtime firecracker --public-host 127.0.0.1` (it needs `/dev/kvm`). Firecracker needs a cluster, which local mode doesn't start, so this starts a one-node cluster instead. Lewbox binds AerolVM's API, SSH gateway and cluster ports to `127.0.0.1`. The egress gateway, its DNS and port 80 still listen on every interface, because sandboxes use them on the host's own addresses: `node add` lists them, and on a machine others can reach, run [`lewbox firewall enable`](../operations/firewall.md) after step 4. On Windows, see [Run on Windows (WSL2)](../setup/run-on-wsl.md).

## 4. Add this machine

<!-- first-run: node-add -->
```bash
lewbox node add
```

This turns on the AerolVM settings Lewbox needs, creates an admin token for Lewbox, and registers the machine as a one-node cluster named after the host.

## 5. Look at it

```bash
lewbox cluster list
lewbox node list
lewbox cluster check my-host     # use your cluster's slug from cluster list
```

```text
SLUG     RUNTIME  STATUS  NODES  VERSION  ENDPOINT
my-host  docker   ready   1      v0.7.11  http://127.0.0.1:21212
```

`ready` means every check passed. `cluster check` shows each check and how to fix any that fail.

AerolVM is running, and Lewbox knows about it.

## 6. Run your first sandbox

Get a key:

<!-- first-run: key -->
```bash
lewbox key create first-sandbox --expires-in 1h
```

On a fresh local instance this is also the first workspace: Lewbox creates a workspace named `default` on a plan named `default` in your only region (the plan is unlimited when Lewbox creates it) and says so. Against a remote dashboard, create a workspace and give it a plan first; see [Customers, plans and limits](../accounts/customers-and-plans.md).

It prints the key once, with the variables a sandbox client needs:

```text
name      : first-sandbox
region    : my-host (docker)
token_hint: avm_…4f2a

token: avm_…
SB_API_URL=http://127.0.0.1:21212
SB_API_TOKEN=avm_…
E2B_API_URL=http://127.0.0.1:21212/e2b
E2B_SANDBOX_URL=http://127.0.0.1:21212/e2b/runtime
E2B_API_KEY=avm_…

local mode: created workspace "default" on plan "default" (unlimited) in region "my-host"; pass --org default to use it
Save the token now: Lewbox keeps only its last four characters and cannot show it again.
```

Export the two AerolVM values, using what it printed:

<!-- first-run: env -->
```bash
export SB_API_URL=http://127.0.0.1:21212
export SB_API_TOKEN=avm_…
```

The example is in [examples/first-sandbox](https://github.com/harlew-dev/lewbox/tree/main/examples/first-sandbox). Copy it and install the SDK:

<!-- first-run: example-fetch -->
```bash
mkdir -p first-sandbox
curl -fsSL -o first-sandbox/package.json https://raw.githubusercontent.com/harlew-dev/lewbox/main/examples/first-sandbox/package.json
curl -fsSL -o first-sandbox/first-sandbox.mjs https://raw.githubusercontent.com/harlew-dev/lewbox/main/examples/first-sandbox/first-sandbox.mjs
npm --prefix first-sandbox install
```

`first-sandbox.mjs` creates a sandbox, runs one command and destroys it:

```js
import { MicroVM } from "@aerol-ai/aerolvm-sdk"

const avm = new MicroVM() // reads SB_API_URL and SB_API_TOKEN
const sb = await avm.create({ image: "ubuntu:22.04", cpu: 1, memoryMB: 1024 })
console.log((await sb.exec("echo hello")).stdout) // hello
await sb.destroy()
```

Run it:

<!-- first-run: sandbox -->
```bash
cd first-sandbox && node first-sandbox.mjs
```

```text
hello
```

The first run pulls `ubuntu:22.04`, so it takes longer than the runs after it.

Confirm it is gone:

<!-- first-run: list -->
```bash
lewbox sandbox list
```

```text
ID  REGION  STATUS  NAME  IMAGE  CPU  MEMORY  CREATED
Page 1 of 1 · 0 sandboxes
```

The example destroyed the sandbox itself. Revoke the key when you are done; it was created with a short lifetime for the same reason:

<!-- first-run: revoke -->
```bash
lewbox key revoke first-sandbox --org default --yes
```

### With the E2B SDK (Docker clusters only)

A Docker cluster also serves an E2B-compatible endpoint at `/e2b`. The key printed the three `E2B_*` variables; export them, then use the [E2B SDK](../../consumer/sandboxes/e2b.md) pinned to 2.50.0:

```text
E2B_API_URL=http://127.0.0.1:21212/e2b
E2B_SANDBOX_URL=http://127.0.0.1:21212/e2b/runtime
E2B_API_KEY=avm_…
```

```bash
npm i e2b@2.50.0
```

```ts
import { Sandbox } from "e2b"

const sbx = await Sandbox.create()
console.log((await sbx.commands.run("echo hello")).stdout)
await sbx.kill()
```

A Firecracker cluster serves `/e2b` too, but the E2B SDK cannot ask for Firecracker (its create has no runtime field), so every create there is refused. Use the AerolVM SDK above and pass `runtime: "firecracker"` to `avm.create(...)`.

## Next

- **[Concepts](concepts.md)**: the dashboard, clusters, nodes, and local vs remote mode.
- **[Try it with Docker](try-with-docker.md)**: a three-machine cluster on your laptop, no spare servers needed.
- **[Start a cluster](../clusters/start-a-cluster.md)**: real machines, reachable by others, that can grow.
- **[Add nodes](../clusters/add-nodes.md)**: join more machines with one command each.
- **[Sign in from anywhere](../accounts/sign-in.md)**: run the CLI against a remote dashboard.
- **[CLI reference](../reference/cli.md)**: every command and flag.
