package micromarkutilchunked

import (
	"math"
	"reflect"
	"testing"
	"time"

	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// TestArrayRef checks Splice and Push on a JavaScript array of the model through its Ref: every holder of the *Array
// sees the change.
func TestArrayRef(t *testing.T) {
	a := micromarkutiltypes.NewArray(1, 2, 3)
	holder := a
	Splice(a.Ref(), 1, 1, &[]any{"x", "y"})
	if got := holder.Items(); !reflect.DeepEqual(got, []any{1, "x", "y", 3}) {
		t.Errorf("after Splice the array is %v", got)
	}
	empty := micromarkutiltypes.NewArray()
	items := micromarkutiltypes.NewArray("z")
	if got := Push(empty.Ref(), items.Ref()); got != items.Ref() || empty.Len() != 0 {
		t.Errorf("Push onto an empty array returned another array, or changed it")
	}
	if got := Push(a.Ref(), items.Ref()); got != a.Ref() || !reflect.DeepEqual(a.Items(), []any{1, "x", "y", 3, "z"}) {
		t.Errorf("Push returned another array, or the array is %v", a.Items())
	}
}

// TestExtremeIndices checks that indices near the ends of an int, which JavaScript reads as huge numbers, are clamped
// without overflowing: math.MaxInt and math.MinInt are ±Infinity, and other huge ints are as huge.
func TestExtremeIndices(t *testing.T) {
	for _, c := range []struct {
		start, remove int
		want          []int
	}{
		{math.MaxInt, math.MaxInt, []int{1, 2, 3, 9}},
		{math.MaxInt - 1, 1, []int{1, 2, 3, 9}},
		{math.MinInt, math.MaxInt, []int{9}},
		{math.MinInt + 1, 1, []int{9, 2, 3}},
		{-3, math.MaxInt - 1, []int{9}},
		{1, math.MinInt, []int{1, 9, 2, 3}},
		{1, math.MinInt + 1, []int{1, 9, 2, 3}},
	} {
		list := []int{1, 2, 3}
		Splice(&list, c.start, c.remove, &[]int{9})
		if !reflect.DeepEqual(list, c.want) {
			t.Errorf("Splice(%d, %d) gives %v, want %v", c.start, c.remove, list, c.want)
		}
	}
}

// TestChunkSizeZero checks the half of a chunk size of 0 or below that returns. The development build, which the port
// follows, inserts in chunks of constants.v8MaxSafeChunkSize: with a size that is not positive its loop over the
// chunks never ends, in the original as here, unless there is nothing to insert, when the loop never starts and only
// the removal is made.
func TestChunkSizeZero(t *testing.T) {
	old := symbol.Constants.V8MaxSafeChunkSize
	defer func() { symbol.Constants.V8MaxSafeChunkSize = old }()
	for _, size := range []float64{0, -1, math.Inf(-1)} {
		symbol.Constants.V8MaxSafeChunkSize = size
		done := make(chan []int, 1)
		go func() {
			list := []int{1, 2, 3}
			Splice(&list, 1, 1, &[]int{})
			done <- *Push(&list, &[]int{})
		}()
		select {
		case got := <-done:
			if !reflect.DeepEqual(got, []int{1, 3}) {
				t.Errorf("with a chunk size of %v, Splice(1, 1) of no items gives %v, want [1 3]", size, got)
			}
		case <-time.After(10 * time.Second):
			t.Fatalf("with a chunk size of %v, an insertion of no items did not return", size)
		}
	}
}
