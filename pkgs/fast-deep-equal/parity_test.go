package fastdeepequal

import (
	"testing"

	spec "github.com/gav4you/npmgo/internal/smallutils2spec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	if want := []any{[]any{"(module)", "function", 2.0, "equal"}}; !spec.Same(want, e.Exports["fast-deep-equal"]) {
		t.Errorf("%s: recorded %s", "fast-deep-equal", e.Exports["fast-deep-equal"])
	}
}

// TestParity runs the recorded calls.
func TestParity(t *testing.T) {
	if spec.RunCalls(t, map[string]func(args []any) any{
		"equal": func(args []any) any { return Equal(spec.Arg(args, 0), spec.Arg(args, 1)) },
	}, nil) == 0 {
		t.Fatal("no cases")
	}
}
