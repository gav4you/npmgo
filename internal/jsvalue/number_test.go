package jsvalue

import (
	"math"
	"testing"
)

// numbered is a function with a string of its own, as a JavaScript function with its own toString has one.
type numbered func()

func (numbered) String() string { return " 5 " }

// component is a value that typeof calls a function, with a string of its own.
type component struct{ text string }

func (component) JSTypeOf() string { return "function" }
func (c component) String() string { return c.text }

// TestNumberOfAFunction checks ToNumber of a function against V8 (Node v25.9.0). A function is an object, so its
// number is the number of its string: Number(function () {}) is NaN, its source text being no number, and Number(f)
// is 5 for a function f whose own toString returns " 5 " (f - 1 is 4, and f > 0). Before, every function was NaN,
// whatever its string, though ToString gave that string.
func TestNumberOfAFunction(t *testing.T) {
	var null numbered
	for _, c := range []struct {
		name string
		v    any
		want float64
	}{
		{"a func", func() {}, math.NaN()},
		{"a func with a string of its own", numbered(func() {}), 5},
		{"a nil func, which is null", null, 0},
		{"a function to typeof, its string a number", component{"7"}, 7},
		{"a function to typeof, its string empty", component{""}, 0},
		{"a function to typeof, its string no number", component{"x"}, math.NaN()},
	} {
		if got := ToNumber(c.v); got != c.want && !(math.IsNaN(got) && math.IsNaN(c.want)) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
		if !IsNull(c.v) && TypeOf(c.v) != "function" {
			t.Errorf("%s: typeof %s, not a function", c.name, TypeOf(c.v))
		}
	}
	if IsNaN(numbered(func() {})) || !IsNaN(func() {}) {
		t.Error("isNaN of a function is not that of its string")
	}
}
