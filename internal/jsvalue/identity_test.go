package jsvalue

import (
	"testing"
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
