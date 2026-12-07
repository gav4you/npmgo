package escapestringregexp

import (
	"testing"

	spec "github.com/gav4you/npmgo/internal/smallutils2spec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	if want := []any{[]any{"(module)", "function", 1.0, ""}}; !spec.Same(want, e.Exports["escape-string-regexp"]) {
		t.Errorf("%s: recorded %s", "escape-string-regexp", e.Exports["escape-string-regexp"])
	}
}

// TestParity runs the recorded calls.
func TestParity(t *testing.T) {
	if spec.RunCalls(t, map[string]func(args []any) any{
		"escapeStringRegexp": func(args []any) any { return EscapeStringRegexp(spec.Arg(args, 0)) },
	}, nil) == 0 {
		t.Fatal("no cases")
	}
}
