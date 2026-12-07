package moduledetailsfrompath

import (
	"testing"

	spec "github.com/gav4you/npmgo/internal/smallutils3spec"
)

// TestParityExports checks the recording of the module's exports, in the process of the cases and in each path row.
func TestParityExports(t *testing.T) {
	c, e := spec.Load(t)
	want := []any{[]any{"(module)", "function", 1.0, ""}}
	if !spec.Same(want, e.Exports["module-details-from-path"]) {
		t.Errorf("recorded %s", e.Exports["module-details-from-path"])
	}
	for _, row := range []string{"path posix", "path win32"} {
		_, rec := spec.RowOf(t, c, e, row)
		if !spec.Same(want, rec.Exports["module-details-from-path"]) {
			t.Errorf("%s: recorded %s", row, rec.Exports["module-details-from-path"])
		}
	}
}

// TestParityCalls runs the recorded calls in each path row, with the module loaded under the row's sep.
func TestParityCalls(t *testing.T) {
	c, e := spec.Load(t)
	for _, name := range []string{"path posix", "path win32"} {
		row, _ := spec.RowOf(t, c, e, name)
		m := Load(row.Sep)
		fns := map[string]func([]any) any{"moduleDetails": func(a []any) any { return m(spec.Arg(a, 0)) }}
		if n := spec.RunRowCalls(t, name, fns, nil); n == 0 {
			t.Fatal("no calls")
		}
	}
}
