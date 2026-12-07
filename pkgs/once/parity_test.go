package once

import (
	"testing"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
	spec "github.com/gav4you/npmgo/internal/smallutils2spec"
	"github.com/gav4you/npmgo/pkgs/wrappy"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	if want := []any{[]any{"(module)", "function", 0.0, "wrapper"}, []any{"strict", "function", 0.0, "wrapper"}}; !spec.Same(want, e.Exports["once"]) {
		t.Errorf("%s: recorded %s", "once", e.Exports["once"])
	}
	if want := []any{[]any{"(module)", "function", 0.0, "wrapper"}}; !spec.Same(want, e.Exports["once.strict"]) {
		t.Errorf("%s: recorded %s", "once.strict", e.Exports["once.strict"])
	}
}

// TestParityIdentity checks that the module has no proto property.
func TestParityIdentity(t *testing.T) {
	_, e := spec.Load(t)
	if !e.Identities["once has no proto"] || !jsvalue.IsUndefined(Module.Get("proto")) {
		t.Error("once has a proto")
	}
}

// TestParityPrograms runs the recorded programs.
func TestParityPrograms(t *testing.T) {
	m := spec.Module{
		Call: func(fn string, args []any) (any, bool) {
			switch fn {
			case "once":
				return Once(args...), true
			case "strict":
				return Strict(args...), true
			}
			return nil, false
		},
		Apply: func(f any, this any, args []any) any { return jsop.Call(f, this, "f", args...) },
		Get:   func(v any, key string) any { return jsop.Get(v, key) },
		Set:   func(v any, key string, value any) { js.Set(v, key, value) },
		Keys:  wrappy.ObjectKeys,
	}
	if spec.RunPrograms(t, "once", m, nil) == 0 {
		t.Fatal("no programs")
	}
}
