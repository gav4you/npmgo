package dequal

import (
	"errors"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/pkgs/dequal/lite"
)

func nest(depth int, leaf any) any {
	v := leaf
	for i := 0; i < depth; i++ {
		v = jsvalue.NewArray(v)
	}
	return v
}

// TestGoForms checks the Go forms the parity cases do not build: Go slices as arrays, Go funcs, the aliases.
func TestGoForms(t *testing.T) {
	f := func() {}
	g := func() {}
	for _, c := range []struct {
		a, b any
		want bool
	}{
		{[]any{1, "a"}, jsvalue.NewArray(1, "a"), true},
		{[]string{"a", "b"}, []any{"a", "b"}, true},
		{[]int{1, 2}, []float64{1, 2}, true},
		{[]any{1}, []any{"1"}, false},
		{[]any{}, Obj(), false},
		{int8(5), 5.0, true},
		{uint64(5), float32(5), true},
		{f, f, true},
		{f, g, false},
		{[]any{f}, []any{f}, true},
		{NewMap("k", []any{1}), NewMap("k", []any{1}), true},
		{NewSet(Obj("a", 1)), NewSet(Obj("a", 1)), true},
		{NewDate(5), NewDate(5.9), true},
		{&RegExp{Source: "a", Flags: "g"}, &RegExp{Source: "a", Flags: "g"}, true},
		{&TypeError{Message: "x"}, &TypeError{Message: "y"}, true},
		{&TypeError{Message: "x"}, &RangeError{Message: "x"}, false},
		{NewTypedArray(Uint8Array, NewArrayBuffer([]byte{1, 2}), 0), NewTypedArray(Uint8Array, NewArrayBuffer([]byte{1, 2}), 0), true},
		{NewDataView(NewArrayBuffer([]byte{1, 2}), 0), NewDataView(NewArrayBuffer([]byte{1, 2}), 0), true},
		{NewSymbol("s"), NewSymbol("s"), false},
	} {
		if got := Dequal(c.a, c.b); got != c.want {
			t.Errorf("Dequal(%#v, %#v) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

// TestUnsupported checks that a Go value outside the model panics when Dequal must look inside it, and is still equal
// to itself.
func TestUnsupported(t *testing.T) {
	m := map[string]int{"a": 1}
	type point struct{ X int }
	p := &point{1}
	same := []struct{ a, b any }{{m, m}, {p, p}, {point{1}, point{1}}, {Obj("x", m), Obj("x", m)}}
	for _, c := range same {
		if !Dequal(c.a, c.b) || !lite.Dequal(c.a, c.b) {
			t.Errorf("Dequal(%#v, %#v) is false for the same value", c.a, c.b)
		}
	}
	for _, c := range []struct{ a, b any }{
		{m, map[string]int{"a": 1}}, {p, &point{1}}, {[]byte{1}, []byte{1}}, {Obj("x", m), Obj("x", map[string]int{"a": 1})},
		{1, p}, {p, 1},
	} {
		for name, f := range map[string]func(a, b any) bool{"Dequal": Dequal, "lite.Dequal": lite.Dequal} {
			func() {
				defer func() {
					r := recover()
					var u *Unsupported
					if err, ok := r.(error); !ok || !errors.As(err, &u) || u.Type == "" {
						t.Errorf("%s(%#v, %#v) panicked with %v, want *Unsupported", name, c.a, c.b, r)
					}
				}()
				f(c.a, c.b)
			}()
		}
	}
}

// TestConstructorProperty checks a plain object whose own constructor is a slice or a func: compared with ===, and no
// Go comparison of an uncomparable value.
func TestConstructorProperty(t *testing.T) {
	s := []any{1}
	f := func() {}
	for _, c := range []struct {
		a, b any
		want bool
	}{
		{Obj("constructor", s), Obj("constructor", s), true},
		{Obj("constructor", s), Obj("constructor", []any{1}), false},
		{Obj("constructor", f), Obj("constructor", f), true},
		{Obj("constructor", f, "a", 1), Obj("constructor", f, "a", 2), false},
	} {
		for name, fn := range map[string]func(a, b any) bool{"Dequal": Dequal, "lite.Dequal": lite.Dequal} {
			if got := fn(c.a, c.b); got != c.want {
				t.Errorf("%s(%v, %v) = %v, want %v", name, c.a, c.b, got, c.want)
			}
		}
	}
}

// TestDepth checks the recursion bound: a value nested more deeply than V8 can compare (but within MaxDepth) is
// compared, a deeper one or a cyclic one panics with V8's RangeError.
func TestDepth(t *testing.T) {
	for name, f := range map[string]func(a, b any) bool{"Dequal": Dequal, "lite.Dequal": lite.Dequal} {
		if !f(nest(20000, 1), nest(20000, 1)) || f(nest(20000, 1), nest(20000, 2)) {
			t.Errorf("%s at 20,000 levels", name)
		}
		for _, c := range []struct{ a, b any }{
			{nest(MaxDepth, 1), nest(MaxDepth, 1)},
			{func() any { o := Obj(); o.Set("self", o); return o }(), func() any { o := Obj(); o.Set("self", o); return o }()},
		} {
			func() {
				defer func() {
					if e, ok := recover().(*RangeError); !ok || e.Message != "Maximum call stack size exceeded" {
						t.Errorf("%s: no RangeError", name)
					}
				}()
				f(c.a, c.b)
			}()
		}
		// MaxDepth-1 arrays around a number are MaxDepth nested calls, the most that return.
		if !f(nest(MaxDepth-1, 1), nest(MaxDepth-1, 1)) {
			t.Errorf("%s just within MaxDepth", name)
		}
	}
}
