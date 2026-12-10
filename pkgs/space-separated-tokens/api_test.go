package spaceseparatedtokens

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

// TestTypedArray joins a typed array that only Go builds (%TypedArray%.prototype.join).
func TestTypedArray(t *testing.T) {
	values := jsvalue.NewTypedArray(jsvalue.Int8Array, jsvalue.NewArrayBuffer([]byte{1, 2, 3}), 0)
	if got := Stringify(values); got != "1 2 3" {
		t.Errorf("got %q", got)
	}
}
