// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-util-decode-numeric-character-reference 2.0.2
// (dev/index.js, whose compiled form is index.js).

// Package micromarkutildecodenumericcharacterreference is a Go translation of the npm package
// micromark-util-decode-numeric-character-reference@2.0.2
// (https://github.com/micromark/micromark/tree/main/packages/micromark-util-decode-numeric-character-reference): it
// turns the number of a numeric character reference into a character. The original copyright notice and MIT license
// are preserved in LICENSE.
//
// The package's "development" export condition (dev/index.js) and its default one (index.js) answer the same, and
// the parity test records both. They differ only for a program that assigns to micromark-util-symbol's codes or
// values: like dev/index.js, DecodeNumericCharacterReference reads symbol.Codes and symbol.Values when it runs, so such
// an assignment changes it, as it changes the development build; the default build has the numbers and the string
// inlined and does not change (the parity test records that for both builds too).
package micromarkutildecodenumericcharacterreference

import (
	"math"

	"github.com/gav4you/npmgo/internal/jsnum"
	"github.com/gav4you/npmgo/internal/jsvalue"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// RangeError is JavaScript's RangeError, which DecodeNumericCharacterReference panics with where the original throws
// one: String.fromCodePoint's "Invalid code point NaN", when parseInt finds no number (see
// DecodeNumericCharacterReference).
type RangeError = jsvalue.RangeError

// DecodeNumericCharacterReference turns the number (in string form as either hexa- or plain decimal) coming from a
// numeric character reference into a character.
//
// Sort of like `String.fromCodePoint(Number.parseInt(value, base))`, but makes non-characters and control characters
// safe.
//
// value is read as Number.parseInt reads it (leading white space, a sign, the digits of base, and before them a 0x
// that base 16 skips and that makes base 0 read hexadecimal digits), and base is converted as parseInt converts its
// radix (ToInt32, with 0 meaning 10). Then a C0 control character other than tab, line feed, form feed and carriage
// return, DEL and the C1 controls, a surrogate, a noncharacter, a negative number and one above U+10FFFF become
// values.replacementCharacter (U+FFFD). NaN, which parseInt gives when value holds no digit of base, and whatever
// value holds when base, converted, is neither 0 nor from 2 to 36, passes every one of those tests and reaches
// String.fromCodePoint, which throws: the port panics with that *RangeError. (Once a program has assigned
// micromark-util-symbol's codes.ht, a negative number can pass the tests too, and the RangeError then names it.)
//
// micromark passes 10 and 16. In a base that is neither 10 nor a power of two, an integer past 2^53 is read rounded
// to nearest here, where V8 accumulates a rounding error (see jsnum.ParseIntRadix; ECMAScript allows an approximation
// there). Every such number is replaced as above, so the difference shows only once a program has assigned codes.ht.
func DecodeNumericCharacterReference(value string, base float64) string {
	code := jsnum.ParseIntRadix(value, int(jsnum.ToInt32(base)))

	if
	// C0 except for HT, LF, FF, CR, space.
	code < symbol.Codes.Ht.Value() ||
		micromarkutiltypes.Num(code) == symbol.Codes.Vt ||
		(code > symbol.Codes.Cr.Value() && code < symbol.Codes.Space.Value()) ||
		// Control character (DEL) of C0, and C1 controls.
		(code > symbol.Codes.Tilde.Value() && code < 160) ||
		// Lone high surrogates and low surrogates.
		(code > 55_295 && code < 57_344) ||
		// Noncharacters.
		(code > 64_975 && code < 65_008) ||
		jsnum.ToInt32(code)&65_535 == 65_535 ||
		jsnum.ToInt32(code)&65_535 == 65_534 ||
		// Out of range
		code > 1_114_111 {
		return symbol.Values.ReplacementCharacter
	}

	return fromCodePoint(code)
}

// fromCodePoint is String.fromCodePoint(code): the character, or JavaScript's RangeError for a number that is not an
// integer from 0 to 0x10FFFF. (A surrogate, which a Go string cannot hold alone, never gets here: the tests above
// replace every one.)
func fromCodePoint(code float64) string {
	if !(code >= 0 && code <= 0x10FFFF) || code != math.Trunc(code) {
		panic(&RangeError{Message: "Invalid code point " + jsnum.String(code)})
	}
	return string(rune(code))
}
