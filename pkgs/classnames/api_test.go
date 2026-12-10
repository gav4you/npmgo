package classnames

import (
	"testing"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// inheriting is a host object whose toString is Object.prototype.toString (as a Proxy gives the one it inherits),
// which counts the reads of it.
type inheriting struct{ reads int }

func (h *inheriting) Get(key string) any {
	if key == "toString" {
		h.reads++
		return js.Get(jsvalue.NewObject(), "toString")
	}
	return jsvalue.Undefined{}
}

func (h *inheriting) Keys() []string { return nil }

// TestToStringReadOnce checks that an object whose toString is Object.prototype.toString has it read once: the
// original's `arg.toString !== Object.prototype.toString && ...` reads it again only when it differs.
func TestToStringReadOnce(t *testing.T) {
	h := &inheriting{}
	if got := ClassNames(h); got != "" || h.reads != 1 {
		t.Errorf("got %q after %d reads of toString, want \"\" after 1", got, h.reads)
	}
}
