package humanizelint_test

import (
	"context"
	"testing"

	humanizelint "github.com/larsartmann/go-humanize-linter"
)

// BenchmarkFullRegistry measures the wall-clock time to scan the testdata
// directory with all 11 rules. This establishes a performance baseline for the
// walker + pattern detection pipeline.
func BenchmarkFullRegistry(b *testing.B) {
	r := humanizelint.DefaultRegistry()

	for b.Loop() {
		_, err := r.Run(context.Background(), "testdata")
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkWalkGoDir measures just the file-walking + parsing overhead without
// rule execution.
func BenchmarkWalkGoDir(b *testing.B) {
	for b.Loop() {
		_, err := humanizelint.WalkGoDir("testdata")
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkH010Detector measures the per-function cost of the H010
// comma-parse detector on the positive fixture directory.
func BenchmarkH010Detector(b *testing.B) {
	for b.Loop() {
		_, err := humanizelint.RuleParseComma().Run(context.Background(), "testdata/h010_comma_parse_var")
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkH012Detector measures the per-function cost of the H012
// word-series detector on the positive fixture directory.
func BenchmarkH012Detector(b *testing.B) {
	for b.Loop() {
		_, err := humanizelint.RuleWordSeries().Run(context.Background(), "testdata/h012_word_series")
		if err != nil {
			b.Fatal(err)
		}
	}
}
