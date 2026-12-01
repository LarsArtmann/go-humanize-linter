#!/usr/bin/env bash
# Corpus sweep: discovers every Go module under a root at depth 1 or 2 (so
# category layouts such as games/KeyCountdown are not skipped the way a
# "repos with a root go.mod" loop skips them) and scans each with a given
# go-humanize-linter binary. Writes one aggregated JSON report plus a
# per-module summary table.
#
# Usage: scripts/corpus-sweep.sh <binary> <root> <out-dir>
# Exit:  0 = sweep completed (findings are data, not failure), 1 = usage or
#        binary error.
set -euo pipefail

if [[ $# -ne 3 ]]; then
  echo "usage: scripts/corpus-sweep.sh <binary> <root> <out-dir>" >&2
  exit 1
fi

binary="$(readlink -f "$1")"
root="$(readlink -f "$2")"
outdir="$3"
[[ -x "$binary" ]] || { echo "corpus-sweep: $1 is not an executable" >&2; exit 1; }
[[ -d "$root" ]] || { echo "corpus-sweep: $2 is not a directory" >&2; exit 1; }
mkdir -p "$outdir"

# Depth-1 modules: <root>/<repo>/go.mod. Depth-2 modules: <root>/<cat>/<repo>/
# go.mod, but only when <root>/<cat> itself is not a module (its scan would
# already cover the child). Directories the walker skips are skipped here too.
find_depth1() {
  local repo
  while IFS= read -r repo; do
    if [[ -f "$repo/go.mod" ]]; then
      printf '%s\n' "$repo"
    fi
  done < <(find "$root" -mindepth 1 -maxdepth 1 -type d \
    ! -name '.*' ! -name '*.bak' ! -name vendor ! -name node_modules \
    ! -name archived ! -name forks ! -name __pycache__ 2>/dev/null | sort)
}
find_depth2() {
  local category child
  while IFS= read -r category; do
    if [[ -f "$category/go.mod" ]]; then
      continue
    fi
    while IFS= read -r child; do
      if [[ -f "$child/go.mod" ]]; then
        printf '%s\n' "$child"
      fi
    done < <(find "$category" -mindepth 1 -maxdepth 1 -type d \
      ! -name '.*' ! -name '*.bak' ! -name vendor ! -name testdata \
      ! -name node_modules ! -name archived ! -name forks ! -name __debug \
      ! -name __pycache__ 2>/dev/null | sort)
  done < <(find "$root" -mindepth 1 -maxdepth 1 -type d \
    ! -name '.*' ! -name '*.bak' ! -name vendor ! -name node_modules \
    ! -name archived ! -name forks 2>/dev/null | sort)
}

modules="$(mktemp)"
trap 'rm -rf "$modules" "$outdir/.per-module"' EXIT
{ find_depth1; find_depth2; } | sort -u > "$modules"

mkdir -p "$outdir/.per-module"
count=0
while IFS= read -r module; do
  count=$((count + 1))
  key="${module#"$root"/}"
  key="${key//\//__}"
  timeout 300 "$binary" --format json --quiet "$module" \
    > "$outdir/.per-module/$key.json" 2> "$outdir/.per-module/$key.err" || true
done < "$modules"

python3 - "$root" "$outdir" "$count" <<'PY'
import collections
import json
import pathlib
import sys

root, outdir, module_count = sys.argv[1], pathlib.Path(sys.argv[2]), int(sys.argv[3])
findings = []
for path in sorted((outdir / ".per-module").glob("*.json")):
    try:
        for finding in json.loads(path.read_text()).get("findings", []):
            finding["module"] = path.stem.replace("__", "/")
            findings.append(finding)
    except (OSError, ValueError) as error:
        print(f"warning: unreadable report {path.name}: {error}", file=sys.stderr)

findings.sort(key=lambda f: (f["rule"], f["module"], f["position"]["file"], f["position"]["line"]))
(outdir / "sweep.json").write_text(json.dumps({"modules": module_count, "findings": findings}, indent=1) + "\n")

by_rule = collections.Counter(f["rule"] for f in findings)
print(f"modules scanned: {module_count}")
print(f"findings: {len(findings)}")
for rule, hits in sorted(by_rule.items()):
    print(f"  {rule}: {hits}")
print()
print()
print("| Rule | Confidence | Module | Site | Message |")
print("| ---- | ---------- | ------ | ---- | ------- |")
for f in findings:
    position = f["position"]
    site = f"{position['file']}:{position['line']}"
    print(f"| {f['rule']} | {f['confidence']} | `{f['module']}` | `{site}` | {f['message'].split(' — ')[0]} |")
PY
