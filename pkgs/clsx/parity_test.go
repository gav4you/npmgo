package clsx

import (
	"testing"

	"github.com/gav4you/npmgo/internal/smallutilsspec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := smallutilsspec.Load(t)
	want := []any{[]any{"(module)", "function", 0.0, "e"}, []any{"clsx", "function", 0.0, "e"}}
	if !smallutilsspec.Same(want, e.Exports["clsx"]) {
		t.Errorf("recorded %s", e.Exports["clsx"])
	}
}

// TestParityExportsImport checks the recording of the "import" build's exports (the cases' calls run through both
// builds, and the oracle fails unless they agree).
func TestParityExportsImport(t *testing.T) {
	_, e := smallutilsspec.Load(t)
	want := []any{[]any{"(module)", "object"}, []any{"clsx", "function", 0.0, "clsx"}, []any{"default", "function", 0.0, "clsx"}}
	if !smallutilsspec.Same(want, e.Exports["clsx (import)"]) {
		t.Errorf("recorded %s", e.Exports["clsx (import)"])
	}
}

// TestParity runs the recorded calls.
func TestParity(t *testing.T) {
	n := smallutilsspec.RunCalls(t, map[string]func(args []any) any{
		"clsx": func(args []any) any { return Clsx(args...) },
	}, nil)
	if n == 0 {
		t.Fatal("no cases")
	}
}
