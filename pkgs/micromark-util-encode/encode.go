// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-util-encode 2.0.1 (index.js).

// Package micromarkutilencode is a Go translation of the npm package micromark-util-encode@2.0.1
// (https://github.com/micromark/micromark/tree/main/packages/micromark-util-encode): it encodes the characters that
// have a special meaning in HTML. The original copyright notice and MIT license are preserved in LICENSE.
//
// The package has one build (index.js), which every export condition loads.
package micromarkutilencode

import "strings"

// characterReferences maps each dangerous character to the name of its character reference.
var characterReferences = map[byte]string{'"': "quot", '&': "amp", '<': "lt", '>': "gt"}

// Encode encodes only the dangerous HTML characters.
//
// This ensures that certain characters which have special meaning in HTML are dealt with. Technically, we can skip
// `>` and `"` in many cases, but CM includes them.
//
// The original is value.replace(/["&<>]/g, replace): each `"`, `&`, `<` and `>` becomes `&quot;`, `&amp;`, `&lt;` or
// `&gt;`, and everything else is kept. The four are ASCII, which no byte of a multi-byte UTF-8 sequence is, so the
// bytes of value are read one by one, and a byte that is not valid UTF-8 is kept too.
func Encode(value string) string {
	var b strings.Builder
	start := 0
	for i := 0; i < len(value); i++ {
		name, ok := characterReferences[value[i]]
		if !ok {
			continue
		}
		b.WriteString(value[start:i])
		b.WriteString("&" + name + ";")
		start = i + 1
	}
	if start == 0 {
		return value
	}
	b.WriteString(value[start:])
	return b.String()
}
