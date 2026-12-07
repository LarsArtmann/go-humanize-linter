# Status Report — 2026-12-01 19:23: pareto plan executed (8 of 9 backlog items closed)

**Scope.** This report describes the session that executed the plan
`docs/planning/2026-12-01_14-24_SUPERB-pareto-unblock-main-guard-and-ship.html`
(P01-P47) and records only what that session did and observed.

Verified in this session (commands run, output read):

- `nix run .#lint` -> exit 0, "0 issues." (after repinning the devShell to Go 1.27)
- `nix run .#test` -> all four packages ok (run before the H003 change; the
  H003 change was then verified with `GOEXPERIMENT=jsonv2 go test ./... -count=1`
  -> all ok)
- `go vet ./...`, `gofmt -l .` (no output), `actionlint` (clean),
  `shellcheck scripts/*.sh` (clean)
- `scripts/check-go-directive.sh` on the repo and on five synthetic fixtures
- `scripts/post-release-check.sh` against v0.5.0, v0.6.0 (default) and a
  non-existent v0.9.9 (fails as intended)
- `scripts/corpus-sweep.sh /tmp/ghl ~/projects /tmp/sweep-out` (236 modules, 18 findings)
- GitHub state read: `gh run list` (last green main run 46571186476), `git status -sb`

NOT verified, and why:

- **CI on this session's changes.** `main` is **22 commits ahead of
  `origin/main`**; nothing was pushed (harness rule: never push unless asked).
  The new guard step, the `verify` job, the `build` matrix, the weekly ritual
  and the rewritten `action.yml` have only local validation (`actionlint`,
  shellcheck, cross-compiles, local dry-runs), no GitHub run.
- The multi-platform release path end to end: needs a tag push.
- The action's prebuilt-download branch: no release with platform assets exists yet.
- `nix run .#test` was not re-run after the H003 confidence change (plain `go test` was).
- gogenfilter v3.7.0 skip-rate: not measured (see "Not done" in the sweep report).

Commit at report time: `git rev-parse --short HEAD` = **a406480** (auto-commit
daemon; working tree clean).

## Headline

- Main is green: the red-main lint findings (T41) were fixed by an auto-commit
  at 04:33, before the plan was written. CI run 46571186476 is green.
- Every actionable backlog item is closed: T41, T34, T35, T36, T37, T38, T39, T40.
- T29 (H011) stays deferred by its demand gate; re-verified zero demand.
- The plan's Tier 1 premise was stale: P01-P05 were already done when
  execution started. Caught by reproducing lint (0 issues) before editing.

## a) FULLY DONE

| Item | What landed                                                                                                                                                                                                                                                       | Evidence                                                                           |
| ---- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| T41  | `CHANGELOG` Fixed entry; row removed from TODO_LIST (code fix was commit 6848314, not this session)                                                                                                                                                               | `gh run view 46571186476` -> lint and test green                                   |
| T34  | `scripts/check-go-directive.sh` (go.mod vs ci.yml/release.yml/action.yml `go-version` and `flake.nix` `go_1_XX`); first step of ci.yml and release.yml                                                                                                            | Fixtures: too high, too low, equal, missing directive all behave; shellcheck clean |
| T34  | Found and fixed a real disagreement: `flake.nix` used `go_1_26` below the go.mod floor 1.27, which made `nix run .#lint` exit 3 with no output                                                                                                                    | `nix run .#lint` -> exit 0 after the change                                        |
| T35  | `BenchmarkH012Detector` (44 µs, 253 allocs/op; H010 32 µs, 195)                                                                                                                                                                                                   | `go test -bench 'H012\|H010' -benchmem`                                            |
| T36  | Corpus re-sweep with a HEAD binary: 18 findings, 13 true positives, 4 borderline, 1 false positive; report `docs/validation/2026-12-01_corpus-resweep.md`                                                                                                         | `/tmp/ghl --format json ~/projects` (51 s)                                         |
| T36  | Detector change: H003 without a duration threshold is now `ConfidenceMedium` (was High); fixture `testdata/h003_no_threshold` + test                                                                                                                              | `go test ./...` ok                                                                 |
| T37  | `scripts/post-release-check.sh` (proxy, `go get` + `go build` in a clean module, pkg.go.dev, Release assets; timeout, retries, what/why/fix messages) and a `verify` job in `release.yml`                                                                         | Dry-run v0.5.0 and v0.6.0 pass; v0.9.9 fails with a readable message               |
| T37  | Found that v0.5.0/v0.6.0 Release assets are bare `go-humanize-linter`/`gohumanize`, not the `-version-os-arch` names release.yml intended; the script accepts both                                                                                                | `gh release view` asset list                                                       |
| T38  | `scripts/corpus-sweep.sh`: module discovery at depth 1 and 2, per-module timeout, aggregated JSON + Markdown table                                                                                                                                                | 236 modules (212 depth 1, 24 depth 2); finding set identical to the single pass    |
| T39  | `release.yml` rewritten: `build` matrix linux/darwin/windows x amd64/arm64, `CGO_ENABLED=0`, `-trimpath -ldflags "-s -w"`, named assets, `checksums.txt`, then `release` job                                                                                      | All six targets cross-compile locally; actionlint clean                            |
| T39  | `action.yml` downloads the runner's prebuilt binary, verifies against `checksums.txt`, falls back to `go install` for older releases                                                                                                                              | Install script run locally: fallback path works for v0.6.0 and `latest`            |
| T40  | `weekly-ritual.yml` (Mondays 06:00 UTC + dispatch): HEAD self-scan with `--verify-suppressions`, upstream tag watch via `.upstream-go-humanize-tag`, artifact, deduplicated issue through `scripts/ritual-issue.sh`; checklist `docs/validation/weekly-ritual.md` | actionlint, shellcheck clean; clean-path dry-run of the issue script               |
| Docs | AGENTS.md (go-directive gotcha, release flow, sweep script, H003 confidence), CONTRIBUTING "Releasing", README (binary download, action version), CHANGELOG Unreleased entries                                                                                    |                                                                                    |
| Misc | `concurrency` blocks in all three workflows (BuildFlow cue-vet finding)                                                                                                                                                                                           | actionlint clean                                                                   |

## b) PARTIALLY DONE

| Item             | State                                                                                                                                                                                          |
| ---------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| CI verification  | Everything is local only; `main` is 22 commits ahead of origin. The guard step, verify job, build matrix and weekly ritual have never run on GitHub.                                           |
| T39 release path | Compiled for all six targets, but the artifact upload/collect/checksum/upload chain runs for the first time on the next tag. README now advertises v0.7.0 assets that do not exist yet.        |
| T40 ritual       | Workflow written, not triggered. The issue script's failure path (open/refresh an issue) was not exercised, only the clean path.                                                               |
| T37              | Script proven; the `verify` job in `release.yml` is unrun. `post-release-check.sh` requires python3 on the runner (present on ubuntu-latest, not verified in a run).                           |
| T36              | Sweep done and triaged; gogenfilter skip-rate not measured. Only one detector changed; the 4 borderline sites are documented, not suppressed (standing decision: consumer repos stay unfixed). |

## c) NOT STARTED

- Pushing to origin and watching CI (needs the owner's go-ahead).
- Curating a release: the next version (v0.7.0 per README/CHANGELOG wording) is
  not tagged. CHANGELOG still says `[Unreleased]`.
- BuildFlow's other findings from the run the user pasted (file sizes over the
  limit in `pattern_helpers.go`, `linter_test.go`, `plugin/plugin_internal_test.go`,
  `suppression.go`, `cmd/go-humanize-linter/main.go`; `gopkg.in/yaml.v3` policy
  preference for `github.com/go-faster/yaml`; `flake.lock` duplicate flake-parts;
  five flake inputs behind master; docs-gates red: annotate/audit-all/cadence/freshness).
  None were TODO_LIST items, so none were planned or done.
- `AGENTS.md` is 230 lines (BuildFlow limit 220) and this session made it longer
  by extending three existing bullets instead of adding a section.

## d) TOTALLY FUCKED UP!

Nothing is broken. Three things went wrong in the session and were caught:

1. **Plan built on stale data.** T41 (P01-P05, Tier 1, 6 of 47 tasks) was
   already fixed 10 hours before the plan was written. The plan did not check
   the latest CI run before declaring main red. Cost: wasted plan tasks; no
   damage, because execution reproduced lint first.
2. **Sweep report had two wrong numbers and one invented claim on first
   draft.** "H003 5, H004 8" (real: 6 and 7), "0 hard false positives"
   (real: one, `nextd/runner.go`), and "13 of the 18 sit in code written after
   September", which was never checked. All corrected before commit.
3. **`nix run .#lint` was silently broken** (exit 3, empty output) because the
   devShell used `go_1_26`. This predates the session; AGENTS.md said to use
   `nix run .#lint` and it did not work. Fixed by the guard's first run.

Smaller slips, all fixed in-session: a missing closing quote, a shell function
called through `timeout`, `set -e` killing a `[[ ]] &&` list under `pipefail`,
a `vv0.5.0` double prefix, a wrong `download-artifact` pin SHA (caught by
`gh api` before it mattered).

## e) WHAT WE SHOULD IMPROVE

1. **Verify before planning.** The pareto plan trusted an injected CI-failure
   notice. The plan skill should start with `gh run list` for the repo.
2. **README advertises v0.7.0 that does not exist.** Either tag v0.7.0 soon or
   reword to "next release".
3. **`AGENTS.md` is 230 lines against a 220 limit.** Three gotchas were
   extended inline; the release-flow and sweep bullets are now paragraphs.
   Move release mechanics to CONTRIBUTING and keep a one-line pointer.
4. **`post-release-check.sh` depends on python3** for the pkg.go.dev check.
   A Go-side or `gh api` equivalent would drop the implicit dependency.
5. **Two asset naming schemes accepted forever.** The check accepts bare and
   suffixed names; once v0.7.0 is out, drop the bare-name branch.
6. **H003 confidence change is a behavior change for consumers** using
   `--min-confidence high`: they lose threshold-less hits. It is in the
   CHANGELOG, but deserves a line in the next release notes header.
7. **`ritual-issue.sh` failure path untested.** Test it by dispatching the
   workflow with a temporarily wrong `.upstream-go-humanize-tag`.
8. **No script-level tests.** The three shell scripts were proven by ad-hoc
   runs. A tiny `scripts/test.sh` with the fixtures used here would make that
   repeatable.
9. **gogenfilter skip rate still unmeasured** since v3.5.0; a debug counter
   in `WalkGoDir` would close it.
10. **Plan HTML is now historical** and states main is red. Add a one-line
    erratum at the top rather than rewriting it.
11. `weekly-ritual.yml` self-scan runs with `--verify-suppressions` over the
    whole repo, including test files with deliberate stale directives; the
    local run was clean (0 findings), so this is fine today but worth
    re-checking after the next test addition.
12. The `flake.lock` and dependency-policy findings from BuildFlow are open
    and untouched.

## f) Up to 50 things to do next (sorted by impact / effort)

| #  | Task                                                                                                                        | Size | Why now                                                     |
| -- | --------------------------------------------------------------------------------------------------------------------------- | ---- | ----------------------------------------------------------- |
| 1  | Push the 22 commits and watch CI (guard step + lint + test)                                                                 | XS   | Nothing is verified on GitHub until then                    |
| 2  | Dispatch `weekly-ritual.yml` once; confirm artifact and the clean path                                                      | XS   | First real run                                              |
| 3  | Dispatch the ritual with a wrong `.upstream-go-humanize-tag`; confirm the issue opens, then fix and close                   | S    | Exercises the only untested branch                          |
| 4  | Decide the version for this batch (behavior change in H003 -> minor bump, v0.7.0) and tag it                                | S    | README already names v0.7.0                                 |
| 5  | Watch the first `build` matrix + `verify` run on that tag; then `gh release edit --notes-file`                              | S    | First exercise of the new release chain                     |
| 6  | Test `action.yml` prebuilt branch on a real runner after the release (linux + macos matrix)                                 | S    | Prebuilt branch never ran                                   |
| 7  | Cut CHANGELOG `[Unreleased]` into `[0.7.0]` with the H003 confidence note up top                                            | XS   | Release hygiene                                             |
| 8  | Fix the plan HTML with an erratum ("T41 was already fixed at plan time")                                                    | XS   | It currently claims main is red                             |
| 9  | Add erratum to `FEATURES.md` for the guard, ritual, multi-platform, scripts                                                 | XS   | Feature inventory is stale                                  |
| 10 | Bring `AGENTS.md` under 220 lines: move release mechanics to CONTRIBUTING                                                   | S    | BuildFlow gate                                              |
| 11 | Add `scripts/test.sh` covering the five guard fixtures, the asset-name regex, and the sweep discovery                       | S    | Make the ad-hoc proofs repeatable                           |
| 12 | Split the five over-limit Go files (BuildFlow file-size errors)                                                             | M    | Red in BuildFlow                                            |
| 13 | Run the BuildFlow docs-gates (annotate/audit-all/cadence/freshness) and fix what is red                                     | M    | Red in BuildFlow                                            |
| 14 | Remove the duplicate flake-parts input from `flake.lock`                                                                    | XS   | BuildFlow finding                                           |
| 15 | Decide the `gopkg.in/yaml.v3` vs `github.com/go-faster/yaml` policy finding; migrate or record a non-fix                    | S    | BuildFlow finding                                           |
| 16 | Update the five flake inputs behind master (go-linter-sdk input among them)                                                 | S    | Local builds run sibling behavior, not published            |
| 17 | Fix the testdata package name that contains uppercase letters                                                               | XS   | BuildFlow finding                                           |
| 18 | Add a debug counter or `--list-skipped` flag for generated-file skips; re-measure the gogenfilter v3.7.0 rate               | S    | Open item from T36                                          |
| 19 | Re-run `nix run .#test-race` and `nix run .#coverage` after the H003 change                                                 | XS   | Not re-run in-session                                       |
| 20 | Suppress the 4 borderline corpus sites with scoped directives if the owner ever lifts the "consumers stay unfixed" decision | S    | Standing decision; do not act without it                    |
| 21 | Regenerate the fleet `--behavior-delta` baselines once v0.7.0 is adopted (H003 confidence shift changes the filtered set)   | S    | Standing TODO note                                          |
| 22 | Lower the H004 message for irregular nouns: suggest `english.Plural(2, noun)` when the noun is not simply `+"s"`            | S    | `library-policy` finding reads as `+"s"`                    |
| 23 | Consider an H004 exclusion for suffix-only plural helpers (`plural := "s"`), or document as borderline                      | S    | `mr-sync` finding                                           |
| 24 | Add `h004_irregular_noun` fixture if 22 is done                                                                             | XS   | Regression guard                                            |
| 25 | Replace python3 in `post-release-check.sh` with `gh api` or a Go one-liner                                                  | S    | Drops an implicit runner dependency                         |
| 26 | Drop the bare-asset-name branch from `post-release-check.sh` after v0.7.0 exists                                            | XS   | Dead code after one release                                 |
| 27 | Add the `verify` job to `release.yml` cue-vet schema check if BuildFlow needs it                                            | XS   | cue-vet flagged release.yml before; re-run to confirm clean |
| 28 | Add `workflow_dispatch` to `release.yml` with a dry-run flag that stops before creating the Release                         | S    | Lets the matrix be tested without a tag                     |
| 29 | Record a weekly-ritual artifact retention decision (28 days set; is that right?)                                            | XS   | Guess made in-session                                       |
| 30 | Review the H012 benchmark allocations (253 allocs for one fixture) for an easy win                                          | M    | T35 produced the number, nothing acted on it                |
| 31 | Roadmap items untouched: per-line diagnostics (positions are the function line)                                             | L    | ROADMAP                                                     |
| 32 | Roadmap: type-aware detection (`go/types`)                                                                                  | L    | ROADMAP                                                     |
| 33 | Roadmap: autofix suggestions as `SuggestedFixes` in the plugin                                                              | L    | ROADMAP                                                     |
| 34 | Roadmap: LSP server                                                                                                         | L    | ROADMAP                                                     |
| 35 | H011 remains gated; nothing to do until upstream tags (ritual will open an issue)                                           | -    | Deferred                                                    |
| 36 | Add the weekly ritual to FEATURES.md and to the README "Project health" section if one exists                               | XS   | Discoverability                                             |
| 37 | Check `CONTRIBUTING.md` "Adding a CLI Flag" section is still accurate after the scripts additions                           | XS   | Untouched in-session                                        |
| 38 | Consider a `make`-free single entry point doc: list all `scripts/*.sh` in CONTRIBUTING                                      | XS   | Four scripts now exist, documented in four places           |
| 39 | Verify the `check-go-directive.sh` sed patterns against a quoted-pin variant (`go-version: '1.27'`)                         | XS   | Single-quote variant untested                               |
| 40 | Pin `gh` and `python3` versions implicitly used by CI scripts, or state them in the workflow `runs-on` note                 | XS   | Implicit dependency                                         |
| 41 | Update `docs/status/2026-10-23_11-25_v0.5.0-release-self-review.md` via docs-health ANNOTATE with this session's closures   | XS   | History hygiene                                             |
| 42 | Harvest this report's items 8-40 into TODO_LIST.md (docs-health HARVEST)                                                    | S    | Report is not a backlog                                     |
| 43 | Re-check that `flake.nix` `go_1_27` resolves in CI-less environments (nixpkgs input pinned)                                 | XS   | Only evaluated locally                                      |
| 44 | Add a `CHANGELOG` note that `nix run .#lint` was broken before the repin                                                    | XS   | Users hitting exit 3 deserve the explanation                |
| 45 | Confirm the dependabot PR branch (red run 45813605660) rebases cleanly onto the new workflows                               | XS   | Open PR                                                     |
| 46 | Close or rebase the stale `Dependabot Updates` dynamic runs if noise                                                        | XS   | Housekeeping                                                |
| 47 | Decide whether the weekly self-scan should also run the corpus sweep on a self-hosted runner                                | M    | Corpus lives on the owner's machine only                    |
| 48 | Document the GOEXPERIMENT=jsonv2 requirement in the action description for the fallback path                                | XS   | Already in the env; user-facing text could say it           |
| 49 | Review `.upstream-go-humanize-tag` placement (repo root) vs `docs/`                                                         | XS   | A root-level file for one byte of state                     |
| 50 | Re-run the full BuildFlow battery after the AGENTS.md trim and the file splits                                              | S    | Confirm the 18 error findings shrink                        |

Items 1-3 block real verification of everything in (a). Items 8, 41 and 42
are this report's own follow-ups.

## g) Questions I cannot answer myself

1. **May I push the 22 commits to `origin/main`?** Nothing from this session
   has run on GitHub. If yes, I will push, watch the CI run, then dispatch the
   weekly ritual once.
2. **Which version is this batch, and when?** The H003 confidence change is a
   visible behavior change for `--min-confidence high` users; README and
   CHANGELOG already say v0.7.0. Keep v0.7.0, or hold the release until the
   first real matrix run is proven some other way?
3. **Should the four borderline corpus sites stay untouched?** The standing
   decision says consumer repos stay unfixed as a demonstration corpus. I
   followed it. Confirm that still holds for `browser-history` (2x H003),
   `mr-sync` (H004) and `wise-go` (H010), or whether you want scoped
   `//nolint` directives there now.

_Waiting for instructions._
