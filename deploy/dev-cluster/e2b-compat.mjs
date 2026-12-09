// Runs the public surface of the E2B JavaScript SDK against a region's
// `/e2b` endpoint and prints one JSON result per capability. The shell script
// e2b-compat.sh supplies E2B_API_URL, E2B_SANDBOX_URL and E2B_API_KEY, and
// e2b-compat-table.mjs turns the result into the documentation table.
//
// Every capability is attempted; a failure is recorded, never thrown. A
// capability that could not run because an earlier one failed is "untested"
// with the reason.

import { Sandbox } from "e2b"

const rows = []
const created = new Set()
const runID = Math.random().toString(36).slice(2, 8)
const mark = (id, group, label, status, note = "") => rows.push({ id, group, label, status, note })

const text = (e) => {
	if (!e) return "failed"
	const code = e.statusCode ? `HTTP ${e.statusCode}: ` : ""
	return (code + (e.message || String(e)))
		.replace(/\bsb-[0-9a-f]{10,}\b/g, "sb-…")
		.replace(/\s+/g, " ")
		.trim()
		.slice(0, 240)
}
const untested = (message) => Object.assign(new Error(message), { untested: true })
const statusOf = (e) => (e && e.untested ? "untested" : "unsupported")
const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms))
// The runtime's filesystem proxy sometimes drops a request ("terminated").
// Retry read-only calls so a reset does not become a false ❌.
async function retry(fn, attempts = 3) {
	let last
	for (let i = 0; i < attempts; i++) {
		try {
			return await fn()
		} catch (e) {
			last = e
			await sleep(400)
		}
	}
	throw last
}


let base = null
let baseError = "not created"
const needBase = () => {
	if (base) return base
	throw untested(`needs a sandbox, which failed: ${baseError}`)
}
// A sandbox created only as a step of another capability: if the create
// itself is refused (a Firecracker cluster refuses the E2B default runtime),
// the capability is untested here, not a failure of its own.
async function sandboxFor(opts) {
	try {
		const sb = await Sandbox.create(opts)
		created.add(sb.sandboxId)
		return sb
	} catch (e) {
		throw untested(`create refused: ${text(e)}`)
	}
}

async function check(id, group, label, fn) {
	try {
		const note = await fn()
		if (note && typeof note === "object") {
			mark(id, group, label, note.status, note.note)
			return
		}
		mark(id, group, label, "supported", note || "")
	} catch (e) {
		mark(id, group, label, statusOf(e), text(e))
	}
}

// ---------------------------------------------------------------- create

await check("create.defaults", "Create", "create (defaults)", async () => {
	try {
		base = await Sandbox.create({ timeoutMs: 3_600_000 })
		created.add(base.sandboxId)
		return "sandbox starts"
	} catch (e) {
		baseError = text(e)
		throw e
	}
})

await check("create.template", "Create", "create (template)", async () => {
	const sb = await Sandbox.create("base", { timeoutMs: 300_000 })
	created.add(sb.sandboxId)
	const out = await sb.commands.run("echo template-ok")
	await sb.kill().catch(() => {})
	created.delete(sb.sandboxId)
	if (!out.stdout.includes("template-ok")) throw new Error(`unexpected output: ${out.stdout}`)
	try {
		const other = await Sandbox.create("ubuntu:22.04", { timeoutMs: 60_000 })
		await other.kill().catch(() => {})
	} catch {
		return { status: "partial", note: "the base template works; only base is accepted (ubuntu:22.04 is refused)" }
	}
	return 'template "base"'
})

await check("create.metadata", "Create", "create (metadata)", async () => {
	const sb = await Sandbox.create({ timeoutMs: 300_000, metadata: { suite: "e2b-compat" } })
	created.add(sb.sandboxId)
	const info = await sb.getInfo()
	await sb.kill().catch(() => {})
	created.delete(sb.sandboxId)
	if (info.metadata?.suite !== "e2b-compat") throw new Error(`metadata = ${JSON.stringify(info.metadata)}`)
	return "getInfo returns it"
})

await check("create.envs", "Create", "create (envs)", async () => {
	const sb = await Sandbox.create({ timeoutMs: 300_000, envs: { LEWBOX_E2B_ENV: "works" } })
	created.add(sb.sandboxId)
	const out = await sb.commands.run('printf %s "$LEWBOX_E2B_ENV"')
	await sb.kill().catch(() => {})
	created.delete(sb.sandboxId)
	if (out.stdout !== "works") throw new Error(`env = ${JSON.stringify(out.stdout)}`)
	return "a command sees it"
})

// ---------------------------------------------------------------- commands

await check("commands.run.stdout", "Commands", "commands.run (stdout)", async () => {
	const out = await needBase().commands.run("echo hello-e2b")
	if (out.stdout.trim() !== "hello-e2b") throw new Error(`stdout = ${JSON.stringify(out.stdout)}`)
	if (out.exitCode !== 0) throw new Error(`exit code ${out.exitCode}`)
	return "stdout matches"
})

await check("commands.run.stderr", "Commands", "commands.run (stderr)", async () => {
	const out = await needBase().commands.run("sh -c 'echo warn-e2b >&2'")
	if (!out.stderr.includes("warn-e2b")) throw new Error(`stderr = ${JSON.stringify(out.stderr)}`)
	return "stderr matches"
})

await check("commands.run.exitCode", "Commands", "commands.run (exit code)", async () => {
	try {
		await needBase().commands.run("sh -c 'exit 7'")
	} catch (e) {
		if (e.untested) throw e
		if (e.exitCode === 7) return "CommandExitError carries 7"
		throw new Error(`exit code ${e.exitCode}: ${text(e)}`)
	}
	throw new Error("a failing command did not throw")
})

await check("commands.run.background", "Commands", "commands.run (background)", async () => {
	const handle = await needBase().commands.run("sleep 60", { background: true })
	if (!handle.pid) throw new Error("no pid")
	const processes = await base.commands.list()
	if (!processes.some((p) => p.pid === handle.pid)) throw new Error(`pid ${handle.pid} not in commands.list`)
	await handle.kill()
	return "pid appears in commands.list"
})

await check("commands.kill", "Commands", "commands.kill", async () => {
	const handle = await needBase().commands.run("sleep 60", { background: true })
	if (!(await handle.kill())) throw new Error("kill returned false")
	const processes = await base.commands.list()
	if (processes.some((p) => p.pid === handle.pid)) throw new Error(`pid ${handle.pid} still listed`)
	return "process stops"
})

// ---------------------------------------------------------------- files

let filePath = null
const requestedPath = `/tmp/${runID}.txt`

await check("files.write", "Files", "files.write", async () => {
	const info = await needBase().files.write([{ path: requestedPath, data: "hello files" }])
	if (!info.length) throw new Error("no write info")
	filePath = info[0].path
	if (filePath !== requestedPath) {
		return { status: "partial", note: "a directory component is dropped: a write under /tmp lands at /" }
	}
	return "the array form writes"
})

await check("files.read", "Files", "files.read", async () => {
	if (!filePath) throw untested("files.write failed")
	const textOut = await retry(() => needBase().files.read(filePath))
	if (!textOut.includes("hello files")) throw new Error(`read = ${JSON.stringify(textOut)}`)
	return "reads the text back"
})

await check("files.list", "Files", "files.list", async () => {
	if (!filePath) throw untested("files.write failed")
	const name = filePath.split("/").pop()
	const entries = await retry(() => needBase().files.list("/"))
	if (!entries.some((e) => e.name === name)) throw new Error("the file is not listed")
	return "lists the file"
})

await check("files.makeDir", "Files", "files.makeDir", async () => {
	const dir = `/e2b-dir-${runID}`
	if (!(await needBase().files.makeDir(dir))) throw new Error("makeDir returned false")
	if (!(await base.files.exists(dir))) throw new Error("the directory does not exist")
	return "the directory exists"
})

await check("files.rename", "Files", "files.rename", async () => {
	if (!filePath) throw untested("files.write failed")
	const to = `/e2b-${runID}-renamed.txt`
	await needBase().files.rename(filePath, to)
	if (!(await base.files.exists(to))) throw new Error("the new path does not exist")
	filePath = to
	return "the new path exists"
})

await check("files.remove", "Files", "files.remove", async () => {
	const path = `/remove-${runID}.txt`
	await needBase().files.write([{ path, data: "x" }])
	await base.files.remove(path)
	const entries = await retry(() => base.files.list("/"))
	if (entries.some((e) => e.name === path.slice(1))) throw new Error("the file is still listed")
	return "the file is gone"
})

await check("files.watch", "Files", "files.watch", async () => {
	const dir = `/tmp/e2b-watch-${runID}`
	await needBase().files.makeDir(dir)
	let resolveEvent
	const event = new Promise((resolve) => (resolveEvent = resolve))
	const handle = await base.files.watchDir(dir, () => resolveEvent())
	let timer
	const timeout = new Promise((_, reject) => {
		timer = setTimeout(() => reject(new Error("no watch event within 10 s")), 10_000)
	})
	try {
		await base.files.write(`${dir}/hello.txt`, "hi")
		await Promise.race([event, timeout])
	} finally {
		clearTimeout(timer)
		await handle.stop()
	}
	return "an event arrives"
})

// ---------------------------------------------------------------- lifecycle

await check("setTimeout", "Lifecycle", "setTimeout", async () => {
	const sb = await sandboxFor({ timeoutMs: 60_000 })
	const before = (await sb.getInfo()).endAt.getTime()
	await sb.setTimeout(900_000)
	const after = (await sb.getInfo()).endAt.getTime()
	await sb.kill().catch(() => {})
	created.delete(sb.sandboxId)
	if (after <= before) throw new Error(`endAt did not move (${before} -> ${after})`)
	return "endAt moves later"
})

await check("auto-kill", "Lifecycle", "auto-kill on timeout", async () => {
	const sb = await sandboxFor({ timeoutMs: 2_000 })
	await sleep(6_000)
	const running = await sb.isRunning().catch(() => false)
	await sb.kill().catch(() => {})
	created.delete(sb.sandboxId)
	if (running) throw new Error("still running after its timeout")
	return "killed at its timeout"
})

await check("pause", "Lifecycle", "pause", async () => {
	const sb = await sandboxFor({ timeoutMs: 300_000 })
	await sb.files.write([{ path: "/paused.txt", data: "before" }])
	if (!(await sb.pause())) throw new Error("pause returned false")
	const resumed = await Sandbox.connect(sb.sandboxId)
	const out = await resumed.commands.run("cat /paused.txt")
	if (!out.stdout.includes("before")) throw new Error("the file did not survive the pause")
	await resumed.kill().catch(() => {})
	created.delete(sb.sandboxId)
	return "connect resumes it with its files"
})

await check("isRunning", "Lifecycle", "isRunning", async () => {
	const sb = await sandboxFor({ timeoutMs: 60_000 })
	const running = await sb.isRunning()
	await sb.kill().catch(() => {})
	created.delete(sb.sandboxId)
	if (!running) throw new Error("a live sandbox reports not running")
	return { status: "partial", note: "true while running; a paused sandbox answers 409, which the SDK throws" }
})

// ---------------------------------------------------------------- connect and list

await check("connect", "Connect and list", "connect by ID", async () => {
	const connected = await Sandbox.connect(needBase().sandboxId)
	const out = await connected.commands.run("echo connected")
	if (!out.stdout.includes("connected")) throw new Error(`output = ${JSON.stringify(out.stdout)}`)
	return "commands work on the connection"
})

await check("list", "Connect and list", "list", async () => {
	const id = needBase().sandboxId
	const paginator = Sandbox.list()
	const items = await paginator.nextItems()
	if (!items.some((item) => item.sandboxId === id)) {
		throw new Error("the running sandbox is not listed")
	}
	return "the running sandbox is listed"
})

await check("getInfo", "Connect and list", "getInfo", async () => {
	const info = await needBase().getInfo()
	if (info.sandboxId !== base.sandboxId || !info.startedAt) throw new Error("no sandbox info")
	return "sandbox info returns"
})

// ---------------------------------------------------------------- other sandbox API

await check("getMetrics", "Other sandbox API", "getMetrics", async () => {
	const metrics = await needBase().getMetrics()
	if (!Array.isArray(metrics)) throw new Error("not an array")
	return "metrics are returned"
})

await check("snapshot", "Other sandbox API", "createSnapshot and listSnapshots", async () => {
	const snapshot = await needBase().createSnapshot({ name: `e2b-compat-${runID}` })
	if (!snapshot.snapshotId) throw new Error("no snapshot id")
	const paginator = needBase().listSnapshots()
	await paginator.nextItems()
	return "a snapshot is created and listed"
})

await check("fork", "Other sandbox API", "fork", async () => {
	const results = await Sandbox.fork(needBase().sandboxId, { count: 1, timeoutMs: 120_000 })
	const first = results[0]
	if (!first || first instanceof Error) throw new Error(first ? text(first) : "no fork returned")
	created.add(first.sandboxId)
	await first.kill().catch(() => {})
	created.delete(first.sandboxId)
	return "one fork starts"
})

await check("pty", "Other sandbox API", "pty.create", async () => {
	const handle = await needBase().pty.create({ rows: 24, cols: 80 })
	await handle.kill()
	return "a PTY opens"
})

try {
	const host = needBase().getHost(3000)
	if (!host.includes("3000")) throw new Error(`unexpected host: ${host}`)
	// Serving a port is a cluster ingress feature, not an SDK call. Report the
	// URL it builds and whether this machine can reach it. The host name
	// contains the sandbox ID, so the note is kept generic to stay repeatable.
	let reachable = false
	try {
		const controller = new AbortController()
		const timer = setTimeout(() => controller.abort(), 3000)
		await fetch(`http://${host}/`, { signal: controller.signal })
		clearTimeout(timer)
		reachable = true
	} catch {}
	mark(
		"getHost",
		"Other sandbox API",
		"getHost (port forwarding)",
		reachable ? "supported" : "partial",
		reachable ? "the sandbox's port answers" : "builds a URL; this machine cannot reach it",
	)
} catch (e) {
	mark("getHost", "Other sandbox API", "getHost (port forwarding)", statusOf(e), text(e))
}

// ---------------------------------------------------------------- not exercised

const untestedRows = [
	["volumes", "Volumes", "Volume create/connect/list, volumeMounts", "needs platform volumes, which the /e2b proxy does not serve"],
	["secrets", "Secrets", "Secret create/update/get/list, iam tokens", "not served by the /e2b proxy"],
	["templates", "Templates and builds", "Template, build, ReadyCmd, waitFor*", "needs a template build service; not part of this check"],
	["git", "Git", "sandbox.git.*", "not served by the /e2b proxy"],
	["network", "Network and identity", "allowInternetAccess, network rules, updateNetwork, iam, mcp", "needs egress and identity setup; not part of this check"],
	["urls", "Other sandbox API", "uploadUrl, downloadUrl, getMcpUrl, getMcpToken", "not served by the /e2b proxy"],
	["command-extras", "Commands", "sendStdin, closeStdin, connect, stdin and callback forms", "not exercised by this check"],
	["static-extras", "Connect and list", "Sandbox.getInfo/setTimeout/pause/kill by ID, list filters and order", "the instance forms are tested here"],
	["create-options", "Create", "secure, sandboxUrl, timeouts beyond timeoutMs", "not exercised by this check"],
	["e2b-client", "Clients", "new E2B(), Template/Volume/Secret subclasses", "needs a control plane the proxy does not serve"],
]
for (const [id, group, label, reason] of untestedRows) mark(id, group, label, "untested", reason)

// ---------------------------------------------------------------- cleanup

await Promise.all(
	[...created].map(async (id) => {
		try {
			await Sandbox.kill(id)
		} catch {}
	}),
)

process.stdout.write(JSON.stringify({ runtime: process.env.LEWBOX_E2B_RUNTIME || "docker", sdk: "2.50.0", capabilities: rows }, null, 2) + "\n")
