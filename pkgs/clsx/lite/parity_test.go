package lite

import (
	"testing"

	"github.com/gav4you/npmgo/internal/smallutilsspec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := smallutilsspec.Load(t)
	want := []any{[]any{"(module)", "function", 0.0, "e"}, []any{"clsx", "function", 0.0, "e"}}
	if !smallutilsspec.Same(want, e.Exports["clsx/lite"]) {
		t.Errorf("recorded %s", e.Exports["clsx/lite"])
	}
}

// TestParityExportsImport checks the recording of the "import" build's exports.
func TestParityExportsImport(t *testing.T) {
	_, e := smallutilsspec.Load(t)
	want := []any{[]any{"(module)", "object"}, []any{"clsx", "function", 0.0, "clsx"}, []any{"default", "function", 0.0, "clsx"}}
	if !smallutilsspec.Same(want, e.Exports["clsx/lite (import)"]) {
		t.Errorf("recorded %s", e.Exports["clsx/lite (import)"])
	}
}

// TestParity runs the recorded calls.
func TestParity(t *testing.T) {
	n := smallutilsspec.RunCalls(t, map[string]func(args []any) any{
		"clsxLite": func(args []any) any { return Clsx(args...) },
	}, nil)
	if n == 0 {
		t.Fatal("no cases")
	}
}
