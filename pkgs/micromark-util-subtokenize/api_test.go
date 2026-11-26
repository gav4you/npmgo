package micromarkutilsubtokenize

import (
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/gav4you/npmgo/internal/micromarkspec"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
)

// TestInitialCopied checks that the buffer copies its initial items, as the original's [...initial] does: a change to
// the buffer leaves the caller's slice as it was.
func TestInitialCopied(t *testing.T) {
	initial := []int{1, 2, 3}
	b := NewSpliceBuffer(initial)
	b.Splice(1, 1, []int{9, 9})
	b.SetCursor(0)
	if !reflect.DeepEqual(initial, []int{1, 2, 3}) {
		t.Errorf("the initial slice is %v after changes to the buffer", initial)
	}
	if got := b.Slice(0); !reflect.DeepEqual(got, []int{1, 9, 9, 3}) {
		t.Errorf("the buffer holds %v", got)
	}
}

// TestNewArrays checks that what Slice and Splice return are new arrays, as the original's slice, concat and splice
// make them: a later change to the buffer leaves them as they were, and a change to them leaves the buffer as it was.
// Each buffer is brought to a state in which a view of its storage would be written over in place.
func TestNewArrays(t *testing.T) {
	// A slice that ends before the cursor.
	b := NewSpliceBuffer([]int{1, 2, 3, 4, 5})
	before := b.Slice(0, 2)
	b.SetCursor(0)
	b.Splice(0, 0, []int{7, 8}) // stored where 1 and 2 were
	if !reflect.DeepEqual(before, []int{1, 2}) {
		t.Errorf("a slice before the cursor is %v after changes to the buffer, want [1 2]", before)
	}

	// A slice across the cursor.
	b = NewSpliceBuffer([]int{1, 2, 3, 4, 5})
	b.SetCursor(2)
	across := b.Slice(1)
	b.Splice(2, 0, []int{7, 8, 9}) // stored after 1 and 2, where Left has room
	if !reflect.DeepEqual(across, []int{2, 3, 4, 5}) {
		t.Errorf("a slice across the cursor is %v after changes to the buffer, want [2 3 4 5]", across)
	}

	// A slice after the cursor, and the items that Splice removes.
	b = NewSpliceBuffer([]int{1, 2, 3, 4, 5})
	b.SetCursor(0)
	after := b.Slice(1, 3)
	removed := b.Splice(0, 2, nil)
	b.Unshift(8) // stored where 2 was
	b.Unshift(9) // and where 1 was
	if !reflect.DeepEqual(after, []int{2, 3}) || !reflect.DeepEqual(removed, []int{1, 2}) {
		t.Errorf("a slice after the cursor and the removed items are %v and %v after changes to the buffer, want [2 3] and [1 2]",
			after, removed)
	}

	// The other way: writing to what was returned.
	b = NewSpliceBuffer([]int{1, 2, 3, 4, 5})
	b.SetCursor(2)
	returned := [][]int{b.Slice(0, 1), b.Slice(1), b.Slice(3), b.Slice(3, 5), b.Splice(2, 1, nil)}
	for _, list := range returned {
		for i := range list {
			list[i] = -1
		}
	}
	if got := b.Slice(0); !reflect.DeepEqual(got, []int{1, 2, 4, 5}) {
		t.Errorf("the buffer holds %v after writes to what Slice and Splice returned, want [1 2 4 5]", got)
	}
}

// TestChunkSizeZero checks the half of a chunk size of 0 or below that returns. The development build, which the port
// follows, pushes several items in chunks of constants.v8MaxSafeChunkSize: with a size that is not positive its loop
// over the chunks never ends, in the original as here, unless there is nothing to push, when the loop never starts.
func TestChunkSizeZero(t *testing.T) {
	old := symbol.Constants.V8MaxSafeChunkSize
	defer func() { symbol.Constants.V8MaxSafeChunkSize = old }()
	for _, size := range []float64{0, -1, math.Inf(-1)} {
		symbol.Constants.V8MaxSafeChunkSize = size
		done := make(chan []int, 1)
		go func() {
			b := NewSpliceBuffer([]int{1, 2, 3}) // the cursor is at the end: nothing below moves it
			b.PushMany([]int{})
			b.Splice(3, 0, []int{})
			b.Push(4)
			item, _ := b.Pop()
			done <- append(b.Slice(0), item)
		}()
		select {
		case got := <-done:
			if !reflect.DeepEqual(got, []int{1, 2, 3, 4}) {
				t.Errorf("with a chunk size of %v the buffer and the item popped are %v, want [1 2 3 4]", size, got)
			}
		case <-time.After(10 * time.Second):
			t.Fatalf("with a chunk size of %v, pushes of no items did not return", size)
		}
	}
}

// TestNeverReturns runs calls that never return, in the original as here, each in a process of its own that must still
// be running a moment later (micromarkspec.NeverReturns): with a chunk size of 0 or below, a push of an array of one
// item or more, and a move of the cursor, which pushes the items it moves.
func TestNeverReturns(t *testing.T) {
	sized := func(size float64, call func()) func() {
		return func() {
			symbol.Constants.V8MaxSafeChunkSize = size
			call()
		}
	}
	micromarkspec.NeverReturns(t, map[string]func(){
		"a chunk size of 0, PushMany of one item":  sized(0, func() { NewSpliceBuffer([]int{1, 2, 3}).PushMany([]int{4}) }),
		"a chunk size of -1, a move of the cursor": sized(-1, func() { NewSpliceBuffer([]int{1, 2, 3}).SetCursor(1) }),
	})
}
