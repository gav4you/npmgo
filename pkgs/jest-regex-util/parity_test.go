package jestregexutil

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
	spec "github.com/gav4you/npmgo/internal/smallutils3spec"
)

// TestParityExports checks the recording of the module's exports, in the process of the cases and in each path row.
func TestParityExports(t *testing.T) {
	c, e := spec.Load(t)
	want := []any{[]any{"(module)", "object"}, []any{"escapePathForRegex", "function", 1.0, "escapePathForRegex"},
		[]any{"escapeStrForRegex", "function", 1.0, "escapeStrForRegex"},
		[]any{"replacePathSepForRegex", "function", 1.0, "replacePathSepForRegex"}, []any{"__esModule", true}}
	if !spec.Same(want, e.Exports["jest-regex-util"]) {
		t.Errorf("recorded %s", e.Exports["jest-regex-util"])
	}
	for _, row := range []string{"path posix", "path win32"} {
		_, rec := spec.RowOf(t, c, e, row)
		if !spec.Same(want, rec.Exports["jest-regex-util"]) {
			t.Errorf("%s: recorded %s", row, rec.Exports["jest-regex-util"])
		}
	}
}

// TestParityCalls runs the recorded calls in each path row, with the functions of the row's sep.
func TestParityCalls(t *testing.T) {
	c, e := spec.Load(t)
	for _, name := range []string{"path posix", "path win32"} {
		row, _ := spec.RowOf(t, c, e, name)
		f := ForSep(row.Sep)
		each := func(g func(any) any) func([]any) any {
			return func(a []any) any {
				out := []any{}
				for _, s := range jsvalue.Items(spec.Arg(a, 0)) {
					out = append(out, g(s))
				}
				return jsvalue.NewArray(out...)
			}
		}
		fns := map[string]func([]any) any{
			"jestRegexUtil.escapePathForRegex":         func(a []any) any { return f.EscapePathForRegex(spec.Arg(a, 0)) },
			"jestRegexUtil.escapeStrForRegex":          func(a []any) any { return f.EscapeStrForRegex(spec.Arg(a, 0)) },
			"jestRegexUtil.replacePathSepForRegex":     func(a []any) any { return f.ReplacePathSepForRegex(spec.Arg(a, 0)) },
			"jestRegexUtil.replacePathSepForRegexEach": each(f.ReplacePathSepForRegex),
			"jestRegexUtil.escapePathForRegexEach":     each(func(s any) any { return f.EscapePathForRegex(s) }),
		}
		if n := spec.RunRowCalls(t, name, fns, nil); n == 0 {
			t.Fatal("no calls")
		}
	}
}
