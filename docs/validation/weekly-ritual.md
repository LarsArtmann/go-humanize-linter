# Weekly ritual

`.github/workflows/weekly-ritual.yml` runs every Monday 06:00 UTC (and on
`workflow_dispatch`). It is the only check that runs without a push, so it
catches what drifts between commits. When it fails it opens or refreshes one
issue labelled `weekly-ritual` and fails the run; a clean run closes that
issue.

## What it checks

| Check              | How                                                                                                    | Why weekly                                                                                                                                  |
| ------------------ | ------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------- |
| Self-scan          | HEAD binary, `--verify-suppressions --format json` over the repo (artifact: `weekly-ritual-self-scan`) | A `//nolint:gohumanize` directive goes stale only when the code it silenced is refactored away; CI's self-scan does not verify suppressions |
| Upstream tag watch | `git ls-remote --tags` on `dustin/go-humanize`, compared with `.upstream-go-humanize-tag`              | A new upstream tag can unlock a new rule (v1.1.0 produced H010)                                                                             |

## Triage steps

1. Open the issue. The body says which check fired.
2. **Self-scan findings**: every line is a finding in this repository.
   - `H0xx` in production code: a hand-roll slipped in. Replace it with the
     suggested `go-humanize` API or add a scoped `//nolint:gohumanize:Hxxx`
     with a reason.
   - `H0SUP` (stale directive): delete the directive, or scope it to the rule
     it actually silences. Misspelled names (`go-humanize-linter`) must become
     `gohumanize`.
3. **Upstream moved**: in a scratch clone run `git diff <old> <new>`, list the
   new exported API, and decide whether it unlocks a new hand-roll class.
   Record the decision in `ROADMAP.md` ("H011+"), then write the new tag into
   `.upstream-go-humanize-tag` and commit.
4. Re-run the workflow with `workflow_dispatch`. The issue closes itself when
   the ritual is clean.

## Adding a check

Put the logic in a step (or a script under `scripts/`), feed it to
`scripts/ritual-issue.sh` through outputs, and document it in the table above.
Keep the issue deduplicated: one open issue, refreshed in place.
