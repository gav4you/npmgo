// natural-compare 1.4.0, by Lauri Rooden (https://github.com/litejs/natural-compare-lite). The package ships no
// licence file; its package.json declares the MIT licence, and its index.js carries this notice:
//
//	/*
//	 * @version    1.4.0
//	 * @date       2015-10-26
//	 * @stability  3 - Stable
//	 * @author     Lauri Rooden (https://github.com/litejs/natural-compare-lite)
//	 * @license    MIT License
//	 */
//
// Translated to Go by the npmgo contributors from natural-compare 1.4.0 (index.js).

// Package naturalcompare is a Go translation of the npm package natural-compare@1.4.0
// (https://github.com/litejs/natural-compare-lite): it compares strings that mix letters and numbers in the order a
// person would sort them ("a2" before "a10"). The package has no licence file; the notice of its index.js is kept at
// the top of this file.
//
// The package has one build (index.js), which every export condition loads; its module is the function (the original
// assigns it to String.naturalCompare instead only where module.exports cannot be assigned, which Node never does).
//
// The original reads String.alphabet, a property of the global String constructor, at each call: an alphabet whose
// characters sort before all others, in its order. Alphabet stands for it (undefined by default, as in Node); it is
// read at each call, as the original reads it, and is any value: a string or an array is searched with indexOf (an
// object's own indexOf is called), and a value that is no alphabet works as the original's arithmetic makes it work.
// Where the original never returns, neither does the port: for a falsy alphabet other than undefined and NaN (null,
// "", 0, false), and for two strings that differ by a run of a string alphabet's first character at the end (the end
// of a string reads as that character, as indexOf("") is 0). Alphabet is a variable of the process, as String.alphabet
// is a property of the process's String: set it before the calls that use it, not while other goroutines compare.
//
// The strings are read by their UTF-16 code units, as the original reads them (charAt, charCodeAt, slice). A code unit
// that is half of a surrogate pair is the character U+FFFD when it is looked up in an alphabet (a Go string cannot hold
// it alone), so an alphabet that holds astral characters does not find their halves, as the original does.
package naturalcompare

import (
	"unicode/utf16"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// TypeError is JavaScript's TypeError, which NaturalCompare panics with where V8 throws one.
type TypeError = jsvalue.TypeError

// Alphabet is String.alphabet (undefined unless it is set).
var Alphabet any = jsvalue.Undefined{}

// NaturalCompare is the module, naturalCompare(a, b): -1, 0 or 1 as a sorts before, with or after b. Each is read as a
// string ("" + a).
func NaturalCompare(a, b any) float64 {
	var i int
	var codeA any
	var codeB any = 1.0
	posA, posB := 0, 0
	alphabet := Alphabet

	var getCode func(str []uint16, pos int, code any) any
	getCode = func(str []uint16, pos int, code any) any {
		if jsvalue.Truthy(code) {
			for i = pos; ; i++ {
				code = getCode(str, i, nil)
				if !(jsop.Less(code, 76.0) && jsop.Greater(code, 65.0)) {
					break
				}
			}
			return jsvalue.ToNumber(slice(str, pos-1, i))
		}
		if jsvalue.Truthy(alphabet) {
			code = jsop.IndexOf(alphabet, "alphabet.indexOf", charAt(str, pos))
		} else {
			code = alphabet
		}
		if jsop.Greater(code, -1.0) {
			return jsop.Add(code, 76.0)
		}
		c := charCodeAt(str, pos)
		switch {
		case c < 45 || c > 127:
			return c
		case c < 46:
			return 65.0 // -
		case c < 48:
			return c - 1
		case c < 58:
			return c + 18 // 0-9
		case c < 65:
			return c - 11
		case c < 91:
			return c + 11 // A-Z
		case c < 97:
			return c - 37
		case c < 123:
			return c + 5 // a-z
		}
		return c - 63
	}

	sa, sb := jsvalue.ToString(a), jsvalue.ToString(b)
	if sa != sb {
		ua, ub := units(sa), units(sb)
		for jsvalue.Truthy(codeB) {
			codeA = getCode(ua, posA, nil)
			posA++
			codeB = getCode(ub, posB, nil)
			posB++

			if jsop.Less(codeA, 76.0) && jsop.Less(codeB, 76.0) && jsop.Greater(codeA, 66.0) && jsop.Greater(codeB, 66.0) {
				codeA = getCode(ua, posA, float64(posA))
				posA = i
				codeB = getCode(ub, posB, float64(posA))
				posB = i
			}

			if !js.Loose(codeA, codeB) {
				if jsop.Less(codeA, codeB) {
					return -1
				}
				return 1
			}
		}
	}
	return 0
}

// units are the UTF-16 code units of s.
func units(s string) []uint16 { return utf16.Encode([]rune(s)) }

// charAt is str.charAt(pos): the code unit at pos as a string, or "" past the end.
func charAt(str []uint16, pos int) string {
	if pos < 0 || pos >= len(str) {
		return ""
	}
	return string(utf16.Decode(str[pos : pos+1]))
}

// charCodeAt is str.charCodeAt(pos) || 0: the code unit at pos, or 0 past the end (where charCodeAt gives NaN).
func charCodeAt(str []uint16, pos int) float64 {
	if pos < 0 || pos >= len(str) {
		return 0
	}
	return float64(str[pos])
}

// slice is str.slice(start, end) for 0 <= start, start-1 >= -1 (a negative start counts from the end, as -1 does).
func slice(str []uint16, start, end int) string {
	n := len(str)
	if start < 0 {
		start = max(n+start, 0)
	}
	start = min(start, n)
	end = min(max(end, 0), n)
	if start >= end {
		return ""
	}
	return string(utf16.Decode(str[start:end]))
}
