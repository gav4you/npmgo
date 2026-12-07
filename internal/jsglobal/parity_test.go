package jsglobal_test

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsglobal"
	spec "github.com/gav4you/npmgo/internal/smallutils3spec"
)

// TestParityCalls runs the recorded calls of Object.prototype.toString (Tag) and of a value's constructor
// (ConstructorOf, by the name of the global it is, or the value itself).
func TestParityCalls(t *testing.T) {
	fns := map[string]func([]any) any{
		"jsglobal.tag": func(a []any) any { return jsglobal.Tag(spec.Arg(a, 0)) },
		"jsglobal.constructor": func(a []any) any {
			c := jsglobal.ConstructorOf(spec.Arg(a, 0))
			if n := jsglobal.NameOf(c); n != "" {
				return n
			}
			return c
		},
	}
	if n := spec.RunCalls(t, fns, nil); n == 0 {
		t.Fatal("no calls")
	}
}
