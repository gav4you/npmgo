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

// TestGoValues compares Go values: slices are arrays, Go maps and structs objects with no properties.
func TestGoValues(t *testing.T) {
	if !Equal([]any{1, "a"}, []any{1.0, "a"}) || Equal([]any{1}, []any{2}) {
		t.Error("slices")
	}
	if !Equal(map[string]int{"a": 1}, map[string]int{"b": 2}) {
		t.Error("two Go maps are two objects with no own keys and Object as their constructor")
	}
}
