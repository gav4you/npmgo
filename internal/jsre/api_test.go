package jsre

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

// TestNotModelled checks the panics for the flags i, m, u and v, for a backreference, for a lookbehind, for a named
// group and for a group of modifiers: an Error that names what is not modelled, not V8's SyntaxError (V8 accepts them).
func TestNotModelled(t *testing.T) {
	const flags = "jsre: the flags i, m, u and v are not modelled"
	for _, c := range [][3]string{
		{"a", "i", flags}, {"a", "m", flags}, {"a", "u", flags}, {"a", "v", flags},
		{"(a)\\1", "", "jsre: a backreference is not modelled"},
		{"(?<=a)b", "", "jsre: a lookbehind is not modelled"},
		{"(?<!a)b", "g", "jsre: a lookbehind is not modelled"},
		{"x(?<n>a)", "", "jsre: a named group is not modelled"},
		{"(?<", "", "jsre: a named group is not modelled"},
		{"(?i:a)", "", "jsre: a group of modifiers is not modelled"},
		{"(?-s:.)", "s", "jsre: a group of modifiers is not modelled"},
		{"(?m-i:^a)", "", "jsre: a group of modifiers is not modelled"},
	} {
		func() {
			defer func() {
				if e, ok := recover().(*jsvalue.Error); !ok || e.Message != c[2] {
					t.Errorf("%v: got %v", c, e)
				}
			}()
			Compile(c[0], c[1])
		}()
	}
}

// TestInvalidGroup checks that a group V8 does not know is still its SyntaxError.
func TestInvalidGroup(t *testing.T) {
	defer func() {
		if e, ok := recover().(*SyntaxError); !ok || e.Message != "Invalid regular expression: /(?a)/: Invalid group" {
			t.Errorf("got %v", e)
		}
	}()
	Compile("(?a)", "")
}
