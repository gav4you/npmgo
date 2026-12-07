package jsre

import (
	"testing"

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

// TestParityCalls runs the recorded RegExp programs: new RegExp(source, flags), then test from lastIndex 0 of each
// string of a list.
func TestParityCalls(t *testing.T) {
	fns := map[string]func([]any) any{
		"jsre.test": func(a []any) any {
			re := Compile(spec.Arg(a, 0).(string), spec.Arg(a, 1).(string))
			out := []any{}
			for _, s := range jsvalue.Items(spec.Arg(a, 2)) {
				out = append(out, re.Test(s.(string)))
			}
			return jsvalue.NewArray(out...)
		},
	}
	if n := spec.RunCalls(t, fns, own); n == 0 {
		t.Fatal("no calls")
	}
}
