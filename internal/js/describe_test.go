package js

import (
	"strings"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

// TestDescribeLongSymbol checks Describe and the in operator's TypeError against V8 (Node v25.9.0, probe1 of the
// shared-code fixes of 2026-12-06): a symbol whose description is longer than 128 UTF-16 code units is written as its
// first 56 and its last 56 with "...<omitted>..." between them, cut at a code unit (a lone surrogate there is U+FFFD
// in Go); 128 units and a string of any length are written whole. Before, Describe wrote every symbol whole.
func TestDescribeLongSymbol(t *testing.T) {
	a := strings.Repeat
	smile := "\U0001F600"
	for _, c := range []struct {
		name        string
		description string
		want        string
	}{
		{"128 units", a("a", 128), "Symbol(" + a("a", 128) + ")"},
		{"129 units", a("a", 129), "Symbol(" + a("a", 56) + "...<omitted>..." + a("a", 56) + ")"},
		{"distinct ends", a("b", 10) + a("c", 110) + a("d", 10),
			"Symbol(" + a("b", 10) + a("c", 46) + "...<omitted>..." + a("c", 46) + a("d", 10) + ")"},
		{"a cut inside an astral character at the start", "a" + a(smile, 70),
			"Symbol(a" + a(smile, 27) + "�...<omitted>..." + a(smile, 28) + ")"},
		{"a cut inside an astral character at the end", a(smile, 70) + "a",
			"Symbol(" + a(smile, 28) + "...<omitted>...�" + a(smile, 27) + "a)"},
		{"200 non-ASCII units", a("é", 200), "Symbol(" + a("é", 56) + "...<omitted>..." + a("é", 56) + ")"},
		{"empty", "", "Symbol()"},
	} {
		symbol := jsvalue.NewSymbol(c.description)
		if got := Describe(symbol); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
		func() {
			defer func() {
				want := "Cannot use 'in' operator to search for 'x' in " + c.want
				if err, ok := recover().(*jsvalue.TypeError); !ok || err.Message != want {
					t.Errorf("%s: in operator %v", c.name, err)
				}
			}()
			Has(symbol, "x")
		}()
	}
	if got := Describe(a("q", 200)); got != a("q", 200) {
		t.Errorf("a long string: %q", got)
	}
	if got := jsvalue.String(jsvalue.NewSymbol(a("a", 129))); got != "Symbol("+a("a", 129)+")" {
		t.Errorf("String of a long symbol is shortened: %q", got)
	}
}
