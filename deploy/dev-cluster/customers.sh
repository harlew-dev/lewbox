#!/usr/bin/env bash
# The customer journey, end to end, against a running dev cluster:
#
#   ./dev.sh up && ./dev.sh cluster && ./customers.sh
#
# Or against a real instance (see plans/RELEASING.md). It changes settings
# while it runs and puts them back on exit; it leaves four test customers and
# an e2e-<time> plan behind:
#
#   LEWBOX_URL=https://lewbox.example.com LEWBOX_REGION=eu-west \
#   LEWBOX_ADMIN_EMAIL=you@example.com LEWBOX_ADMIN_PASSWORD=… ./customers.sh
#
# Sign-up and operator-created customers, a sandbox key, a sandbox run with that key straight on the cluster,
# Lewbox's mirror and isolation, the plan's limit enforced by AerolVM, stop and
# delete from Lewbox, usage, monitoring, suspension and revocation.
# e2e.sh runs it too. Each step prints PASS or FAIL; it exits 1 on a failure.
set -euo pipefail

API="${LEWBOX_URL:-http://127.0.0.1:${LEWBOX_DEV_PORT:-8080}}"
CLUSTER="${LEWBOX_REGION:-${LEWBOX_DEV_CLUSTER:-lab}}"
RUN="$(date +%s)"
JAR="$(mktemp -d)"

STEP=0
pass() { printf '\033[32mPASS\033[0m %s\n' "$*"; }
fail() { printf '\033[31mFAIL\033[0m %s\n' "$*"; exit 1; }
step() { STEP=$((STEP + 1)); printf '\n\033[1m[customers %d] %s\033[0m\n' "$STEP" "$*"; }
expect() { if jq -e "$2" >/dev/null <<<"$3"; then pass "$1"; else echo "$3" | jq . >&2 || echo "$3" >&2; fail "$1"; fi; }
# eventually <seconds> <description> <command…>: retry the command once a second.
eventually() {
	local secs="$1" what="$2"; shift 2
	for _ in $(seq "$secs"); do "$@" >/dev/null 2>&1 && { pass "$what"; return; }; sleep 1; done
	"$@" || true
	fail "$what (after ${secs}s)"
}

# The operator, with a bearer token.
tok=$(curl -fsS -X POST "$API/v0/auth/login" -H 'Content-Type: application/json' \
	-d "$(jq -n --arg e "${LEWBOX_ADMIN_EMAIL:-${LEWBOX_DEV_EMAIL:-admin@lewbox.dev}}" --arg p "${LEWBOX_ADMIN_PASSWORD:-${LEWBOX_DEV_PASSWORD:-dev-password-123}}" '{email: $e, password: $p}')" | jq -r .token)
admin() { local m="$1" p="$2"; shift 2; curl -fsS -X "$m" -H "Authorization: Bearer $tok" -H 'Content-Type: application/json' "$API$p" "$@"; }

# Put the operator's settings back however the run ends. Step 8 may cordon the
# admin node while it forces a sandbox onto the other one; leave it uncordoned.
CORDONED=""
uncordon() {
	[[ -z $CORDONED ]] && return 0
	curl -sS -o /dev/null -X POST -H "Authorization: Bearer ${LEWBOX_DEV_CLUSTER_ADMIN_TOKEN:-}" \
		"$EP/v1/cluster/nodes/$CORDONED/uncordon" || echo "could not uncordon $CORDONED" >&2
}
cleanup() {
	uncordon
	admin PATCH /v0/settings -d "$ORIGINAL" >/dev/null || echo "could not restore settings: $ORIGINAL" >&2
	rm -rf "$JAR"
}
ORIGINAL=$(admin GET /v0/settings | jq -c '{signup, default_plan, default_region}')
trap cleanup EXIT

# A customer: a browser session cookie and their workspace in the path.
declare -A ORG KEY
# Cookie writes need the session's CSRF token, which sign-in and sign-up return.
csrf() { cat "$JAR/$1.csrf" 2>/dev/null || true; }
cust() {
	local who="$1" m="$2" p="$3" out
	shift 3
	case $p in
	/v0/members* | /v0/admin-keys* | /v0/sandbox-keys* | /v0/sandboxes* | /v0/snapshots* | /v0/archives* | /v0/usage* | /v0/limits* | /v0/subscriptions* | /v0/regions*)
		p="/v0/organizations/${ORG[$who]}${p#/v0}" ;;
	esac
	out=$(curl -fsS -X "$m" -b "$JAR/$who" -c "$JAR/$who" -H 'Content-Type: application/json' -H "X-CSRF-Token: $(csrf "$who")" "$API$p" "$@") || return
	case $p in /v0/auth/session | /v0/auth/signup) jq -r '.csrf_token // empty' <<<"$out" >"$JAR/$who.csrf" ;; esac
	printf '%s\n' "$out"
}
code() { curl -s -o /dev/null -w '%{http_code}' "$@"; }

# The cluster's own API with a customer's sandbox key. EP is the region's endpoint.
EP=""
avm() { local who="$1" m="$2" p="$3"; shift 3; curl -sS -X "$m" -H "Authorization: Bearer ${KEY[$who]}" -H 'Content-Type: application/json' "$EP$p" "$@"; }
SANDBOX="{\"image\":\"alpine:3.20\",\"runtime\":\"${LEWBOX_DEV_RUNTIME:-docker}\",\"cpu\":1,\"memory_mb\":512}"
create_code() { avm "$1" POST /v1/sandboxes -d "$SANDBOX" -o "$JAR/created" -w '%{http_code}'; }
status_of() { avm "$1" GET "/v1/sandboxes/$2" | jq -r .status; }
# Customer GETs as plain functions, so `eventually` can call them.
sandboxes_of() { cust "$1" GET /v0/sandboxes; }
limits_of() { cust "$1" GET /v0/limits; }
usage_of() { cust "$1" GET /v0/usage; }
org_of() { admin GET "/v0/organizations/$1"; }

has_sandbox() { sandboxes_of "$1" | jq -e "[.data[] | select(.id == \"$2\" and .region == \"$CLUSTER\")] | length == 1"; }
quota_pushed() { limits_of "$1" | jq -e "[.regions[] | select(.slug == \"$CLUSTER\") | .quota.max_sandboxes] == [$2]"; }
has_usage() { usage_of "$1" | jq -e '.totals.sandbox_hours > 0 and .totals.vcpu_hours > 0'; }
org_is() { org_of "$1" | jq -e "$2"; }
is_status() { test "$(status_of "$1" "$2")" = "$3"; }
create_is() { test "$(create_code "$1")" = "$2"; }
create_ok() { create_code "$1" >/dev/null; jq -e '.status == "started"' "$JAR/created" >/dev/null; }
# create_after_cordon <who>: from AerolVM v0.7.13 a create that picks a node just
# before its cordon spreads is refused with a 503 to retry, as the SDKs do. Only
# that refusal is retried.
create_after_cordon() {
	for _ in $(seq 15); do
		create_ok "$1" && return 0
		jq -e '.error | contains("the chosen worker is cordoned")' "$JAR/created" >/dev/null || return 1
		sleep 1
	done
	return 1
}
whoami_is() { test "$(avm "$1" GET /v1/whoami -o /dev/null -w '%{http_code}')" = "$2"; }

step "the operator opens sign-up on a plan of 2 sandboxes"
plan="e2e-$RUN"
p=$(admin POST /v0/plans -d "{\"slug\":\"$plan\",\"name\":\"E2E\",\"max_sandboxes\":2,\"max_vcpus\":4,\"max_memory_mb\":4096}")
expect "plan created" ".slug == \"$plan\" and .max_sandboxes == 2" "$p"
s=$(admin PATCH /v0/settings -d "{\"signup\":\"open\",\"default_plan\":\"$plan\",\"default_region\":\"$CLUSTER\"}")
expect "sign-up open, plan and region are the defaults" ".signup == \"open\" and .default_plan == \"$plan\" and .default_region == \"$CLUSTER\"" "$s"
expect "the public instance info says so" '.signup == "open"' "$(curl -fsS "$API/v0/instance")"

# The operator creates a customer the way the admin dashboard's New customer form does:
# the account, the workspace with it as owner, and (optionally) a region plan.
new_customer() {
	local who="$1" region="$2" email="$1-$RUN@e2e.dev"
	admin POST /v0/users -d "{\"email\":\"$email\",\"password\":\"customer-password-123\"}" >/dev/null
	admin POST /v0/organizations -d "{\"slug\":\"$who-$RUN\",\"name\":\"$who workspace\",\"owner\":\"$email\"}" >/dev/null
	[[ -z $region ]] || admin PATCH "/v0/organizations/$who-$RUN/subscriptions/$region" -d "{\"plan\":\"$plan\"}" >/dev/null
	cust "$who" POST /v0/auth/session -d "{\"email\":\"$email\",\"password\":\"customer-password-123\"}" >/dev/null
}

step "a signs up and creates a workspace; the operator creates b; both are on that plan"
r=$(cust a POST /v0/auth/signup -d "{\"email\":\"a-$RUN@e2e.dev\",\"password\":\"customer-password-123\"}")
expect "a signed up" ".user.email == \"a-$RUN@e2e.dev\" and (.user.instance_admin | not)" "$r"
expect "sign-up made no workspace" '.organizations == []' "$(cust a GET /v0/profile)"
aorg=$(cust a POST /v0/organizations -d "{\"name\":\"a workspace\"}")
expect "a created its own workspace on the default plan and region" '.slug | startswith("a-workspace-")' "$aorg"
expect "a's workspace got the defaults" ".region.slug == \"$CLUSTER\" and .region.plan.slug == \"$plan\" and .status == \"active\" and .role == \"owner\"" "$aorg"
new_customer b "$CLUSTER" && pass "the operator created b with a plan in $CLUSTER"
for who in a b; do
	me=$(cust "$who" GET /v0/profile)
	ORG[$who]=$(jq -r '.organizations[0].slug' <<<"$me")
	expect "$who owns an active workspace" '(.organizations | length == 1) and .organizations[0].role == "owner" and .organizations[0].status == "active"' "$me"
	o=$(cust "$who" GET "/v0/organizations/${ORG[$who]}")
	expect "$who is subscribed to $plan in $CLUSTER, and can't see its team" ".region.slug == \"$CLUSTER\" and .region.plan.slug == \"$plan\" and (.team == null)" "$o"
done
[[ $(code -b "$JAR/a" "$API/v0/clusters") == 403 ]] && pass "a customer can't list clusters" || fail "clusters visible to a customer"
expect "a customer sees its subscribed region with the plan" "[.data[] | select(.slug == \"$CLUSTER\" and .plan.slug == \"$plan\")] | length == 1" "$(cust a GET /v0/regions)"

step "each customer creates a sandbox key for the region"
for who in a b; do
	k=$(cust "$who" POST /v0/sandbox-keys -d "{\"name\":\"e2e\",\"region\":\"$CLUSTER\"}")
	expect "$who's key is an avm_ token with SDK settings" '(.token | startswith("avm_")) and .env.SB_API_TOKEN == .token' "$k"
	# Only Docker regions serve E2B.
	if [[ ${LEWBOX_DEV_RUNTIME:-docker} == docker ]]; then
		expect "$who's key has E2B settings" '.e2b_env.E2B_API_URL | endswith("/e2b")' "$k"
	else
		expect "$who's key has no E2B settings on $LEWBOX_DEV_RUNTIME" '.e2b_env == null' "$k"
	fi
	KEY[$who]=$(jq -r .token <<<"$k")
	EP=$(jq -r .env.SB_API_URL <<<"$k")
done
expect "the key list never shows a token" '[.. | strings | select(startswith("avm_") and length > 20)] | length == 0' "$(cust a GET /v0/sandbox-keys)"
eventually 30 "a's key works on the cluster" whoami_is a 200
eventually 30 "b's key works on the cluster" whoami_is b 200

step "a customer gets no region until the operator assigns one"
new_customer c ""
ORG[c]="c-$RUN"
expect "c sees no regions" '.data == []' "$(cust c GET /v0/regions)"
c_code=$(code -X POST -b "$JAR/c" -H "X-CSRF-Token: $(csrf c)" -H 'Content-Type: application/json' \
	"$API/v0/organizations/${ORG[c]}/sandbox-keys" -d "{\"name\":\"e2e\",\"region\":\"$CLUSTER\"}")
[[ $c_code == 404 ]] && pass "c can't create a key in a region it has no plan in (404, the region is hidden)" || fail "c's key got $c_code, want 404"
sub=$(admin PATCH "/v0/organizations/${ORG[c]}/subscriptions/$CLUSTER" -d "{\"plan\":\"$plan\"}")
expect "the operator subscribed c in $CLUSTER" ".region.slug == \"$CLUSTER\" and .plan.slug == \"$plan\" and .limits.sandboxes == 2" "$sub"
expect "c sees the region now" "[.data[] | select(.slug == \"$CLUSTER\" and .plan.slug == \"$plan\")] | length == 1" "$(cust c GET /v0/regions)"
k=$(cust c POST /v0/sandbox-keys -d "{\"name\":\"e2e\"}")
KEY[c]=$(jq -r .token <<<"$k")
eventually 30 "c's key works after the subscription" whoami_is c 200

step "a setup link lets someone in while sign-up is closed"
admin PATCH /v0/settings -d '{"signup":"closed"}' >/dev/null
sl=$(admin POST /v0/setup-links -d "{\"plan\":\"$plan\",\"region\":\"$CLUSTER\",\"expires_in_hours\":24,\"note\":\"e2e\"}")
expect "the operator created a setup link" ".status == \"unused\" and .plan.slug == \"$plan\" and .region.slug == \"$CLUSTER\" and (.token | startswith(\"lbs_\"))" "$sl"
stoken=$(jq -r .token <<<"$sl")
page=$(curl -fsS -X POST -H 'Content-Type: application/json' "$API/v0/setup-links/check" -d "$(jq -n --arg t "$stoken" '{token: $t}')")
expect "the public page names the plan and region" ".plan.name == \"E2E\" and (.region.name | length > 0) and (.instance_name | length > 0)" "$page"
expect "the public page has no slugs" '[.. | objects | has("slug")] | any | not' "$page"
r=$(cust d POST /v0/auth/signup -d "{\"email\":\"d-$RUN@e2e.dev\",\"password\":\"customer-password-123\",\"setup_token\":\"$stoken\"}")
expect "d signed up while sign-up is closed" ".user.email == \"d-$RUN@e2e.dev\"" "$r"
dorg=$(cust d POST /v0/organizations -d "{\"name\":\"d workspace\",\"setup_token\":\"$stoken\"}")
expect "d's workspace is active on the link's plan and region" ".status == \"active\" and .role == \"owner\" and .region.slug == \"$CLUSTER\" and .region.plan.slug == \"$plan\"" "$dorg"
ORG[d]=$(jq -r .slug <<<"$dorg")
e_code=$(code -X POST -H 'Content-Type: application/json' "$API/v0/auth/signup" \
	-d "{\"email\":\"e-$RUN@e2e.dev\",\"password\":\"customer-password-123\",\"setup_token\":\"$stoken\"}")
[[ $e_code == 422 ]] && pass "the used token cannot register anyone else (422)" || fail "reused token got $e_code, want 422"
[[ $(code -X POST -H 'Content-Type: application/json' "$API/v0/setup-links/check" -d "{\"token\":\"$stoken\"}") == 404 ]] && pass "the public page is gone after use" || fail "the used link still has a page"

step "a runs a sandbox with its key, straight on the cluster (no Lewbox in the path)"
create_ok a && pass "sandbox started" || { cat "$JAR/created" >&2; fail "create"; }
id1=$(jq -r .id "$JAR/created")
out=$(avm a POST "/v1/sandboxes/$id1/toolbox/process/execute" -d '{"command":"echo hello-from-sandbox"}')
grep -q 'hello-from-sandbox' <<<"$out" && pass "a command ran in it" || { echo "$out" >&2; fail "exec"; }

step "Lewbox mirrors it for a, and only for a"
eventually 60 "a's sandbox list has it" has_sandbox a "$id1"
expect "b's list doesn't" "[.data[] | select(.id == \"$id1\")] | length == 0" "$(sandboxes_of b)"
[[ $(avm b GET "/v1/sandboxes/$id1" -o /dev/null -w '%{http_code}') == 404 ]] && pass "b's key gets 404 for a's sandbox" || fail "b reached a's sandbox"
[[ $(code -X POST -b "$JAR/b" -H "X-CSRF-Token: $(csrf b)" "$API/v0/organizations/${ORG[b]}/sandboxes/$id1/stop?region=$CLUSTER") == 404 ]] && pass "b can't stop it through Lewbox" || fail "b stopped a's sandbox"

step "a snapshots a sandbox with its key; Lewbox lists it for a, and a deletes it"
snapname="snap-$RUN"
# The case that failed: the snapshot lives on the node that is not behind the
# cluster's admin URL, and the fresh delete token is not valid there yet. In
# the dev cluster, cordon the admin node so the sandbox is placed on the other
# one. e2e.sh supplies the admin token and the node's URL; a run against a real
# instance snapshots the sandbox it already has.
SNAP_ID=$id1
if [[ -n ${LEWBOX_DEV_CLUSTER_ADMIN_TOKEN:-} && -n ${LEWBOX_DEV_NON_ADMIN_URL:-} ]]; then
	cb() { local m="$1" p="$2"; shift 2; curl -fsS -X "$m" -H "Authorization: Bearer $LEWBOX_DEV_CLUSTER_ADMIN_TOKEN" -H 'Content-Type: application/json' "$EP$p" "$@"; }
	members=$(cb GET /v1/cluster/members)
	admin_node=$(jq -r --arg ep "${EP%/}" '.members[] | select((.api_url | rtrimstr("/")) == $ep) | .node_id' <<<"$members")
	nonadmin_node=$(jq -r --arg url "${LEWBOX_DEV_NON_ADMIN_URL%/}" '.members[] | select((.api_url | rtrimstr("/")) == $url) | .node_id' <<<"$members")
	[[ -n $admin_node && -n $nonadmin_node ]] || fail "could not identify the admin and non-admin nodes"
	cb POST "/v1/cluster/nodes/$admin_node/cordon" >/dev/null || fail "could not cordon $admin_node"
	CORDONED=$admin_node
	create_after_cordon a && pass "a dedicated sandbox started while $admin_node was cordoned" || { cat "$JAR/created" >&2; fail "create on the non-admin node"; }
	SNAP_ID=$(jq -r .id "$JAR/created")
	placement=$(cb GET "/v1/cluster/sandbox-index?limit=5000" | jq -r --arg id "$SNAP_ID" '.placements[] | select(.sandbox_id == $id) | .owner_node_id')
	[[ $placement == "$nonadmin_node" ]] && pass "it runs on ${LEWBOX_DEV_NON_ADMIN_NODE:-the non-admin node}" \
		|| fail "the dedicated sandbox landed on $placement, want $nonadmin_node"
	cb POST "/v1/cluster/nodes/$admin_node/uncordon" >/dev/null && CORDONED="" && pass "$admin_node uncordoned" \
		|| fail "could not uncordon $admin_node"
fi
sc=$(avm a POST "/v1/sandboxes/$SNAP_ID/snapshot" -d "{\"name\":\"$snapname\"}" -o "$JAR/snapshot" -w '%{http_code}')
[[ $sc == 201 ]] && pass "a took a snapshot with its key" || { cat "$JAR/snapshot" >&2; fail "snapshot got $sc, want 201"; }
has_snapshot() { cust "$1" GET "/v0/snapshots?region=$CLUSTER" | jq -e "[.data[] | select(.name == \"$snapname\" and .region == \"$CLUSTER\")] | length == 1"; }
eventually 60 "Lewbox lists it for a" has_snapshot a
expect "b's snapshot list doesn't have it" "[.data[] | select(.name == \"$snapname\")] | length == 0" "$(cust b GET "/v0/snapshots?region=$CLUSTER")"
del_code=$(curl -s -o "$JAR/deleted" -w '%{http_code}' -X DELETE -b "$JAR/a" -c "$JAR/a" \
	-H "X-CSRF-Token: $(csrf a)" "$API/v0/organizations/${ORG[a]}/snapshots/$snapname?region=$CLUSTER")
[[ $del_code == 204 && ! -s "$JAR/deleted" ]] && pass "a deleted it through Lewbox (204, no body)" || { cat "$JAR/deleted" >&2; fail "delete got $del_code, want 204 with no body"; }
snapshot_gone() { avm a GET /v1/snapshots | jq -e "[.snapshots[] | select(.name == \"$snapname\")] | length == 0"; }
eventually 30 "the cluster no longer lists it" snapshot_gone
if [[ -n ${LEWBOX_DEV_NON_ADMIN_URL:-} ]]; then
	holding_gone() { curl -sS -H "Authorization: Bearer ${KEY[a]}" "$LEWBOX_DEV_NON_ADMIN_URL/v1/snapshots?limit=500" |
		jq -e --arg n "$snapname" '[.snapshots[] | select(.name == $n)] | length == 0'; }
	eventually 30 "the node that held it no longer lists it" holding_gone
fi
if [[ $SNAP_ID != "$id1" ]]; then
	cust a DELETE "/v0/sandboxes/$SNAP_ID?region=$CLUSTER" >/dev/null || fail "delete the dedicated sandbox"
	pass "the dedicated sandbox is gone"
fi

step "the plan's limit (2 sandboxes) is enforced by AerolVM"
eventually 60 "the quota reached the cluster" quota_pushed a 2
create_ok a && pass "a second sandbox is fine" || { cat "$JAR/created" >&2; fail "second sandbox"; }
id2=$(jq -r .id "$JAR/created")
c3=$(create_code a)
[[ $c3 == 429 ]] && pass "a third is refused with 429" || { cat "$JAR/created" >&2; fail "third sandbox got $c3, want 429"; }

step "a stops and deletes a sandbox through Lewbox"
expect "stopped" '.status == "stopped"' "$(cust a POST "/v0/sandboxes/$id1/stop?region=$CLUSTER")"
cust a DELETE "/v0/sandboxes/$id1?region=$CLUSTER" >/dev/null && pass "deleted"
[[ $(avm a GET "/v1/sandboxes/$id1" -o /dev/null -w '%{http_code}') == 404 ]] && pass "gone on the cluster" || fail "still on the cluster"

step "usage is recorded and the operator sees the fleet"
eventually 60 "a has usage" has_usage a
# The mirror can lag a sync pass behind the cluster, so give it a few passes.
overview_ok() { admin GET /v0/overview | jq -e '.customers.total >= 2 and .sandboxes.running >= 1'; }
eventually 30 "overview counts customers and running sandboxes" overview_ok
# The first health sample comes with the first check after the dashboard starts.
has_health() { admin GET "/v0/clusters/$CLUSTER/health?days=30" | jq -e '(.cluster.days | length == 30) and ([.cluster.days[] | select(.uptime != null)] | length >= 1) and (.nodes | length >= 1)'; }
eventually 90 "the cluster has health history" has_health
expect "and node metrics" '[.nodes[].data[]] | length >= 1' "$(admin GET "/v0/clusters/$CLUSTER/metrics?range=24h")"
[[ $(code -b "$JAR/a" "$API/v0/overview") == 403 ]] && pass "customers can't see the overview" || fail "overview visible to a customer"

step "suspending a stops its sandboxes and blocks creates; restoring allows them again"
admin PATCH "/v0/organizations/${ORG[a]}" -d '{"status":"suspended"}' >/dev/null
eventually 60 "a's running sandbox was stopped" is_status a "$id2" stopped
eventually 30 "creates are refused while suspended" create_is a 429
admin PATCH "/v0/organizations/${ORG[a]}" -d '{"status":"active"}' >/dev/null
cust a DELETE "/v0/sandboxes/$id2?region=$CLUSTER" >/dev/null
eventually 60 "creates work again after restore" create_ok a
id3=$(jq -r .id "$JAR/created")

step "revoking a key locks it out of the cluster"
cust a DELETE "/v0/sandboxes/$id3?region=$CLUSTER" >/dev/null || true
cust a DELETE /v0/sandbox-keys/e2e >/dev/null && pass "revoked in Lewbox"
eventually 30 "the cluster answers 401" whoami_is a 401
cust b DELETE /v0/sandbox-keys/e2e >/dev/null
cust c DELETE /v0/sandbox-keys/e2e >/dev/null

printf '\n\033[32mcustomer journey passed\033[0m\n'
