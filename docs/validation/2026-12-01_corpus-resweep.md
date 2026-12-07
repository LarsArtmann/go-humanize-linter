# Corpus re-sweep — 2026-12-01

**Binary:** HEAD (built `go build -o /tmp/ghl ./cmd/go-humanize-linter/`), not
the PATH store snapshot (AGENTS.md: "PATH binary is a nix-store snapshot").
**Corpus:** all of `~/projects`, one pass, default settings (all rules,
`--min-confidence low`), `--format json`. The walker's own exclusions applied
(`vendor`, `testdata`, `archived`, `forks`, `*.bak`, generated files via
gogenfilter v3.7.0).
**Trigger:** T36, the gogenfilter pin had moved (v3.6.0 to v3.7.0) and the
fleet had grown rules H010 and H012 since the 2026-09-18 sweep.
**Duration:** 51 s wall clock.

## Results

| Metric               | 2026-10-08 (HEAD run) | 2026-09-18 (H010 only) | 2026-12-01 (all) |
| -------------------- | --------------------- | ---------------------- | ---------------- |
| Findings             | 5 (known, see below)  | 1                      | 18               |
| Clear true positives |                       | 0                      | 13               |
| Borderline           |                       | 1                      | 4                |
| False positives      | 0                     | 0                      | 1                |

Per rule: H001 1, H002 2, H003 6, H004 7, H010 1, H012 1. H005-H009 are silent.

The jump from 5 to 18 reflects two rules that did not exist in August (H010,
H012) and rules whose detectors changed since; it was not re-derived per
site. Every H002/H004/H012 hit reads as a textbook hand-roll.

## Triage, per finding

Verdicts: **TP** = the suggestion is a drop-in replacement, **BL** = the
pattern is present but the suggestion does not fit (suppress with a scoped
directive and a reason), **FP** = nothing to replace.

| Rule | Site                                                         | Verdict | Note                                                                                                 |
| ---- | ------------------------------------------------------------ | ------- | ---------------------------------------------------------------------------------------------------- |
| H001 | nextd/main.go:858 `humanBytes`                               | TP      | B/KB/MB/GB switch with `const unit = 1024` -> `humanize.Bytes`                                       |
| H002 | crm-stage-reasons2/internal/domain/money/money.go:162        | TP      | mod-3 grouping loop -> `humanize.Comma`                                                              |
| H002 | invoices/internal/dashboard/format.go:44 `groupDigits`       | TP      | step-by-3 grouping -> `humanize.Comma`                                                               |
| H003 | file-and-image-renamer/healthd/handlers_deadletter.go:140    | TP      | duration thresholds + "ago" -> `humanize.RelTime`                                                    |
| H003 | file-and-image-renamer/pkg/injector/health_checks.go:156     | TP      | same shape                                                                                           |
| H003 | go-taskqueue/internal/webui/components.go:492 `repriAge`     | TP      | same shape                                                                                           |
| H003 | browser-history/api/doctor_checks.go:121 `checkJournal`      | BL      | `time.Since` + "newest %s ago" through a custom `roundAge`; the age rounding is the product decision |
| H003 | browser-history/api/doctor_checks.go:216                     | BL      | same helper                                                                                          |
| H003 | nextd/runner.go:244 `parseTriageReport`                      | FP      | `time.Since` and "days ago" live in an error message of a JSON validator, not a formatter            |
| H004 | BuildFlow/internal/cli/compliance_now.go:127 `countWithNoun` | TP      | `if count == 1` + `"%ds"` -> `english.PluralWord`                                                    |
| H004 | browser-history/api/chat_tools.go:550 `chatCount`            | TP      | same                                                                                                 |
| H004 | browser-history/api/chat_tools.go:559 `chatPlural`           | TP      | singular/plural params -> `english.Plural`                                                           |
| H004 | go-taskqueue/internal/webui/render.go:1298 `faultCopy`       | TP      | "1 task dead" / "N tasks dead"                                                                       |
| H004 | invoices/internal/dashboard/ledger_text.go:170 `pluralize`   | TP      | singular/plural params                                                                               |
| H004 | library-policy/.../cli/fleet_run.go:156 `repositoryCount`    | TP      | "1 repository" / "N repositories" (irregular noun: `english.Plural(2, "repository")`, not `+"s"`)    |
| H004 | mr-sync/cmd/mr-sync/rename.go:325 `probeFailureNotice`       | BL      | builds an `"s"` suffix for `%d probe%s`; `english.PluralWord` needs the whole noun                   |
| H010 | wise-go/activities.go:315 `parseActivityAmount`              | BL      | locale-aware regex amount parser; same class as the 2026-09-18 CreditReform finding                  |
| H012 | ChastityAPI/internal/dashboard/view/humanize.go:39           | TP      | prefix join + " and " + last element -> `english.WordSeries`                                         |

## Detector change from this sweep

**H003 without a duration threshold is now `ConfidenceMedium`** (was `High`).
Evidence: of the five H003 hits, the three with thresholds are true
positives; the two threshold-less hits are one false positive and two
borderline (all three lacked a `switch`/`case` on a duration). The threshold
comparison is the signal that separates a formatter from prose. Regression
fixture: `testdata/h003_no_threshold` (the `nextd` shape),
`TestRuleRelTime_NoThresholdIsMediumConfidence`.

No other rule produced a hard false positive, so no other filter changed.

## Not done

- gogenfilter v3.7.0 skip-rate re-measurement (the 2026-08-10 figure was
  ~2.8% of non-test files skipped as generated). The CLI does not expose the
  skip set; measuring it needs a debug counter in `WalkGoDir`. Deferred.
- Consumer repos stay unfixed as the demonstration corpus (standing decision).

## Method

```sh
go build -o /tmp/ghl ./cmd/go-humanize-linter/
/tmp/ghl --format json ~/projects > sweep.json                      # single pass
scripts/corpus-sweep.sh /tmp/ghl ~/projects /tmp/sweep-out           # per-module pass
```

**Nested modules (T38).** The 2026-09-18 sweep enumerated only repos with a
root `go.mod`, which skips category layouts such as `games/KeyCountdown`.
`scripts/corpus-sweep.sh` now discovers modules at depth 1 and 2 (a depth-2
module counts only when its parent directory is not itself a module) and
scans each one with a per-module timeout, writing `sweep.json` plus a
per-module Markdown table. On this corpus: 236 modules (212 at depth 1, 24
at depth 2), and the finding set is identical to the single pass (the walker
already recursed into nested directories; the per-module pass adds
attribution and coverage that does not depend on the walker's recursion).
No depth-2 module produced a finding.
