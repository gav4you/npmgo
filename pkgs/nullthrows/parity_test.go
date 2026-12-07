package nullthrows

import (
	"testing"

	"github.com/gav4you/npmgo/internal/smallutilsspec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := smallutilsspec.Load(t)
	want := []any{[]any{"(module)", "function", 2.0, "nullthrows"}, []any{"default", "function", 2.0, "nullthrows"}, []any{"__esModule", true}}
	if !smallutilsspec.Same(want, e.Exports["nullthrows"]) {
		t.Errorf("recorded %s", e.Exports["nullthrows"])
	}
}

// TestParity runs the recorded calls.
func TestParity(t *testing.T) {
	n := smallutilsspec.RunCalls(t, map[string]func(args []any) any{
		"nullthrows": func(args []any) any {
			if len(args) == 0 {
				return Nullthrows(Undefined{})
			}
			return Nullthrows(args[0], args[1:]...)
		},
	}, func(r any) []any {
		if e, ok := r.(*Error); ok {
			return []any{"Error", e.Message, e.FramesToPop}
		}
		return nil
	})
	if n == 0 {
		t.Fatal("no cases")
	}
}
