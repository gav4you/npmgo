package naturalcompare

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
	spec "github.com/gav4you/npmgo/internal/smallutils3spec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	if want := []any{[]any{"(module)", "function", 2.0, "naturalCompare"}}; !spec.Same(want, e.Exports["natural-compare"]) {
		t.Errorf("recorded %s", e.Exports["natural-compare"])
	}
}

// TestParityCalls runs the recorded calls; naturalCompare.alphabet sets String.alphabet (Alphabet) for its call.
func TestParityCalls(t *testing.T) {
	fns := map[string]func([]any) any{
		"naturalCompare": func(a []any) any { return NaturalCompare(spec.Arg(a, 0), spec.Arg(a, 1)) },
		"naturalCompare.alphabet": func(a []any) any {
			Alphabet = spec.Arg(a, 0)
			defer func() { Alphabet = jsvalue.Undefined{} }()
			return NaturalCompare(spec.Arg(a, 1), spec.Arg(a, 2))
		},
	}
	if n := spec.RunCalls(t, fns, nil); n == 0 {
		t.Fatal("no calls")
	}
}
