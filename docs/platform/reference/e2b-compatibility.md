---
title: E2B compatibility
description: What the JavaScript E2B SDK can do against a Docker region, per Lewbox release.
order: 5
section: Reference
---

Lewbox does not implement E2B: AerolVM serves an E2B-compatible endpoint at `/e2b` on every cluster, and this page records what the [E2B JavaScript SDK](https://github.com/e2b-dev/e2b) can do against it. What works depends on the runtime. A Docker cluster runs the sandboxes the SDK creates. A Firecracker cluster answers on `/e2b`, but the E2B API has no runtime field, so AerolVM asks for a Docker sandbox and the node's create policy refuses it; no E2B sandbox starts there. Use the AerolVM SDK with `runtime: "firecracker"` on those clusters. The Firecracker column below is from that run: the create calls reached the endpoint and were refused, and the capabilities that need a sandbox are marked untested for that reason, not because the endpoint is missing.

`make e2b-compat` runs the SDK's public surface against a fresh dev cluster of each runtime and regenerates the tables below. There is one table per Lewbox minor release, newest first. Each heading names the Lewbox version, the AerolVM pin from `internal/aerolvm/release.go` and the E2B SDK version; a Go test fails when the newest table is stale for the pin.

| Cell | Meaning |
|---|---|
| ✅ supported | The SDK call completed and its result matched. |
| ⚠️ partial | It works with a caveat, in the Notes. |
| ❌ not supported | The call reached the endpoint and failed. These are AerolVM's to fix, not Lewbox's. |
| — not served | The runtime has no E2B endpoint. |
| untested | Not exercised by this check, with the reason in Notes. |

The first step of each run is a fresh dev cluster, so a result never depends on what ran before. Only the JavaScript SDK is checked; the Python SDK is not.

## lewbox v0.8 · AerolVM v0.7.14 · e2b (JS) 2.50.0

| Capability | Docker | Firecracker | Notes |
|---|---|---|---|
| create (defaults) | ✅ | ❌ | sandbox starts; Firecracker: HTTP 403: 403: create refused by policy rule "runtimes": runtime "docker" is not allowed on this server |
| create (template) | ⚠️ | ❌ | the base template works; only base is accepted (ubuntu:22.04 is refused); Firecracker: HTTP 403: 403: create refused by policy rule "runtimes": runtime "docker" is not allowed on this server |
| create (metadata) | ✅ | ❌ | getInfo returns it; Firecracker: HTTP 403: 403: create refused by policy rule "runtimes": runtime "docker" is not allowed on this server |
| create (envs) | ✅ | ❌ | a command sees it; Firecracker: HTTP 403: 403: create refused by policy rule "runtimes": runtime "docker" is not allowed on this server |
| commands.run (stdout) | ✅ | untested | stdout matches |
| commands.run (stderr) | ✅ | untested | stderr matches |
| commands.run (exit code) | ✅ | untested | CommandExitError carries 7 |
| commands.run (background) | ✅ | untested | pid appears in commands.list |
| commands.kill | ✅ | untested | process stops |
| files.write | ⚠️ | untested | a directory component is dropped: a write under /tmp lands at / |
| files.read | ✅ | untested | reads the text back |
| files.list | ✅ | untested | lists the file |
| files.makeDir | ✅ | untested | the directory exists |
| files.rename | ✅ | untested | the new path exists |
| files.remove | ✅ | untested | the file is gone |
| files.watch | ❌ | untested | 2: [unknown] HTTP 501 |
| setTimeout | ✅ | untested | endAt moves later |
| auto-kill on timeout | ❌ | untested | still running after its timeout |
| pause | ✅ | untested | connect resumes it with its files |
| isRunning | ⚠️ | untested | true while running; a paused sandbox answers 409, which the SDK throws |
| connect by ID | ✅ | untested | commands work on the connection |
| list | ✅ | untested | the running sandbox is listed |
| getInfo | ✅ | untested | sandbox info returns |
| getMetrics | ❌ | untested | HTTP 404: 404: 404 page not found |
| createSnapshot and listSnapshots | ✅ | untested | a snapshot is created and listed |
| fork | ❌ | untested | Sandbox sb-… not found |
| pty.create | ✅ | untested | a PTY opens |
| getHost (port forwarding) | ⚠️ | untested | builds a URL; this machine cannot reach it |
| Volume create/connect/list, volumeMounts | untested | untested | needs platform volumes, which the /e2b proxy does not serve |
| Secret create/update/get/list, iam tokens | untested | untested | not served by the /e2b proxy |
| Template, build, ReadyCmd, waitFor* | untested | untested | needs a template build service; not part of this check |
| sandbox.git.* | untested | untested | not served by the /e2b proxy |
| allowInternetAccess, network rules, updateNetwork, iam, mcp | untested | untested | needs egress and identity setup; not part of this check |
| uploadUrl, downloadUrl, getMcpUrl, getMcpToken | untested | untested | not served by the /e2b proxy |
| sendStdin, closeStdin, connect, stdin and callback forms | untested | untested | not exercised by this check |
| Sandbox.getInfo/setTimeout/pause/kill by ID, list filters and order | untested | untested | the instance forms are tested here |
| secure, sandboxUrl, timeouts beyond timeoutMs | untested | untested | not exercised by this check |
| new E2B(), Template/Volume/Secret subclasses | untested | untested | needs a control plane the proxy does not serve |

## lewbox v0.7 · AerolVM v0.7.11 · e2b (JS) 2.50.0

| Capability | Docker | Firecracker | Notes |
|---|---|---|---|
| create (defaults) | ✅ | ❌ | sandbox starts; Firecracker: HTTP 403: 403: create refused by policy rule "runtimes": runtime "docker" is not allowed on this server |
| create (template) | ⚠️ | ❌ | the base template works; only base is accepted (ubuntu:22.04 is refused); Firecracker: HTTP 403: 403: create refused by policy rule "runtimes": runtime "docker" is not allowed on this server |
| create (metadata) | ✅ | ❌ | getInfo returns it; Firecracker: HTTP 403: 403: create refused by policy rule "runtimes": runtime "docker" is not allowed on this server |
| create (envs) | ✅ | ❌ | a command sees it; Firecracker: HTTP 403: 403: create refused by policy rule "runtimes": runtime "docker" is not allowed on this server |
| commands.run (stdout) | ✅ | untested | stdout matches |
| commands.run (stderr) | ✅ | untested | stderr matches |
| commands.run (exit code) | ✅ | untested | CommandExitError carries 7 |
| commands.run (background) | ✅ | untested | pid appears in commands.list |
| commands.kill | ✅ | untested | process stops |
| files.write | ⚠️ | untested | a directory component is dropped: a write under /tmp lands at / |
| files.read | ✅ | untested | reads the text back |
| files.list | ✅ | untested | lists the file |
| files.makeDir | ✅ | untested | the directory exists |
| files.rename | ✅ | untested | the new path exists |
| files.remove | ✅ | untested | the file is gone |
| files.watch | ❌ | untested | 2: [unknown] HTTP 501 |
| setTimeout | ✅ | untested | endAt moves later |
| auto-kill on timeout | ❌ | untested | still running after its timeout |
| pause | ✅ | untested | connect resumes it with its files |
| isRunning | ⚠️ | untested | true while running; a paused sandbox answers 409, which the SDK throws |
| connect by ID | ✅ | untested | commands work on the connection |
| list | ✅ | untested | the running sandbox is listed |
| getInfo | ✅ | untested | sandbox info returns |
| getMetrics | ❌ | untested | HTTP 404: 404: 404 page not found |
| createSnapshot and listSnapshots | ✅ | untested | a snapshot is created and listed |
| fork | ❌ | untested | Sandbox sb-… not found |
| pty.create | ✅ | untested | a PTY opens |
| getHost (port forwarding) | ⚠️ | untested | builds a URL; this machine cannot reach it |
| Volume create/connect/list, volumeMounts | untested | untested | needs platform volumes, which the /e2b proxy does not serve |
| Secret create/update/get/list, iam tokens | untested | untested | not served by the /e2b proxy |
| Template, build, ReadyCmd, waitFor* | untested | untested | needs a template build service; not part of this check |
| sandbox.git.* | untested | untested | not served by the /e2b proxy |
| allowInternetAccess, network rules, updateNetwork, iam, mcp | untested | untested | needs egress and identity setup; not part of this check |
| uploadUrl, downloadUrl, getMcpUrl, getMcpToken | untested | untested | not served by the /e2b proxy |
| sendStdin, closeStdin, connect, stdin and callback forms | untested | untested | not exercised by this check |
| Sandbox.getInfo/setTimeout/pause/kill by ID, list filters and order | untested | untested | the instance forms are tested here |
| secure, sandboxUrl, timeouts beyond timeoutMs | untested | untested | not exercised by this check |
| new E2B(), Template/Volume/Secret subclasses | untested | untested | needs a control plane the proxy does not serve |

## lewbox v0.6 · AerolVM v0.7.7 · e2b (JS) 2.50.0

| Capability | Docker | Firecracker | Notes |
|---|---|---|---|
| create (defaults) | ✅ | ❌ | sandbox starts; Firecracker: HTTP 403: 403: create refused by policy rule "runtimes": runtime "docker" is not allowed on this server |
| create (template) | ⚠️ | ❌ | the base template works; only base is accepted (ubuntu:22.04 is refused); Firecracker: HTTP 403: 403: create refused by policy rule "runtimes": runtime "docker" is not allowed on this server |
| create (metadata) | ✅ | ❌ | getInfo returns it; Firecracker: HTTP 403: 403: create refused by policy rule "runtimes": runtime "docker" is not allowed on this server |
| create (envs) | ✅ | ❌ | a command sees it; Firecracker: HTTP 403: 403: create refused by policy rule "runtimes": runtime "docker" is not allowed on this server |
| commands.run (stdout) | ✅ | untested | stdout matches |
| commands.run (stderr) | ✅ | untested | stderr matches |
| commands.run (exit code) | ✅ | untested | CommandExitError carries 7 |
| commands.run (background) | ✅ | untested | pid appears in commands.list |
| commands.kill | ✅ | untested | process stops |
| files.write | ⚠️ | untested | a directory component is dropped: a write under /tmp lands at / |
| files.read | ✅ | untested | reads the text back |
| files.list | ✅ | untested | lists the file |
| files.makeDir | ✅ | untested | the directory exists |
| files.rename | ✅ | untested | the new path exists |
| files.remove | ✅ | untested | the file is gone |
| files.watch | ❌ | untested | 2: [unknown] HTTP 501 |
| setTimeout | ✅ | untested | endAt moves later |
| auto-kill on timeout | ❌ | untested | still running after its timeout |
| pause | ✅ | untested | connect resumes it with its files |
| isRunning | ⚠️ | untested | true while running; a paused sandbox answers 409, which the SDK throws |
| connect by ID | ✅ | untested | commands work on the connection |
| list | ✅ | untested | the running sandbox is listed |
| getInfo | ✅ | untested | sandbox info returns |
| getMetrics | ❌ | untested | HTTP 404: 404: 404 page not found |
| createSnapshot and listSnapshots | ✅ | untested | a snapshot is created and listed |
| fork | ❌ | untested | Sandbox sb-… not found |
| pty.create | ✅ | untested | a PTY opens |
| getHost (port forwarding) | ⚠️ | untested | builds a URL; this machine cannot reach it |
| Volume create/connect/list, volumeMounts | untested | untested | needs platform volumes, which the /e2b proxy does not serve |
| Secret create/update/get/list, iam tokens | untested | untested | not served by the /e2b proxy |
| Template, build, ReadyCmd, waitFor* | untested | untested | needs a template build service; not part of this check |
| sandbox.git.* | untested | untested | not served by the /e2b proxy |
| allowInternetAccess, network rules, updateNetwork, iam, mcp | untested | untested | needs egress and identity setup; not part of this check |
| uploadUrl, downloadUrl, getMcpUrl, getMcpToken | untested | untested | not served by the /e2b proxy |
| sendStdin, closeStdin, connect, stdin and callback forms | untested | untested | not exercised by this check |
| Sandbox.getInfo/setTimeout/pause/kill by ID, list filters and order | untested | untested | the instance forms are tested here |
| secure, sandboxUrl, timeouts beyond timeoutMs | untested | untested | not exercised by this check |
| new E2B(), Template/Volume/Secret subclasses | untested | untested | needs a control plane the proxy does not serve |

## lewbox v0.6 · AerolVM v0.7.0 · e2b (JS) 2.50.0

| Capability | Docker | Firecracker | Notes |
|---|---|---|---|
| create (defaults) | ✅ | ❌ | sandbox starts; Firecracker: HTTP 403: 403: create refused by policy rule "runtimes": runtime "docker" is not allowed on this server |
| create (template) | ⚠️ | ❌ | the base template works; only base is accepted (ubuntu:22.04 is refused); Firecracker: HTTP 403: 403: create refused by policy rule "runtimes": runtime "docker" is not allowed on this server |
| create (metadata) | ✅ | ❌ | getInfo returns it; Firecracker: HTTP 403: 403: create refused by policy rule "runtimes": runtime "docker" is not allowed on this server |
| create (envs) | ✅ | ❌ | a command sees it; Firecracker: HTTP 403: 403: create refused by policy rule "runtimes": runtime "docker" is not allowed on this server |
| commands.run (stdout) | ✅ | untested | stdout matches |
| commands.run (stderr) | ✅ | untested | stderr matches |
| commands.run (exit code) | ✅ | untested | CommandExitError carries 7 |
| commands.run (background) | ✅ | untested | pid appears in commands.list |
| commands.kill | ✅ | untested | process stops |
| files.write | ⚠️ | untested | a directory component is dropped: a write under /tmp lands at / |
| files.read | ✅ | untested | reads the text back |
| files.list | ✅ | untested | lists the file |
| files.makeDir | ✅ | untested | the directory exists |
| files.rename | ✅ | untested | the new path exists |
| files.remove | ✅ | untested | the file is gone |
| files.watch | ❌ | untested | 2: [unknown] HTTP 501 |
| setTimeout | ✅ | untested | endAt moves later |
| auto-kill on timeout | ❌ | untested | still running after its timeout |
| pause | ✅ | untested | connect resumes it with its files |
| isRunning | ⚠️ | untested | true while running; a paused sandbox answers 409, which the SDK throws |
| connect by ID | ✅ | untested | commands work on the connection |
| list | ✅ | untested | the running sandbox is listed |
| getInfo | ✅ | untested | sandbox info returns |
| getMetrics | ❌ | untested | HTTP 404: 404: 404 page not found |
| createSnapshot and listSnapshots | ✅ | untested | a snapshot is created and listed |
| fork | ❌ | untested | Sandbox sb-… not found |
| pty.create | ✅ | untested | a PTY opens |
| getHost (port forwarding) | ⚠️ | untested | builds a URL; this machine cannot reach it |
| Volume create/connect/list, volumeMounts | untested | untested | needs platform volumes, which the /e2b proxy does not serve |
| Secret create/update/get/list, iam tokens | untested | untested | not served by the /e2b proxy |
| Template, build, ReadyCmd, waitFor* | untested | untested | needs a template build service; not part of this check |
| sandbox.git.* | untested | untested | not served by the /e2b proxy |
| allowInternetAccess, network rules, updateNetwork, iam, mcp | untested | untested | needs egress and identity setup; not part of this check |
| uploadUrl, downloadUrl, getMcpUrl, getMcpToken | untested | untested | not served by the /e2b proxy |
| sendStdin, closeStdin, connect, stdin and callback forms | untested | untested | not exercised by this check |
| Sandbox.getInfo/setTimeout/pause/kill by ID, list filters and order | untested | untested | the instance forms are tested here |
| secure, sandboxUrl, timeouts beyond timeoutMs | untested | untested | not exercised by this check |
| new E2B(), Template/Volume/Secret subclasses | untested | untested | needs a control plane the proxy does not serve |
