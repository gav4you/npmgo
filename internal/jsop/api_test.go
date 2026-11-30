package jsop_test

import (
	"sync"
	"testing"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// The values below are Go's own, which the parity cases cannot build (parity/unist/cases.json holds a Uint8Array as a
// *jsvalue.TypedArray, an array as a *jsvalue.Array, a function as a value of its own). What they must give is what
// the recording has for their JavaScript counterparts.

// TestBytes checks a []byte as an operand: a Uint8Array, whose primitive value is its bytes joined with commas, also
// as an element of an array and as what a string is searched for.
func TestBytes(t *testing.T) {
	if got := jsop.Add([]byte{1, 2}, ""); got != "1,2" {
		t.Errorf(`[]byte{1, 2} + "" = %q`, got)
	}
	if got := jsop.Add([]byte{}, 1.0); got != "1" {
		t.Errorf("[]byte{} + 1 = %q", got)
	}
	if got := jsop.Add(jsvalue.NewArray([]byte{1, 2}, 3.0), ""); got != "1,2,3" {
		t.Errorf(`[[]byte{1, 2}, 3] + "" = %q`, got)
	}
	if !jsop.Less(1.0, []byte{2}) || jsop.Less(2.0, []byte{2}) || !jsop.Greater([]byte{7}, 6.0) || jsop.Less(0.0, []byte{1, 2}) {
		t.Error("a []byte compared with a number")
	}
	if got := jsop.IndexOf("a1,2", "s.indexOf", []byte{1, 2}); got != 1.0 {
		t.Errorf(`"a1,2".indexOf([]byte{1, 2}) = %v`, got)
	}
}

// TestSlicesThatHoldThemselves checks the string of a Go slice that holds itself: "" where it meets itself, as an
// *Array's (which the recording has).
func TestSlicesThatHoldThemselves(t *testing.T) {
	self := make([]any, 3)
	self[0], self[1], self[2] = 1.0, self, 2.0
	if got := jsop.Add(self, ""); got != "1,,2" {
		t.Errorf(`a slice that holds itself + "" = %q`, got)
	}
	// The same array twice, one after the other, is joined twice: only an array inside itself is "".
	inner := []any{"a", "b"}
	if got := jsop.Add([]any{inner, inner}, ""); got != "a,b,a,b" {
		t.Errorf(`an array twice in an array + "" = %q`, got)
	}
	if got := jsop.IndexOf("x1,,2", "s.indexOf", self); got != 1.0 {
		t.Errorf(`"x1,,2".indexOf(a slice that holds itself) = %v`, got)
	}
	// A slice of another length at the same address is another array (as it is to internal/js's Same): one that holds
	// its own first element only does not hold itself.
	whole := []any{"a", nil}
	whole[1] = whole[:1]
	if got := jsop.Add(whole, ""); got != "a,a" {
		t.Errorf(`a slice that holds a shorter slice of itself + "" = %q`, got)
	}
}

// TestIndexOfClosures checks that indexOf finds each Go closure of one func literal at its own index: each is a
// function of its own, as each evaluation of a JavaScript function expression is.
func TestIndexOfClosures(t *testing.T) {
	var fns []any
	for i := 0; i < 3; i++ {
		fns = append(fns, func() int { return i })
	}
	for i, f := range fns {
		if got := jsop.IndexOf(jsvalue.NewArray(fns...), "a.indexOf", f); got != float64(i) {
			t.Errorf("the index of closure %d: %v", i, got)
		}
		if got := jsop.IndexOf(fns, "a.indexOf", f); got != float64(i) {
			t.Errorf("the index of closure %d in a Go slice: %v", i, got)
		}
	}
}

// TestParallelReads reads the properties an object inherits from Object.prototype in parallel (run with -race):
// internal/js makes the value of each when it is first read, in a map without a lock, and jsop reads them all when
// the program starts so that no goroutine writes that map later.
func TestParallelReads(t *testing.T) {
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			object := jsvalue.NewObject()
			for name := range js.ObjectPrototypeNames {
				if jsvalue.TypeOf(jsop.Get(object, name)) != "function" {
					t.Errorf("%s of an object is no function", name)
				}
			}
		}()
	}
	wg.Wait()
}
