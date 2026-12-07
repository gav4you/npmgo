package rangeparser

import (
	"testing"

	spec "github.com/gav4you/npmgo/internal/smallutils2spec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	if want := []any{[]any{"(module)", "function", 3.0, "rangeParser"}}; !spec.Same(want, e.Exports["range-parser"]) {
		t.Errorf("%s: recorded %s", "range-parser", e.Exports["range-parser"])
	}
}

func init() {
	spec.AddDescriber(func(st *spec.State, v any, inside map[any]bool, top bool) (any, bool) {
		if r, ok := v.(*Ranges); ok {
			items := []any{}
			for _, x := range r.Ranges {
				items = append(items, map[string]any{"$": "obj", "props": []any{
					[]any{"start", spec.Number(x.Start)}, []any{"end", spec.Number(x.End)}}})
			}
			return map[string]any{"$": "arr", "items": items, "props": []any{[]any{"type", r.Type}}}, true
		}
		return nil, false
	})
}

// TestParity runs the recorded calls.
func TestParity(t *testing.T) {
	if spec.RunCalls(t, map[string]func(args []any) any{
		"rangeParser": func(args []any) any { return RangeParser(spec.Arg(args, 0), spec.Arg(args, 1), spec.Arg(args, 2)) },
	}, nil) == 0 {
		t.Fatal("no cases")
	}
}
