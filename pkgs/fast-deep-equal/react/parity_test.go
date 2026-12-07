package react

import (
	"testing"

	spec "github.com/gav4you/npmgo/internal/smallutils3spec"
	fastdeepequal "github.com/gav4you/npmgo/pkgs/fast-deep-equal"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	if want := []any{[]any{"(module)", "function", 2.0, "equal"}}; !spec.Same(want, e.Exports["fast-deep-equal/react"]) {
		t.Errorf("recorded %s", e.Exports["fast-deep-equal/react"])
	}
}

// TestParityCalls runs the recorded calls, and those of the main build (pkgs/fast-deep-equal) on the same values.
func TestParityCalls(t *testing.T) {
	fns := map[string]func([]any) any{
		"fde.react": func(a []any) any { return Equal(spec.Arg(a, 0), spec.Arg(a, 1)) },
		"fde.main":  func(a []any) any { return fastdeepequal.Equal(spec.Arg(a, 0), spec.Arg(a, 1)) },
	}
	if n := spec.RunCalls(t, fns, nil); n == 0 {
		t.Fatal("no calls")
	}
}
