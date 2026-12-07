# Status 2026-12-01 19:55 — upstream golangci-lint question, jsonv2 correction, nothing shipped

**Scope.** This report covers ONE session: the question "do we have / should we have a PR on
`golangci/golangci-lint` to support this linter in-tree", plus two corrections the owner made
to my answers. No source, doc, config, or workflow file was edited this session. The tree was
clean at session start and is still clean (only auto-daemon commits landed).

VERIFIED this session (fresh command output):

- `gh pr list --repo golangci/golangci-lint --state all --search humanize` → `[]`; the issue
  search returned one unrelated 2019 issue. No in-tree PR or issue exists.
- `rg` over all `*.md` in this repo: the only upstream-distribution item is ROADMAP
  "golangci-lint plugin index" (T18, submission declined 2026-09-19). No golangci-lint PR is
  planned or tracked anywhere in the docs.
- `golangci/golangci-lint` HEAD `go.mod`: `go 1.26.0`. Latest release v2.15.0 (2026-10-16).
- `golangci-lint` new-linters policy (`docs/content/docs/contributing/new-linters.md`, read via
  GitHub API): in-tree linters MUST be `go/analysis`; integration steps are
  `pkg/golinters/{name}`, `builder_linter.go`, `.golangci.next.reference.yml`, `config.go`.
- Merged "add new linter" PRs are rare: 5 in the window searched (2020 ×2, 2024, 2026 ×2,
  the 2026 ones being workflow/ch checklist chores, not linters). Last real linter additions:
  `canonicalheader` (2024-04), `godot` (2020), `gomodguard` (2020).
- `env -u GOEXPERIMENT go build ./...` on go1.27.4 → **passes**. The `GOEXPERIMENT=jsonv2`
  requirement documented in AGENTS.md/README/CONTRIBUTING is obsolete on Go 1.27.
- 8 non-doc files still set `GOEXPERIMENT=jsonv2`: `flake.nix`, `scripts/post-release-check.sh`,
  `action.yml`, `CONTRIBUTING.md`, `AGENTS.md`, `README.md`,
  `cmd/go-humanize-linter/main_test.go`, `plugin/plugin_integration_test.go`.

NOT verified (and why):

- **CI red on main.** The harness reported run `46567662519` failing (2 of last 5). My
  `gh run view` failed with "error connecting to api.github.com" (network). I did NOT inspect
  which job or why. Treat CI state as UNKNOWN-RED, not diagnosed.
- Whether a `LarsArtmann/golangci-lint` fork or branch already exists with a draft integration
  (network down before I tried; not attempted).
- Whether `encoding/json/v2` is formally GA in Go 1.27 or merely default-on. I verified only the
  observable fact that this repo builds without the env var.
- Whether `go-linter-sdk` / `go-finding` / `gogenfilter` build without `GOEXPERIMENT` on 1.26
  (the toolchain golangci-lint currently builds with). Relevant to the upstream plan; not tested.
- Tests, lint, nix battery: not run (no changes to test).

Commit at report time: `bbc3cc7` (`git rev-parse --short HEAD`).

---

## a) FULLY DONE

1. **Answered "do we have a PR?"** — No. Verified by PR + issue search on the upstream repo.
2. **Correctly identified the existing ROADMAP item** (plugin index, T18, declined) as a
   different thing from an in-tree PR, so the two were not conflated.
3. **Read the upstream policy** before recommending, rather than guessing at it.
4. **Verified the owner's jsonv2 correction empirically** (`env -u GOEXPERIMENT go build`)
   and located every file that still forces the env var.
5. **Verified the upstream toolchain** (`go 1.26.0`) after the owner prompted, and derived the
   consequence: this repo's `go 1.27` directive makes it un-importable by golangci-lint today.

## b) PARTIALLY DONE

Nothing was started and left half-finished in the repo. Partially done _investigation_:

1. **Upstream feasibility assessment** — policy read, toolchain checked, blocker identified;
   NOT done: appetite check (no Discussion opened), no fork check, no dependency audit under
   golangci-lint's 1.26 toolchain, no sizing of the `go/analysis` extraction.
2. **Stale `GOEXPERIMENT` inventory** — file list produced; nothing stripped.

## c) NOT STARTED

1. Discussion on golangci-lint via the `new-linter-proposals` template.
2. Extraction of a stdlib-only `go/analysis` core (`analyzer/` package).
3. v1.0 release (stable rule IDs — a stated prerequisite for upstream).
4. Stripping `GOEXPERIMENT=jsonv2` from the 8 files and running the nix battery.
5. Diagnosing the red CI run.
6. Updating AGENTS.md / README / CONTRIBUTING to say jsonv2 is no longer required on 1.27.
7. Updating ROADMAP "Ecosystem & distribution" with the in-tree upstream option and its real
   gate (golangci-lint's `go` directive), which the ROADMAP does not currently mention.

## d) TOTALLY FUCKED UP!

Nothing in the repo is broken by this session (zero edits). Process failures, honestly:

1. **I asserted `GOEXPERIMENT=jsonv2` was a "hard blocker" without testing it.** I trusted the
   AGENTS.md line "all `go` commands need GOEXPERIMENT=jsonv2" while the same file says the
   repo is on Go 1.27. One `go build` without the variable would have caught it. The owner had
   to correct me.
2. **I did not check golangci-lint's `go` directive before recommending "wait for v1.0".** The
   toolchain gate is the single most important fact for an "can we be imported upstream"
   question, and I only checked it after a second owner prompt. Two corrections in a row on one
   question is a pattern: I reasoned from memory instead of measuring.
3. **I presented the "merged new-linter PRs" frequency as a signal of strictness** in a draft
   of my thinking but it did not make the final answer in a verifiable form; the search window
   (`add new linter in:title`) is a weak query and undercounts. Do not cite "5 merged" as fact.
4. **I asked "Want me to strip it?" instead of doing it.** Trivial, already-understood
   staleness (the env var) is fix-on-sight under the global policy; I converted a 5-minute fix
   into a question.

## e) WHAT WE SHOULD IMPROVE

**Repo (ordered by leverage):**

1. **Drop `GOEXPERIMENT=jsonv2` everywhere, or scope it to Go < 1.27.** It is a no-op on 1.27
   and a confusing hard requirement for anyone reading the README. Decide the support floor
   first (see Q3): if the project is 1.27-only, delete the variable outright.
2. **AGENTS.md "Critical: GOEXPERIMENT=jsonv2 REQUIRED" section is wrong** and is the exact
   kind of stale instruction that misleads the next session (it misled this one). Rewrite it to
   "not required on Go 1.27+; required on 1.26".
3. **ROADMAP should name the in-tree golangci-lint path** with its true gate: golangci-lint
   `go.mod` is `go 1.26.0`, this module is `go 1.27`, so the module cannot be a dependency
   until upstream bumps. A dep-free analyzer package with a lower `go` directive sidesteps this.
4. **Stale-binary gotcha is a standing trap** (AGENTS.md): every fleet triage must rebuild
   from HEAD. A `nix run .#` wrapper or a version/commit check in the CLI banner would remove
   the "36 vs 5 findings" class of mistake.
5. **T34 guard (auto-commit daemon sweeping unintended `go.mod` bumps) is still open** per
   AGENTS.md; it has recurred 4 times. This is the highest-value small guard in the repo.
6. **CI is red on main right now and nobody in this session knows why.** That is the top
   operational risk: a red main poisons any release or upstream pitch.

**My process (this agent):**

7. Measure before declaring a blocker: any "X is required / blocks Y" claim gets one command
   behind it in the same turn.
8. For any "can upstream consume this" question, read the upstream `go.mod` FIRST.
9. Fix-on-sight for trivial staleness instead of offering.
10. Say "I don't know" for CI state when the network is down rather than letting the red flag
    sit unexplained.

## f) Up to 50 things to do next

Impact-sorted. Items 1–6 are operational and small; 7–15 are the upstream track; the rest is
ROADMAP fuel from this session plus long-open items I noticed in the docs.

| #  | Task                                                                                                 | Impact | Size | Track        |
| -- | ---------------------------------------------------------------------------------------------------- | ------ | ---- | ------------ |
| 1  | Diagnose red CI run `46567662519` (2/5 failing); fix or document                                     | High   | S    | Ops          |
| 2  | Strip `GOEXPERIMENT=jsonv2` from `flake.nix`, `action.yml`, `scripts/post-release-check.sh`          | High   | S    | Ops          |
| 3  | Strip it from the two integration tests (`main_test.go`, `plugin_integration_test.go`)               | High   | S    | Ops          |
| 4  | Rewrite AGENTS.md "Critical: GOEXPERIMENT" section + README + CONTRIBUTING                           | High   | S    | Docs         |
| 5  | Run `nix run .#test`, `.#lint`, `.#vet` after 2–4                                                    | High   | S    | Ops          |
| 6  | Add CHANGELOG Unreleased entry for the jsonv2 requirement removal                                    | Med    | XS   | Docs         |
| 7  | Decide support floor: Go 1.27-only vs keep 1.26 (Q3)                                                 | High   | —    | Decision     |
| 8  | Check whether a `LarsArtmann/golangci-lint` fork exists; if not, none needed yet                     | Med    | XS   | Upstream     |
| 9  | Size the extraction: list which `pattern_*.go`/`rule_*.go` files depend on `go-finding`/SDK types    | High   | S    | Upstream     |
| 10 | Design the dep-free `analyzer/` package boundary (findings as `analysis.Diagnostic`, no SDK)         | High   | M    | Upstream     |
| 11 | Decide how generated-file skipping works in a stdlib-only analyzer (gogenfilter is a dep)            | Med    | S    | Upstream     |
| 12 | Confirm `go-finding`/`go-linter-sdk` build under Go 1.26 w/o jsonv2 (what upstream could import)     | Med    | S    | Upstream     |
| 13 | Open the golangci-lint `new-linter-proposals` Discussion (after Q1/Q2 answered)                      | High   | S    | Upstream     |
| 14 | Write the pitch: 12 rules, multi-signal FP design, real-corpus sweep numbers                         | High   | S    | Upstream     |
| 15 | Revisit T18 (plugin index) decision if "no foreign-repo actions" has changed (Q2)                    | Med    | S    | Ecosystem    |
| 16 | Cut v1.0: freeze rule IDs (prerequisite for upstream `WithSince`)                                    | High   | M    | Release      |
| 17 | Implement the stdlib-only analyzer; make plugin AND CLI both consume it (kill the dual path)         | High   | L    | Architecture |
| 18 | Update ROADMAP "Ecosystem & distribution" with the in-tree path + the `go 1.26` gate                 | Med    | XS   | Docs         |
| 19 | T34: guard against auto-commit daemon sweeping `go.mod` `go` directive bumps (4 recurrences)         | High   | S    | Ops          |
| 20 | T37: `scripts/post-release-check.sh` bounded proxy/pkg.go.dev checks (open since v0.4.0)             | Med    | M    | Ops          |
| 21 | Make the CLI print build commit in `--version` so stale PATH binaries are detectable                 | Med    | S    | UX           |
| 22 | Add a fleet-triage note/script that rebuilds from HEAD before scanning (`/tmp/ghl` recipe in AGENTS) | Med    | S    | Docs         |
| 23 | H011 manual-si-parse (T29, deferred) — re-check on next `dustin/go-humanize` tag                     | Low    | M    | Rules        |
| 24 | H003 inline `.String() + " ago"` detection (ROADMAP)                                                 | Low    | S    | Rules        |
| 25 | H006 `%.1f` + `TrimRight` combined detection (ROADMAP)                                               | Low    | S    | Rules        |
| 26 | H010 `strings.NewReplacer(",", "")` strip form (ROADMAP; negative fixture exists)                    | Low    | S    | Rules        |
| 27 | Auto-fix via `go-finding` `FixEngine` (ROADMAP)                                                      | Med    | L    | Feature      |
| 28 | SARIF: rule descriptions, help URIs, fix suggestions (ROADMAP)                                       | Low    | M    | Feature      |
| 29 | Output-change warnings (`--strict-compat`; ROADMAP)                                                  | Low    | M    | Feature      |
| 30 | Benchmark scan speed on k8s/cockroach with `benchstat` (ROADMAP)                                     | Low    | M    | Perf         |
| 31 | Module-level SI/IEC consistency check (ROADMAP)                                                      | Low    | M    | Rules        |
| 32 | Re-scan `darknet-monitor` with the v0.6.0 binary (open item from v0.5.0 self-review)                 | Low    | S    | Fleet        |
| 33 | Docs-health HARVEST this report's section (f) into TODO_LIST/ROADMAP (routing rigor per item)        | Med    | S    | Docs         |
| 34 | Verify `encoding/json/v2` status in the Go 1.27 release notes; record it in AGENTS.md                | Low    | XS   | Docs         |

34 items. I stopped at 34 rather than pad to 50; items 23–31 are ROADMAP fuel, not commitments.

## g) Questions I cannot figure out myself

1. **What is the actual goal of "official support": in-tree linter, or adoption?** An in-tree
   PR means a permanent, stdlib-only second surface of the 12 detectors (the SDK/confidence/
   baseline/suppression-verification features cannot go upstream). That is a split-brain risk I
   would have to maintain forever. Is that trade acceptable, or is module-plugin distribution
   ("works today") + README discoverability the real target?

2. **Does the 2026-09-19 "no foreign-repo actions" decision (which declined T18) still stand?**
   It decides whether I may open a golangci-lint Discussion at all, or only prepare a draft for
   you to post.

3. **Go support floor:** Go 1.27-only (delete `GOEXPERIMENT` and all `<1.27` caveats
   everywhere, simplest), or keep 1.26 working (then the env var stays behind a version
   check and `action.yml` must keep setting it)? go.mod already says `go 1.27`, which makes
   1.26 unreachable for consumers anyway, but I do not know if that was a deliberate floor.

---

_Written 2026-12-01 19:55 CET. Waiting for instructions._
