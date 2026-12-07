package camelcase

import (
	"testing"

	spec "github.com/gav4you/npmgo/internal/smallutils2spec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	want := []any{[]any{"(module)", "function", 2.0, "camelCase"}, []any{"default", "function", 2.0, "camelCase"}}
	if !spec.Same(want, e.Exports["camelcase"]) {
		t.Errorf("recorded %s", e.Exports["camelcase"])
	}
	if !e.Identities["camelcase.default is itself"] {
		t.Error("recorded: camelcase.default is not camelcase")
	}
}

// TestParity runs the recorded calls.
func TestParity(t *testing.T) {
	if spec.RunCalls(t, map[string]func(args []any) any{
		"camelCase": func(args []any) any { return CamelCase(spec.Arg(args, 0), spec.Arg(args, 1)) },
	}, nil) == 0 {
		t.Fatal("no cases")
	}
}
