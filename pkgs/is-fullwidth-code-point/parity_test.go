package isfullwidthcodepoint

import (
	"testing"

	"github.com/gav4you/npmgo/internal/smallutilsspec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := smallutilsspec.Load(t)
	want := []any{[]any{"(module)", "function", 1.0, "isFullwidthCodePoint"}, []any{"default", "function", 1.0, "isFullwidthCodePoint"}}
	if !smallutilsspec.Same(want, e.Exports["is-fullwidth-code-point"]) {
		t.Errorf("recorded %s", e.Exports["is-fullwidth-code-point"])
	}
}

// TestParity runs the recorded calls.
func TestParity(t *testing.T) {
	n := smallutilsspec.RunCalls(t, map[string]func(args []any) any{
		"isFullwidthCodePoint": func(args []any) any { return IsFullwidthCodePoint(smallutilsspec.Arg(args, 0)) },
	}, nil)
	if n == 0 {
		t.Fatal("no cases")
	}
}
