package micromarkutilcombineextensions

import (
	"errors"
	"testing"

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

// TestUnsupported checks the values outside the model, where the original reads keys or a property: a Go struct as an
// element of a list of constructs, a non-empty string as a hook's value (for-in would list its characters), and a
// construct as a hook's value (for-in would list its properties).
func TestUnsupported(t *testing.T) {
	type notJS struct{ Add string }
	for name, ext := range map[string]*micromarkutiltypes.Extension{
		"a struct element":     micromarkutiltypes.NewObject("flow", micromarkutiltypes.NewObject("1", []any{notJS{"after"}})),
		"a string hook value":  micromarkutiltypes.NewObject("flow", "abc"),
		"a construct as hooks": micromarkutiltypes.NewObject("flow", &micromarkutiltypes.Construct{}),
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
