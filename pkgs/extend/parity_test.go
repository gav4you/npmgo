package extend

import (
	"testing"

	"github.com/gav4you/npmgo/internal/smallutilsspec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := smallutilsspec.Load(t)
	want := []any{[]any{"(module)", "function", 0.0, "extend"}}
	if !smallutilsspec.Same(want, e.Exports["extend"]) {
		t.Errorf("recorded %s", e.Exports["extend"])
	}
}

// TestParity runs the recorded calls.
func TestParity(t *testing.T) {
	n := smallutilsspec.RunCalls(t, map[string]func(args []any) any{
		"extend": func(args []any) any { return Extend(args...) },
	}, nil)
	if n == 0 {
		t.Fatal("no cases")
	}
}
