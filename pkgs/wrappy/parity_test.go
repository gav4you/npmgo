package wrappy

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsop"
	spec "github.com/gav4you/npmgo/internal/smallutils2spec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	if want := []any{[]any{"(module)", "function", 2.0, "wrappy"}}; !spec.Same(want, e.Exports["wrappy"]) {
		t.Errorf("%s: recorded %s", "wrappy", e.Exports["wrappy"])
	}
}

// TestParityPrograms runs the recorded programs.
func TestParityPrograms(t *testing.T) {
	m := spec.Module{
		Call: func(fn string, args []any) (any, bool) {
			if fn == "wrappy" {
				return Wrappy(spec.Arg(args, 0), args[min(1, len(args)):]...), true
			}
			return nil, false
		},
		Apply: func(f any, this any, args []any) any { return jsop.Call(f, this, "f", args...) },
		Get:   func(v any, key string) any { return jsop.Get(v, key) },
		Keys:  ObjectKeys,
	}
	if spec.RunPrograms(t, "wrappy", m, nil) == 0 {
		t.Fatal("no programs")
	}
}
