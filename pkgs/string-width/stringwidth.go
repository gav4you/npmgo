// Copyright (c) Sindre Sorhus <sindresorhus@gmail.com> (sindresorhus.com). MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from string-width 4.2.3 (index.js).

// Package stringwidth is a Go translation of the npm package string-width@4.2.3
// (https://github.com/sindresorhus/string-width): the visual width of a string, the number of columns it takes in a
// terminal. The original copyright notice and MIT license are preserved in LICENSE.
//
// The package has one build (index.js), which every export condition loads; its module is the function, with itself
// as `default`. Its dependencies are pkgs/strip-ansi (strip-ansi@6.0.1), pkgs/is-fullwidth-code-point
// (is-fullwidth-code-point@3.0.0) and pkgs/emoji-regex (emoji-regex@8.0.0).
package stringwidth

import (
	"unicode/utf16"

	emojiregex "github.com/gav4you/npmgo/pkgs/emoji-regex"
	isfullwidthcodepoint "github.com/gav4you/npmgo/pkgs/is-fullwidth-code-point"
	stripansi "github.com/gav4you/npmgo/pkgs/strip-ansi"
)

// StringWidth is the original's stringWidth(string): 0 for anything but a non-empty string; otherwise, with the ANSI
// codes stripped (strip-ansi) and each emoji replaced by two spaces (emoji-regex), the sum over its code points
// (codePointAt over its UTF-16 code units: a pair is one code point, a lone surrogate itself) of 2 for a fullwidth one
// (is-fullwidth-code-point), 0 for a control character (up to U+001F, U+007F to U+009F) and a combining one (U+0300 to
// U+036F), and 1 for any other. The width is a float64, as the original's is a number.
//
// A Go string has no lone surrogates: a byte that is not part of valid UTF-8 is one code unit, U+FFFD, which is 1 wide,
// as a lone surrogate is.
func StringWidth(value any) float64 {
	str, ok := value.(string)
	if !ok || str == "" {
		return 0
	}

	str = stripansi.StripAnsi(str).(string)

	if str == "" {
		return 0
	}

	str = emojiregex.EmojiRegex().Regexp().ReplaceAllLiteralString(str, "  ")

	width := 0.0
	units := utf16.Encode([]rune(str))

	for i := 0; i < len(units); i++ {
		code := codePointAt(units, i)

		// Ignore control characters
		if code <= 0x1F || (code >= 0x7F && code <= 0x9F) {
			continue
		}

		// Ignore combining characters
		if code >= 0x300 && code <= 0x36F {
			continue
		}

		// Surrogates
		if code > 0xFFFF {
			i++
		}

		if isfullwidthcodepoint.IsFullwidthCodePoint(float64(code)) {
			width += 2
		} else {
			width++
		}
	}

	return width
}

// codePointAt is String.prototype.codePointAt(i) for an index inside the string: the code point of a pair that starts
// at i, or the unit at i.
func codePointAt(units []uint16, i int) int {
	first := int(units[i])
	if first >= 0xD800 && first <= 0xDBFF && i+1 < len(units) {
		second := int(units[i+1])
		if second >= 0xDC00 && second <= 0xDFFF {
			return (first-0xD800)*0x400 + second - 0xDC00 + 0x10000
		}
	}
	return first
}
