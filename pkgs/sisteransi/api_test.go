package sisteransi

import (
	"errors"
	"strings"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

func panicOf(f func()) (r any) {
	defer func() { r = recover() }()
	f()
	return nil
}

// TestLinesLength checks the RangeError of the concatenation in the loop of Lines for a this that is not erase (the
// limit lowered, so that it is reached with little memory), and in the loop of erase itself.
func TestLinesLength(t *testing.T) {
	saved := maxStringLength
	defer func() { maxStringLength = saved }()
	maxStringLength = 100
	this := jsvalue.NewObject("line", strings.Repeat("x", 30))
	if got := Lines(this, 3.0); jsvalue.Len16(got) != 30*3+2*len(Cursor.Up())+len(Cursor.Left) {
		t.Errorf("3 lines: %q", got)
	}
	var re *RangeError
	if r := panicOf(func() { Lines(this, 4.0) }); !errors.As(asError(r), &re) || re.Message != "Invalid string length" {
		t.Errorf("4 lines: %v", r)
	}
	if r := panicOf(func() { Lines(Erase, 30.0) }); !errors.As(asError(r), &re) {
		t.Errorf("erase, 30 lines: %v", r)
	}
	if got := Lines(&Erase, 2.0); got != Erase.Line+Cursor.Up()+Erase.Line+Cursor.Left {
		t.Errorf("*EraseCodes: %q", got)
	}
}

func asError(r any) error {
	if e, ok := r.(error); ok {
		return e
	}
	return nil
}

// TestEraseLinesFast checks the loop of erase against the general loop on numbers of every kind.
func TestEraseLinesFast(t *testing.T) {
	this := jsvalue.NewObject("line", Erase.Line)
	for _, c := range []float64{0, 1, 2, 2.5, 3, -1, 0.5} {
		if a, b := Lines(Erase, c), Lines(this, c); a != b {
			t.Errorf("%v: %q, general %q", c, a, b)
		}
	}
}
