package mdastutilphrasing

import (
	"testing"

	"github.com/gav4you/npmgo/internal/tomarkdownspec"
)

// TestParityExports checks the recording of the module's exports (phrasing, unist-util-is's check of three parameters,
// named check) and that the port's check has the same length and name.
func TestParityExports(t *testing.T) {
	_, e := tomarkdownspec.Load(t)
	want := []any{[]any{"phrasing", "function", []any{3.0, "check"}}}
	if !tomarkdownspec.Same(want, e.Exports["mdast-util-phrasing"]) {
		t.Errorf("recorded %s", e.Exports["mdast-util-phrasing"])
	}
	if !tomarkdownspec.Same([]any{Phrasing.Get("length"), Phrasing.Get("name")}, e.PhrasingProps) {
		t.Errorf("length and name %v %v, recorded %s", Phrasing.Get("length"), Phrasing.Get("name"), e.PhrasingProps)
	}
}

// TestParity runs the cases of phrasing: nodes of every type, values that are no node, hosts whose reads are logged.
func TestParity(t *testing.T) {
	c, e := tomarkdownspec.Load(t)
	for i := range c.Phrasing {
		kase := &c.Phrasing[i]
		st := tomarkdownspec.NewState()
		out := map[string]any{}
		func() {
			defer func() {
				if r := recover(); r != nil {
					out["throw"] = tomarkdownspec.ErrorOf(r)
				}
			}()
			for _, v := range kase.Vals {
				st.Build(v)
			}
			args := []any{}
			for _, a := range kase.Args {
				args = append(args, st.Build(a))
			}
			out["ret"] = st.Describe(Phrasing.CallJS(args...))
		}()
		out["log"] = st.Entries()
		if want := tomarkdownspec.Record(e.Phrasing[i][1]); !tomarkdownspec.Same(out, want) {
			t.Errorf("%s:\n got %s\nwant %s", kase.Name, tomarkdownspec.JSON(out), want)
		}
	}
}
