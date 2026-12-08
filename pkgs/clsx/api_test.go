package clsx

import (
	"errors"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

func TestGoValues(t *testing.T) {
	if got := Clsx("a", int16(3), []string{"b", "", "c"}, map[string]bool{"x": true}, jsvalue.NewObject("y", 1, "z", 0)); got != "a 3 b c y" {
		t.Errorf("got %q", got)
	}
}

func TestMaxDepth(t *testing.T) {
	a := jsvalue.NewArray("x")
	a.Push(a)
	defer func() {
		r := recover()
		var e *RangeError
		if err, ok := r.(error); !ok || !errors.As(err, &e) || e.Message != "Maximum call stack size exceeded" {
			t.Fatalf("panicked with %v", r)
		}
	}()
	Clsx(a)
}

// TestMaxDepthBoundary nests a string in MaxDepth-1 arrays, which Clsx follows (the string is the MaxDepth-th nested
// call of the original's function), and in one more, where it panics.
func TestMaxDepthBoundary(t *testing.T) {
	nest := func(arrays int) any {
		var v any = "core"
		for i := 0; i < arrays; i++ {
			v = jsvalue.NewArray(v)
		}
		return v
	}
	if got := Clsx(nest(MaxDepth - 1)); got != "core" {
		t.Fatalf("MaxDepth-1 arrays: %q", got)
	}
	defer func() {
		r := recover()
		var e *RangeError
		if err, ok := r.(error); !ok || !errors.As(err, &e) || e.Message != "Maximum call stack size exceeded" {
			t.Fatalf("MaxDepth arrays: panicked with %v", r)
		}
	}()
	Clsx(nest(MaxDepth))
}
