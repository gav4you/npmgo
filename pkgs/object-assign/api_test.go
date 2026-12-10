package objectassign

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// TestNullSources checks that sources that are null to the model (nil pointers and a nil slice of the kinds whose
// keys the functions list) are skipped, as null is.
func TestNullSources(t *testing.T) {
	for name, assign := range map[string]func(any, ...any) any{"ObjectAssign": ObjectAssign, "Ponyfill": Ponyfill} {
		target := jsvalue.NewObject("a", 1.0)
		got := assign(target, (*jsfunc.Func)(nil), (*jsvalue.Object)(nil), []byte(nil), jsvalue.NewObject("b", 2.0))
		if got != target || len(target.Keys()) != 2 || target.Get("b") != 2.0 {
			t.Errorf("%s: got the keys %v", name, target.Keys())
		}
	}
}

// TestGoTargetsAndSources assigns to a []any target (an index within it) and from a typed array that only Go builds,
// and checks the panics for the assignments that the model cannot make.
func TestGoTargetsAndSources(t *testing.T) {
	int8s := jsvalue.NewTypedArray(jsvalue.Int8Array, jsvalue.NewArrayBuffer([]byte{5, 6}), 0)
	for name, assign := range map[string]func(any, ...any) any{"ObjectAssign": ObjectAssign, "Ponyfill": Ponyfill} {
		target := []any{"a", "b", "c"}
		assign(target, jsvalue.NewObject("1", "x"), "y")
		if target[0] != "y" || target[1] != "x" || target[2] != "c" {
			t.Errorf("%s: a []any target: %v", name, target)
		}
		object := assign(jsvalue.NewObject(), int8s).(*jsvalue.Object)
		if keys := object.Keys(); len(keys) != 2 || object.Get("0") != 5.0 || object.Get("1") != 6.0 {
			t.Errorf("%s: a typed array source: keys %v", name, keys)
		}
		for _, c := range []struct {
			what string
			call func()
		}{
			{`an assignment of "3" to a object target of this kind`, func() { assign([]any{"a"}, jsvalue.NewObject("3", "far")) }},
			{`an assignment of "k" to a object target of this kind`, func() { assign(jsvalue.NewArray(), jsvalue.NewObject("k", 1.0)) }},
			{`an assignment of "k" to a object target of this kind`, func() { assign(jsvalue.NewMap(), jsvalue.NewObject("k", 1.0)) }},
			{`an assignment of a symbol key to a target of this kind`, func() {
				source := jsvalue.NewObject()
				source.SetSymbol(jsvalue.NewSymbol("s"), 1.0)
				assign(jsvalue.NewArray(), source)
			}},
			{`a number target (JavaScript wraps it in an object)`, func() { assign(5.0, jsvalue.NewObject("k", 1.0)) }},
			{`an assignment of "name" to a function target of this kind`, func() { assign(jsfunc.New("f", 0, nil), jsvalue.NewObject("name", "x")) }},
			{`an assignment of "k" to a function target of this kind`, func() { assign(func() {}, jsvalue.NewObject("k", 1.0)) }},
		} {
			func() {
				defer func() {
					if e, ok := recover().(*Error); !ok || e.Message != "object-assign: "+c.what+" is not modelled" {
						t.Errorf("%s: %s: recovered %v", name, c.what, e)
					}
				}()
				c.call()
			}()
		}
	}
}
