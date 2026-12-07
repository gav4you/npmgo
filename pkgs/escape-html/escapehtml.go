// Copyright (c) 2012-2013 TJ Holowaychuk, Copyright (c) 2015 Andreas Lubbe, Copyright (c) 2015 Tiancheng "Timothy"
// Gu. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from escape-html 1.0.3 (index.js).

// Package escapehtml is a Go translation of the npm package escape-html@1.0.3
// (https://github.com/component/escape-html): it escapes the characters of a string that are special in HTML. The
// original copyright notice and MIT license are preserved in LICENSE.
//
// The package has one build (index.js), which every export condition loads.
package escapehtml

import (
	"regexp"

	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// Undefined is JavaScript's undefined.
	Undefined = jsvalue.Undefined
	// TypeError is JavaScript's TypeError, which EscapeHtml panics with where V8 throws one.
	TypeError = jsvalue.TypeError
)

// matchHtmlRegExp is the original's /["'&<>]/: five ASCII characters, the same in Go's regexp.
var matchHtmlRegExp = regexp.MustCompile(`["'&<>]`)

// EscapeHtml is the original's escapeHtml(string): the string of value (the empty string plus value: a symbol panics
// with V8's TypeError), with each ", &, ', < and > replaced by &quot;, &amp;, &#39;, &lt; and &gt;.
//
// The original walks the string's UTF-16 code units from the first match; the five characters are ASCII, so the port
// walks its bytes, which finds them at the same characters and copies everything else as it is (a byte that is not
// part of valid UTF-8 too).
func EscapeHtml(value any) string {
	str := jsop.Add("", value).(string)
	match := matchHtmlRegExp.FindStringIndex(str)

	if match == nil {
		return str
	}

	var escape string
	html := ""
	index := 0
	lastIndex := 0

	for index = match[0]; index < len(str); index++ {
		switch str[index] {
		case 34: // "
			escape = "&quot;"
		case 38: // &
			escape = "&amp;"
		case 39: // '
			escape = "&#39;"
		case 60: // <
			escape = "&lt;"
		case 62: // >
			escape = "&gt;"
		default:
			continue
		}

		if lastIndex != index {
			html += str[lastIndex:index]
		}

		lastIndex = index + 1
		html += escape
	}

	if lastIndex != index {
		return html + str[lastIndex:index]
	}
	return html
}
