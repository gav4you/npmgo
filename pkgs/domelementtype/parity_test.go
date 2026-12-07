package domelementtype

import (
	"testing"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	spec "github.com/gav4you/npmgo/internal/smallutils3spec"
)

// TestParityExports checks the recording of the module's exports (both builds), and the constants.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	want := []any{[]any{"(module)", "object"}, []any{"ElementType", "object"}, []any{"isTag", "function", 1.0, "isTag"},
		[]any{"Root", "string"}, []any{"Text", "string"}, []any{"Directive", "string"}, []any{"Comment", "string"},
		[]any{"Script", "string"}, []any{"Style", "string"}, []any{"Tag", "string"}, []any{"CDATA", "string"},
		[]any{"Doctype", "string"}, []any{"__esModule", true}}
	if !spec.Same(want, e.Exports["domelementtype"]) {
		t.Errorf("recorded %s", e.Exports["domelementtype"])
	}
	// the import build is a module namespace: its keys in alphabetical order, no __esModule
	wantImport := []any{[]any{"(module)", "object"}, []any{"CDATA", "string"}, []any{"Comment", "string"},
		[]any{"Directive", "string"}, []any{"Doctype", "string"}, []any{"ElementType", "object"}, []any{"Root", "string"},
		[]any{"Script", "string"}, []any{"Style", "string"}, []any{"Tag", "string"}, []any{"Text", "string"},
		[]any{"isTag", "function", 1.0, "isTag"}}
	if !spec.Same(wantImport, e.Exports["domelementtype (import)"]) {
		t.Errorf("recorded %s", e.Exports["domelementtype (import)"])
	}
	for k, v := range map[string]string{"Root": Root, "Text": Text, "Directive": Directive, "Comment": Comment,
		"Script": Script, "Style": Style, "Tag": Tag, "CDATA": CDATA, "Doctype": Doctype} {
		if ElementType.Get(k) != v {
			t.Errorf("ElementType.%s is %v, the constant %s", k, ElementType.Get(k), v)
		}
	}
}

// TestParityCalls runs the recorded calls.
func TestParityCalls(t *testing.T) {
	fns := map[string]func([]any) any{"domelementtype.isTag": func(a []any) any { return IsTag(spec.Arg(a, 0)) }}
	if n := spec.RunCalls(t, fns, nil); n == 0 {
		t.Fatal("no calls")
	}
}

// TestParityPrograms runs the recorded programs, which change ElementType and restore it.
func TestParityPrograms(t *testing.T) {
	m := spec.Module{
		Call: func(fn string, args []any) (any, bool) {
			switch fn {
			case "isTag":
				return IsTag(spec.Arg(args, 0)), true
			case "enum":
				return ElementType, true
			}
			return nil, false
		},
		Get:  func(v any, key string) any { return jsop.Get(v, key) },
		Set:  func(v any, key string, value any) { js.Set(v, key, value) },
		Keys: func(v any) []string { return js.ForIn(v) },
	}
	if spec.RunPrograms(t, "domelementtype", m, nil) == 0 {
		t.Fatal("no programs")
	}
}
