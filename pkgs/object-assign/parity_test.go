package objectassign

import (
	"testing"

	spec "github.com/gav4you/npmgo/internal/smallutils2spec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	if want := []any{[]any{"(module)", "function", 2.0, "assign"}}; !spec.Same(want, e.Exports["object-assign"]) {
		t.Errorf("%s: recorded %s", "object-assign", e.Exports["object-assign"])
	}
	if want := []any{[]any{"(module)", "function", 2.0, ""}}; !spec.Same(want, e.Exports["object-assign (ponyfill)"]) {
		t.Errorf("%s: recorded %s", "object-assign (ponyfill)", e.Exports["object-assign (ponyfill)"])
	}
}

// TestParityIdentity checks that the module is Object.assign.
func TestParityIdentity(t *testing.T) {
	_, e := spec.Load(t)
	if !e.Identities["object-assign is Object.assign"] {
		t.Error("recorded: object-assign is not Object.assign")
	}
}

// TestParity runs the recorded calls.
func TestParity(t *testing.T) {
	if spec.RunCalls(t, map[string]func(args []any) any{
		"objectAssign":         func(args []any) any { return ObjectAssign(spec.Arg(args, 0), rest(args)...) },
		"objectAssignPonyfill": func(args []any) any { return Ponyfill(spec.Arg(args, 0), rest(args)...) },
	}, nil) == 0 {
		t.Fatal("no cases")
	}
}

func rest(args []any) []any {
	if len(args) < 2 {
		return nil
	}
	return args[1:]
}
