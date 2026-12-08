package extend

import (
	"errors"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

func panicOf(f func()) (r any) {
	defer func() { r = recover() }()
	f()
	return nil
}

func TestGoValues(t *testing.T) {
	target := []any{1, 2}
	if got := Extend(target, []any{"a"}); !jsvalue.Identical(got, target) || target[0] != "a" {
		t.Errorf("[]any target: %v", target)
	}
	deep := Extend(true, nil, jsvalue.NewObject("a", jsvalue.NewArray(1, jsvalue.NewObject("b", 2)))).(*jsvalue.Object)
	inner := deep.Get("a").(*jsvalue.Array)
	if inner.Len() != 2 || inner.At(1).(*jsvalue.Object).Get("b") != 2 {
		t.Errorf("deep clone %v", inner.Items())
	}
}

// TestGap assigns past the end of an array: the elements before are undefined, up to MaxGap of them.
func TestGap(t *testing.T) {
	a := Extend(jsvalue.NewArray(), jsvalue.NewObject("65536", 1)).(*jsvalue.Array)
	if a.Len() != MaxGap+1 || a.At(MaxGap) != 1 || a.At(0) != (Undefined{}) {
		t.Fatalf("length %d", a.Len())
	}
}

func TestNotModelled(t *testing.T) {
	for name, f := range map[string]func(){
		"function target":    func() { Extend(func() {}, jsvalue.NewObject("a", 1)) },
		"name on an array":   func() { Extend(jsvalue.NewArray(), jsvalue.NewObject("a", 1)) },
		"gap past MaxGap":    func() { Extend(jsvalue.NewArray(), jsvalue.NewObject("65537", 1)) },
		"past a []any's end": func() { Extend([]any{}, []any{1}) },
		"map target":         func() { Extend(jsvalue.NewMap(), "a") },
	} {
		r := panicOf(f)
		var e *Error
		if err, ok := r.(error); !ok || !errors.As(err, &e) {
			t.Errorf("%s: panicked with %v", name, r)
		}
	}
}

func TestMaxDepth(t *testing.T) {
	c := jsvalue.NewObject()
	c.Set("self", c)
	r := panicOf(func() { Extend(true, jsvalue.NewObject(), c) })
	var e *RangeError
	if err, ok := r.(error); !ok || !errors.As(err, &e) || e.Message != "Maximum call stack size exceeded" {
		t.Fatalf("panicked with %v", r)
	}
}

// TestMaxDepthBoundary extends deeply with a source nested MaxDepth-1 objects deep, which Extend follows (the first
// call is one of the MaxDepth), and one deeper, where it panics.
func TestMaxDepthBoundary(t *testing.T) {
	nest := func(depth int) *jsvalue.Object {
		o := jsvalue.NewObject("leaf", 1)
		for i := 0; i < depth; i++ {
			o = jsvalue.NewObject("in", o)
		}
		return o
	}
	got := Extend(true, jsvalue.NewObject(), nest(MaxDepth-1)).(*jsvalue.Object)
	for i := 0; i < MaxDepth-1; i++ {
		got = got.Get("in").(*jsvalue.Object)
	}
	if got.Get("leaf") != 1 {
		t.Fatalf("the leaf of MaxDepth-1 objects: %v", got.Get("leaf"))
	}
	r := panicOf(func() { Extend(true, jsvalue.NewObject(), nest(MaxDepth)) })
	var e *RangeError
	if err, ok := r.(error); !ok || !errors.As(err, &e) || e.Message != "Maximum call stack size exceeded" {
		t.Fatalf("MaxDepth objects: panicked with %v", r)
	}
}

// TestFunctionConstructor reads the constructor of a host object that is a Go func, a function expression: the
// original reads its prototype, an object without an own isPrototypeOf, and so reads the constructor four times.
func TestFunctionConstructor(t *testing.T) {
	h := &counting{constructor: func() {}}
	got := Extend(true, jsvalue.NewObject(), jsvalue.NewObject("h", h)).(*jsvalue.Object)
	if h.reads != 4 {
		t.Errorf("the constructor was read %d times, want 4", h.reads)
	}
	// its constructor is not its own and has no isPrototypeOf: the host is no plain object, and is copied as it is
	if got.Get("h") != any(h) {
		t.Errorf("the host was not copied as it is: %v", got.Get("h"))
	}
	own := &counting{constructor: func() {}, own: true}
	got = Extend(true, jsvalue.NewObject(), jsvalue.NewObject("h", own)).(*jsvalue.Object)
	if own.reads != 4 {
		t.Errorf("an own constructor was read %d times, want 4", own.reads)
	}
	if clone, ok := got.Get("h").(*jsvalue.Object); !ok || clone.Len() != 0 {
		t.Errorf("a host with an own constructor is a plain object, cloned: %v", got.Get("h"))
	}
}

// counting is a host object with a constructor, whose reads it counts.
type counting struct {
	constructor any
	own         bool
	reads       int
}

func (h *counting) Get(key string) any {
	if key == "constructor" {
		h.reads++
		return h.constructor
	}
	return Undefined{}
}

func (h *counting) HasOwnProperty(key string) bool { return h.own && key == "constructor" }
