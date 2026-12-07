package jsonschema

import (
	"testing"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
	spec "github.com/gav4you/npmgo/internal/smallutils3spec"
)

// own describes the RegExp constructor's SyntaxError.
func own(r any) []any {
	if e, ok := r.(*SyntaxError); ok {
		return []any{"SyntaxError", e.Message}
	}
	return nil
}

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	want := []any{[]any{"(module)", "function", 2.0, "validate"}, []any{"Integer", "object"},
		[]any{"validate", "function", 2.0, "validate"}, []any{"checkPropertyChange", "function", 3.0, ""},
		[]any{"_validate", "function", 3.0, ""}, []any{"mustBeValid", "function", 1.0, ""}}
	if !spec.Same(want, e.Exports["json-schema"]) {
		t.Errorf("recorded %s", e.Exports["json-schema"])
	}
}

// TestParityCalls runs the recorded calls.
func TestParityCalls(t *testing.T) {
	a := spec.Arg
	fns := map[string]func([]any) any{
		"jsonSchema":                     func(x []any) any { return Validate(a(x, 0), a(x, 1)) },
		"jsonSchema.checkPropertyChange": func(x []any) any { return CheckPropertyChange(a(x, 0), a(x, 1), a(x, 2)) },
		"jsonSchema._validate":           func(x []any) any { return ValidateOptions(a(x, 0), a(x, 1), a(x, 2)) },
		"jsonSchema.mustBeValid":         func(x []any) any { MustBeValid(a(x, 0)); return jsvalue.Undefined{} },
		"jsonSchema.mustBeValidOf": func(x []any) any {
			MustBeValid(Validate(a(x, 0), a(x, 1)))
			return jsvalue.Undefined{}
		},
	}
	if n := spec.RunCalls(t, fns, own); n == 0 {
		t.Fatal("no calls")
	}
}

// TestParityPrograms runs the program that changes Integer and restores it.
func TestParityPrograms(t *testing.T) {
	m := spec.Module{
		Call: func(fn string, args []any) (any, bool) {
			switch fn {
			case "Integer":
				return Integer, true
			case "validate":
				return Validate(spec.Arg(args, 0), spec.Arg(args, 1)), true
			}
			return nil, false
		},
		Get: func(v any, key string) any { return jsop.Get(v, key) },
		Set: func(v any, key string, value any) { js.Set(v, key, value) },
	}
	if spec.RunPrograms(t, "jsonSchema", m, own) == 0 {
		t.Fatal("no programs")
	}
}
