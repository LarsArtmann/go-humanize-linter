package humanizelint_test

import (
	"context"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/larsartmann/go-finding"
	humanizelint "github.com/larsartmann/go-humanize-linter"
	"github.com/larsartmann/go-linter-sdk"
)

func testdataDir(t *testing.T, name string) string {
	t.Helper()

	return filepath.Join("testdata", name)
}

func runRule(t *testing.T, rule linter.RuleFunc, dir string) []finding.Finding {
	t.Helper()

	findings, err := rule.Run(context.Background(), dir)
	if err != nil {
		t.Fatalf("rule %s failed: %v", rule.Meta.ID, err)
	}

	return findings
}

// assertFindings runs rule on the named testdata fixture and fails the test
// unless it reports exactly want findings. context explains the expectation
// ("when //nolint present") and is included in the failure message. The
// findings are returned for follow-up assertions (rule ID, confidence).
func assertFindings(t *testing.T, rule linter.RuleFunc, fixture string, want int, context string) []finding.Finding {
	t.Helper()

	findings := runRule(t, rule, testdataDir(t, fixture))
	if len(findings) != want {
		message := fmt.Sprintf("expected %d findings", want)
		if context != "" {
			message += " " + context
		}

		t.Fatalf("%s, got %d: %+v", message, len(findings), findings)
	}

	return findings
}

func ruleIDs(findings []finding.Finding) []string {
	ids := make([]string, 0, len(findings))
	for _, f := range findings {
		ids = append(ids, string(f.Rule))
	}

	return ids
}

// ---------------------------------------------------------------------------
// H001 — manual-bytes-format
// ---------------------------------------------------------------------------

func TestRuleBytes_KMGTPETrick(t *testing.T) {
	t.Parallel()

	findings := assertFindings(t, humanizelint.RuleBytes(), "h001_bytes_kmgtptrick", 1, "")
	if findings[0].Rule != "H001" {
		t.Errorf("expected rule H001, got %s", findings[0].Rule)
	}
}

func TestRuleBytes_SwitchConstants(t *testing.T) {
	t.Parallel()

	assertFindings(t, humanizelint.RuleBytes(), "h001_bytes_switch", 1, "")
}

func TestRuleBytes_UnitSlice(t *testing.T) {
	t.Parallel()

	assertFindings(t, humanizelint.RuleBytes(), "h001_bytes_unitslice", 1, "")
}

func TestRuleBytes_Negative(t *testing.T) {
	t.Parallel()

	assertFindings(t, humanizelint.RuleBytes(), "h001_negative", 0, "on clean code")
}

func TestRuleBytes_SizeBucket_NoFalsePositive(t *testing.T) {
	t.Parallel()

	assertFindings(t, humanizelint.RuleBytes(), "h001_sizebucket", 0, "on size-bucket lookup code")
}

func TestCLI_SuppressedByDirective(t *testing.T) {
	t.Parallel()

	assertFindings(t, humanizelint.RuleBytes(), "h001_suppressed", 0, "when //nolint:gohumanize present")
}

func TestCLI_SuppressedByDirectiveCommaList(t *testing.T) {
	t.Parallel()

	// Verifies that a comma-list directive like
	// "//nolint:gohumanize,unused" still suppresses gohumanize findings
	// when other linter names are listed alongside it.
	assertFindings(t, humanizelint.RuleBytes(), "h001_suppressed_comma", 0, "with comma-list //nolint")
}

func TestCLI_SuppressedByInBodyDirective(t *testing.T) {
	t.Parallel()

	// Verifies that a //nolint:gohumanize directive placed INSIDE the function
	// body (on a specific statement line) is honoured as a suppression.
	assertFindings(t, humanizelint.RuleBytes(), "h001_suppressed_inbody", 0, "with in-body //nolint")
}

func TestCLI_ScopedSuppression_H001Only(t *testing.T) {
	t.Parallel()

	assertFindings(t, humanizelint.RuleBytes(), "h001_scoped_h001", 0, "with //nolint:gohumanize:H001")
}

func TestCLI_ScopedSuppression_DoesNotSuppressOtherRule(t *testing.T) {
	t.Parallel()

	assertFindings(t, humanizelint.RuleBytes(), "h001_scoped_h002_only", 1, "H002 scope must NOT suppress H001")
}

func TestCLI_InBodyDirectiveIsolation(t *testing.T) {
	t.Parallel()

	assertFindings(
		t,
		humanizelint.RuleBytes(),
		"h001_inbody_isolation",
		1,
		"func B only; func A suppressed by in-body //nolint",
	)
}

func TestCLI_InBodyDirectiveStandalone(t *testing.T) {
	t.Parallel()

	assertFindings(
		t,
		humanizelint.RuleBytes(),
		"h001_suppressed_inbody_standalone",
		0,
		"with standalone in-body //nolint",
	)
}

// ---------------------------------------------------------------------------
// H002 — manual-comma-format
// ---------------------------------------------------------------------------

func TestRuleComma_Modulo3(t *testing.T) {
	t.Parallel()

	assertFindings(t, humanizelint.RuleComma(), "h002_comma_mod3", 1, "")
}

// TestRuleComma_BigIntSuggestion verifies the H002 suggestion points at
// humanize.BigComma when the flagged function operates on *big.Int values.
func TestRuleComma_BigIntSuggestion(t *testing.T) {
	t.Parallel()

	findings := assertFindings(t, humanizelint.RuleComma(), "h002_bigint", 1, "")

	if !strings.Contains(findings[0].Suggestion, "BigComma") {
		t.Errorf("expected BigComma hint in suggestion, got: %s", findings[0].Suggestion)
	}
}

func TestRuleComma_StepBy3(t *testing.T) {
	t.Parallel()

	assertFindings(t, humanizelint.RuleComma(), "h002_comma_step3", 1, "")
}

func TestRuleComma_FallbackNamedConstant(t *testing.T) {
	t.Parallel()

	findings := assertFindings(t, humanizelint.RuleComma(), "h002_comma_fallback", 1, "")
	// Fallback path should have medium confidence.
	if findings[0].Confidence > finding.ConfidenceMedium {
		t.Errorf("expected medium confidence, got %v", findings[0].Confidence)
	}
}

// ---------------------------------------------------------------------------
// H003 — manual-reltime-format
// ---------------------------------------------------------------------------

func TestRuleRelTime_Positive(t *testing.T) {
	t.Parallel()

	assertFindings(t, humanizelint.RuleRelTime(), "h003_reltime", 1, "")
}

func TestRuleRelTime_Negative(t *testing.T) {
	t.Parallel()

	assertFindings(t, humanizelint.RuleRelTime(), "h003_negative", 0, "")
}

func TestRuleRelTime_NoThresholdIsMediumConfidence(t *testing.T) {
	t.Parallel()

	findings := assertFindings(t, humanizelint.RuleRelTime(), "h003_no_threshold", 1,
		"when time.Since and an \"ago\" string appear without a duration threshold")
	if findings[0].Confidence != finding.ConfidenceMedium {
		t.Errorf("expected medium confidence without a time threshold, got %v", findings[0].Confidence)
	}
}

func TestRuleRelTime_DotImport(t *testing.T) {
	t.Parallel()

	findings := assertFindings(t, humanizelint.RuleRelTime(), "h003_dot_import", 1, "")
	// Dot-imported time constants should still produce full confidence.
	if findings[0].Confidence != finding.ConfidenceFull {
		t.Errorf("expected full confidence for dot-imported time threshold, got %v", findings[0].Confidence)
	}
}

// ---------------------------------------------------------------------------
// H004 — manual-plural
// ---------------------------------------------------------------------------

func TestRulePlural_NamedParams(t *testing.T) {
	t.Parallel()

	assertFindings(t, humanizelint.RulePlural(), "h004_plural_params", 1, "")
}

func TestRuleComma_Negative(t *testing.T) {
	t.Parallel()

	// formatSSN writes separators but lacks mod-3 / step-by-3 / for-loop +
	// digit-conversion patterns. H002 must not fire.
	assertFindings(t, humanizelint.RuleComma(), "h002_negative", 0, "on H002 negative fixture")
}

func TestRulePlural_IfOne(t *testing.T) {
	t.Parallel()

	assertFindings(t, humanizelint.RulePlural(), "h004_plural_if", 1, "")
}

func TestRulePlural_DelegatingWrapperNotFlagged(t *testing.T) {
	t.Parallel()

	// Wrappers whose bodies already call english.Plural / english.PluralWord
	// (zero-suppression, int64-to-uint64 boundary) delegate instead of
	// reimplementing: the signature shape alone must not fire.
	assertFindings(t, humanizelint.RulePlural(), "h004_plural_wrapper", 0, "on a delegating wrapper")
}

func TestRulePlural_Negative(t *testing.T) {
	t.Parallel()

	assertFindings(t, humanizelint.RulePlural(), "h004_negative", 0, "for non-string-returning if==1")
}

// ---------------------------------------------------------------------------
// H005 — manual-si-format
// ---------------------------------------------------------------------------

func TestRuleSI_Positive(t *testing.T) {
	t.Parallel()

	assertFindings(t, humanizelint.RuleSI(), "h005_si", 1, "")
}

func TestRuleSI_Negative(t *testing.T) {
	t.Parallel()

	assertFindings(t, humanizelint.RuleSI(), "h005_negative", 0, "")
}

// ---------------------------------------------------------------------------
// H006 — manual-ftoa
// ---------------------------------------------------------------------------

func TestRuleFtoa_Positive(t *testing.T) {
	t.Parallel()

	assertFindings(t, humanizelint.RuleFtoa(), "h006_ftoa", 1, "")
}

// ---------------------------------------------------------------------------
// H009 — manual-commaf
// ---------------------------------------------------------------------------

func TestRuleCommaf_Positive(t *testing.T) {
	t.Parallel()

	findings := assertFindings(t, humanizelint.RuleCommaf(), "h009_commaf", 1, "")
	if findings[0].Rule != "H009" {
		t.Errorf("expected rule H009, got %s", findings[0].Rule)
	}
}

func TestRuleCommaf_Negative(t *testing.T) {
	t.Parallel()

	assertFindings(t, humanizelint.RuleCommaf(), "h009_negative", 0, "on H009 negative fixture")
}

// ---------------------------------------------------------------------------
// H010 — manual-comma-parse
// ---------------------------------------------------------------------------

func TestRuleParseComma_InlineStrip_FullConfidence(t *testing.T) {
	t.Parallel()

	findings := assertFindings(t, humanizelint.RuleParseComma(), "h010_comma_parse_direct", 1, "")

	if findings[0].Rule != "H010" {
		t.Errorf("expected rule H010, got %s", findings[0].Rule)
	}

	if findings[0].Confidence != finding.ConfidenceFull {
		t.Errorf("expected full confidence for strip inlined in strconv call, got %v", findings[0].Confidence)
	}
}

func TestRuleParseComma_VarStrip_HighConfidence(t *testing.T) {
	t.Parallel()

	findings := assertFindings(t, humanizelint.RuleParseComma(), "h010_comma_parse_var", 1, "")

	if findings[0].Confidence != finding.ConfidenceHigh {
		t.Errorf("expected high confidence for comma strip + strconv parse, got %v", findings[0].Confidence)
	}
}

func TestRuleParseComma_SplitJoin_MediumConfidence(t *testing.T) {
	t.Parallel()

	findings := assertFindings(t, humanizelint.RuleParseComma(), "h010_comma_parse_splitjoin", 1, "")

	if findings[0].Confidence != finding.ConfidenceMedium {
		t.Errorf("expected medium confidence for indirect strip, got %v", findings[0].Confidence)
	}
}

// TestRuleParseComma_Negative guards the H010 false-positive filters: CSV
// field splitting (no Join rebuild), non-comma stripping, comma stripping
// without a number parse, comma-rejecting validators (no string rebuild),
// and the strings.NewReplacer strip form (documented gap).
func TestRuleParseComma_Negative(t *testing.T) {
	t.Parallel()

	assertFindings(
		t,
		humanizelint.RuleParseComma(),
		"h010_negative",
		0,
		"on CSV split, space strip, display cleanup, NewReplacer, and validator fixtures",
	)
}

func TestRuleParseComma_AliasedImport(t *testing.T) {
	t.Parallel()

	findings := assertFindings(t, humanizelint.RuleParseComma(), "h010_aliased_import", 1, "")

	if findings[0].Confidence != finding.ConfidenceHigh {
		t.Errorf("expected high confidence for aliased strip + parse, got %v", findings[0].Confidence)
	}
}

func TestRuleParseComma_DotImport(t *testing.T) {
	t.Parallel()

	findings := assertFindings(t, humanizelint.RuleParseComma(), "h010_dot_import", 1, "")

	if findings[0].Confidence != finding.ConfidenceHigh {
		t.Errorf("expected high confidence for dot-imported strip + parse, got %v", findings[0].Confidence)
	}
}

func TestRuleParseComma_ScopedSuppression(t *testing.T) {
	t.Parallel()

	assertFindings(
		t,
		humanizelint.RuleParseComma(),
		"h010_scoped_h010",
		0,
		"when scoped //nolint:gohumanize:H010 present",
	)
}

func TestRuleParseComma_RuneFilterLoop(t *testing.T) {
	t.Parallel()

	findings := assertFindings(t, humanizelint.RuleParseComma(), "h010_rune_loop", 1, "")

	if findings[0].Confidence != finding.ConfidenceMedium {
		t.Errorf("expected medium confidence for rune-filter loop, got %v", findings[0].Confidence)
	}
}

// ---------------------------------------------------------------------------
// H012 — manual-word-series
// ---------------------------------------------------------------------------

func TestRuleWordSeries_FullClone(t *testing.T) {
	t.Parallel()

	findings := assertFindings(t, humanizelint.RuleWordSeries(), "h012_word_series", 1, "")

	if findings[0].Rule != "H012" {
		t.Errorf("expected rule H012, got %s", findings[0].Rule)
	}

	if findings[0].Confidence != finding.ConfidenceFull {
		t.Errorf(
			"expected full confidence for prefix join + conjunction + last element, got %v",
			findings[0].Confidence,
		)
	}
}

// TestRuleWordSeries_Negative guards the H012 false-positive filters: a
// plain comma join without conjunction handling is a simple list, not a
// word series; prose "and" without a Join; non-comma separators. It also
// regression-guards the conjunction-position filter: "and" in prose (a
// Sprintf format string or a bare literal) next to a comma join must stay
// clean, as must the prefix-join shape without any conjunction.
func TestRuleWordSeries_Negative(t *testing.T) {
	t.Parallel()

	assertFindings(
		t,
		humanizelint.RuleWordSeries(),
		"h012_negative",
		0,
		"on plain join, prose and, slash join, prose-position, and prefix-join fixtures",
	)
}

// TestRuleComma_StringsJoinSpace_NoFalsePositive is a regression test for the
// issue where H002/H009 fired on functions that joined CLI args with a single
// space (" "). A space is not a thousands separator, so this pattern must
// stay clean even when paired with a for-loop and strconv.Itoa (the fallback
// heuristic's other triggers). See pattern_comma.go and the feedback doc at
// docs/feedback/new/2026-08-05_h002-h009-strings-join-space-false-positive.md.
func TestRuleComma_StringsJoinSpace_NoFalsePositive(t *testing.T) {
	t.Parallel()

	assertFindings(t, humanizelint.RuleComma(), "h002_strings_join_space", 0, `on strings.Join(args, " ") fixture`)
}

func TestRuleCommaf_StringsJoinSpace_NoFalsePositive(t *testing.T) {
	t.Parallel()

	assertFindings(
		t,
		humanizelint.RuleCommaf(),
		"h002_strings_join_space",
		0,
		`on strings.Join(args, " ") fixture for H009`,
	)
}

// ---------------------------------------------------------------------------
// H008 — manual-ordinal
// ---------------------------------------------------------------------------

func TestRuleOrdinal_Positive(t *testing.T) {
	t.Parallel()

	findings := assertFindings(t, humanizelint.RuleOrdinal(), "h008_ordinal", 1, "")
	if findings[0].Rule != "H008" {
		t.Errorf("expected rule H008, got %s", findings[0].Rule)
	}
}

func TestRuleOrdinal_Negative(t *testing.T) {
	t.Parallel()

	assertFindings(t, humanizelint.RuleOrdinal(), "h008_negative", 0, "on H008 negative fixture")
}

// ---------------------------------------------------------------------------
// H007 — manual-parse-bytes
// ---------------------------------------------------------------------------

func TestRuleParseBytes_SuffixChecks(t *testing.T) {
	t.Parallel()

	assertFindings(t, humanizelint.RuleParseBytes(), "h007_parsebytes_suffix", 1, "")
}

func TestRuleParseBytes_MultiplierMap(t *testing.T) {
	t.Parallel()

	assertFindings(t, humanizelint.RuleParseBytes(), "h007_parsebytes_map", 1, "")
}

func TestRuleParseBytes_PackageVarMultiplierMap(t *testing.T) {
	t.Parallel()

	findings := runRule(t, humanizelint.RuleParseBytes(), testdataDir(t, "h007_package_var"))

	found := false

	for _, f := range findings {
		if string(f.Rule) == humanizelint.RuleIDH007 && strings.Contains(f.Message, "package-level") {
			found = true
		}
	}

	if !found {
		t.Fatalf("expected package-level multiplier map finding, got %d: %+v", len(findings), findings)
	}
}

func TestRuleParseBytes_AliasedImport(t *testing.T) {
	t.Parallel()

	// Verifies that H007 detects byte-unit suffix checks through an aliased
	// import (e.g. `import str "strings"` → str.HasSuffix).
	findings := runRule(t, humanizelint.RuleParseBytes(), testdataDir(t, "h007_aliased_import"))
	if len(findings) == 0 {
		t.Fatal("expected H007 finding for aliased import, got 0")
	}
}

func TestRuleParseBytes_DotImport(t *testing.T) {
	t.Parallel()

	// Verifies that H007 detects byte-unit suffix checks through a dot
	// import (e.g. `import . "strings"` → bare HasSuffix calls).
	findings := runRule(t, humanizelint.RuleParseBytes(), testdataDir(t, "h007_dot_import"))
	if len(findings) == 0 {
		t.Fatal("expected H007 finding for dot import, got 0")
	}
}

func TestH009H002_NoOverlap(t *testing.T) {
	t.Parallel()

	dir := testdataDir(t, "h009_h002_overlap")
	r := humanizelint.DefaultRegistry()

	report, err := r.Run(context.Background(), dir)
	if err != nil {
		t.Fatalf("registry.Run failed: %v", err)
	}

	var ids []string

	for f := range report.All() {
		ids = append(ids, string(f.Rule))
	}

	hasH009 := slices.Contains(ids, "H009")
	hasH002 := slices.Contains(ids, "H002")

	if !hasH009 {
		t.Errorf("expected H009 finding (float+comma function), got rules: %v", ids)
	}

	if !hasH002 {
		t.Errorf("expected H002 finding (integer-comma function), got rules: %v", ids)
	}

	// Verify H009 and H002 don't fire on the SAME function. The overlap
	// fixture has two functions: one float+comma (should fire H009 only)
	// and one integer+comma (should fire H002 only). Each should fire exactly once.
	countRule := func(ruleID string) int {
		matches := 0

		for _, id := range ids {
			if id == ruleID {
				matches++
			}
		}

		return matches
	}

	h009Count := countRule("H009")
	h002Count := countRule("H002")

	if h009Count != 1 {
		t.Errorf("expected exactly 1 H009 finding, got %d (rules: %v)", h009Count, ids)
	}

	if h002Count != 1 {
		t.Errorf("expected exactly 1 H002 finding, got %d (rules: %v)", h002Count, ids)
	}
}

// ---------------------------------------------------------------------------
// Cross-rule: clean code produces no findings from any rule
// ---------------------------------------------------------------------------

func TestAllRules_CleanCode(t *testing.T) {
	t.Parallel()
	dir := testdataDir(t, "clean")

	for _, rule := range humanizelint.AllRules() {
		findings := runRule(t, rule, dir)
		if len(findings) != 0 {
			t.Errorf("rule %s produced %d findings on clean code: %+v",
				rule.Meta.ID, len(findings), findings)
		}
	}
}

// ---------------------------------------------------------------------------
// Registry integration
// ---------------------------------------------------------------------------

func TestDefaultRegistry_AllRules(t *testing.T) {
	t.Parallel()

	r := humanizelint.DefaultRegistry()
	if len(r.All()) != 11 {
		t.Fatalf("expected 11 rules, got %d", len(r.All()))
	}
}

// TestDefaultRegistry_CoverageEvidence pins the TODO #29 fleet adoption: the
// registry's rules must carry real filesScanned evidence (via
// linter.CoverageReporter), not a meaningless zero — a fleet dashboard cannot
// tell "clean tree" from "scanned nothing" otherwise. Per-rule Coverage is
// the honest walked count; the report summary ACCUMULATES per-rule counts
// (go-finding's AddDetectResult contract: N rules × F files = N·F).
func TestDefaultRegistry_CoverageEvidence(t *testing.T) {
	t.Parallel()

	dir := testdataDir(t, "clean")

	walked := 0

	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() && filepath.Ext(path) == ".go" && !strings.HasSuffix(path, "_test.go") {
			walked++
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	if walked == 0 {
		t.Fatalf("fixture %s has no walkable Go files — test is vacuous", dir)
	}

	registry := humanizelint.DefaultRegistry()

	report, err := registry.Run(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}

	if report.Summary.FilesScanned == 0 {
		t.Fatal("expected non-zero filesScanned — the coverage wrapper is not reporting evidence")
	}

	for _, rule := range registry.All() {
		cov, ok := rule.(linter.CoverageReporter)
		if !ok {
			t.Errorf("rule %s does not implement CoverageReporter", rule.ID())

			continue
		}

		scanned, skipped := cov.Coverage(context.Background(), ".")
		if skipped != nil {
			t.Errorf("rule %s reported skipped modules %v; the walker descends everywhere", rule.ID(), skipped)
		}

		if scanned != walked {
			t.Errorf("rule %s Coverage()=%d, want %d (the honest walk count)", rule.ID(), scanned, walked)
		}
	}

	if want := len(registry.All()) * walked; report.Summary.FilesScanned != want {
		t.Errorf("summary filesScanned=%d, want %d (N rules × F files accumulation)", report.Summary.FilesScanned, want)
	}
}

func TestDefaultRegistry_RunOnRelTime(t *testing.T) {
	t.Parallel()

	registry := humanizelint.DefaultRegistry()

	report, err := registry.Run(context.Background(), testdataDir(t, "h003_reltime"))
	if err != nil {
		t.Fatal(err)
	}

	if report.Len() != 1 {
		t.Fatalf("expected 1 finding, got %d", report.Len())
	}
}

func TestDefaultRegistry_RunOnClean(t *testing.T) {
	t.Parallel()

	r := humanizelint.DefaultRegistry()

	report, err := r.Run(context.Background(), testdataDir(t, "clean"))
	if err != nil {
		t.Fatal(err)
	}

	if report.Len() != 0 {
		t.Fatalf("expected 0 findings on clean code, got %d", report.Len())
	}
}

func TestDefaultRegistry_RunOnKMGTPETrick(t *testing.T) {
	t.Parallel()

	r := humanizelint.DefaultRegistry()

	report, err := r.Run(context.Background(), testdataDir(t, "h001_bytes_kmgtptrick"))
	if err != nil {
		t.Fatal(err)
	}

	ids := ruleIDs(report.FindingsSnapshot())
	if len(ids) != 1 || ids[0] != "H001" {
		t.Fatalf("expected exactly H001, got %v", ids)
	}
}

// ---------------------------------------------------------------------------
// Exit code
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// Self-scan: the linter must produce zero findings on its own source
// ---------------------------------------------------------------------------

func TestLintsItself_Clean(t *testing.T) {
	t.Parallel()

	r := humanizelint.DefaultRegistry()

	report, err := r.Run(context.Background(), ".")
	if err != nil {
		t.Fatalf("self-scan failed: %v", err)
	}

	if report.Len() != 0 {
		t.Fatalf("expected 0 findings on own source, got %d: %+v",
			report.Len(), report.FindingsSnapshot())
	}
}

func TestExitCode_CleanIsZero(t *testing.T) {
	t.Parallel()

	r := humanizelint.DefaultRegistry()

	report, err := r.Run(context.Background(), testdataDir(t, "clean"))
	if err != nil {
		t.Fatal(err)
	}

	if code := linter.ExitCodeFromReport(report); code != 0 {
		t.Errorf("expected exit 0, got %d", code)
	}
}

func TestExitCode_FindingsIsOne(t *testing.T) {
	t.Parallel()

	r := humanizelint.DefaultRegistry()

	report, err := r.Run(context.Background(), testdataDir(t, "h002_comma_mod3"))
	if err != nil {
		t.Fatal(err)
	}

	if code := linter.ExitCodeFromReport(report); code != 1 {
		t.Errorf("expected exit 1, got %d", code)
	}
}
