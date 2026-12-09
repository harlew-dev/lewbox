// Renders one release's E2B compatibility table from e2b-compat.mjs results.
//
//   node e2b-compat-table.mjs docker.json firecracker.json
//   node e2b-compat-table.mjs docker.json -            # one runtime only
//
// LEWBOX_VERSION, AEROLVM_VERSION and E2B_VERSION set the heading.

import fs from "node:fs"

const [firstPath, secondPath] = process.argv.slice(2)
const version = process.env.LEWBOX_VERSION || "v0.6"
const aerolvm = process.env.AEROLVM_VERSION || "unknown"
const sdk = process.env.E2B_VERSION || "2.50.0"

const read = (path) => JSON.parse(fs.readFileSync(path, "utf8"))
const first = read(firstPath)
const second = secondPath && secondPath !== "-" ? read(secondPath) : null

const icon = (status) =>
	({
		supported: "✅",
		partial: "⚠️",
		unsupported: "❌",
		untested: "untested",
		not_served: "— not served",
	})[status] || status

const cell = (text) => String(text ?? "").replace(/\|/g, "\\|")

const secondById = new Map((second?.capabilities || []).map((row) => [row.id, row]))
const secondCell = (row) => {
	if (!second) return null
	if (second.not_served) return "— not served"
	const match = secondById.get(row.id)
	return icon(match?.status || "untested")
}

const lines = [
	`## lewbox ${version} · AerolVM ${aerolvm} · e2b (JS) ${sdk}`,
	"",
	second
		? "| Capability | Docker | Firecracker | Notes |"
		: `| Capability | ${first.runtime} | Notes |`,
	second ? "|---|---|---|---|" : "|---|---|---|",
]
for (const row of first.capabilities) {
	if (second) {
		// A real result on the second runtime goes in the Notes, so a ❌ there
		// says why rather than repeating "needs a sandbox".
		const other = secondById.get(row.id)
		let note = row.note
		if (other && (other.status === "unsupported" || other.status === "partial") && other.note) {
			note = note ? `${note}; Firecracker: ${other.note}` : `Firecracker: ${other.note}`
		}
		lines.push(`| ${cell(row.label)} | ${icon(row.status)} | ${secondCell(row)} | ${cell(note)} |`)
	} else {
		lines.push(`| ${cell(row.label)} | ${icon(row.status)} | ${cell(row.note)} |`)
	}
}
process.stdout.write(lines.join("\n") + "\n")
