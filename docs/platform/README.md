---
title: Lewbox documentation
description: Install AerolVM on your machines, join them into clusters, and manage them all from one server.
order: 0
---

Lewbox runs [AerolVM](https://github.com/aerol-ai/microvm) sandbox clusters for you. One CLI installs AerolVM on a machine, starts or joins a cluster, and registers it with the Lewbox orchestrator, which keeps checking it from then on.

```bash
lewbox serve                                     # the orchestrator
lewbox install --public-host 10.0.0.5            # on each machine
lewbox node add node-1 --new-cluster eu-west     # the first one
lewbox node add node-2 --cluster eu-west         # every one after it
```

New here? Start with the **[Quickstart](getting-started/quickstart.md)**: one machine, about five minutes. If you are setting up workspaces for other people, see **[what your customers see](../consumer/README.md)** in the customer book.

A few starting points: [requirements](setup/requirements.md), [installing the CLI](setup/install-the-cli.md), [running the orchestrator](setup/run-the-orchestrator.md), [starting a cluster](clusters/start-a-cluster.md), and the [CLI reference](reference/cli.md). For the whole picture first, read the [concepts](getting-started/concepts.md).

Contributors: see [AGENTS.md](../../AGENTS.md), [web console development](../../web/README.md) and the [dev cluster](../../deploy/dev-cluster/README.md). The design notes are in [docs/design](../design/): [CLI commands](../design/cli-commands.md), [CLI conventions](../design/cli-conventions.md) and the [AerolVM integration](../design/aerolvm-integration.md). They are for contributors and are not part of either book.

## What's built

Built and tested end to end: the orchestrator, the admin web console, accounts and sign-in, access tokens, organizations with members and API keys, customer sign-up and setup links, plans (one region per workspace), sandbox keys, sandboxes and usage, snapshots, the customer portal, installing AerolVM, starting and joining clusters, registering existing clusters, health checks, removing nodes and clusters, and updating. Planned: webhooks and cluster-wide rolling upgrades.
