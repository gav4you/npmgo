package webnamespaces

import (
	"testing"

	spec "github.com/gav4you/npmgo/internal/smallutils3spec"
)

// TestParityExports checks the recording of the module's exports (the import build is the module itself) and of the
// map's entries in their order.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	want := []any{[]any{"(module)", "object"}, []any{"webNamespaces", "object"}}
	for _, k := range []string{"web-namespaces", "web-namespaces (import)"} {
		if !spec.Same(want, e.Exports[k]) {
			t.Errorf("%s: recorded %s", k, e.Exports[k])
		}
	}
	var same bool
	spec.Identity(t, e, "web-namespaces import is its require", &same)
	if !same {
		t.Error("the import build is not the require build")
	}
	got := []any{}
	for _, k := range WebNamespaces.Keys() {
		got = append(got, []any{k, WebNamespaces.Get(k)})
	}
	var rec any
	spec.Identity(t, e, "web-namespaces", &rec)
	if !spec.Same(got, []byte(spec.JSON(rec))) {
		t.Errorf("got %s, recorded %s", spec.JSON(got), spec.JSON(rec))
	}
}
