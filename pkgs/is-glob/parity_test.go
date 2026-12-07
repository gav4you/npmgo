package isglob

import (
	"testing"

	"github.com/gav4you/npmgo/internal/smallutilsspec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := smallutilsspec.Load(t)
	want := []any{[]any{"(module)", "function", 2.0, "isGlob"}}
	if !smallutilsspec.Same(want, e.Exports["is-glob"]) {
		t.Errorf("recorded %s", e.Exports["is-glob"])
	}
}

// TestParity runs the recorded calls.
func TestParity(t *testing.T) {
	n := smallutilsspec.RunCalls(t, map[string]func(args []any) any{
		"isGlob": func(args []any) any {
			if len(args) == 0 {
				return IsGlob(Undefined{})
			}
			return IsGlob(args[0], args[1:]...)
		},
	}, nil)
	if n == 0 {
		t.Fatal("no cases")
	}
}
