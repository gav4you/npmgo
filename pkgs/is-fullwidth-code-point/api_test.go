package isfullwidthcodepoint

import (
	"math/big"
	"testing"
)

func TestGoValues(t *testing.T) {
	for _, c := range []struct {
		in   any
		want bool
	}{
		{0x4E00, true},
		{int32(0x3000), true},
		{uint8(65), false},
		{float32(0x2329), true},
		{big.NewInt(0x2329), false}, // === is strict
		{big.NewInt(0x4E00), true},
		{"19968", true},
		{[]any{19968.0}, true},
	} {
		if got := IsFullwidthCodePoint(c.in); got != c.want {
			t.Errorf("IsFullwidthCodePoint(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}
