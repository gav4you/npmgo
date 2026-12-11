// Copyright (c) 2018 Terkel Gjervig Nielsen. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from sisteransi 1.0.5 (src/index.js).

// Package sisteransi is a Go translation of the npm package sisteransi@1.0.5 (https://github.com/terkelg/sisteransi):
// ANSI escape codes that move the cursor, scroll and erase. The original copyright notice and MIT license are preserved
// in LICENSE.
//
// The package has one build (src/index.js), which every export condition loads. Its module is {cursor, scroll, erase,
// beep}: Cursor, Scroll, Erase and Beep here, each object's strings as fields and its functions as methods.
//
// The functions take any value, as the original's do: a count or a coordinate is put into the code by a template
// literal (its string, so 2.5 gives "2.5", "x" "x" and a symbol V8's TypeError), x + 1 is JavaScript's + (a string
// coordinate is concatenated: "3" gives "31"), -x is JavaScript's negation (a BigInt stays one), x < 0 and x > 0 are
// JavaScript's comparisons, and a count of a repeated code is read by String.prototype.repeat, with its RangeErrors. A
// count left out, or undefined, is 1, as the original's default parameters give.
package sisteransi

import (
	"math"
	"math/big"
	"strings"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// TypeError is JavaScript's TypeError, which the functions panic with where V8 throws one.
	TypeError = jsvalue.TypeError
	// RangeError is JavaScript's RangeError, which the repeated codes panic with for a count that
	// String.prototype.repeat refuses.
	RangeError = jsvalue.RangeError
)

const (
	esc = "\x1B"
	csi = esc + "["
	// Beep is beep.
	Beep = "\u0007"
)

// CursorCodes is the type of Cursor.
type CursorCodes struct {
	Left, Hide, Show, Save, Restore string
}

// ScrollCodes is the type of Scroll.
type ScrollCodes struct{}

// EraseCodes is the type of Erase.
type EraseCodes struct {
	Screen, Line, LineEnd, LineStart string
}

var (
	// Cursor is cursor.
	Cursor = CursorCodes{
		Left:    csi + "G",
		Hide:    csi + "?25l",
		Show:    csi + "?25h",
		Save:    esc + "7",
		Restore: esc + "8",
	}
	// Scroll is scroll.
	Scroll = ScrollCodes{}
	// Erase is erase.
	Erase = EraseCodes{
		Screen:    csi + "2J",
		Line:      csi + "2K",
		LineEnd:   csi + "K",
		LineStart: csi + "1K",
	}
)

// template is ${v} in a template literal: ToString(v).
func template(v any) string { return jsvalue.ToString(v) }

// count is a parameter `count = 1`: its value, or 1 when it is left out or undefined.
func count(c []any) any {
	if len(c) == 0 || jsvalue.IsUndefined(c[0]) {
		return 1.0
	}
	return c[0]
}

// To is cursor.to(x, y).
func (CursorCodes) To(x, y any) string {
	if !jsvalue.Truthy(y) {
		return csi + template(jsop.Add(x, 1.0)) + "G"
	}
	return csi + template(jsop.Add(y, 1.0)) + ";" + template(jsop.Add(x, 1.0)) + "H"
}

// Move is cursor.move(x, y).
func (CursorCodes) Move(x, y any) string {
	ret := ""

	if jsop.Less(x, 0.0) {
		ret += csi + template(negate(x)) + "D"
	} else if jsop.Greater(x, 0.0) {
		ret += csi + template(x) + "C"
	}

	if jsop.Less(y, 0.0) {
		ret += csi + template(negate(y)) + "A"
	} else if jsop.Greater(y, 0.0) {
		ret += csi + template(y) + "B"
	}

	return ret
}

// Up is cursor.up(count = 1).
func (CursorCodes) Up(c ...any) string { return csi + template(count(c)) + "A" }

// Down is cursor.down(count = 1).
func (CursorCodes) Down(c ...any) string { return csi + template(count(c)) + "B" }

// Forward is cursor.forward(count = 1).
func (CursorCodes) Forward(c ...any) string { return csi + template(count(c)) + "C" }

// Backward is cursor.backward(count = 1).
func (CursorCodes) Backward(c ...any) string { return csi + template(count(c)) + "D" }

// NextLine is cursor.nextLine(count = 1).
func (CursorCodes) NextLine(c ...any) string { return repeat(csi+"E", count(c)) }

// PrevLine is cursor.prevLine(count = 1).
func (CursorCodes) PrevLine(c ...any) string { return repeat(csi+"F", count(c)) }

// Up is scroll.up(count = 1).
func (ScrollCodes) Up(c ...any) string { return repeat(csi+"S", count(c)) }

// Down is scroll.down(count = 1).
func (ScrollCodes) Down(c ...any) string { return repeat(csi+"T", count(c)) }

// Up is erase.up(count = 1).
func (EraseCodes) Up(c ...any) string { return repeat(csi+"1J", count(c)) }

// Down is erase.down(count = 1).
func (EraseCodes) Down(c ...any) string { return repeat(csi+"J", count(c)) }

// Lines is erase.lines(count), called on erase.
func (e EraseCodes) Lines(count any) string { return Lines(e, count) }

// Lines is erase.lines called with any this (erase.lines.call(this, count)): it reads this.line, as JavaScript reads
// it, for each line (an EraseCodes' Line is its own line, whatever a program set it to; a this of no object throws
// V8's TypeError at the read, when count asks for a line).
func Lines(this any, count any) string {
	if c, ok := count.(float64); ok {
		if l, ok := eraseLine(this); ok {
			return eraseLines(l, c)
		}
	}
	var clear strings.Builder
	units := 0
	for i := 0.0; jsop.Less(i, count); i++ {
		l := line(this)
		var next any = ""
		if jsop.Less(i, minusOne(count)) {
			next = Cursor.Up()
		}
		part := jsop.Add(l, next).(string)
		// clear += part, which throws V8's RangeError past its longest string
		if units += jsvalue.Len16(part); float64(units) > maxStringLength {
			panic(&RangeError{Message: "Invalid string length"})
		}
		clear.WriteString(part)
	}
	if jsvalue.Truthy(count) {
		// clear += cursor.left
		if float64(units+jsvalue.Len16(Cursor.Left)) > maxStringLength {
			panic(&RangeError{Message: "Invalid string length"})
		}
		clear.WriteString(Cursor.Left)
	}
	return clear.String()
}

// eraseLine is this.line of an erase (an EraseCodes, or a pointer to one): a read with no effect, of a string.
func eraseLine(this any) (string, bool) {
	switch e := this.(type) {
	case EraseCodes:
		return e.Line, true
	case *EraseCodes:
		if e != nil {
			return e.Line, true
		}
	}
	return "", false
}

// eraseLines is the loop of Lines for an erase whose line is line and a number count, which it runs at once:
// ceil(count) lines when count is above 0 (none for NaN), each but the last followed by cursor.up(), then cursor.left
// for a count that is not 0 or NaN, and the RangeError of the concatenation where the result would be longer than V8's
// longest string (an infinite count's, after 2^29 units, as the loop reaches it).
func eraseLines(line string, count float64) string {
	n := 0.0
	if count > 0 {
		n = math.Ceil(count)
	}
	up := Cursor.Up()
	left := count != 0 && !math.IsNaN(count)
	units := 0.0
	if n > 0 {
		units = (n-1)*float64(jsvalue.Len16(line)+jsvalue.Len16(up)) + float64(jsvalue.Len16(line))
	}
	if left {
		units += float64(jsvalue.Len16(Cursor.Left))
	}
	if units > maxStringLength {
		panic(&RangeError{Message: "Invalid string length"})
	}
	var clear strings.Builder
	for i := 0.0; i < n; i++ {
		clear.WriteString(line)
		if i < count-1 {
			clear.WriteString(up)
		}
	}
	if left {
		clear.WriteString(Cursor.Left)
	}
	return clear.String()
}

// line is this.line.
func line(this any) any {
	if e, ok := this.(EraseCodes); ok {
		return e.Line
	}
	if e, ok := this.(*EraseCodes); ok && e != nil {
		return e.Line
	}
	return jsop.Get(this, "line")
}

// numeric is ToNumeric(v): a float64, or a *big.Int for a BigInt; a symbol throws V8's TypeError.
func numeric(v any) any {
	if b, ok := v.(*big.Int); ok && b != nil {
		return b
	}
	return jsvalue.ToNumber(v)
}

// negate is -v.
func negate(v any) any {
	switch n := numeric(v).(type) {
	case *big.Int:
		return new(big.Int).Neg(n)
	default:
		return -n.(float64)
	}
}

// minusOne is count - 1.
func minusOne(v any) any {
	switch n := numeric(v).(type) {
	case *big.Int:
		panic(js.TypeError("Cannot mix BigInt and other types, use explicit conversions"))
	default:
		return n.(float64) - 1
	}
}

// maxStringLength is V8's String::kMaxLength on 64-bit platforms: 2^29 - 24 UTF-16 code units (a variable only so
// that the tests can reach the limit with less memory).
var maxStringLength float64 = 1<<29 - 24

// countText is the count as V8 writes it in its RangeError (Object::NoSideEffectsToString): a primitive by its string,
// but an array as "[object Array]" and a typed array as "[object Int8Array]", not by the string that made it a number
// ("x".repeat([-1]) is "Invalid count value: [object Array]").
func countText(count any) string {
	if t, ok := count.(*jsvalue.TypedArray); ok && t != nil {
		return "[object " + t.Kind().String() + "]"
	}
	if jsvalue.IsArray(count) {
		return "[object Array]"
	}
	return jsvalue.ToString(count)
}

// repeat is s.repeat(count), String.prototype.repeat as V8 runs it: count is read by ToIntegerOrInfinity (a BigInt or
// a symbol throws V8's TypeError), a negative or infinite count throws "Invalid count value", and a result longer than
// V8's longest string "Invalid string length".
func repeat(s string, count any) string {
	f := jsvalue.ToNumber(count)
	n := math.Trunc(f)
	if math.IsNaN(f) {
		n = 0
	}
	if n < 0 || math.IsInf(n, 1) {
		panic(&RangeError{Message: "Invalid count value: " + countText(count)})
	}
	if n == 0 || s == "" {
		return ""
	}
	if n*float64(jsvalue.Len16(s)) > maxStringLength {
		panic(&RangeError{Message: "Invalid string length"})
	}
	return strings.Repeat(s, int(n))
}
