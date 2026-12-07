// Copyright (c) Sindre Sorhus <sindresorhus@gmail.com> (sindresorhus.com). MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from is-fullwidth-code-point 3.0.0 (index.js).

// Package isfullwidthcodepoint is a Go translation of the npm package is-fullwidth-code-point@3.0.0
// (https://github.com/sindresorhus/is-fullwidth-code-point): whether the character of a code point is fullwidth. The
// original copyright notice and MIT license are preserved in LICENSE.
//
// The package has one build (index.js), which every export condition loads; its module is the function, with itself as
// `default`.
package isfullwidthcodepoint

import (
	"math"
	"math/big"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// Undefined is JavaScript's undefined.
	Undefined = jsvalue.Undefined
	// TypeError is JavaScript's TypeError, which IsFullwidthCodePoint panics with where V8 throws one.
	TypeError = jsvalue.TypeError
)

// operand is a value compared with the number constants of the original by <= and >=: a number, or a BigInt, which
// JavaScript compares with a number by their mathematical values.
type operand struct {
	f   float64
	big *big.Int
}

// toOperand is ToPrimitive and then ToNumeric of a relational comparison's operand (the other being a number): a
// string is made a number, a symbol panics with V8's TypeError, and an object is converted by its string (internal/js's
// model).
func toOperand(v any) operand {
	if b, ok := v.(*big.Int); ok && b != nil {
		return operand{big: b}
	}
	switch v.(type) {
	case string, bool, nil, Undefined, jsvalue.Symbol:
		return operand{f: jsvalue.ToNumber(v)}
	}
	if jsvalue.IsNumber(v) {
		return operand{f: jsvalue.Float(v)}
	}
	return operand{f: jsvalue.StringToNumber(jsvalue.ToString(v))}
}

// cmp compares x with the number c: -1, 0 or 1, and false when x is NaN (the comparison is undefined, which <= and >=
// make false).
func (x operand) cmp(c float64) (int, bool) {
	if x.big != nil {
		return x.big.Cmp(big.NewInt(int64(c))), true
	}
	if math.IsNaN(x.f) {
		return 0, false
	}
	switch {
	case x.f < c:
		return -1, true
	case x.f > c:
		return 1, true
	}
	return 0, true
}

// ge is codePoint >= c, le codePoint <= c and atLeast c <= codePoint, for the operand of codePoint (each converts it
// again in the original; the conversions of the model's values have no side effects).
func (x operand) ge(c float64) bool { r, ok := x.cmp(c); return ok && r >= 0 }
func (x operand) le(c float64) bool { r, ok := x.cmp(c); return ok && r <= 0 }

// is is codePoint === c: a number equal to c (a BigInt or a string is never strictly equal to a number).
func is(v any, c float64) bool { return jsvalue.IsNumber(v) && jsvalue.Float(v) == c }

// IsFullwidthCodePoint is the original's isFullwidthCodePoint(codePoint): whether codePoint is in one of the
// fullwidth ranges of Unicode's EastAsianWidth.txt that the original lists. A number NaN is false; any other value is
// compared as JavaScript's <= and >= compare it with a number (a numeric string as its number, a BigInt by its value, a
// symbol panics with V8's TypeError), and === 0x2329, === 0x232A and !== 0x303F are strict.
func IsFullwidthCodePoint(codePoint any) bool {
	if jsvalue.IsNumber(codePoint) && math.IsNaN(jsvalue.Float(codePoint)) {
		return false
	}

	x := toOperand(codePoint)

	// Code points are derived from:
	// http://www.unix.org/Public/UNIDATA/EastAsianWidth.txt
	if x.ge(0x1100) && (x.le(0x115F) || // Hangul Jamo
		is(codePoint, 0x2329) || // LEFT-POINTING ANGLE BRACKET
		is(codePoint, 0x232A) || // RIGHT-POINTING ANGLE BRACKET
		// CJK Radicals Supplement .. Enclosed CJK Letters and Months
		(x.ge(0x2E80) && x.le(0x3247) && !is(codePoint, 0x303F)) ||
		// Enclosed CJK Letters and Months .. CJK Unified Ideographs Extension A
		(x.ge(0x3250) && x.le(0x4DBF)) ||
		// CJK Unified Ideographs .. Yi Radicals
		(x.ge(0x4E00) && x.le(0xA4C6)) ||
		// Hangul Jamo Extended-A
		(x.ge(0xA960) && x.le(0xA97C)) ||
		// Hangul Syllables
		(x.ge(0xAC00) && x.le(0xD7A3)) ||
		// CJK Compatibility Ideographs
		(x.ge(0xF900) && x.le(0xFAFF)) ||
		// Vertical Forms
		(x.ge(0xFE10) && x.le(0xFE19)) ||
		// CJK Compatibility Forms .. Small Form Variants
		(x.ge(0xFE30) && x.le(0xFE6B)) ||
		// Halfwidth and Fullwidth Forms
		(x.ge(0xFF01) && x.le(0xFF60)) ||
		(x.ge(0xFFE0) && x.le(0xFFE6)) ||
		// Kana Supplement
		(x.ge(0x1B000) && x.le(0x1B001)) ||
		// Enclosed Ideographic Supplement
		(x.ge(0x1F200) && x.le(0x1F251)) ||
		// CJK Unified Ideographs Extension B .. Tertiary Ideographic Plane
		(x.ge(0x20000) && x.le(0x3FFFD))) {
		return true
	}

	return false
}
