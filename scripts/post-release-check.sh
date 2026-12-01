#!/usr/bin/env bash
# Post-release verification: proves that a released version of this module is
# consumable, instead of hand-polling the proxy after every release.
#
# Checks, in order, each with a timeout and bounded retries:
#   1. proxy.golang.org serves the version (.info through the go tool)
#   2. `go get module@version` succeeds in a clean temp module
#   3. pkg.go.dev has indexed the version
#   4. the GitHub Release exists and carries both binaries as assets
#
# Usage: scripts/post-release-check.sh [version]   (default: latest v* tag)
# Env:   RETRIES (default 10), SLEEP_SECONDS (default 30) for the retry loop.
# Exit:  0 = all checks pass, 1 = a check failed after all retries.
set -euo pipefail

retries="${RETRIES:-10}"
sleep_seconds="${SLEEP_SECONDS:-30}"
timeout_seconds="${TIMEOUT_SECONDS:-60}"

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
module="$(awk '$1 == "module" { print $2; exit }' "$root/go.mod")"
if [[ -z "$module" ]]; then
  echo "post-release-check: cannot read the module path from go.mod" >&2
  exit 1
fi

if [[ $# -ge 1 ]]; then
  version="$1"
else
  version="$(git -C "$root" describe --tags --match 'v*' --abbrev=0 2>/dev/null || true)"
fi
if [[ -z "$version" ]]; then
  echo "post-release-check: no v* tag found; pass the version explicitly" >&2
  exit 1
fi
version="v${version#v}"

export GOFLAGS=-mod=mod
export GOEXPERIMENT=jsonv2
export GOPROXY="https://proxy.golang.org,direct"

# Accepts both the bare asset names (releases up to v0.6.0) and the
# name-version-os-arch names every release from v0.7.0 on must carry.
check_release_assets() {
  local version="$1" repo="$2"
  local assets
  assets="$(gh release view "$version" --repo "$repo" --json assets --jq '[.assets[].name] | join(" ")')"
  for binary in go-humanize-linter gohumanize; do
    if [[ " $assets " =~ \ ${binary}(-${version}-[a-z0-9]+-[a-z0-9]+)?\  ]]; then
      continue
    fi
    echo "missing asset for $binary (present: $assets)"
    return 1
  done
}

fail() {
  echo "post-release-check: $1" >&2
  cat >&2 <<EOF

What failed: $2
Data safety: nothing was modified outside a temporary directory.
Why: $3
Fix: $4
Escape: re-run with RETRIES=1 SLEEP_SECONDS=0 for a single attempt.
EOF
  exit 1
}

# retry <label> <command...>: runs the command up to $retries times.
retry() {
  local label="$1"
  shift
  local attempt=1
  while true; do
    local status=0
    if declare -F "$1" > /dev/null; then
      output="$("$@" 2>&1)" || status=$?
    else
      output="$(timeout "$timeout_seconds" "$@" 2>&1)" || status=$?
    fi
    if (( status == 0 )); then
      echo "ok    $label"
      return 0
    fi
    if (( attempt >= retries )); then
      echo "FAIL  $label"
      echo "      ${output//$'\n'/$'\n'      }" >&2
      return 1
    fi
    echo "wait  $label (attempt $attempt/$retries: $(echo "$output" | head -1))"
    attempt=$((attempt + 1))
    sleep "$sleep_seconds"
  done
}

echo "post-release-check: $module@$version"

retry "proxy.golang.org serves the version" \
  go list -m -json "${module}@${version}" ||
  fail "the module proxy does not serve $module@$version" \
    "proxy.golang.org has not indexed the tag yet (or the tag is missing / malformed)" \
    "the proxy needs 2-10 minutes after a tag push; a misspelled tag never propagates" \
    "wait and re-run; if it still fails, check that the tag exists: git ls-remote --tags origin"

workdir="$(mktemp -d)"
trap 'rm -rf "$workdir"' EXIT
(
  cd "$workdir"
  go mod init releasecheck >/dev/null 2>&1
  retry "go get in a clean module" go get "${module}@${version}"
) || fail "go get ${module}@${version} failed in a clean module" \
  "the proxy or checksum database does not have a consistent copy of the version" \
  "propagation delay between proxy.golang.org and sum.golang.org" \
  "wait and re-run; a persistent checksum mismatch means the tag was moved: retraction is required (go-release skill, failure-modes)"

(
  cd "$workdir"
  retry "the version builds in a consumer module" go build "${module}/..."
) || fail "go build ${module}/... failed in a consumer module" \
  "the released source does not compile outside this repository" \
  "a dependency or go directive in the tag is not resolvable for consumers" \
  "inspect: go build ${module}/... in a clean module with GOEXPERIMENT=jsonv2"

retry "pkg.go.dev indexed the version" python3 - "$module" "$version" <<'PY' ||
import sys, urllib.request

module, version = sys.argv[1], sys.argv[2]
url = f"https://pkg.go.dev/{module}@{version}"
with urllib.request.urlopen(url, timeout=30) as response:
    body = response.read().decode("utf-8", "replace")
if version not in body:
    sys.exit(f"page does not mention {version}")
PY
  fail "pkg.go.dev has not indexed $module@$version" \
    "documentation is generated on demand after the proxy indexed the version" \
    "pkg.go.dev lags the proxy by a few minutes" \
    "wait and re-run; request the page once: https://pkg.go.dev/fetch/${module}@${version}"

retry "GitHub Release ${version} has its assets" check_release_assets "$version" "${GITHUB_REPOSITORY:-LarsArtmann/go-humanize-linter}" ||
  fail "GitHub Release ${version} lacks the expected assets" \
    "the release workflow did not finish, or the asset naming changed" \
    "the tag push may have run while CI was red (AGENTS.md: never tag on red main)" \
    "inspect: gh run list --workflow release.yml, then gh release view ${version}"

echo "post-release-check: OK, $module@$version is released and consumable"
