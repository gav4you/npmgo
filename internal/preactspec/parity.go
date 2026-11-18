package preactspec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Check runs the cases of configuration cfg.Name and compares their traces with the recording; root is the path
// of the repository's root from the test's directory. It reports the first lines that differ (of at most
// PREACT_PARITY_REPORT cases, default 10) and the number of mismatching cases, and returns the cases and
// checks (trace lines) it compared.
func Check(t testing.TB, root string, cfg *Config) (cases, checks int) {
	t.Helper()
	dir := filepath.Join(root, "parity", "preact")
	schema, err := LoadSchema(filepath.Join(dir, "dom.json"))
	if err != nil {
		t.Fatal(err)
	}
	f, exp, err := Load(filepath.Join(dir, "cases.json"), filepath.Join(dir, "expected.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(exp.Results) != len(f.Cases) {
		t.Fatalf("%d cases, %d recorded results: re-record parity/preact/expected.json", len(f.Cases), len(exp.Results))
	}
	only := os.Getenv("PREACT_CASE")
	report := 10
	mismatches := 0
	for i, c := range f.Cases {
		if c.ConfigName() != cfg.Name || (only != "" && !strings.Contains(c.Name, only)) {
			continue
		}
		want := exp.Results[i]
		if want.Name != c.Name {
			t.Fatalf("case %d is %q, recorded %q: re-record", i, c.Name, want.Name)
		}
		got := Run(schema, c, cfg)
		cases++
		checks += len(want.Trace)
		if at, msg := Diff(got, want.Trace); at >= 0 {
			mismatches++
			if mismatches <= report {
				t.Errorf("%s: %s", c.Name, msg)
				if os.Getenv("PREACT_TRACE") != "" {
					t.Logf("got:\n  %s", strings.Join(got, "\n  "))
					t.Logf("want:\n  %s", strings.Join(want.Trace, "\n  "))
				}
			}
		}
	}
	if mismatches > 0 {
		t.Errorf("%d of %d %s cases mismatch", mismatches, cases, cfg.Name)
	}
	if cases == 0 {
		t.Errorf("no %s cases", cfg.Name)
	}
	return cases, checks
}
