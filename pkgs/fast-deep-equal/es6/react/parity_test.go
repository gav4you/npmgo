package react

import (
	"testing"

	"github.com/gav4you/npmgo/internal/micromarkspec"
	spec "github.com/gav4you/npmgo/internal/smallutils3spec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	if want := []any{[]any{"(module)", "function", 2.0, "equal"}}; !spec.Same(want, e.Exports["fast-deep-equal/es6/react"]) {
		t.Errorf("recorded %s", e.Exports["fast-deep-equal/es6/react"])
	}
}

var fns = map[string]func([]any) any{"fde.es6react": func(a []any) any { return Equal(spec.Arg(a, 0), spec.Arg(a, 1)) }}

// TestParityCalls runs the recorded calls.
func TestParityCalls(t *testing.T) {
	if n := spec.RunCalls(t, fns, nil); n == 0 {
		t.Fatal("no calls")
	}
}

// TestNeverReturns checks that the cases the original never returns from (two distinct DataViews) never return.
func TestNeverReturns(t *testing.T) {
	micromarkspec.NeverReturns(t, spec.HangCalls(t, fns))
}
