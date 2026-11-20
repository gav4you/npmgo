package js

import (
	"math"
	"math/big"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

// The values of the equality matrices, in the order of their rows and columns: undefined, null, true, false, 0, -0, 1,
// 2, NaN, Infinity, "", "0", "1", " 1 ", "1.0", "a", "true", "0x10", 16, 0n, 1n, 16n, "1,2", "[object Object]", {}, [], [1],
// [1,2], "null", "undefined", "NaN".
func equalityValues() []any {
	return []any{
		jsvalue.Undefined{}, nil, true, false, 0.0, math.Copysign(0, -1), 1.0, 2.0, math.NaN(), math.Inf(1), "", "0", "1", " 1 ", "1.0",
		"a", "true", "0x10", 16.0, big.NewInt(0), big.NewInt(1), big.NewInt(16), "1,2", "[object Object]", &jsvalue.Object{},
		jsvalue.NewArray(), jsvalue.NewArray(1.0), jsvalue.NewArray(1.0, 2.0), "null", "undefined", "NaN",
	}
}

// The matrices are Node v25.9.0's a == b, a === b and Object.is(a, b) for every pair of the values (row a, column b).
var (
	looseMatrix = []string{
		"1100000000000000000000000000000",
		"1100000000000000000000000000000",
		"0010001000001110000010000010000",
		"0001110000110000000100000100000",
		"0001110000110000000100000100000",
		"0001110000110000000100000100000",
		"0010001000001110000010000010000",
		"0000000100000000000000000000000",
		"0000000000000000000000000000000",
		"0000000001000000000000000000000",
		"0001110000100000000100000100000",
		"0001110000010000000100000000000",
		"0010001000001000000010000010000",
		"0010001000000100000010000000000",
		"0010001000000010000000000000000",
		"0000000000000001000000000000000",
		"0000000000000000100000000000000",
		"0000000000000000011001000000000",
		"0000000000000000011001000000000",
		"0001110000110000000100000100000",
		"0010001000001100000010000010000",
		"0000000000000000011001000000000",
		"0000000000000000000000100001000",
		"0000000000000000000000011000000",
		"0000000000000000000000011000000",
		"0001110000100000000100000100000",
		"0010001000001000000010000010000",
		"0000000000000000000000100001000",
		"0000000000000000000000000000100",
		"0000000000000000000000000000010",
		"0000000000000000000000000000001",
	}
	strictMatrix = []string{
		"1000000000000000000000000000000",
		"0100000000000000000000000000000",
		"0010000000000000000000000000000",
		"0001000000000000000000000000000",
		"0000110000000000000000000000000",
		"0000110000000000000000000000000",
		"0000001000000000000000000000000",
		"0000000100000000000000000000000",
		"0000000000000000000000000000000",
		"0000000001000000000000000000000",
		"0000000000100000000000000000000",
		"0000000000010000000000000000000",
		"0000000000001000000000000000000",
		"0000000000000100000000000000000",
		"0000000000000010000000000000000",
		"0000000000000001000000000000000",
		"0000000000000000100000000000000",
		"0000000000000000010000000000000",
		"0000000000000000001000000000000",
		"0000000000000000000100000000000",
		"0000000000000000000010000000000",
		"0000000000000000000001000000000",
		"0000000000000000000000100000000",
		"0000000000000000000000010000000",
		"0000000000000000000000001000000",
		"0000000000000000000000000100000",
		"0000000000000000000000000010000",
		"0000000000000000000000000001000",
		"0000000000000000000000000000100",
		"0000000000000000000000000000010",
		"0000000000000000000000000000001",
	}
	isMatrix = []string{
		"1000000000000000000000000000000",
		"0100000000000000000000000000000",
		"0010000000000000000000000000000",
		"0001000000000000000000000000000",
		"0000100000000000000000000000000",
		"0000010000000000000000000000000",
		"0000001000000000000000000000000",
		"0000000100000000000000000000000",
		"0000000010000000000000000000000",
		"0000000001000000000000000000000",
		"0000000000100000000000000000000",
		"0000000000010000000000000000000",
		"0000000000001000000000000000000",
		"0000000000000100000000000000000",
		"0000000000000010000000000000000",
		"0000000000000001000000000000000",
		"0000000000000000100000000000000",
		"0000000000000000010000000000000",
		"0000000000000000001000000000000",
		"0000000000000000000100000000000",
		"0000000000000000000010000000000",
		"0000000000000000000001000000000",
		"0000000000000000000000100000000",
		"0000000000000000000000010000000",
		"0000000000000000000000001000000",
		"0000000000000000000000000100000",
		"0000000000000000000000000010000",
		"0000000000000000000000000001000",
		"0000000000000000000000000000100",
		"0000000000000000000000000000010",
		"0000000000000000000000000000001",
	}
)

func TestEquality(t *testing.T) {
	vals := equalityValues()
	for _, m := range []struct {
		name   string
		matrix []string
		f      func(a, b any) bool
	}{{"==", looseMatrix, Loose}, {"===", strictMatrix, Same}, {"Object.is", isMatrix, Is}} {
		if len(m.matrix) != len(vals) {
			t.Fatalf("%s: %d rows for %d values", m.name, len(m.matrix), len(vals))
		}
		for i, a := range vals {
			for j, b := range vals {
				if got, want := m.f(a, b), m.matrix[i][j] == '1'; got != want {
					t.Errorf("%s of values %d and %d (%v, %v): %v, want %v", m.name, i, j, a, b, got, want)
				}
			}
		}
	}
}

// A function is the same as itself only: each evaluation of a function literal that captures variables is a new
// function, as each evaluation of a JavaScript function expression is.
func TestFunctionIdentity(t *testing.T) {
	make := func(n int) func() int { return func() int { return n } }
	f, g := make(1), make(2)
	for _, eq := range []func(a, b any) bool{Same, Loose, Is} {
		if !eq(f, f) || eq(f, g) {
			t.Errorf("a closure must equal itself and no other closure of its literal")
		}
	}
	if Identity(f) == Identity(g) || Identity(f) != Identity(f) {
		t.Errorf("Identity must tell two closures apart")
	}
}

// The messages are Node v25.9.0's for [1].map(value).
func TestNotCallable(t *testing.T) {
	long := ""
	for i := 0; i < 101; i++ {
		long += "y"
	}
	for _, c := range []struct {
		v    any
		want string
	}{
		{jsvalue.Undefined{}, "undefined is not a function"},
		{nil, "object null is not a function"},
		{5.0, "number 5 is not a function"},
		{math.Copysign(0, -1), "number 0 is not a function"},
		{math.NaN(), "number NaN is not a function"},
		{1e21, "number 1e+21 is not a function"},
		{"str", `string "str" is not a function`},
		{"a\"b\n", "string \"a\"b\n\" is not a function"},
		{long[:100], `string "` + long[:100] + `" is not a function`},
		{long, `string "` + long[:100] + `<...>" is not a function`},
		{"\U0001F600\U0001F600", "string \"\U0001F600\U0001F600\" is not a function"},
		{true, "boolean true is not a function"},
		{false, "boolean false is not a function"},
		{&jsvalue.Object{}, "object is not a function"},
		{jsvalue.NewArray(), "object is not a function"},
		{jsvalue.NewSymbol("s"), "symbol is not a function"},
		{big.NewInt(10), "bigint is not a function"},
	} {
		if got := NotCallable(c.v).Message; got != c.want {
			t.Errorf("NotCallable(%v) = %q, want %q", c.v, got, c.want)
		}
	}
}

// A function's length is the number of parameters it declares (a variadic parameter is a rest parameter and does
// not count); any other property of a Go func reads undefined.
func TestFunctionLength(t *testing.T) {
	for _, c := range []struct {
		f    any
		want float64
	}{
		{func() {}, 0},
		{func(a any) any { return a }, 1},
		{func(a, b any, c string) {}, 3},
		{func(args ...any) {}, 0},
		{func(a any, rest ...any) {}, 1},
	} {
		if got := Get(c.f, "length"); !Same(got, c.want) {
			t.Errorf("length of %T = %v, want %v", c.f, got, c.want)
		}
	}
	if got := Get(func() {}, "name"); !IsUndefined(got) {
		t.Errorf("another property of a Go func reads %v", got)
	}
}
