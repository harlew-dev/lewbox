#!/usr/bin/env bash
# E2B compatibility: run the JavaScript SDK's public surface against a dev
# cluster of each runtime, then regenerate
# docs/platform/reference/e2b-compatibility.md.
#
#   ./e2b-compat.sh                     # docker then firecracker, write the page
#   ./e2b-compat.sh --check             # fail if the newest committed table differs
#   ./e2b-compat.sh --runtime docker    # one runtime; print its table, do not write
#   ./e2b-compat.sh --no-write          # both runtimes, print the table
#   ./e2b-compat.sh --keep              # leave the last cluster running
#
# One table per Lewbox minor release, newest first. Each run is a fresh dev
# cluster, so the result does not depend on what ran before. Docker clusters
# serve E2B; Firecracker clusters do not, which the run checks rather than
# assumes.
#
# Needs Docker with Compose, Node 20.18.1+ or 22+, jq, curl, and /dev/kvm
# for the Firecracker pass. About 10 minutes for both runtimes. LEWBOX_VERSION
# names the table's release; it defaults to v0.6.
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$HERE/../.." && pwd)"
PAGE="$ROOT/docs/platform/reference/e2b-compatibility.md"
CACHE="$HERE/.cache"
E2B_VERSION="2.50.0"
VERSION="${LEWBOX_VERSION:-v0.6}"
CLUSTER="${LEWBOX_DEV_CLUSTER:-lab}"
WRITE=true CHECK=false KEEP=false SINGLE=""

while (($#)); do
	case "$1" in
		--runtime) SINGLE="${2:-}"; shift ;;
		--runtime=*) SINGLE="${1#*=}" ;;
		--check) CHECK=true WRITE=false ;;
		--no-write) WRITE=false ;;
		--keep) KEEP=true ;;
		-h | --help) sed -n '2,21p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
		*) echo "unknown flag $1" >&2; exit 2 ;;
	esac
	shift
done
if [[ -n $SINGLE ]]; then
	case "$SINGLE" in docker | firecracker) ;; *) echo "--runtime must be docker or firecracker" >&2; exit 2 ;; esac
	WRITE=false
fi
if [[ -z $SINGLE || $SINGLE == firecracker ]] && [[ ! -c /dev/kvm ]]; then
	echo "the firecracker pass needs /dev/kvm on this host" >&2
	exit 2
fi
command -v jq >/dev/null || { echo "jq is required" >&2; exit 2; }
command -v node >/dev/null || { echo "node 20.18.1+ or 22+ is required" >&2; exit 2; }
node -e 'const [a,b]=process.versions.node.split(".").map(Number); process.exit((a===20&&b>=18)||a>=22?0:1)' ||
	{ echo "node 20.18.1+ or 22+ is required (found $(node --version))" >&2; exit 2; }
[[ -f $PAGE ]] || { echo "missing $PAGE" >&2; exit 1; }

AEROLVM="$(sed -n 's/^[[:space:]]*PinnedVersion = "\(v[^"]*\)"/\1/p' "$ROOT/internal/aerolvm/release.go")"
[[ -n $AEROLVM ]] || { echo "no PinnedVersion in internal/aerolvm/release.go" >&2; exit 1; }

say() { printf '\033[1m==> %s\033[0m\n' "$*" >&2; }
pass() { printf '\033[32mPASS\033[0m %s\n' "$*"; }
fail() { printf '\033[31mFAIL\033[0m %s\n' "$*" >&2; exit 1; }
dev() { "$HERE/dev.sh" "$@"; }
lb() { dev compose exec -T -u lewbox node-1 lewbox "$@"; }

# A failed run must not leave a cluster behind; a successful one tears down
# where it says it does.
cleanup() {
	local code=$?
	if ((code != 0)) && ! $KEEP; then
		echo "cleaning up after the failure (use --keep to leave it running)" >&2
		dev down >/dev/null 2>&1 || true
	fi
}
trap cleanup EXIT

mkdir -p "$CACHE"

# run_runtime <docker|firecracker> <result.json> creates a fresh cluster, makes
# a workspace and key, and writes the result. It leaves the cluster up.
run_runtime() {
	local runtime="$1" result="$2" key key_name token ep e2b_api e2b_sandbox work code
	say "fresh $runtime dev cluster"
	dev down >/dev/null 2>&1 || true
	dev up
	dev cluster --runtime "$runtime"

	say "workspace and key"
	lb plan create e2b-compat --name "E2B compatibility" >/dev/null 2>&1 || true
	lb org create e2b-compat --name "E2B compatibility" >/dev/null 2>&1 || true
	lb subscription set "$CLUSTER" --plan e2b-compat --org e2b-compat >/dev/null
	key_name="e2b-$runtime-$(date +%s)"
	key="$(lb key create "$key_name" --org e2b-compat --expires-in 1h --json)"
	token="$(jq -r .token <<<"$key")"
	ep="$(jq -r .env.SB_API_URL <<<"$key")"
	[[ -n $token && $token != null && -n $ep && $ep != null ]] || fail "no key from the orchestrator"
	cleanup_key() { lb key revoke "$key_name" --org e2b-compat --yes >/dev/null 2>&1 || true; }

	if [[ $runtime == firecracker ]]; then
		# The runtime has no E2B endpoint. Check, do not assume: a route that
		# answers means the SDK should be run and its real result recorded.
		code="$(curl -sS -o /dev/null -w '%{http_code}' -H "Authorization: Bearer $token" "$ep/e2b/sandboxes" || true)"
		if [[ $code == 404 || $code == 405 ]]; then
			pass "firecracker serves no /e2b endpoint (HTTP $code)"
			jq -n --arg r "$runtime" --arg sdk "$E2B_VERSION" '{runtime:$r, sdk:$sdk, not_served:true, capabilities: []}' >"$result"
			cleanup_key
			return
		fi
		say "firecracker answered /e2b with HTTP $code; running the SDK"
	fi

	e2b_api="$ep/e2b"
	e2b_sandbox="$e2b_api/runtime"
	work="$CACHE/e2b-compat-$runtime"
	rm -rf "$work"
	mkdir -p "$work"
	cp "$HERE/e2b-compat.mjs" "$work/"
	cat >"$work/package.json" <<JSON
{"name":"lewbox-e2b-compat","private":true,"type":"module","dependencies":{"e2b":"$E2B_VERSION"}}
JSON
	say "installing e2b@$E2B_VERSION"
	(cd "$work" && npm install --silent --no-audit --no-fund) || fail "npm install"
	say "running the SDK against $ep"
	(
		cd "$work"
		LEWBOX_E2B_RUNTIME="$runtime" \
			E2B_API_URL="$e2b_api" \
			E2B_SANDBOX_URL="$e2b_sandbox" \
			E2B_API_KEY="$token" \
			node e2b-compat.mjs >"$result"
	) || fail "the SDK run failed"
	jq -e '.capabilities | length > 0' "$result" >/dev/null || fail "no capabilities in $result"
	# A public row with a real failure is the point of the table, not a script
	# failure; only an empty result stops the run.
	local failed
	failed="$(jq '[.capabilities[] | select(.status == "unsupported")] | length' "$result")"
	pass "$runtime: $(jq '.capabilities | length' "$result") rows, $failed unsupported"
	cleanup_key
}

render() { # files...; prints the Markdown block
	LEWBOX_VERSION="$VERSION" AEROLVM_VERSION="$AEROLVM" E2B_VERSION="$E2B_VERSION" \
		node "$HERE/e2b-compat-table.mjs" "$@"
}

section() { awk 'BEGIN { n = 0 } /^## lewbox / { n++; if (n == 2) exit } n >= 1' "$PAGE"; }

replace_or_insert() { # blockfile
	local head="## lewbox $VERSION · AerolVM $AEROLVM · e2b (JS) $E2B_VERSION" block="$1" tmp
	tmp="$(mktemp)"
	if grep -qxF "$head" "$PAGE"; then
		awk -v head="$head" -v bf="$block" '
			$0 == head { while ((getline line < bf) > 0) print line; close(bf); skip = 1; next }
			skip && /^## lewbox / { print ""; skip = 0 }
			!skip { print }
		' "$PAGE" >"$tmp"
	elif grep -q '^## lewbox ' "$PAGE"; then
		awk -v bf="$block" '
			!done && /^## lewbox / { while ((getline line < bf) > 0) print line; close(bf); print ""; done = 1 }
			{ print }
		' "$PAGE" >"$tmp"
	else
		{ cat "$PAGE"; echo; cat "$block"; } >"$tmp"
	fi
	# Write in place rather than mv, so the page keeps its mode: mktemp makes
	# 0600 files, which the Docker builds cannot read.
	cat "$tmp" >"$PAGE"
	rm -f "$tmp"
}

DOCKER="$CACHE/e2b-compat-docker.json"
FIRE="$CACHE/e2b-compat-firecracker.json"

if [[ -n $SINGLE ]]; then
	rm -f "$CACHE/e2b-compat-$SINGLE.json"
	run_runtime "$SINGLE" "$CACHE/e2b-compat-$SINGLE.json"
	render "$CACHE/e2b-compat-$SINGLE.json" -
	$KEEP || dev down >/dev/null 2>&1 || true
	exit 0
fi

run_runtime docker "$DOCKER"
run_runtime firecracker "$FIRE"

block="$(mktemp)"
render "$DOCKER" "$FIRE" >"$block"

if $CHECK; then
	current="$(mktemp)"
	section >"$current" || true
	if diff -u "$current" "$block"; then
		pass "the newest table matches a fresh run"
	else
		fail "docs/platform/reference/e2b-compatibility.md is stale; run make e2b-compat"
	fi
	rm -f "$current" "$block"
	$KEEP || dev down >/dev/null 2>&1 || true
	exit 0
fi

if $WRITE; then
	replace_or_insert "$block"
	pass "wrote the $VERSION table to docs/platform/reference/e2b-compatibility.md"
else
	cat "$block"
fi
rm -f "$block"
$KEEP || dev down >/dev/null 2>&1 || true
