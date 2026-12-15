---
title: Customer documentation
description: Run sandboxes in your workspace, with an API key and the AerolVM or E2B SDK.
order: 0
---

A **workspace** is your team's place in Lewbox. It owns your sandboxes, snapshots, usage and API keys, and it runs in exactly one **region**, the location your provider picked for you. Everyone in the workspace shares that region and those sandboxes. Your provider runs the region and sets your plan; you never manage its machines.

Your apps talk to the region's API directly with a sandbox API key. Lewbox itself is not in the path of a sandbox request.

New here? Start with the **[Quickstart](getting-started/quickstart.md)**: create a workspace, get a key, and run your first sandbox.

A few starting points: [workspaces and members](getting-started/workspaces.md), [sandbox API keys](sandboxes/api-keys.md), the [AerolVM SDK](sandboxes/aerolvm-sdk.md) and [E2B SDK](sandboxes/e2b.md), [sandboxes and snapshots](sandboxes/sandboxes-and-snapshots.md), and [usage and limits](usage/usage-and-limits.md). For the routes your backend can call, see the [management API](reference/management-api.md).

Running Lewbox for other people? That is the [platform book](../platform/README.md).
