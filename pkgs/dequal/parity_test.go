package dequal

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/gav4you/npmgo/internal/devlopspec"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/pkgs/dequal/lite"
)

const (
	casesPath    = "../../parity/devlop/cases.json"
	expectedPath = "../../parity/devlop/expected.json"
)

type recording struct {
	Pool    int      `json:"pool"`
	Dequal  []string `json:"dequal"`
	Lite    []string `json:"lite"`
	Default struct {
		Exports map[string][][2]string `json:"exports"`
	} `json:"default"`
}

func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatal(err)
	}
}

// pool builds the cases' pool once, as the oracle does: an entry compared with itself is the same value.
func pool(t *testing.T) []any {
	t.Helper()
	var cases struct {
		Pool []json.RawMessage `json:"pool"`
	}
	readJSON(t, casesPath, &cases)
	b := devlopspec.New()
	out := make([]any, len(cases.Pool))
	for i, raw := range cases.Pool {
		out[i] = b.Build(raw)
	}
	return out
}

// compare runs f(a, b) and reports t, f, R (V8's RangeError for a stack overflow) or what else it panicked with.
func compare(f func(a, b any) bool, a, b any) (result string) {
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(*jsvalue.RangeError); ok && e.Message == "Maximum call stack size exceeded" {
				result = "R"
				return
			}
			result = fmt.Sprintf("panic(%v)", r)
		}
	}()
	if f(a, b) {
		return "t"
	}
	return "f"
}

func checkMatrix(t *testing.T, name string, f func(a, b any) bool, values []any, want []string) {
	t.Helper()
	if len(want) != len(values) {
		t.Fatalf("%s: recorded %d rows for a pool of %d", name, len(want), len(values))
	}
	mismatches := 0
	for i, a := range values {
		if len(want[i]) != len(values) {
			t.Fatalf("%s: row %d has %d results for a pool of %d", name, i, len(want[i]), len(values))
		}
		for j, b := range values {
			if got := compare(f, a, b); got != want[i][j:j+1] {
				mismatches++
				if mismatches <= 20 {
					t.Errorf("%s(pool[%d], pool[%d]) = %s, want %s", name, i, j, got, want[i][j:j+1])
				}
			}
		}
	}
	t.Logf("%s: %d pairs checked, %d mismatches", name, len(values)*len(values), mismatches)
}

// TestParityExports checks the exports of the two entry points: one function, dequal, in each.
func TestParityExports(t *testing.T) {
	var rec recording
	readJSON(t, expectedPath, &rec)
	for _, entry := range []string{"dequal", "dequal/lite"} {
		got := rec.Default.Exports[entry]
		if len(got) != 1 || got[0] != [2]string{"dequal", "function"} {
			t.Errorf("%s exports %v, want [[dequal function]]", entry, got)
		}
	}
}

// TestParityDequal compares every ordered pair of the pool with Dequal.
func TestParityDequal(t *testing.T) {
	var rec recording
	readJSON(t, expectedPath, &rec)
	values := pool(t)
	if rec.Pool != len(values) {
		t.Fatalf("recorded a pool of %d, the cases have %d", rec.Pool, len(values))
	}
	checkMatrix(t, "Dequal", Dequal, values, rec.Dequal)
}

// TestParityLite compares every ordered pair of the pool with lite.Dequal.
func TestParityLite(t *testing.T) {
	var rec recording
	readJSON(t, expectedPath, &rec)
	values := pool(t)
	checkMatrix(t, "lite.Dequal", lite.Dequal, values, rec.Lite)
}
