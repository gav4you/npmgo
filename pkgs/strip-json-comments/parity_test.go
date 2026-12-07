package stripjsoncomments

import (
	"testing"

	spec "github.com/gav4you/npmgo/internal/smallutils3spec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	if want := []any{[]any{"(module)", "function", 1.0, ""}}; !spec.Same(want, e.Exports["strip-json-comments"]) {
		t.Errorf("recorded %s", e.Exports["strip-json-comments"])
	}
}

// TestParityCalls runs the recorded calls.
func TestParityCalls(t *testing.T) {
	fns := map[string]func([]any) any{
		"stripJsonComments": func(a []any) any {
			if len(a) > 1 {
				return StripJSONComments(spec.Arg(a, 0), a[1])
			}
			return StripJSONComments(spec.Arg(a, 0))
		},
	}
	if n := spec.RunCalls(t, fns, nil); n == 0 {
		t.Fatal("no calls")
	}
}
