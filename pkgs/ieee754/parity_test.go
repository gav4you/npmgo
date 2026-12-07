package ieee754

import (
	"testing"

	spec "github.com/gav4you/npmgo/internal/smallutils2spec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	if want := []any{[]any{"(module)", "object"}, []any{"read", "function", 5.0, ""}, []any{"write", "function", 6.0, ""}}; !spec.Same(want, e.Exports["ieee754"]) {
		t.Errorf("%s: recorded %s", "ieee754", e.Exports["ieee754"])
	}
}

// TestParity runs the recorded calls.
func TestParity(t *testing.T) {
	if spec.RunCalls(t, map[string]func(args []any) any{
		"ieee754.read": func(args []any) any {
			return Read(spec.Arg(args, 0), spec.Arg(args, 1), spec.Arg(args, 2), spec.Arg(args, 3), spec.Arg(args, 4))
		},
		"ieee754.write": func(args []any) any {
			Write(spec.Arg(args, 0), spec.Arg(args, 1), spec.Arg(args, 2), spec.Arg(args, 3), spec.Arg(args, 4), spec.Arg(args, 5))
			return spec.Arg(args, 0)
		},
	}, nil) == 0 {
		t.Fatal("no cases")
	}
}
