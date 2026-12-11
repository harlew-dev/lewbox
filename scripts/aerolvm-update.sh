#!/usr/bin/env bash
# Move Lewbox's AerolVM pin to a newer release, prove the bump with the test
# suite, and end in one verdict.
#
#   scripts/aerolvm-update.sh                 # latest release: rewrite, e2b, make test, e2e
#   scripts/aerolvm-update.sh --version v0.7.7
#   scripts/aerolvm-update.sh --check         # is a newer release published?
#   scripts/aerolvm-update.sh --quick         # pin + e2b + make test, no e2e
#   scripts/aerolvm-update.sh --e2b           # force e2b-compat.sh when up to date
#   scripts/aerolvm-update.sh --firecracker   # also run e2e on Firecracker (needs /dev/kvm)
#   scripts/aerolvm-update.sh --revert-on-fail
#   scripts/aerolvm-update.sh --force         # run even when already up to date
#
# It edits internal/aerolvm/release.go, internal/machine/source.go,
# docs/platform/setup/requirements.md and the pinned version and installer
# SHA-256 in docs/platform/reference/configuration.md, then regenerates the E2B
# compatibility page (make test fails without it; it also fails while any other
# doc names an AerolVM version that is not the pin), and runs the dev-cluster e2e on the new
# pin and along the upgrade path from the old one. Logs land in
# deploy/dev-cluster/.cache/aerolvm-update/<timestamp>/.
#
# Exit codes: 0 updated / up to date, 1 failure, 2 usage, 3 update available.
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$HERE/.." && pwd)"
RELEASE_GO="$ROOT/internal/aerolvm/release.go"
SOURCE_GO="$ROOT/internal/machine/source.go"
REQUIREMENTS="$ROOT/docs/platform/setup/requirements.md"
CONFIGURATION="$ROOT/docs/platform/reference/configuration.md"
E2B_PAGE="$ROOT/docs/platform/reference/e2b-compatibility.md"
DEV_CLUSTER="$ROOT/deploy/dev-cluster"
LOG_ROOT="$DEV_CLUSTER/.cache/aerolvm-update"
REPO="aerol-ai/microvm"
TAG_RE='^v[0-9]+\.[0-9]+\.[0-9]+$'

usage() {
	cat <<'EOF'
Usage: scripts/aerolvm-update.sh [flags]

Moves the AerolVM pin to a newer release and proves it. With no --version it
targets the latest published release.

  --version TAG      the release to pin (vX.Y.Z)
  --check            print UPDATE AVAILABLE vA -> vB or UP TO DATE vX; edit
                     nothing; exit 3 when an update is available
  --quick            skip the dev-cluster e2e runs (on a bump the E2B page
                     still runs, because make test needs it)
  --e2b              force deploy/dev-cluster/e2b-compat.sh when up to date
                     (it always runs on a bump)
  --firecracker      also run e2e with --runtime firecracker (needs /dev/kvm)
  --force            run the checks even when already up to date
  --revert-on-fail   restore the backed-up files when a step fails
  -h, --help         this text

Logs: deploy/dev-cluster/.cache/aerolvm-update/<timestamp>/
Exit codes: 0 updated/up to date, 1 failure, 2 usage, 3 update available.
EOF
}

say() { printf '\033[1m==> %s\033[0m\n' "$*" >&2; }
pass() { printf '\033[32mPASS\033[0m %s\n' "$*"; }
abort_fail() { printf '\033[31mFAIL\033[0m  %s\n' "$*" >&2; exit 1; }

VERSION=""
VERSION_FLAG=false
CHECK=false QUICK=false FIRECRACKER=false E2B=false FORCE=false REVERT=false
while (($#)); do
	case "$1" in
		--version)
			[[ $# -ge 2 ]] || { echo "--version needs a release tag" >&2; exit 2; }
			VERSION="$2" VERSION_FLAG=true
			shift
			;;
		--version=*) VERSION="${1#*=}" VERSION_FLAG=true ;;
		--check) CHECK=true ;;
		--quick) QUICK=true ;;
		--e2b) E2B=true ;;
		--firecracker) FIRECRACKER=true ;;
		--force) FORCE=true ;;
		--revert-on-fail) REVERT=true ;;
		-h | --help) usage; exit 0 ;;
		*) echo "unknown flag $1" >&2; exit 2 ;;
	esac
	shift
done
if $VERSION_FLAG && [[ -z $VERSION ]]; then
	echo "--version needs a release tag" >&2
	exit 2
fi

if [[ $(id -u) -eq 0 && ${LEWBOX_ALLOW_ROOT:-} != 1 ]]; then
	echo "error: run this as your normal user, not root (set LEWBOX_ALLOW_ROOT=1 to override)" >&2
	exit 1
fi
for tool in curl jq; do
	command -v "$tool" >/dev/null || { echo "$tool is required" >&2; exit 2; }
done

read_pin() { sed -n 's/^[[:space:]]*PinnedVersion = "\(v[^"]*\)"/\1/p' "$RELEASE_GO"; }
read_const() { sed -n "s/^[[:space:]]*$1 = \"\([^\"]*\)\"/\1/p" "$2"; }
is_sha256() { [[ $1 =~ ^[0-9a-fA-F]{64}$ ]]; }
newer() { [[ $1 != "$2" && $(printf '%s\n%s\n' "$1" "$2" | sort -V | tail -n1) == "$1" ]]; }

PIN="$(read_pin)"
[[ $PIN =~ $TAG_RE ]] || { echo "no PinnedVersion in internal/aerolvm/release.go" >&2; exit 1; }

if [[ -n $VERSION ]]; then
	TARGET="$VERSION"
else
	say "finding AerolVM's latest release"
	TARGET="$(curl -fsSL --proto '=https' --retry 2 --max-time 30 \
		-H 'Accept: application/vnd.github+json' \
		"https://api.github.com/repos/$REPO/releases/latest" | jq -r '.tag_name // empty')" ||
		{ echo "error: could not read AerolVM's latest release from GitHub" >&2; exit 1; }
fi
[[ $TARGET =~ $TAG_RE ]] || { echo "error: \"$TARGET\" is not an AerolVM release tag such as v0.7.7" >&2; exit 2; }

if newer "$PIN" "$TARGET"; then
	echo "error: $TARGET is older than the pin $PIN; the AerolVM pin does not go backwards" >&2
	exit 2
fi

if $CHECK; then
	if [[ $TARGET == "$PIN" ]]; then
		printf 'UP TO DATE  AerolVM %s\n' "$PIN"
		exit 0
	fi
	printf 'UPDATE AVAILABLE  %s → %s\n' "$PIN" "$TARGET"
	exit 3
fi
if [[ $TARGET == "$PIN" && $FORCE == false ]]; then
	printf 'UP TO DATE  AerolVM %s\n' "$PIN"
	exit 0
fi

CHANGED=false
[[ $TARGET != "$PIN" ]] && CHANGED=true

STAMP="$(date -u +%Y%m%dT%H%M%SZ)"
LOG_DIR="$LOG_ROOT/$STAMP"
BACKUP="$LOG_DIR/backup"
mkdir -p "$LOG_DIR"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/aerolvm-update.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT

EDIT_FILES=("$RELEASE_GO" "$SOURCE_GO" "$REQUIREMENTS" "$CONFIGURATION")
BACKUP_FILES=("${EDIT_FILES[@]}" "$E2B_PAGE")
BACKED_UP=false
E2B_RAN=false
NEW_CHECKSUMS_SHA256=""
NEW_INSTALL_SHA256=""

backup_files() {
	local f rel
	for f in "${BACKUP_FILES[@]}"; do
		[[ -f $f ]] || continue
		rel="${f#"$ROOT"/}"
		mkdir -p "$BACKUP/$(dirname "$rel")"
		cp -p "$f" "$BACKUP/$rel"
	done
	BACKED_UP=true
}

restore_files() {
	$BACKED_UP || return 0
	local f rel
	for f in "${BACKUP_FILES[@]}"; do
		rel="${f#"$ROOT"/}"
		[[ -f $BACKUP/$rel ]] && cp -p "$BACKUP/$rel" "$f"
	done
}

checksum_for() { # file name
	awk -v name="$2" '{ f = $NF; sub(/^\*/, "", f); if (f == name) { print $1; exit } }' "$1"
}

# download_release fetches the target's files over HTTPS and checks them before
# anything in the checkout changes.
download_release() {
	local base="https://github.com/$REPO/releases/download/$TARGET" f
	for f in checksums.txt install.sh release.json; do
		say "downloading $TARGET/$f"
		curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 --max-time 180 \
			-o "$TMP/$f" "$base/$f" || abort_fail "$TARGET/$f could not be downloaded"
	done

	local want_install got_install want_meta got_meta rel_version
	want_install="$(checksum_for "$TMP/checksums.txt" install.sh)"
	is_sha256 "$want_install" || abort_fail "checksums.txt for $TARGET has no install.sh line"
	got_install="$(sha256sum "$TMP/install.sh" | awk '{print $1}')"
	[[ $got_install == "$want_install" ]] ||
		abort_fail "install.sh for $TARGET has SHA-256 $got_install, but checksums.txt says $want_install"

	want_meta="$(checksum_for "$TMP/checksums.txt" release.json)"
	is_sha256 "$want_meta" || abort_fail "checksums.txt for $TARGET has no release.json line"
	got_meta="$(sha256sum "$TMP/release.json" | awk '{print $1}')"
	[[ $got_meta == "$want_meta" ]] ||
		abort_fail "release.json for $TARGET has SHA-256 $got_meta, but checksums.txt says $want_meta"

	rel_version="$(jq -r '.version // empty' "$TMP/release.json")" || abort_fail "release.json for $TARGET is not valid JSON"
	[[ $rel_version == "$TARGET" ]] || abort_fail "release.json for $TARGET describes version $rel_version"

	NEW_CHECKSUMS_SHA256="$(sha256sum "$TMP/checksums.txt" | awk '{print $1}')"
	NEW_INSTALL_SHA256="$want_install"
	pass "$TARGET release files verified"
}

occurrences() { awk -v s="$2" '{ line = $0; while ((i = index(line, s)) > 0) { n++; line = substr(line, i + length(s)) } } END { print n + 0 }' "$1"; }
replace_once() { # file old new
	local file="$1" old="$2" new="$3" tmp
	tmp="$(mktemp "$TMP/replace.XXXXXX")"
	awk -v old="$old" -v new="$new" '{
		line = $0; out = ""
		while ((i = index(line, old)) > 0) { out = out substr(line, 1, i - 1) new; line = substr(line, i + length(old)) }
		print out line
	}' "$file" >"$tmp"
	cat "$tmp" >"$file"
	rm -f "$tmp"
}

# apply_pin rewrites the three constants and the requirements line. It checks
# every pattern matches exactly once before touching a file, so a mismatch
# leaves the checkout untouched.
apply_pin() {
	local old_sums old_install
	old_sums="$(read_const PinnedChecksumsSHA256 "$RELEASE_GO")"
	old_install="$(read_const PinnedInstallSHA256 "$SOURCE_GO")"
	is_sha256 "$old_sums" || abort_fail "could not read PinnedChecksumsSHA256 from internal/aerolvm/release.go"
	is_sha256 "$old_install" || abort_fail "could not read PinnedInstallSHA256 from internal/machine/source.go"

	[[ $(occurrences "$RELEASE_GO" "PinnedVersion = \"$PIN\"") == 1 ]] ||
		abort_fail "expected exactly one PinnedVersion line in internal/aerolvm/release.go; nothing was edited"
	[[ $(occurrences "$RELEASE_GO" "PinnedChecksumsSHA256 = \"$old_sums\"") == 1 ]] ||
		abort_fail "expected exactly one PinnedChecksumsSHA256 line in internal/aerolvm/release.go; nothing was edited"
	[[ $(occurrences "$SOURCE_GO" "PinnedInstallSHA256 = \"$old_install\"") == 1 ]] ||
		abort_fail "expected exactly one PinnedInstallSHA256 line in internal/machine/source.go; nothing was edited"
	[[ $(occurrences "$REQUIREMENTS" "Lewbox installs $PIN by default") == 1 ]] ||
		abort_fail "expected exactly one \"Lewbox installs $PIN by default\" line in ${REQUIREMENTS#"$ROOT"/}; nothing was edited"
	[[ $(occurrences "$CONFIGURATION" "installs AerolVM **$PIN** by default") == 1 ]] ||
		abort_fail "expected exactly one \"installs AerolVM **$PIN** by default\" in ${CONFIGURATION#"$ROOT"/}; nothing was edited"
	[[ $(occurrences "$CONFIGURATION" "\`$old_install\`") == 1 ]] ||
		abort_fail "expected the installer SHA-256 $old_install exactly once in ${CONFIGURATION#"$ROOT"/}; nothing was edited"

	backup_files
	replace_once "$RELEASE_GO" "PinnedVersion = \"$PIN\"" "PinnedVersion = \"$TARGET\""
	replace_once "$RELEASE_GO" "PinnedChecksumsSHA256 = \"$old_sums\"" "PinnedChecksumsSHA256 = \"$NEW_CHECKSUMS_SHA256\""
	replace_once "$SOURCE_GO" "PinnedInstallSHA256 = \"$old_install\"" "PinnedInstallSHA256 = \"$NEW_INSTALL_SHA256\""
	replace_once "$REQUIREMENTS" "Lewbox installs $PIN by default" "Lewbox installs $TARGET by default"
	replace_once "$CONFIGURATION" "installs AerolVM **$PIN** by default" "installs AerolVM **$TARGET** by default"
	replace_once "$CONFIGURATION" "\`$old_install\`" "\`$NEW_INSTALL_SHA256\`"

	[[ $(read_pin) == "$TARGET" ]] || abort_fail "PinnedVersion did not become $TARGET"
	[[ $(read_const PinnedChecksumsSHA256 "$RELEASE_GO") == "$NEW_CHECKSUMS_SHA256" ]] ||
		abort_fail "PinnedChecksumsSHA256 did not change"
	[[ $(read_const PinnedInstallSHA256 "$SOURCE_GO") == "$NEW_INSTALL_SHA256" ]] ||
		abort_fail "PinnedInstallSHA256 did not change"
	pass "pin rewritten to $TARGET"
}

STEP_NAMES=() STEP_STATUS=() STEP_SECONDS=() STEP_LOGS=()
FAILED_STEP=""
FAILED_LOG=""

slug() { printf '%s' "$1" | tr -c 'A-Za-z0-9._-' '-' | sed 's/-\+/-/g; s/^-//; s/-$//'; }

run_step() { # label command...
	local label="$1"
	shift
	local index=$((${#STEP_NAMES[@]} + 1))
	local log
	log="$(printf '%s/%02d-%s.log' "$LOG_DIR" "$index" "$(slug "$label")")"
	STEP_NAMES+=("$label")
	STEP_LOGS+=("$log")
	if [[ -n $FAILED_STEP ]]; then
		STEP_STATUS+=("SKIP")
		STEP_SECONDS+=("--")
		printf '\033[33mSKIP\033[0m %s\n' "$label"
		return 0
	fi
	say "$label (log: ${log#"$ROOT"/})"
	local start end status
	start="$(date +%s)"
	if "$@" >"$log" 2>&1; then status=PASS; else status=FAIL; FAILED_STEP="$label" FAILED_LOG="$log"; fi
	end="$(date +%s)"
	STEP_STATUS+=("$status")
	STEP_SECONDS+=("$((end - start))s")
	if [[ $status == PASS ]]; then pass "$label"; else printf '\033[31mFAIL\033[0m %s\n' "$label" >&2; fi
	return 0
}

summary() {
	printf '\n%-48s %-6s %8s  %s\n' STEP RESULT TIME LOG
	local i
	for i in "${!STEP_NAMES[@]}"; do
		printf '%-48s %-6s %8s  %s\n' "${STEP_NAMES[$i]}" "${STEP_STATUS[$i]}" "${STEP_SECONDS[$i]}" "${STEP_LOGS[$i]#"$ROOT"/}"
	done
	printf '\n'
}

finish() {
	summary
	if [[ -n $FAILED_STEP ]]; then
		printf '\033[31mFAIL\033[0m  %s (log: %s)\n' "$FAILED_STEP" "${FAILED_LOG#"$ROOT"/}"
		if $REVERT && $BACKED_UP; then
			restore_files
			printf 'reverted the pin and every file this run changed\n'
		elif $CHANGED; then
			printf 'kept the bump for debugging; files changed:\n'
			local f
			for f in "${EDIT_FILES[@]}"; do printf '  %s\n' "${f#"$ROOT"/}"; done
			$E2B_RAN && printf '  %s\n' "${E2B_PAGE#"$ROOT"/}"
		fi
		exit 1
	fi
	if $CHANGED; then
		if $QUICK; then
			printf '\033[32mUPDATED\033[0m  AerolVM %s → %s · all checks PASS (--quick: e2e skipped)\n' "$PIN" "$TARGET"
		else
			printf '\033[32mUPDATED\033[0m  AerolVM %s → %s · all checks PASS\n' "$PIN" "$TARGET"
		fi
	else
		printf '\033[32mUP TO DATE\033[0m  AerolVM %s · all checks PASS\n' "$PIN"
	fi
}

DNS="${LEWBOX_DEV_DNS:-1.1.1.1 8.8.8.8}"

if $CHANGED; then
	say "moving the AerolVM pin $PIN → $TARGET"
	download_release
	apply_pin
	E2B_RAN=true
	run_step "e2b compatibility page" env LEWBOX_DEV_DNS="$DNS" bash "$DEV_CLUSTER/e2b-compat.sh"
elif $E2B; then
	backup_files
	E2B_RAN=true
	run_step "e2b compatibility page" env LEWBOX_DEV_DNS="$DNS" bash "$DEV_CLUSTER/e2b-compat.sh"
fi

run_step "make test" make -C "$ROOT" test

if ! $QUICK; then
	run_step "e2e (AerolVM $TARGET, docker)" \
		env LEWBOX_DEV_DNS="$DNS" bash "$DEV_CLUSTER/e2e.sh" --runtime docker
	if $CHANGED; then
		run_step "e2e (upgrade $PIN -> $TARGET, docker)" \
			env LEWBOX_DEV_DNS="$DNS" LEWBOX_DEV_AEROLVM_VERSION="$PIN" LEWBOX_DEV_UPGRADE_VERSION="$TARGET" \
			bash "$DEV_CLUSTER/e2e.sh" --runtime docker
	fi
	if $FIRECRACKER; then
		run_step "e2e (AerolVM $TARGET, firecracker)" \
			env LEWBOX_DEV_DNS="$DNS" bash "$DEV_CLUSTER/e2e.sh" --runtime firecracker
	fi
fi

finish
