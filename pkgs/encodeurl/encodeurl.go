// Copyright (c) 2016 Douglas Christopher Wilson. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from encodeurl 2.0.0 (index.js).

// Package encodeurl is a Go translation of the npm package encodeurl@2.0.0 (https://github.com/pillarjs/encodeurl):
// it percent-encodes the characters of a URL that are no URL code points, leaving valid percent-encodings as they
// are. The original copyright notice and MIT license are preserved in LICENSE.
//
// The package has one build (index.js), which every export condition loads.
//
// Strings: a JavaScript string can hold a lone surrogate, which the original replaces with U+FFFD before it encodes;
// a Go string cannot hold one. A byte of the Go string that is not part of valid UTF-8 is read as one U+FFFD (as
// jsvalue.Len16 reads it), so it is encoded as %EF%BF%BD, as the original encodes a lone surrogate.
package encodeurl

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

// encodeCharsRegexp is ENCODE_CHARS_REGEXP. Its classes match one UTF-16 code unit in JavaScript and one character
// here; the two halves of an astral character are both in the negated class, so a run that holds one holds both, and
// the runs are the same.
var encodeCharsRegexp = regexp.MustCompile(`(?:[^\x21\x23-\x3B\x3D\x3F-\x5F\x61-\x7A\x7C\x7E]|%(?:[^0-9A-Fa-f]|[0-9A-Fa-f][^0-9A-Fa-f]|$))+`)

// EncodeUrl is the module, encodeUrl(url): String(url), its unmatched surrogates replaced with U+FFFD (here: its
// bytes that are not part of valid UTF-8), and each run of characters that are no URL code points, or a % that begins
// no valid percent-encoding, encoded by encodeURI.
func EncodeUrl(url any) string {
	str := jsvalue.String(url)
	// .replace(UNMATCHED_SURROGATE_PAIR_REGEXP, UNMATCHED_SURROGATE_PAIR_REPLACE)
	str = replaceInvalid(str)
	// .replace(ENCODE_CHARS_REGEXP, encodeURI)
	return encodeCharsRegexp.ReplaceAllStringFunc(str, encodeURI)
}

// replaceInvalid replaces each byte of s that is not part of valid UTF-8 with U+FFFD.
func replaceInvalid(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			b.WriteString("�")
		} else {
			b.WriteString(s[i : i+size])
		}
		i += size
	}
	return b.String()
}

// encodeURI is the global encodeURI(s) of a string with no lone surrogate: every character but the unreserved and
// reserved ones and # written as the percent-encoding of its UTF-8 bytes, in upper case.
func encodeURI(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 0x80 && (c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' ||
			strings.IndexByte("-_.!~*'();/?:@&=+$,#", c) >= 0) {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&15])
	}
	return b.String()
}
