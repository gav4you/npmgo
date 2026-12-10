package objectassign

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// TestNullSources checks that sources that are null to the model (nil pointers and a nil slice of the kinds whose
// keys the functions list) are skipped, as null is.
func TestNullSources(t *testing.T) {
	for name, assign := range map[string]func(any, ...any) any{"ObjectAssign": ObjectAssign, "Ponyfill": Ponyfill} {
		target := jsvalue.NewObject("a", 1.0)
		got := assign(target, (*jsfunc.Func)(nil), (*jsvalue.Object)(nil), []byte(nil), jsvalue.NewObject("b", 2.0))
		if got != target || len(target.Keys()) != 2 || target.Get("b") != 2.0 {
			t.Errorf("%s: got the keys %v", name, target.Keys())
		}
	}
}
