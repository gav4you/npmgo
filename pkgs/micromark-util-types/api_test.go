package micromarkutiltypes

import (
	"math"
	"testing"
)

// TestCodeEquality checks that == on Codes is JavaScript's === on number | null.
func TestCodeEquality(t *testing.T) {
	negZero := math.Copysign(0, -1)
	for _, c := range []struct {
		name string
		a, b Code
		want bool
	}{
		{"null === null", Null, Null, true},
		{"null === 0", Null, Num(0), false},
		{"null === -0", Null, Num(negZero), false},
		{"0 === -0", Num(0), Num(negZero), true},
		{"NaN === NaN", Num(math.NaN()), Num(math.NaN()), false},
		{"null === NaN", Null, Num(math.NaN()), false},
		{"32 === 32", Num(32), Num(32), true},
		{"-5 === -4", Num(-5), Num(-4), false},
		{"Infinity === Infinity", Num(math.Inf(1)), Num(math.Inf(1)), true},
		{"zero Code === 0", Code{}, Num(0), true},
	} {
		if got := c.a == c.b; got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

func TestCodeAccessors(t *testing.T) {
	if !Null.IsNull() || Num(0).IsNull() || (Code{}).IsNull() || Num(math.NaN()).IsNull() {
		t.Error("IsNull is wrong")
	}
	// ToNumber(null) is +0.
	if v := Null.Value(); v != 0 || math.Signbit(v) {
		t.Errorf("Null.Value() = %v, want +0", v)
	}
	if v := Num(math.Copysign(0, -1)).Value(); v != 0 || !math.Signbit(v) {
		t.Errorf("Num(-0).Value() = %v, want -0", v)
	}
	if v := Num(-5.5).Value(); v != -5.5 {
		t.Errorf("Num(-5.5).Value() = %v", v)
	}
	if v := Num(math.NaN()).Value(); !math.IsNaN(v) {
		t.Errorf("Num(NaN).Value() = %v", v)
	}
}
