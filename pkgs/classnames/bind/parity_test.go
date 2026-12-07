package bind

import (
	"testing"

	spec "github.com/gav4you/npmgo/internal/smallutils2spec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	if want := []any{[]any{"(module)", "function", 0.0, "classNames"}, []any{"default", "function", 0.0, "classNames"}}; !spec.Same(want, e.Exports["classnames/bind"]) {
		t.Errorf("%s: recorded %s", "classnames/bind", e.Exports["classnames/bind"])
	}
}

// TestParity runs the recorded calls.
func TestParity(t *testing.T) {
	if spec.RunCalls(t, map[string]func(args []any) any{
		"classNamesBind": func(args []any) any { return Call(spec.Arg(args, 0), args[1:]...) },
	}, nil) == 0 {
		t.Fatal("no cases")
	}
}
