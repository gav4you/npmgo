package micromarkutilencode

import (
	"reflect"
	"testing"

	"github.com/gav4you/npmgo/internal/micromarkspec"
)

// TestParity checks Encode against the recording of parity/oracle_micromark_util.cjs: the original module's exports,
// and encode of the cases' strings and of 3,000 seeded pseudo-random ones.
func TestParity(t *testing.T) {
	e, _ := micromarkspec.Load(t)
	e.CheckVersion(t, "micromark-util-encode", "2.0.1")
	if got, want := e.Exports["micromark-util-encode"], [][2]string{{"encode", "function"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("the original exports %v, want %v (Encode here)", got, want)
	}
	for _, p := range e.Encode {
		if got := micromarkspec.Call(func() any { return Encode(p.Input) }); !micromarkspec.Same(got, p.Outcome) {
			t.Errorf("Encode(%q) = %v, want %v", p.Input, got, p.Outcome)
		}
	}
	if len(e.Encode) < 3000 {
		t.Errorf("%d strings recorded", len(e.Encode))
	}
}
