package micromarkutilsubtokenize

import (
	"reflect"
	"testing"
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
