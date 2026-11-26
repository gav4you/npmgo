package micromarkutilcombineextensions

import (
	"errors"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// TestGoSlices checks that a Go slice serves as an array of constructs, as jsvalue.IsArray reads one, and that the
// result's values are *Arrays.
func TestGoSlices(t *testing.T) {
	a, b := &micromarkutiltypes.Construct{}, &micromarkutiltypes.Construct{Add: "after"}
	c := &micromarkutiltypes.Construct{}
	ext := micromarkutiltypes.NewObject("flow", micromarkutiltypes.NewObject("42", []*micromarkutiltypes.Construct{a, b}))
	ext2 := micromarkutiltypes.NewObject("flow", micromarkutiltypes.NewObject("42", c))
	all := CombineExtensions([]*micromarkutiltypes.Extension{ext, ext2})
	list, ok := all.Get("flow").(*Object).Get("42").(*Array)
	if !ok {
		t.Fatalf("flow[42] is %T, want an *Array", all.Get("flow").(*Object).Get("42"))
	}
	items := list.Items()
	if len(items) != 3 || items[0] != c || items[1] != a || items[2] != b {
		t.Errorf("flow[42] = %v, want c, a, b", items)
	}
}

// TestUnsupported checks the values whose keys or add the functions do not read, where the original reads them: a Go
// struct as an element of a list of constructs, a non-empty string as a hook's value (for-in would list its
// characters), a construct as a hook's value (for-in would list its properties), and one of the model's other objects,
// a Map, as either (for-in would list nothing, and it has no add).
func TestUnsupported(t *testing.T) {
	type notJS struct{ Add string }
	for name, ext := range map[string]*micromarkutiltypes.Extension{
		"a struct element":     micromarkutiltypes.NewObject("flow", micromarkutiltypes.NewObject("1", []any{notJS{"after"}})),
		"a string hook value":  micromarkutiltypes.NewObject("flow", "abc"),
		"a construct as hooks": micromarkutiltypes.NewObject("flow", &micromarkutiltypes.Construct{}),
		"a Map hook value":     micromarkutiltypes.NewObject("flow", jsvalue.NewMap()),
		"a Map element":        micromarkutiltypes.NewObject("flow", micromarkutiltypes.NewObject("1", []any{jsvalue.NewMap()})),
	} {
		func() {
			defer func() {
				err, _ := recover().(error)
				var u *Unsupported
				if !errors.As(err, &u) || u.Type == "" {
					t.Errorf("%s: panicked with %v, want *Unsupported", name, err)
				}
			}()
			CombineExtensions([]*micromarkutiltypes.Extension{ext})
		}()
	}
	// An empty string is falsy: the hook gets an empty record, as in the original.
	all := CombineExtensions([]*micromarkutiltypes.Extension{micromarkutiltypes.NewObject("flow", "")})
	if keys := all.Keys(); len(keys) != 1 || all.Get("flow").(*Object).Len() != 0 {
		t.Errorf("an empty string as a hook's value gives %v", keys)
	}
}

// TestNullElements checks the TypeErrors of null and undefined elements: nil, a nil *Construct and a null Code are
// null.
func TestNullElements(t *testing.T) {
	for name, element := range map[string]any{
		"nil":              nil,
		"a nil *Construct": (*micromarkutiltypes.Construct)(nil),
		"a null Code":      micromarkutiltypes.Null,
	} {
		func() {
			defer func() {
				e, ok := recover().(*TypeError)
				if !ok || e.Message != "Cannot read properties of null (reading 'add')" {
					t.Errorf("%s: panicked with %v, want the TypeError for null", name, e)
				}
			}()
			CombineExtensions([]*micromarkutiltypes.Extension{
				micromarkutiltypes.NewObject("flow", micromarkutiltypes.NewObject("1", []any{element})),
			})
		}()
	}
}

// TestPrototypeValues checks what a "__proto__" token type of an HTML extension does with each kind of value. The
// original makes an object or null the prototype of the combined record, and CombineHtmlExtensions follows what
// that prototype does to the assignments after it: a Go value whose properties it does not know (neither an *Object,
// an array, a func, a primitive nor null) panics with *Unsupported there, and the others do not, and add no key.
func TestPrototypeValues(t *testing.T) {
	type notJS struct{}
	combine := func(v any) *Object {
		// NewObject makes "__proto__" an own property, as JSON.parse does.
		return CombineHtmlExtensions([]*micromarkutiltypes.HtmlExtension{
			micromarkutiltypes.NewObject("enter", micromarkutiltypes.NewObject("__proto__", v, "a", 1)),
		})
	}
	for name, v := range map[string]any{
		"a struct":    notJS{},
		"a Go map":    map[string]any{},
		"a Construct": &micromarkutiltypes.Construct{},
		"a Map":       jsvalue.NewMap(),
	} {
		func() {
			defer func() {
				err, _ := recover().(error)
				var u *Unsupported
				if !errors.As(err, &u) || u.Type == "" {
					t.Errorf("%s as a prototype: panicked with %v, want *Unsupported", name, err)
				}
			}()
			combine(v)
		}()
	}
	for name, v := range map[string]any{
		"nil":            nil,
		"a nil func":     (func())(nil),
		"a func":         func() {},
		"an object":      micromarkutiltypes.NewObject("q", 1),
		"an array":       micromarkutiltypes.NewArray(1),
		"a Go slice":     []int{1},
		"undefined":      jsvalue.Undefined{},
		"a number":       5,
		"a string":       "s",
		"a null Code":    micromarkutiltypes.Null,
		"a number Code":  micromarkutiltypes.Num(7),
		"a boolean":      true,
		"a symbol":       jsvalue.NewSymbol("s"),
		"a nil *Object":  (*Object)(nil),
		"a nil Go slice": []any(nil),
	} {
		if keys := combine(v).Get("enter").(*Object).Keys(); len(keys) != 1 || keys[0] != "a" {
			t.Errorf("%s as a prototype: the record's keys are %v, want [a]", name, keys)
		}
	}
}
