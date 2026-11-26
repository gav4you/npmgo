// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-util-sanitize-uri 2.0.1 (dev/index.js, whose compiled
// form is index.js).

// Package micromarkutilsanitizeuri is a Go translation of the npm package micromark-util-sanitize-uri@2.0.1
// (https://github.com/micromark/micromark/tree/main/packages/micromark-util-sanitize-uri): it makes URLs safe to put
// in HTML. The original copyright notice and MIT license are preserved in LICENSE.
//
// The package's "development" export condition (dev/index.js) and its default one (index.js) answer the same, and
// the parity test records both. They differ only for a program that assigns to micromark-util-symbol's codes or
// values: like dev/index.js, NormalizeUri reads symbol.Codes and symbol.Values when it runs, so such an assignment
// changes it, as it changes the development build; the default build has the number and the string inlined and does
// not change (the parity test records that for both builds too).
package micromarkutilsanitizeuri

import (
	"math"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/gav4you/npmgo/internal/jsvalue"
	micromarkutilcharacter "github.com/gav4you/npmgo/pkgs/micromark-util-character"
	micromarkutilencode "github.com/gav4you/npmgo/pkgs/micromark-util-encode"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// SanitizeUri makes a value safe for injection as a URL.
//
// This encodes unsafe characters with percent-encoding and skips already encoded sequences (see `normalizeUri`).
// Further unsafe characters are encoded as character references (see `micromark-util-encode`).
//
// A regex of allowed protocols can be given, in which case the URL is sanitized. For example,
// `/^(https?|ircs?|mailto|xmpp)$/i` can be used for `a[href]`, or `/^https?$/i` for `img[src]` (this is what
// `github.com` allows). If the URL includes an unknown protocol (one not matched by `protocol`, such as a dangerous
// example, `javascript:`), the value is ignored.
//
// url is the original's string | null | undefined, which it reads as url || "": null and undefined are "" here.
// protocol is the original's RegExp | null | undefined, of which the original calls protocol.test, and nil stands
// for null and undefined. It is called at most once: with the part of the encoded value before its first colon, when
// the value has a colon and has no "/", "?" or "#" before it. That text is ASCII, since NormalizeUri has
// percent-encoded every other character (unless a program has assigned codes.percentSign a code above 127), so a
// *regexp.Regexp's MatchString answers as the JavaScript expression does, even one with Go's (?i), which, unlike
// JavaScript's i flag without the u flag, also folds U+017F with s and U+212A with k: neither reaches it. Any func
// serves, and it can keep state as a RegExp with the g or y flag keeps its lastIndex.
func SanitizeUri(url string, protocol func(string) bool) string {
	value := micromarkutilencode.Encode(NormalizeUri(url))

	if protocol == nil {
		return value
	}

	colon := strings.IndexByte(value, ':')
	questionMark := strings.IndexByte(value, '?')
	numberSign := strings.IndexByte(value, '#')
	slash := strings.IndexByte(value, '/')

	if
	// If there is no protocol, it’s relative.
	colon < 0 ||
		// If the first colon is after a `?`, `#`, or `/`, it’s not a protocol.
		(slash > -1 && colon > slash) ||
		(questionMark > -1 && colon > questionMark) ||
		(numberSign > -1 && colon > numberSign) ||
		// It is a protocol, it should be allowed.
		protocol(value[:colon]) {
		return value
	}

	return ""
}

// NormalizeUri normalizes a URL.
//
// Encode unsafe characters with percent-encoding, skipping already encoded sequences.
//
// The original walks the UTF-16 code units of value, and so does the port: a character above U+FFFF is two units (a
// surrogate pair), encoded together. A `%` followed by two ASCII letters or digits (not only hexadecimal ones) is
// kept with them; the ASCII characters outside [!#$&-;=?-Z_a-z~] and every other character are percent-encoded as
// encodeURIComponent encodes them. A byte that is not part of valid UTF-8, which no JavaScript string holds, is one
// unit, the U+FFFD it decodes to (as jsvalue.Len16 counts it), and is encoded as %EF%BF%BD; a lone surrogate, which a
// JavaScript string can hold and a Go string cannot, becomes values.replacementCharacter in the original (encoded as
// %EF%BF%BD too, unless a program assigned another value to it).
func NormalizeUri(value string) string {
	units, offsets := codeUnits(value)
	result := []string{}
	index := -1
	start := 0
	skip := 0

	for index++; index < len(units); index++ {
		code := float64(units[index])
		replace := ""

		if
		// A correct percent encoded value.
		micromarkutiltypes.Num(code) == symbol.Codes.PercentSign &&
			micromarkutilcharacter.AsciiAlphanumeric(unitAt(units, index+1)) &&
			micromarkutilcharacter.AsciiAlphanumeric(unitAt(units, index+2)) {
			skip = 2
		} else if code < 128 {
			// ASCII.
			if !uriSafe(units[index]) {
				replace = string(rune(units[index]))
			}
		} else if code > 55_295 && code < 57_344 {
			// Astral.
			next := unitAt(units, index+1).Value()

			if code < 56_320 && next > 56_319 && next < 57_344 {
				// A correct surrogate pair.
				replace = string(utf16.DecodeRune(rune(code), rune(next)))
				skip = 1
			} else {
				// Lone surrogate. (Not reached from a Go string: see the comment above.)
				replace = symbol.Values.ReplacementCharacter
			}
		} else {
			// Unicode.
			replace = string(rune(units[index]))
		}

		if replace != "" {
			result = append(result, value[offsets[start]:offsets[index]], encodeURIComponent(replace))
			start = index + skip + 1
		}

		if skip != 0 {
			index += skip
			skip = 0
		}
	}

	return strings.Join(result, "") + value[offsets[start]:]
}

// uriSafe is /[!#$&-;=?-Z_a-z~]/.test(String.fromCharCode(u)) for an ASCII code unit u.
func uriSafe(u uint16) bool {
	switch {
	case u == '!', u == '#', u == '$', '&' <= u && u <= ';', u == '=', '?' <= u && u <= 'Z', u == '_',
		'a' <= u && u <= 'z', u == '~':
		return true
	}
	return false
}

// encodeURIComponent is the global encodeURIComponent of one character. In JavaScript it throws a URIError for a
// string that is not well-formed, which the original can give it only after a program has assigned such a string to
// values.replacementCharacter. The port never gives it one (the lone-surrogate branch is not reached from a Go
// string), and would panic with the *jsvalue.URIError if it did.
func encodeURIComponent(s string) string {
	encoded, err := jsvalue.EncodeURIComponent(s)
	if err != nil {
		panic(err)
	}
	return encoded
}

// codeUnits returns the UTF-16 code units of s, as a JavaScript string holds it, and for each unit the offset in s of
// the character it belongs to, with len(s) after the last unit. A character above U+FFFF is two units, which both
// have its offset (the second is never where a slice starts or ends: the loop takes the pair as one); a byte that is
// not part of valid UTF-8 is one unit, U+FFFD.
func codeUnits(s string) ([]uint16, []int) {
	units := make([]uint16, 0, len(s))
	offsets := make([]int, 0, len(s)+1)
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r > 0xFFFF {
			high, low := utf16.EncodeRune(r)
			units = append(units, uint16(high), uint16(low))
			offsets = append(offsets, i, i)
		} else {
			units = append(units, uint16(r))
			offsets = append(offsets, i)
		}
		i += size
	}
	return units, append(offsets, len(s))
}

// unitAt is value.charCodeAt(i) as a Code: the unit, or NaN past the end.
func unitAt(units []uint16, i int) micromarkutiltypes.Code {
	if i < len(units) {
		return micromarkutiltypes.Num(float64(units[i]))
	}
	return micromarkutiltypes.Num(math.NaN())
}
