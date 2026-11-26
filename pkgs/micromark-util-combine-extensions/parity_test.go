package micromarkutilcombineextensions

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/gav4you/npmgo/internal/micromarkspec"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// run builds the extensions of a case, calls f, and returns the recording's form of the outcome: {"r": the description
// of the result} or {"t": [name, message]}.
func run(t *testing.T, specs []json.RawMessage, f func([]*Object) *Object) map[string]any {
	b := micromarkspec.NewBuilder(t)
	var extensions []*Object
	for _, spec := range specs {
		switch v := b.Build(spec).(type) {
		case *Object:
			extensions = append(extensions, v)
		default:
			if !micromarkspec.SameJSON(t, b.Describe(v), json.RawMessage("null")) &&
				!micromarkspec.SameJSON(t, b.Describe(v), json.RawMessage(`{"undef":1}`)) {
				t.Fatalf("an extension that is %T", v)
			}
			extensions = append(extensions, nil) // null and undefined
		}
	}
	var out map[string]any
	func() {
		defer func() {
			if r := recover(); r != nil {
				e, ok := r.(*TypeError)
				if !ok {
					panic(r)
				}
				out = map[string]any{"t": []any{"TypeError", e.Message}}
			}
		}()
		out = map[string]any{"r": b.Describe(f(extensions))}
	}()
	return out
}

// TestParity checks CombineExtensions and CombineHtmlExtensions against the recording of
// parity/oracle_micromark_lists.cjs: the original module's exports, and the cases' extensions (hooks, codes and token
// types in every key order, constructs with every add, single constructs, arrays, falsy and other values, "__proto__"
// keys, an extension combined twice, null and undefined elements), as the result's keys in order and each value, or
// the TypeError thrown.
func TestParity(t *testing.T) {
	e, c := micromarkspec.LoadLists(t)
	e.CheckVersion(t, "micromark-util-combine-extensions", "2.0.1")
	want := [][2]string{{"combineExtensions", "function"}, {"combineHtmlExtensions", "function"}}
	if got := e.Exports["micromark-util-combine-extensions"]; !reflect.DeepEqual(got, want) {
		t.Errorf("the original exports %v, want %v (CombineExtensions and CombineHtmlExtensions here)", got, want)
	}
	for _, set := range []struct {
		name  string
		cases [][]json.RawMessage
		want  []json.RawMessage
		f     func([]*Object) *Object
	}{
		{"CombineExtensions", c.CombineExtensions, e.CombineExtensions, func(x []*Object) *Object {
			return CombineExtensions([]*micromarkutiltypes.Extension(x))
		}},
		{"CombineHtmlExtensions", c.CombineHtmlExtensions, e.CombineHtmlExtensions, func(x []*Object) *Object {
			return CombineHtmlExtensions([]*micromarkutiltypes.HtmlExtension(x))
		}},
	} {
		if len(set.cases) != len(set.want) {
			t.Fatalf("%s: %d cases, %d recorded", set.name, len(set.cases), len(set.want))
		}
		for i, specs := range set.cases {
			if got := run(t, specs, set.f); !micromarkspec.SameJSON(t, got, set.want[i]) {
				t.Errorf("%s case %d: %s,\nwant %s", set.name, i, micromarkspec.JSON(got), set.want[i])
			}
		}
	}
}
