package dedupe

import (
	"testing"

	spec "github.com/gav4you/npmgo/internal/smallutils2spec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	if want := []any{[]any{"(module)", "function", 0.0, "_classNames"}, []any{"default", "function", 0.0, "_classNames"}}; !spec.Same(want, e.Exports["classnames/dedupe"]) {
		t.Errorf("%s: recorded %s", "classnames/dedupe", e.Exports["classnames/dedupe"])
	}
}

// TestParity runs the recorded calls.
func TestParity(t *testing.T) {
	if spec.RunCalls(t, map[string]func(args []any) any{
		"classNamesDedupe": func(args []any) any { return ClassNames(args...) },
	}, nil) == 0 {
		t.Fatal("no cases")
	}
}
