package deepmerge

import (
	"testing"

	spec "github.com/gav4you/npmgo/internal/smallutils2spec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	want := []any{[]any{"(module)", "function", 3.0, "deepmerge"}, []any{"all", "function", 2.0, "deepmergeAll"}}
	if !spec.Same(want, e.Exports["deepmerge"]) {
		t.Errorf("recorded %s", e.Exports["deepmerge"])
	}
}

// TestParity runs the recorded calls.
func TestParity(t *testing.T) {
	if spec.RunCalls(t, map[string]func(args []any) any{
		"deepmerge":     func(args []any) any { return Deepmerge(spec.Arg(args, 0), spec.Arg(args, 1), spec.Arg(args, 2)) },
		"deepmerge.all": func(args []any) any { return All(spec.Arg(args, 0), spec.Arg(args, 1)) },
	}, nil) == 0 {
		t.Fatal("no cases")
	}
}
