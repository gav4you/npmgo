package jsjson

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
	spec "github.com/gav4you/npmgo/internal/smallutils3spec"
)

// TestParityCalls runs the recorded calls of JSON.stringify.
func TestParityCalls(t *testing.T) {
	fns := map[string]func([]any) any{
		"JSON.stringify": func(a []any) any {
			s, ok := Stringify(spec.Arg(a, 0), spec.Arg(a, 1), spec.Arg(a, 2))
			if !ok {
				return jsvalue.Undefined{}
			}
			return s
		},
	}
	if n := spec.RunCalls(t, fns, nil); n == 0 {
		t.Fatal("no calls")
	}
}
