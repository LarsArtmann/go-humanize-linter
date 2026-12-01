#!/usr/bin/env bash
# Fails when the go.mod `go` directive and the Go version pins that CI, the
# release workflow, the Action and the nix devShell declare disagree.
#
# Background: tooling bumped the go.mod directive four times without repinning
# the workflows; CI pins `GOTOOLCHAIN: local`, so main went red within minutes
# each time. This check makes a one-sided bump fail in seconds, before setup-go.
#
# Usage: scripts/check-go-directive.sh [repo-root]
# Exit: 0 = all pins agree, 1 = disagreement or unreadable input.
set -euo pipefail

root="${1:-.}"
failures=0

# Prints major.minor of a Go version string such as 1.27, 1.27.1 or go1.27.4.
normalize() {
  local version="$1"
  version="${version#go}"
  printf '%s.%s\n' "${version%%.*}" "$(printf '%s' "${version#*.}" | cut -d. -f1)"
}

directive="$(awk '$1 == "go" && $2 ~ /^[0-9]/ { print $2; exit }' "$root/go.mod")"
if [[ -z "$directive" ]]; then
  echo "check-go-directive: go.mod has no 'go <version>' directive" >&2
  exit 1
fi
want="$(normalize "$directive")"

# check <file> <label> <actual-version>
check() {
  local file="$1" label="$2" actual="$3"
  if [[ "$(normalize "$actual")" != "$want" ]]; then
    echo "check-go-directive: $file pins Go $actual ($label) but go.mod says go $directive" >&2
    failures=$((failures + 1))
  fi
}

for file in .github/workflows/ci.yml .github/workflows/release.yml action.yml; do
  path="$root/$file"
  [[ -f "$path" ]] || continue
  while IFS= read -r pin; do
    check "$file" 'go-version' "$pin"
  done < <(sed -nE 's/^[[:space:]]*go-version:[[:space:]]*"?([0-9.]+)"?.*/\1/p' "$path")
done

if [[ -f "$root/flake.nix" ]]; then
  while IFS= read -r attr; do
    check flake.nix 'nix devShell Go package' "$(printf '%s' "${attr#go_}" | tr '_' '.')
  done < <(sed -nE 's/.*pkgs\.(go_1_[0-9]+).*/\1/p' "$root/flake.nix" | tr '_' '.')
fi

if (( failures > 0 )); then
  cat >&2 <<EOF
check-go-directive: $failures pin(s) disagree with go.mod.

Why this fails: CI runs with GOTOOLCHAIN=local, so a go.mod directive above the
pinned Go version breaks every job ("go.mod requires go >= X").

Fix: bump or revert go.mod AND every pin together (ci.yml, release.yml,
action.yml, flake.nix go_1_XX), then run this script again.
EOF
  exit 1
fi

echo "check-go-directive: OK, every pin agrees with go $directive"
