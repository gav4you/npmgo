package jestgettype

import (
	"testing"

	"github.com/gav4you/npmgo/internal/smallutilsspec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := smallutilsspec.Load(t)
	want := []any{[]any{"(module)", "object"}, []any{"getType", "function", 1.0, "getType"}, []any{"isPrimitive", "function", 1.0, "isPrimitive"}, []any{"__esModule", true}}
	if !smallutilsspec.Same(want, e.Exports["jest-get-type"]) {
		t.Errorf("recorded %s", e.Exports["jest-get-type"])
	}
}

// TestParity runs the recorded calls.
func TestParity(t *testing.T) {
	n := smallutilsspec.RunCalls(t, map[string]func(args []any) any{
		"getType":     func(args []any) any { return GetType(smallutilsspec.Arg(args, 0)) },
		"isPrimitive": func(args []any) any { return IsPrimitive(smallutilsspec.Arg(args, 0)) },
	}, nil)
	if n == 0 {
		t.Fatal("no cases")
	}
}
