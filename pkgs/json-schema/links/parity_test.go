package links

import (
	"testing"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	spec "github.com/gav4you/npmgo/internal/smallutils3spec"
)

// own describes decodeURIComponent's URIError.
func own(r any) []any {
	if e, ok := r.(*URIError); ok {
		return []any{"URIError", e.Message}
	}
	return nil
}

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	want := []any{[]any{"(module)", "object"}, []any{"cacheLinks", "boolean"}, []any{"getLink", "function", 3.0, ""},
		[]any{"substitute", "function", 2.0, ""}}
	if !spec.Same(want, e.Exports["json-schema/lib/links"]) {
		t.Errorf("recorded %s", e.Exports["json-schema/lib/links"])
	}
}

// TestParityCalls runs the recorded calls.
func TestParityCalls(t *testing.T) {
	a := spec.Arg
	fns := map[string]func([]any) any{
		"links.getLink":    func(x []any) any { return GetLink(a(x, 0), a(x, 1), a(x, 2)) },
		"links.substitute": func(x []any) any { return Substitute(a(x, 0), a(x, 1)) },
	}
	if n := spec.RunCalls(t, fns, own); n == 0 {
		t.Fatal("no calls")
	}
}

// TestParityPrograms runs the program that turns cacheLinks off and on.
func TestParityPrograms(t *testing.T) {
	m := spec.Module{
		Call: func(fn string, args []any) (any, bool) {
			switch fn {
			case "getLink":
				return GetLink(spec.Arg(args, 0), spec.Arg(args, 1), spec.Arg(args, 2)), true
			case "setCacheLinks":
				CacheLinks = spec.Arg(args, 0)
				return spec.Arg(nil, 0), true
			}
			return nil, false
		},
		Get: func(v any, key string) any { return jsop.Get(v, key) },
		Set: func(v any, key string, value any) { js.Set(v, key, value) },
	}
	if spec.RunPrograms(t, "links", m, own) == 0 {
		t.Fatal("no programs")
	}
}
