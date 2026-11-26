// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-util-decode-string 2.0.1 (dev/index.js, whose compiled
// form is index.js).

// Package micromarkutildecodestring is a Go translation of the npm package micromark-util-decode-string@2.0.1
// (https://github.com/micromark/micromark/tree/main/packages/micromark-util-decode-string): it decodes the character
// escapes and character references of markdown strings. The original copyright notice and MIT license are preserved
// in LICENSE.
//
// The package's "development" export condition (dev/index.js) and its default one (index.js) answer the same, and
// the parity test records both. They differ only for a program that assigns to micromark-util-symbol's codes or
// constants: like dev/index.js, DecodeString reads symbol.Codes and symbol.Constants when it runs, so such an
// assignment changes it, as it changes the development build; the default build has the numbers inlined and does not
// change (the parity test records that for both builds too). Both builds read the table of
// decode-named-character-reference (character-entities' CharacterEntities) when they run.
package micromarkutildecodestring

import (
	"math"
	"regexp"
	"strings"

	decodenamed "github.com/gav4you/npmgo/pkgs/decode-named-character-reference"
	decodenumeric "github.com/gav4you/npmgo/pkgs/micromark-util-decode-numeric-character-reference"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// RangeError is JavaScript's RangeError, which DecodeString panics with where the original throws one (see
// DecodeString).
type RangeError = decodenumeric.RangeError

// characterEscapeOrReference is the original's
// /\\([!-/:-@[-`{-~])|&(#(?:\d{1,7}|x[\da-f]{1,6})|[\da-z]{1,31});/gi. The letters are written in both cases in place
// of the i flag: JavaScript's i flag without the u flag matches ASCII letters only, where Go's (?i) also matches
// U+017F for s and U+212A for k. Every atom is ASCII, so matching the UTF-8 bytes finds what matching the UTF-16
// units finds, and Go's leftmost-first matching chooses among the alternatives as JavaScript's backtracking does.
var characterEscapeOrReference = regexp.MustCompile("\\\\([!-/:-@\\[-`{-~])|&(#(?:[0-9]{1,7}|[xX][0-9A-Fa-f]{1,6})|[0-9A-Za-z]{1,31});")

// DecodeString decodes markdown strings (which occur in places such as fenced code info strings, destinations,
// labels, and titles).
//
// The “string” content type allows character escapes and -references. This decodes those.
//
// A backslash before ASCII punctuation is removed. A numeric reference (`&#` and 1 to 7 decimal digits, or `&#x` or
// `&#X` and 1 to 6 hexadecimal digits, then `;`) is decoded by micromark-util-decode-numeric-character-reference, and
// a named one (1 to 31 ASCII letters and digits, then `;`) by decode-named-character-reference when its table has the
// name (and maps it to a non-empty string); otherwise the text is kept. What the numeric decoding panics with passes
// through: no value the expression matches gives one, but a program that assigns to micromark-util-symbol's tables
// can make a named reference read as a numeric one with no digits, or have the digits read in a base that has none
// of them, which panics with a *RangeError.
func DecodeString(value string) string {
	matches := characterEscapeOrReference.FindAllStringSubmatchIndex(value, -1)
	if matches == nil {
		return value
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		b.WriteString(value[last:m[0]])
		b.WriteString(decode(value, m))
		last = m[1]
	}
	b.WriteString(value[last:])
	return b.String()
}

// decode is the original's decode($0, $1, $2) for the match m (the indices of the match and of its two groups in
// value; a group that did not take part, which in JavaScript is undefined, has index -1).
func decode(value string, m []int) string {
	if m[2] >= 0 {
		// Escape.
		return value[m[2]:m[3]] // $1, one character, is never ""
	}

	match, reference := value[m[0]:m[1]], value[m[4]:m[5]]

	// Reference.
	head := charCodeAt(reference, 0)

	if head == symbol.Codes.NumberSign {
		head := charCodeAt(reference, 1)
		hex := head == symbol.Codes.LowercaseX || head == symbol.Codes.UppercaseX
		if hex {
			return decodenumeric.DecodeNumericCharacterReference(reference[2:], symbol.Constants.NumericBaseHexadecimal)
		}
		return decodenumeric.DecodeNumericCharacterReference(reference[1:], symbol.Constants.NumericBaseDecimal)
	}

	// decodeNamedCharacterReference($2) || $0
	if characters, ok := decodenamed.DecodeNamedCharacterReference(reference); ok && characters != "" {
		return characters
	}
	return match
}

// charCodeAt is s.charCodeAt(i) for the ASCII text the expression matches (one unit per byte): the unit as a Code,
// or NaN past the end.
func charCodeAt(s string, i int) micromarkutiltypes.Code {
	if i < len(s) {
		return micromarkutiltypes.Num(float64(s[i]))
	}
	return micromarkutiltypes.Num(math.NaN())
}
