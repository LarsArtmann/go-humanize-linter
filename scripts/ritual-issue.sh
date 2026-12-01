#!/usr/bin/env bash
# Opens (or refreshes) one deduplicated issue for the weekly ritual, or closes
# it when the ritual is clean again. Called from weekly-ritual.yml; expects
# GH_TOKEN plus SCAN_EXIT, UPSTREAM_*, RUN_URL in the environment.
set -euo pipefail

title="Weekly ritual needs attention"
label="weekly-ritual"
existing="$(gh issue list --state open --label "$label" --json number --jq '.[0].number')"

scan_findings() {
  if [[ -f ritual-self-scan.txt && -s ritual-self-scan.txt ]]; then
    sed 's/^/    /' ritual-self-scan.txt
  else
    echo "    (no output)"
  fi
}

if [[ "$SCAN_EXIT" == "0" && "$UPSTREAM_CHANGED" != "true" ]]; then
  if [[ -n "$existing" ]]; then
    gh issue close "$existing" --comment "Ritual clean again ($RUN_URL)."
  fi
    echo "ritual clean"
  exit 0
fi

body="The weekly ritual found something a human should triage. Check docs/validation/weekly-ritual.md."
if [[ "$SCAN_EXIT" != "0" ]]; then
  body+="

## Self-scan (exit $SCAN_EXIT)

Findings or stale suppressions in this repository, scanned with the HEAD binary:
$(scan_findings)"
fi
if [[ "$UPSTREAM_CHANGED" == "true" ]]; then
  body+="

## Upstream go-humanize moved

\`dustin/go-humanize\` is at \`$UPSTREAM_LATEST\`; the last reviewed tag recorded in \`.upstream-go-humanize-tag\` is \`$UPSTREAM_SEEN\`.
Diff the tags, enumerate new public API, and decide whether it unlocks a new rule (AGENTS.md \"Upstream-tag watch\"). Then update the file."
fi
body+="

Run: $RUN_URL"

if [[ -n "$existing" ]]; then
  gh issue edit "$existing" --body "$body"
  echo "updated issue #$existing"
else
  gh issue create --title "$title" --label "$label" --body "$body"
fi
