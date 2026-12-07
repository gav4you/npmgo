package jsonstringifysafe

import (
	"testing"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	spec "github.com/gav4you/npmgo/internal/smallutils3spec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	want := []any{[]any{"(module)", "function", 4.0, "stringify"}, []any{"getSerialize", "function", 2.0, "serializer"}}
	if !spec.Same(want, e.Exports["json-stringify-safe"]) {
		t.Errorf("recorded %s", e.Exports["json-stringify-safe"])
	}
}

// TestParityCalls runs the recorded calls.
func TestParityCalls(t *testing.T) {
	fns := map[string]func([]any) any{
		"jsonStringifySafe": func(a []any) any { return Stringify(spec.Arg(a, 0), spec.Arg(a, 1), spec.Arg(a, 2), spec.Arg(a, 3)) },
	}
	if n := spec.RunCalls(t, fns, nil); n == 0 {
		t.Fatal("no calls")
	}
}

// TestParityPrograms runs the recorded programs of getSerialize.
func TestParityPrograms(t *testing.T) {
	m := spec.Module{
		Call: func(fn string, args []any) (any, bool) {
			if fn == "getSerialize" {
				return GetSerialize(spec.Arg(args, 0), spec.Arg(args, 1)), true
			}
			return nil, false
		},
		Apply: func(f any, this any, args []any) any { return jsop.Call(f, this, "s", args...) },
		Get:   func(v any, key string) any { return jsop.Get(v, key) },
		Set:   func(v any, key string, value any) { js.Set(v, key, value) },
	}
	if spec.RunPrograms(t, "jsonStringifySafe", m, nil) == 0 {
		t.Fatal("no programs")
	}
}
