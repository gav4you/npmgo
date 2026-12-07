// Copyright (c) Sindre Sorhus <sindresorhus@gmail.com> (https://sindresorhus.com). MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from escape-string-regexp 4.0.0 (index.js).

// Package escapestringregexp is a Go translation of the npm package escape-string-regexp@4.0.0
// (https://github.com/sindresorhus/escape-string-regexp): it escapes the characters of a string that have a meaning in
// a regular expression. The original copyright notice and MIT license are preserved in LICENSE.
//
// The package has one build (index.js), which every export condition loads.
package escapestringregexp

import (
	"strings"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

// TypeError is JavaScript's TypeError, which EscapeStringRegexp panics with for a value that is no string.
type TypeError = jsvalue.TypeError

// EscapeStringRegexp is the module: string with each of | \ { } ( ) [ ] ^ $ + * ? . escaped with a backslash, and
// each - written \x2d. It panics with a TypeError "Expected a string" for a value that is no string.
func EscapeStringRegexp(value any) string {
	str, ok := value.(string)
	if !ok {
		panic(&TypeError{Message: "Expected a string"})
	}

	// .replace(/[|\\{}()[\]^$+*?.]/g, '\\$&')
	var b strings.Builder
	for i := 0; i < len(str); i++ {
		if strings.IndexByte(`|\{}()[]^$+*?.`, str[i]) >= 0 {
			b.WriteByte('\\')
		}
		b.WriteByte(str[i])
	}
	// .replace(/-/g, '\\x2d')
	return strings.ReplaceAll(b.String(), "-", `\x2d`)
}
