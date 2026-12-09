#!/usr/bin/env bash
# Runs the operator quickstart exactly as written, on this machine, and times
# it: install the CLI, start the orchestrator, install AerolVM, register the
# node, create a key and run the first sandbox.
#
#   scripts/first-run.sh                 # Docker, into ./first-run.json
#   scripts/first-run.sh --out DIR       # put first-run.json and first-run.md in DIR
#   FIRST_RUN_RUNTIME=firecracker scripts/first-run.sh   # needs /dev/kvm
#
# The commands come from the fences marked <!-- first-run: NAME --> in
# docs/platform/getting-started/quickstart.md, in file order. Two are adapted
# for a machine with no terminal, and the table says so:
#   - `lewbox install` gets `--yes` (and `--runtime firecracker`);
#   - the documented export block is filled from what `lewbox key create`
#     printed, instead of its placeholder token.
#
# It fails when the sandbox does not print exactly `hello`, or when the total
# from install to that output is over FIRST_RUN_BUDGET_SECONDS (default 300).
# CI runs it on a clean Ubuntu 24.04 runner on every release.
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$HERE/.." && pwd)"
QUICKSTART="$ROOT/docs/platform/getting-started/quickstart.md"
OUT="."
RUNTIME="${FIRST_RUN_RUNTIME:-docker}"
BUDGET="${FIRST_RUN_BUDGET_SECONDS:-300}"

while (($#)); do
	case "$1" in
		--out) OUT="${2:-}"; shift ;;
		--out=*) OUT="${1#*=}" ;;
		-h | --help)
			sed -n '2,24p' "$0" | sed 's/^# \{0,1\}//'
			exit 0
			;;
		*) echo "unknown flag $1" >&2; exit 2 ;;
	esac
	shift
done

case "$RUNTIME" in docker | firecracker) ;; *) echo "FIRST_RUN_RUNTIME must be docker or firecracker" >&2; exit 2 ;; esac
[[ -f $QUICKSTART ]] || { echo "missing $QUICKSTART; run this from a lewbox checkout" >&2; exit 2; }
[[ $BUDGET =~ ^[0-9]+$ ]] || { echo "FIRST_RUN_BUDGET_SECONDS must be a number" >&2; exit 2; }
if [[ $RUNTIME == firecracker && ! -c /dev/kvm ]]; then
	echo "the firecracker run needs /dev/kvm on this machine" >&2
	exit 2
fi
for tool in curl jq node npm; do
	command -v "$tool" >/dev/null || { echo "$tool is required" >&2; exit 2; }
done
node -e 'const [a,b]=process.versions.node.split(".").map(Number); process.exit((a===20&&b>=18)||a>=22?0:1)' ||
	{ echo "node 20.18.1+ or 22+ is required (found $(node --version))" >&2; exit 2; }

mkdir -p "$OUT"
OUT="$(cd "$OUT" && pwd)"
WORK="$(mktemp -d)"
SERVE_PID=""
KEY_CREATED=""
INSTALLED_VERSION="unknown"

cleanup() {
	if [[ -n $SERVE_PID ]]; then
		kill "$SERVE_PID" 2>/dev/null || true
		wait "$SERVE_PID" 2>/dev/null || true
		SERVE_PID=""
	fi
	if [[ -n $KEY_CREATED ]]; then
		( cd "$WORK" && lewbox key revoke first-sandbox --org default --yes ) >/dev/null 2>&1 || true
		KEY_CREATED=""
	fi
	rm -rf "$WORK"
}
trap cleanup EXIT
cd "$WORK"

NAMES=() CMDS=() TIMES=() STATE=() NOTES=()
TOTAL_MS=0
SANDWICH=""
FAILED=""

secs() { awk -v ms="$1" 'BEGIN { printf "%.1f", ms / 1000 }'; }
since() { echo $((($(date +%s%N) - $1) / 1000000)); }
first_line() { sed -n '/[^[:space:]]/{p;q;}' <<<"$1"; }
counted() {
	case "$1" in install | serve | install-aerolvm | node-add | key | env | example-fetch | sandbox) return 0 ;; esac
	return 1
}
add_step() { # name command ms state [note]
	NAMES+=("$1")
	CMDS+=("$2")
	TIMES+=("$3")
	STATE+=("$4")
	NOTES+=("${5:-}")
	if [[ $4 == ok ]] && counted "$1"; then TOTAL_MS=$((TOTAL_MS + $3)); fi
}

finish() { # exit code
	local code="$1" total_ms="$TOTAL_MS" total_s steps='[]' i version="$INSTALLED_VERSION"
	total_s="$(secs "$total_ms")"
	if awk -v t="$total_s" -v b="$BUDGET" 'BEGIN { exit !(t > b) }'; then
		[[ -n $FAILED ]] || FAILED="total ${total_s}s is over the ${BUDGET}s budget"
		code=1
	fi
	for i in "${!NAMES[@]}"; do
		steps="$(jq -c \
			--arg name "${NAMES[$i]}" --arg command "${CMDS[$i]}" \
			--argjson seconds "$(awk -v ms="${TIMES[$i]}" 'BEGIN { printf "%.3f", ms / 1000 }')" \
			--arg status "${STATE[$i]}" --arg note "${NOTES[$i]}" \
			'. + [{name:$name, command:$command, seconds:$seconds, status:$status, note:$note}]' <<<"$steps")"
	done
	jq -n \
		--arg version "$version" --arg runtime "$RUNTIME" \
		--argjson total "$total_s" --argjson budget "$BUDGET" \
		--arg output "$SANDWICH" --arg failed "$FAILED" --argjson steps "$steps" \
		'{version:$version, runtime:$runtime, total_seconds:$total, budget_seconds:$budget, ok:($failed == ""), reason:$failed, sandbox_output:$output, steps:$steps}' \
		>"$OUT/first-run.json"
	{
		echo "### First run ($RUNTIME)"
		echo
		echo "| Step | Ran | Seconds | Status |"
		echo "|---|---|---|---|"
		for i in "${!NAMES[@]}"; do
			printf '| %s | `%s` | %s | %s |\n' "${NAMES[$i]}" "$(sed 's/|/\\|/g' <<<"${CMDS[$i]}")" "$(secs "${TIMES[$i]}")" "${STATE[$i]}${NOTES[$i]:+ (${NOTES[$i]})}"
		done
		echo
		echo "**Total to \`hello\`: ${total_s}s** (budget ${BUDGET}s)."
		[[ -n $FAILED ]] && echo && echo "**Failed:** $FAILED"
	} >"$OUT/first-run.md"
	cp "$WORK/steps.log" "$OUT/first-run.log" 2>/dev/null || true
	cat "$OUT/first-run.md"
	cleanup
	if [[ -n $FAILED ]]; then
		printf '\033[31mFAIL\033[0m %s\n' "$FAILED" >&2
		exit 1
	fi
	printf '\033[32mPASS\033[0m first sandbox in %ss (budget %ss)\n' "$total_s" "$BUDGET" >&2
	exit "$code"
}

extract() { # step name
	awk -v marker="<!-- first-run: $1 -->" '
		$0 == marker { armed = 1; next }
		armed && /^```/ { if (inblock) exit; inblock = 1; next }
		inblock { print }
	' "$QUICKSTART"
}
step_names() {
	awk '/^<!-- first-run: / { line = $0; sub(/^<!-- first-run: /, "", line); sub(/ -->$/, "", line); print line }' "$QUICKSTART"
}

run_block() { # lines; stdout is captured by the caller
	( bash -euo pipefail -c "$1" ) 2>>"$WORK/steps.log"
}

mapfile -t ORDER < <(step_names)
for required in install serve install-aerolvm node-add key env example-fetch sandbox list revoke; do
	printf '%s\n' "${ORDER[@]}" | grep -qx "$required" ||
		{ echo "quickstart.md has no <!-- first-run: $required --> block" >&2; exit 2; }
done

for name in "${ORDER[@]}"; do
	lines="$(extract "$name")"
	cmd="$(first_line "$lines")"
	start=$(date +%s%N)
	printf '==> %s: %s\n' "$name" "$cmd" >&2
	case "$name" in
		install)
			if ! run_block "$lines" >"$WORK/install.out"; then
				add_step install "$cmd" "$(since "$start")" failed "the installer failed; see steps.log"
				FAILED="lewbox was not installed"
				finish 1
			fi
			export PATH="$HOME/.local/bin:$PATH"
			hash -r
			command -v lewbox >/dev/null || { add_step install "$cmd" "$(since "$start")" failed "no lewbox on PATH"; FAILED="no lewbox on PATH"; finish 1; }
			INSTALLED_VERSION="$(lewbox version 2>&1 | tr -d '[:space:]')"
			if [[ -n ${LEWBOX_VERSION:-} ]]; then
				want="${LEWBOX_VERSION#v}"
				got="${INSTALLED_VERSION#v}"
				if [[ $got != "$want" ]]; then
					add_step install "$cmd" "$(since "$start")" failed "installed $INSTALLED_VERSION, wanted v$want"
					FAILED="install.sh installed $INSTALLED_VERSION, not v$want"
					finish 1
				fi
			fi
			add_step install "$cmd" "$(since "$start")" ok "$INSTALLED_VERSION"
			;;
		serve)
			nohup bash -euo pipefail -c "$lines" >"$WORK/serve.log" 2>&1 &
			SERVE_PID=$!
			healthy=false
			for _ in $(seq 60); do
				if curl -fsS http://127.0.0.1:8080/v0/health >/dev/null 2>&1; then healthy=true; break; fi
				if ! kill -0 "$SERVE_PID" 2>/dev/null; then break; fi
				sleep 1
			done
			if ! $healthy; then
				add_step serve "$cmd" "$(since "$start")" failed "no /v0/health on :8080; see serve.log"
				FAILED="lewbox serve did not become healthy on :8080"
				finish 1
			fi
			add_step serve "$cmd" "$(since "$start")" ok "healthy on :8080"
			;;
		install-aerolvm)
			if [[ $RUNTIME == firecracker ]]; then
				lines="${lines/lewbox install/lewbox install --yes --runtime firecracker}"
				cmd="lewbox install --yes --runtime firecracker"
			else
				lines="${lines/lewbox install/lewbox install --yes}"
				cmd="lewbox install --yes"
			fi
			if ! run_block "$lines" >/dev/null; then
				add_step install-aerolvm "$cmd" "$(since "$start")" failed "AerolVM's installer failed; see steps.log"
				FAILED="lewbox install failed"
				finish 1
			fi
			add_step install-aerolvm "$cmd" "$(since "$start")" ok "no terminal, so --yes"
			;;
		key)
			# Read the values as JSON (the same body the API returns) instead
			# of scraping the terminal text; the quickstart still shows text.
			lines="$lines --json"
			cmd="$cmd --json"
			# A node that was just added can refuse the first write while its
			# policy is applied. Retry; if the shortcut already made the
			# workspace, the retry has to name it.
			attempt=0
			until run_block "$lines" >"$WORK/key.out"; do
				attempt=$((attempt + 1))
				if ((attempt >= 5)); then
					add_step key "$cmd" "$(since "$start")" failed "key create failed after $attempt attempts; see steps.log"
					FAILED="lewbox key create failed"
					finish 1
				fi
				if ! grep -q -- '--org' <<<"$lines" &&
					lewbox org list --json 2>/dev/null | jq -e '.data | map(.slug) | index("default")' >/dev/null 2>&1; then
					lines="$lines --org default"
					cmd="$cmd --org default"
				fi
				sleep 1
			done
			SB_API_URL="$(jq -r '.env.SB_API_URL // empty' "$WORK/key.out")"
			SB_API_TOKEN="$(jq -r '.env.SB_API_TOKEN // empty' "$WORK/key.out")"
			if [[ -z $SB_API_URL || -z $SB_API_TOKEN ]]; then
				add_step key "$cmd" "$(since "$start")" failed "the output had no SB_API_URL/SB_API_TOKEN"
				FAILED="lewbox key create printed no SB_API_URL/SB_API_TOKEN"
				finish 1
			fi
			export SB_API_URL SB_API_TOKEN
			KEY_CREATED=1
			if [[ ${GITHUB_ACTIONS:-} == true ]]; then echo "::add-mask::$SB_API_TOKEN"; fi
			add_step key "$cmd" "$(since "$start")" ok "workspace and key created"
			;;
		env)
			# The documented lines are placeholders; the values came from the
			# key create above and are already exported.
			add_step env "export SB_API_URL/SB_API_TOKEN from key create" "$(since "$start")" ok "placeholder block filled from the key"
			;;
		sandbox)
			if [[ $RUNTIME == firecracker ]]; then
				[[ -f first-sandbox/first-sandbox.mjs ]] || {
					add_step sandbox "$cmd" "$(since "$start")" failed "the example was not downloaded"
					FAILED="first-sandbox.mjs is missing"
					finish 1
				}
				sed 's/cpu: 1, memoryMB: 1024/cpu: 1, memoryMB: 1024, runtime: "firecracker"/' \
					first-sandbox/first-sandbox.mjs >first-sandbox/first-sandbox-firecracker.mjs
				lines='cd first-sandbox && node first-sandbox-firecracker.mjs'
				cmd="$lines"
			fi
			if ! output="$(run_block "$lines")"; then
				add_step sandbox "$cmd" "$(since "$start")" failed "the example failed; see steps.log"
				FAILED="the sandbox example failed"
				finish 1
			fi
			SANDWICH="$(printf '%s\n' "$output" | awk 'NF { last = $0 } END { print last }')"
			if [[ $SANDWICH != "hello" ]]; then
				add_step sandbox "$cmd" "$(since "$start")" failed "printed $(printf '%q' "$SANDWICH")"
				FAILED="the sandbox printed $(printf '%q' "$SANDWICH"), not hello"
				finish 1
			fi
			note="printed hello"
			[[ $RUNTIME == firecracker ]] && note="printed hello (runtime: firecracker)"
			add_step sandbox "$cmd" "$(since "$start")" ok "$note"
			;;
		list)
			lines="$lines --json"
			cmd="$cmd --json"
			if ! run_block "$lines" >"$WORK/list.out"; then
				add_step list "$cmd" "$(since "$start")" failed "sandbox list failed; see steps.log"
				FAILED="lewbox sandbox list failed"
				finish 1
			fi
			if ! jq -e '.data | length == 0' "$WORK/list.out" >/dev/null; then
				add_step list "$cmd" "$(since "$start")" failed "the list is not empty"
				FAILED="the sandbox was not cleaned up"
				finish 1
			fi
			add_step list "$cmd" "$(since "$start")" ok "0 sandboxes"
			;;
		revoke)
			if ! run_block "$lines" >/dev/null; then
				add_step revoke "$cmd" "$(since "$start")" failed "key revoke failed; see steps.log"
				FAILED="lewbox key revoke failed"
				finish 1
			fi
			KEY_CREATED=""
			add_step revoke "$cmd" "$(since "$start")" ok ""
			;;
		node-add)
			if ! run_block "$lines" >/dev/null; then
				add_step "$name" "$cmd" "$(since "$start")" failed "$name failed; see steps.log"
				FAILED="$name failed"
				finish 1
			fi
			add_step "$name" "$cmd" "$(since "$start")" ok ""
			;;
		example-fetch)
			# CI downloads the example from the repository, as the docs say.
			# A local run (FIRST_RUN_EXAMPLE_DIR) can use the checkout instead,
			# before that file is on main.
			if [[ -n ${FIRST_RUN_EXAMPLE_DIR:-} ]]; then
				if ! { mkdir -p first-sandbox &&
					cp "$FIRST_RUN_EXAMPLE_DIR/package.json" "$FIRST_RUN_EXAMPLE_DIR/first-sandbox.mjs" first-sandbox/ &&
					npm --prefix first-sandbox install; } >>"$WORK/steps.log" 2>&1; then
					add_step example-fetch "copy the local example" "$(since "$start")" failed "the local example failed"
					FAILED="the local example could not be used"
					finish 1
				fi
				add_step example-fetch "copy $FIRST_RUN_EXAMPLE_DIR" "$(since "$start")" ok "local checkout"
			elif ! run_block "$lines" >/dev/null; then
				add_step "$name" "$cmd" "$(since "$start")" failed "$name failed; see steps.log"
				FAILED="$name failed"
				finish 1
			else
				add_step "$name" "$cmd" "$(since "$start")" ok ""
			fi
			;;
		*)
			echo "unknown first-run step $name" >&2
			exit 2
			;;
	esac
done

finish 0
