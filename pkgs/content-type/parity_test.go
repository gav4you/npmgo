package contenttype

import (
	"testing"

	spec "github.com/gav4you/npmgo/internal/smallutils2spec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	if want := []any{[]any{"(module)", "object"}, []any{"format", "function", 1.0, "format"}, []any{"parse", "function", 1.0, "parse"}}; !spec.Same(want, e.Exports["content-type"]) {
		t.Errorf("%s: recorded %s", "content-type", e.Exports["content-type"])
	}
}

func init() {
	spec.AddDescriber(func(st *spec.State, v any, inside map[any]bool, top bool) (any, bool) {
		if c, ok := v.(*ContentType); ok {
			return map[string]any{"$": "obj", "props": []any{
				[]any{"parameters", st.DescribeIn(c.Parameters, inside, false)}, []any{"type", c.Type}}}, true
		}
		return nil, false
	})
}

// TestParity runs the recorded calls.
func TestParity(t *testing.T) {
	if spec.RunCalls(t, map[string]func(args []any) any{
		"contentType.parse":  func(args []any) any { return Parse(spec.Arg(args, 0)) },
		"contentType.format": func(args []any) any { return Format(spec.Arg(args, 0)) },
	}, nil) == 0 {
		t.Fatal("no cases")
	}
}
