package jsvalue

import (
	"math"
	"reflect"
	"testing"
	"unsafe"
)

// counter makes closures of one func literal: each call gives a function of its own, as each evaluation of a
// JavaScript function expression does, though all share the literal's code.
func counter(start int) func() int {
	n := start
	return func() int { n++; return n }
}

// TestClosuresOfOneLiteral checks that ===, Object.is and SameValueZero, and through them an array's indexOf and
// includes, tell apart the closures of one func literal (they once compared the code the closures share).
func TestClosuresOfOneLiteral(t *testing.T) {
	f, g := counter(0), counter(10)
	if !StrictEquals(f, f) || !ObjectIs(f, f) || !SameValueZero(f, f) || !Identical(f, f) {
		t.Error("a closure is not itself")
	}
	if StrictEquals(f, g) || ObjectIs(f, g) || SameValueZero(f, g) || Identical(f, g) {
		t.Error("two closures of one literal are one function")
	}
	list := NewArray(f, g)
	if got := list.IndexOf(g); got != 1 {
		t.Errorf("indexOf of the second closure: %d", got)
	}
	if list.Includes(counter(20)) {
		t.Error("includes found a closure that is not there")
	}
	m := NewMap()
	m.Set(f, "f")
	m.Set(g, "g")
	if m.Get(f) != "f" || m.Get(g) != "g" || m.Size() != 2 {
		t.Errorf("Map keys of two closures: %v %v %d", m.Get(f), m.Get(g), m.Size())
	}
}

// node is a tree node as a Go program may write one: a struct value with its children in an interface field.
type node struct {
	Type     string
	Children any
}

// listNode holds its children in a slice field, which makes the type one that == cannot compare.
type listNode struct {
	Type     string
	Children []any
}

// private holds what == cannot compare in fields that are not exported, a func among them.
type private struct {
	name  string
	run   func() int
	parts []int
	more  any
}

// TestStructValuesThatEqualsCannotCompare checks Go struct values that hold a slice, a map or a func: each is the same
// as itself and as a copy of it, compared part by part, where Go's == panicked (a slice in an interface field) or
// they were never the same (a slice field).
func TestStructValuesThatEqualsCannotCompare(t *testing.T) {
	kids := []any{"a"}
	n := node{"x", kids}
	copied := n
	other := node{"x", []any{"a"}}
	same := func(name string, a, b any, want bool) {
		t.Helper()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("%s: panic %v", name, r)
			}
		}()
		if got := StrictEquals(a, b); got != want {
			t.Errorf("%s: === %v, want %v", name, got, want)
		}
		if got := ObjectIs(a, b); got != want {
			t.Errorf("%s: Object.is %v, want %v", name, got, want)
		}
		if got := SameValueZero(a, b); got != want {
			t.Errorf("%s: SameValueZero %v, want %v", name, got, want)
		}
	}
	same("a slice in an interface field, itself", n, n, true)
	same("a slice in an interface field, a copy", n, copied, true)
	same("a slice in an interface field, another slice", n, other, false)
	same("a map in an interface field", node{"x", map[string]int{}}, node{"x", map[string]int{}}, false)
	m := map[string]int{}
	same("a map in an interface field, the same map", node{"x", m}, node{"x", m}, true)
	same("a comparable value in the interface field", node{"x", 1.0}, node{"x", 1.0}, true)
	same("another type in the interface field", node{"x", 1.0}, node{"x", "1"}, false)
	same("nil in the interface field", node{"x", nil}, node{"x", nil}, true)
	ln := listNode{"list", kids}
	same("a slice field, itself", ln, ln, true)
	same("a slice field, the same slice", ln, listNode{"list", kids}, true)
	same("a slice field, a shorter one", ln, listNode{"list", kids[:0]}, false)
	same("a slice field, another type", ln, listNode{"other", kids}, false)
	f, g := counter(0), counter(0)
	p := private{"p", f, []int{1}, kids}
	same("fields not exported, itself", p, p, true)
	same("fields not exported, another closure of one literal", p, private{"p", g, p.parts, kids}, false)
	same("fields not exported, a nil func", private{"p", nil, nil, nil}, private{"p", nil, nil, nil}, true)
	same("a struct value in an interface field", node{"x", p}, node{"x", p}, true)
	same("an array of such values", [2]node{n, n}, [2]node{n, copied}, true)
	same("an array of such values, one other", [2]node{n, n}, [2]node{n, other}, false)

	list := NewArray(other, n)
	if got := list.IndexOf(copied); got != 1 {
		t.Errorf("indexOf of a copy of a node: %d", got)
	}
	set := NewSet()
	set.Add(n)
	set.Add(copied)
	set.Add(other)
	if set.Size() != 2 || !set.Has(n) {
		t.Errorf("Set of such values: size %d, has %v", set.Size(), set.Has(n))
	}
}

// sameByAll checks ===, Object.is and SameValueZero of a and b, and Identical of b and a: none may panic.
func sameByAll(t *testing.T, name string, a, b any, want bool) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("%s: panic %v", name, r)
		}
	}()
	if got := StrictEquals(a, b); got != want {
		t.Errorf("%s: === %v, want %v", name, got, want)
	}
	if got := ObjectIs(a, b); got != want {
		t.Errorf("%s: Object.is %v, want %v", name, got, want)
	}
	if got := SameValueZero(a, b); got != want {
		t.Errorf("%s: SameValueZero %v, want %v", name, got, want)
	}
	if got := Identical(b, a); got != want {
		t.Errorf("%s: Identical the other way round %v, want %v", name, got, want)
	}
}

// hidden holds a value in an interface field that is not exported.
type hidden struct {
	name string
	held any
}

// runner holds a func in a field that is not exported.
type runner struct{ run func() int }

// TestFuncsBehindInterfaceFieldsNotExported checks that a func reached through an interface field that is not
// exported is told apart by its closure, as any other func is. Such a func was once compared by its code, so two
// closures of one func literal there were one function, and the values that held them the same.
func TestFuncsBehindInterfaceFieldsNotExported(t *testing.T) {
	f, g := counter(0), counter(0)
	sameByAll(t, "a func in the field, itself", hidden{"h", f}, hidden{"h", f}, true)
	sameByAll(t, "a func in the field, another closure of one literal", hidden{"h", f}, hidden{"h", g}, false)
	sameByAll(t, "a func in a struct in the field, itself", hidden{"h", runner{f}}, hidden{"h", runner{f}}, true)
	sameByAll(t, "a func in a struct in the field, another closure", hidden{"h", runner{f}}, hidden{"h", runner{g}}, false)
	sameByAll(t, "two fields deep, itself", hidden{"h", hidden{"i", f}}, hidden{"h", hidden{"i", f}}, true)
	sameByAll(t, "two fields deep, another closure", hidden{"h", hidden{"i", f}}, hidden{"h", hidden{"i", g}}, false)
	sameByAll(t, "in an array in the field, another closure", hidden{"h", [2]any{1, runner{f}}}, hidden{"h", [2]any{1, runner{g}}}, false)
	sameByAll(t, "a nil func in the field", hidden{"h", runner{}}, hidden{"h", runner{}}, true)
	sameByAll(t, "a nil func and a func", hidden{"h", runner{}}, hidden{"h", runner{f}}, false)
	kids := []any{"a"}
	sameByAll(t, "a slice in the field, the same", hidden{"h", kids}, hidden{"h", kids}, true)
	sameByAll(t, "a slice in the field, another", hidden{"h", kids}, hidden{"h", []any{"a"}}, false)
	sameByAll(t, "another name beside the func", hidden{"h", f}, hidden{"i", f}, false)

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("indexOf or a Set of such values: panic %v", r)
		}
	}()
	list := NewArray(hidden{"h", f}, hidden{"h", g})
	if got := list.IndexOf(hidden{"h", g}); got != 1 {
		t.Errorf("indexOf of the value that holds the second closure: %d", got)
	}
	if NewSet(hidden{"h", f}, hidden{"h", g}, hidden{"h", f}).Size() != 2 {
		t.Error("Set of two values that hold two closures of one literal")
	}
}

// point is a struct value that == compares, and reading one that it cannot.
type point struct{ x, y float64 }

type reading struct {
	value float64
	tags  []string
}

// TestNaNInAStructValue checks that a Go struct or array value that holds a NaN is the same as itself and as a copy
// of it, as every object is the same as itself in JavaScript: Go's == tells a NaN from itself, and with it the value
// that holds one. Anything else in the value is compared as before (+0 and -0 are the same there, as == has them).
func TestNaNInAStructValue(t *testing.T) {
	nan := math.NaN()
	p := point{nan, 1}
	copied := p
	sameByAll(t, "a value that == compares, itself", p, p, true)
	sameByAll(t, "a value that == compares, a copy", p, copied, true)
	sameByAll(t, "a value that == compares, another NaN", p, point{math.Float64frombits(0x7ff8000000000001), 1}, true)
	sameByAll(t, "a value that == compares, another part", p, point{nan, 2}, false)
	sameByAll(t, "a NaN and a number", p, point{1, 1}, false)
	sameByAll(t, "a number and a NaN", point{1, nan}, point{1, 1}, false)
	sameByAll(t, "no NaN", point{1, 2}, point{1, 2}, true)
	sameByAll(t, "no NaN, another part", point{1, 2}, point{1, 3}, false)
	sameByAll(t, "+0 and -0", point{0, 1}, point{math.Copysign(0, -1), 1}, true)
	tags := []string{"a"}
	r := reading{nan, tags}
	sameByAll(t, "a value that == cannot compare, itself", r, r, true)
	sameByAll(t, "a value that == cannot compare, another slice", r, reading{nan, []string{"a"}}, false)
	sameByAll(t, "a value that == cannot compare, a number", r, reading{1, tags}, false)
	sameByAll(t, "+0 and -0 beside a slice", reading{0, tags}, reading{math.Copysign(0, -1), tags}, true)
	sameByAll(t, "a NaN in an interface field", node{"x", nan}, node{"x", nan}, true)
	sameByAll(t, "a NaN in an interface field not exported", hidden{"h", nan}, hidden{"h", nan}, true)
	sameByAll(t, "a NaN and a number in an interface field", node{"x", nan}, node{"x", 1.0}, false)
	sameByAll(t, "an array of floats", [2]float64{nan, 1}, [2]float64{nan, 1}, true)
	sameByAll(t, "an array of floats, another element", [2]float64{nan, 1}, [2]float64{nan, 2}, false)
	nan32 := float32(nan)
	sameByAll(t, "a float32", struct{ f float32 }{nan32}, struct{ f float32 }{nan32}, true)
	sameByAll(t, "a float32 and a number", struct{ f float32 }{nan32}, struct{ f float32 }{1}, false)
	type wave struct{ c complex128 }
	sameByAll(t, "a complex number, NaN its real part", wave{complex(nan, 1)}, wave{complex(nan, 1)}, true)
	sameByAll(t, "a complex number, NaN its imaginary part", wave{complex(1, nan)}, wave{complex(1, nan)}, true)
	sameByAll(t, "a complex number, another imaginary part", wave{complex(nan, 1)}, wave{complex(nan, 2)}, false)
	sameByAll(t, "a complex number, another real part", wave{complex(1, nan)}, wave{complex(2, nan)}, false)
	sameByAll(t, "a complex64", struct{ c complex64 }{complex(nan32, 1)}, struct{ c complex64 }{complex(nan32, 1)}, true)

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("indexOf, a Set or a Map of such values: panic %v", r)
		}
	}()
	list := NewArray(point{1, 1}, p)
	if got := list.IndexOf(copied); got != 1 || !list.Includes(copied) {
		t.Errorf("indexOf and includes of a value that holds a NaN: %d", got)
	}
	set := NewSet(p, copied, r, r)
	if set.Size() != 2 || !set.Has(p) || !set.Has(r) {
		t.Errorf("Set of values that hold a NaN: size %d", set.Size())
	}
	m := NewMap()
	m.Set(p, "p")
	if m.Get(copied) != "p" {
		t.Errorf("Map key that holds a NaN: %v", m.Get(copied))
	}
}

// TestBlankFields checks that a blank field is no part of a struct value, as it is none to Go's ==: a copy of a
// struct value need not copy it.
func TestBlankFields(t *testing.T) {
	type blank struct {
		a    int
		_    int
		kids []any
	}
	kids := []any{"a"}
	// made is a blank{a, _, kids} with the blank field set, which only unsafe can do.
	made := func(a, hidden int) any {
		v := reflect.New(reflect.TypeOf(blank{})).Elem()
		*(*blank)(v.Addr().UnsafePointer()) = blank{a: a, kids: kids}
		*(*int)(unsafe.Pointer(v.Field(1).UnsafeAddr())) = hidden
		out := v.Interface()
		if got := reflect.ValueOf(out).Field(1).Int(); got != int64(hidden) {
			t.Fatalf("the blank field was not set: %d", got)
		}
		return out
	}
	sameByAll(t, "blank fields that differ", made(1, 2), made(1, 3), true)
	sameByAll(t, "another field beside them", made(1, 2), made(2, 2), false)
}

// TestIdenticalValues checks Identical of the values that are objects by themselves: nil, slices, maps, pointers,
// channels and funcs, and values of two types.
func TestIdenticalValues(t *testing.T) {
	type list []any
	type first struct{ kids []any }
	type second struct{ kids []any }
	kids := []any{"a", "b"}
	m := map[string]int{}
	n := 1
	c := make(chan int)
	f := counter(0)
	var nilSlice []any
	for _, x := range []struct {
		name string
		a, b any
		want bool
	}{
		{"nil and nil", nil, nil, true},
		{"nil and a value", nil, kids, false},
		{"a value and nil", kids, nil, false},
		{"a slice, itself", kids, kids, true},
		{"a slice, the same elements", kids, kids[:2], true},
		{"a slice, a shorter one at its address", kids, kids[:1], false},
		{"a slice, one that starts later", kids[:1], kids[1:], false},
		{"a slice, another with equal elements", kids, []any{"a", "b"}, false},
		{"two empty slices at one address", []any{}, []any{}, true},
		{"a nil slice and an empty one", nilSlice, []any{}, false},
		{"a slice and one of another type at its address", kids, list(kids), false},
		{"a map, itself", m, m, true},
		{"a map, another", m, map[string]int{}, false},
		{"a pointer, itself", &n, &n, true},
		{"a pointer, another", &n, new(int), false},
		{"a channel, itself", c, c, true},
		{"a channel, another", c, make(chan int), false},
		{"a func, itself", f, f, true},
		{"a func, another closure of its literal", f, counter(0), false},
		{"struct values of two types with the same parts", first{kids}, second{kids}, false},
		{"struct values of one type with the same parts", first{kids}, first{kids}, true},
	} {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("%s: panic %v", x.name, r)
				}
			}()
			if got := Identical(x.a, x.b); got != x.want {
				t.Errorf("%s: %v, want %v", x.name, got, x.want)
			}
			if got := Identical(x.b, x.a); got != x.want {
				t.Errorf("%s, the other way round: %v, want %v", x.name, got, x.want)
			}
		}()
	}
}
