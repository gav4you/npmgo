package slash

import (
	"testing"

	"github.com/gav4you/npmgo/internal/smallutilsspec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := smallutilsspec.Load(t)
	want := []any{[]any{"(module)", "function", 1.0, ""}}
	if !smallutilsspec.Same(want, e.Exports["slash"]) {
		t.Errorf("recorded %s", e.Exports["slash"])
	}
}

// TestParity runs the recorded calls.
func TestParity(t *testing.T) {
	n := smallutilsspec.RunCalls(t, map[string]func(args []any) any{
		"slash": func(args []any) any { return Slash(smallutilsspec.Arg(args, 0)) },
	}, nil)
	if n == 0 {
		t.Fatal("no cases")
	}
}
