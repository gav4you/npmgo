package isarray

import (
	"testing"

	spec "github.com/gav4you/npmgo/internal/smallutils2spec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	if want := []any{[]any{"(module)", "function", 1.0, "isArray"}}; !spec.Same(want, e.Exports["isarray"]) {
		t.Errorf("%s: recorded %s", "isarray", e.Exports["isarray"])
	}
}

// TestParityIdentity checks that the module is Array.isArray.
func TestParityIdentity(t *testing.T) {
	_, e := spec.Load(t)
	if !e.Identities["isarray is Array.isArray"] {
		t.Error("recorded: isarray is not Array.isArray")
	}
}

// TestParity runs the recorded calls.
func TestParity(t *testing.T) {
	if spec.RunCalls(t, map[string]func(args []any) any{
		"isArray": func(args []any) any { return IsArray(spec.Arg(args, 0)) },
	}, nil) == 0 {
		t.Fatal("no cases")
	}
}
