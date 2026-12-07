// Copyright (c) Sindre Sorhus <sindresorhus@gmail.com> (https://sindresorhus.com). MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from strip-json-comments 3.1.1 (index.js).

// Package stripjsoncomments is a Go translation of the npm package strip-json-comments@3.1.1
// (https://github.com/sindresorhus/strip-json-comments): it removes // and /* */ comments from JSON, or replaces them
// with white space. The original copyright notice and MIT license are preserved in LICENSE.
//
// The package has one build (index.js), which every export condition loads.
//
// The string is read by its UTF-16 code units, as the original reads it (jsonString[i]); a comment replaced with
// white space keeps the line terminators and the other white space of JavaScript's \s and gives a space for every
// other code unit, so an astral character in a comment gives two spaces, as in the original. A byte that is not part
// of valid UTF-8 is one unit (U+FFFD). options is read as JavaScript reads it: its whitespace (a host object's through
// its Get), with V8's TypeError for null.
package stripjsoncomments

import (
	"unicode/utf16"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// TypeError is JavaScript's TypeError, which StripJSONComments panics with where the original throws one.
type TypeError = jsvalue.TypeError

// comment kinds: insideComment is false, singleComment or multiComment.
const (
	none = iota
	singleComment
	multiComment
)

// stripWithoutWhitespace is the original's () => "": nothing.
func stripWithoutWhitespace(string []uint16, start, end int) []uint16 { return nil }

// stripWithWhitespace is (string, start, end) => string.slice(start, end).replace(/\S/g, ' '); end -1 is no end.
func stripWithWhitespace(string []uint16, start, end int) []uint16 {
	if end < 0 || end > len(string) {
		end = len(string)
	}
	out := make([]uint16, 0, end-start)
	for _, u := range string[start:end] {
		if isSpace(u) {
			out = append(out, u)
		} else {
			out = append(out, ' ')
		}
	}
	return out
}

// isSpace is /\s/ on one code unit: JavaScript's WhiteSpace and LineTerminator.
func isSpace(u uint16) bool {
	switch u {
	case '\t', '\n', '\v', '\f', '\r', ' ', 0x00A0, 0x1680, 0x2028, 0x2029, 0x202F, 0x205F, 0x3000, 0xFEFF:
		return true
	}
	return u >= 0x2000 && u <= 0x200A
}

// isEscaped reports whether the quote at quotePosition follows an odd number of backslashes.
func isEscaped(jsonString []uint16, quotePosition int) bool {
	index := quotePosition - 1
	backslashCount := 0

	for index >= 0 && jsonString[index] == '\\' {
		index--
		backslashCount++
	}

	return backslashCount%2 != 0
}

// pair reports whether the units at i and i+1 are a then b (currentCharacter + nextCharacter === a + b; past the end
// nextCharacter is undefined, and the sum ends in "undefined").
func pair(s []uint16, i int, a, b uint16) bool {
	return s[i] == a && i+1 < len(s) && s[i+1] == b
}

// StripJSONComments is the module, stripJsonComments(jsonString, options = {}).
func StripJSONComments(jsonString any, options ...any) string {
	str, ok := jsonString.(string)
	if !ok {
		panic(&TypeError{Message: "Expected argument `jsonString` to be a `string`, got `" + js.TypeOf(jsonString) + "`"})
	}
	var opts any = jsvalue.NewObject()
	if len(options) > 0 && !jsvalue.IsUndefined(options[0]) {
		opts = options[0]
	}

	strip := stripWithWhitespace
	if js.Same(jsop.Get(opts, "whitespace"), false) {
		strip = stripWithoutWhitespace
	}

	s := utf16.Encode([]rune(str))
	insideString := false
	insideComment := none
	offset := 0
	result := []uint16{}

	for i := 0; i < len(s); i++ {
		currentCharacter := s[i]

		if insideComment == none && currentCharacter == '"' {
			escaped := isEscaped(s, i)
			if !escaped {
				insideString = !insideString
			}
		}

		if insideString {
			continue
		}

		if insideComment == none && pair(s, i, '/', '/') {
			result = append(result, s[offset:i]...)
			offset = i
			insideComment = singleComment
			i++
		} else if insideComment == singleComment && pair(s, i, '\r', '\n') {
			i++
			insideComment = none
			result = append(result, strip(s, offset, i)...)
			offset = i
			continue
		} else if insideComment == singleComment && currentCharacter == '\n' {
			insideComment = none
			result = append(result, strip(s, offset, i)...)
			offset = i
		} else if insideComment == none && pair(s, i, '/', '*') {
			result = append(result, s[offset:i]...)
			offset = i
			insideComment = multiComment
			i++
			continue
		} else if insideComment == multiComment && pair(s, i, '*', '/') {
			i++
			insideComment = none
			result = append(result, strip(s, offset, i+1)...)
			offset = i + 1
			continue
		}
	}

	if insideComment != none {
		result = append(result, strip(s[offset:], 0, -1)...)
	} else {
		result = append(result, s[offset:]...)
	}
	return string(utf16.Decode(result))
}
