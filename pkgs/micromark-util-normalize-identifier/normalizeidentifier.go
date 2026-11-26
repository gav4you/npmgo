// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-util-normalize-identifier 2.0.1 (dev/index.js, whose
// compiled form is index.js).

// Package micromarkutilnormalizeidentifier is a Go translation of the npm package
// micromark-util-normalize-identifier@2.0.1
// (https://github.com/micromark/micromark/tree/main/packages/micromark-util-normalize-identifier): it normalizes the
// identifiers of references and definitions. The original copyright notice and MIT license are preserved in
// LICENSE.
//
// The package's "development" export condition (dev/index.js) and its default one (index.js) answer the same, and
// the parity test records both. They differ only for a program that assigns to micromark-util-symbol's values: like
// dev/index.js, NormalizeIdentifier reads symbol.Values.Space when it runs, so such an assignment changes it, as it
// changes the development build; the default build has the string inlined and does not change (the parity test
// records that for both builds too).
package micromarkutilnormalizeidentifier

import (
	"strings"

	"github.com/gav4you/npmgo/internal/jsvalue"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
)

// NormalizeIdentifier normalizes an identifier (as found in references, definitions).
//
// Collapses markdown whitespace, trim, and then lower- and uppercase.
//
// Some characters are considered “uppercase”, such as U+03F4 (`ϴ`), but if their lowercase counterpart (U+03B8
// (`θ`)) is uppercased will result in a different uppercase character (U+0398 (`Θ`)). So, to get a canonical form, we
// perform both lower- and uppercase.
//
// Using uppercase last makes sure keys will never interact with default prototypal values (such as `constructor`):
// nothing in the prototype of `Object` is uppercase.
//
// Each run of tabs, line feeds, carriage returns and spaces becomes values.space (a space), a space at the start and
// one at the end are removed, and the case mappings are JavaScript's toLowerCase and toUpperCase: the full,
// locale-independent mappings of Node's ICU (Unicode 17.0), so ß becomes SS and İ becomes I followed by U+0307
// (jsvalue.ToLowerCase and jsvalue.ToUpperCase).
func NormalizeIdentifier(value string) string {
	// Collapse markdown whitespace.
	value = collapse(value, symbol.Values.Space)
	// Trim.
	value = trim(value)
	// Some characters are considered “uppercase”, but if their lowercase counterpart is uppercased will result in a
	// different uppercase character. Hence, to get that form, we perform both lower- and uppercase. Upper case makes
	// sure keys will not interact with default prototypal methods: no method is uppercase.
	return jsvalue.ToUpperCase(jsvalue.ToLowerCase(value))
}

// collapse is value.replace(/[\t\n\r ]+/g, space): each run of the four characters becomes space.
func collapse(value, space string) string {
	var b strings.Builder
	start := 0
	replaced := false
	for i := 0; i < len(value); {
		if !markdownWhitespace(value[i]) {
			i++
			continue
		}
		end := i + 1
		for end < len(value) && markdownWhitespace(value[end]) {
			end++
		}
		b.WriteString(value[start:i])
		b.WriteString(space)
		start, i, replaced = end, end, true
	}
	if !replaced {
		return value
	}
	b.WriteString(value[start:])
	return b.String()
}

// markdownWhitespace reports whether c is in the class [\t\n\r ].
func markdownWhitespace(c byte) bool { return c == '\t' || c == '\n' || c == '\r' || c == ' ' }

// trim is value.replace(/^ | $/g, ""): a space at the start and a space at the end are removed. The two matches do
// not overlap, so a value that is one space loses it once (and is then empty).
func trim(value string) string {
	start, end := 0, len(value)
	if end > 0 && value[0] == ' ' {
		start = 1
	}
	if end > start && value[end-1] == ' ' {
		end--
	}
	return value[start:end]
}
