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
