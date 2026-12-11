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
	maxStringLength = 101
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

// TestLinesLeftLength checks the RangeError of the last concatenation, clear += cursor.left, where the lines fit V8's
// longest string and cursor.left after them does not: in the general loop and in the loop of erase.
func TestLinesLeftLength(t *testing.T) {
	saved := maxStringLength
	defer func() { maxStringLength = saved }()
	var re *RangeError
	// 3 lines of 30 and 2 of cursor.up() are 98 units; cursor.left makes 101
	maxStringLength = 100
	this := jsvalue.NewObject("line", strings.Repeat("x", 30))
	if r := panicOf(func() { Lines(this, 3.0) }); !errors.As(asError(r), &re) || re.Message != "Invalid string length" {
		t.Errorf("general loop: %v", r)
	}
	// 13 lines of erase.line and 12 of cursor.up() are 100 units; cursor.left makes 103
	if r := panicOf(func() { Lines(Erase, 13.0) }); !errors.As(asError(r), &re) || re.Message != "Invalid string length" {
		t.Errorf("erase: %v", r)
	}
	maxStringLength = 103
	if got := Lines(Erase, 13.0); len(got) != 103 {
		t.Errorf("erase, 13 lines: %d units", len(got))
	}
	// a count of 0 adds nothing, and a negative one only cursor.left
	maxStringLength = 2
	if got := Lines(Erase, 0.0); got != "" {
		t.Errorf("erase, 0 lines: %q", got)
	}
	if r := panicOf(func() { Lines(Erase, -1.0) }); !errors.As(asError(r), &re) {
		t.Errorf("erase, -1 lines: %v", r)
	}
}

// TestEraseOfAnotherLine checks that the loop of an erase reads the line of the erase it is called on (this.line), not
// the package's: a copy of Erase with another line, by value and by pointer, and the same through the general loop.
func TestEraseOfAnotherLine(t *testing.T) {
	e := Erase
	e.Line = "<line>"
	want := "<line>" + Cursor.Up() + "<line>" + Cursor.Left
	if got := e.Lines(2.0); got != want {
		t.Errorf("by value: %q", got)
	}
	if got := Lines(&e, 2.0); got != want {
		t.Errorf("by pointer: %q", got)
	}
	if got := Lines(e, "2"); got != want {
		t.Errorf("a string count (the general loop): %q", got)
	}
	if got := Erase.Lines(2.0); got != Erase.Line+Cursor.Up()+Erase.Line+Cursor.Left {
		t.Errorf("erase itself: %q", got)
	}
}

// TestCountText checks the count as V8's RangeError writes it for the values of Go alone: a typed array by its tag.
func TestCountText(t *testing.T) {
	view := jsvalue.NewTypedArray(jsvalue.Int8Array, jsvalue.NewArrayBuffer([]byte{0xFF}), 0)
	var re *RangeError
	if r := panicOf(func() { Scroll.Up(view) }); !errors.As(asError(r), &re) || re.Message != "Invalid count value: [object Int8Array]" {
		t.Errorf("Int8Array [-1]: %v", r)
	}
	if r := panicOf(func() { Scroll.Up([]any{-2.0}) }); !errors.As(asError(r), &re) || re.Message != "Invalid count value: [object Array]" {
		t.Errorf("[-2]: %v", r)
	}
}

// lineReads is a this whose line is read through its Get, which counts the reads.
type lineReads struct{ n *int }

func (h lineReads) Get(key string) any {
	if key == "line" {
		*h.n++
		return strings.Repeat("x", 30)
	}
	return jsvalue.Undefined{}
}

// TestLinesStopAtTheLength checks that the general loop throws at the concatenation that passes V8's longest string,
// not after the loop: a this that counts the reads of its line is read three times for a thousand lines of 30 units
// (each with the 4 of cursor.up()) where 101 fit.
func TestLinesStopAtTheLength(t *testing.T) {
	saved := maxStringLength
	defer func() { maxStringLength = saved }()
	maxStringLength = 101
	n := 0
	var re *RangeError
	if r := panicOf(func() { Lines(lineReads{&n}, 1000.0) }); !errors.As(asError(r), &re) || re.Message != "Invalid string length" {
		t.Errorf("1000 lines: %v", r)
	}
	if n != 3 {
		t.Errorf("this.line read %d times, want 3", n)
	}
}
