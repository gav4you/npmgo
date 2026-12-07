// Copyright (c) 2014-2018, Jon Schlinkert. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from normalize-path 3.0.0 (index.js).

// Package normalizepath is a Go translation of the npm package normalize-path@3.0.0
// (https://github.com/jonschlinkert/normalize-path): it writes a path with forward slashes, collapses runs of slashes
// and drops a trailing one. The original copyright notice and MIT license are preserved in LICENSE.
//
// The package has one build (index.js), which every export condition loads. Positions in the path are UTF-16 code
// units, as the original reads them (a byte that is not part of valid UTF-8 is one unit).
package normalizepath

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

// TypeError is JavaScript's TypeError, which NormalizePath panics with for a path that is no string.
type TypeError = jsvalue.TypeError

var separators = regexp.MustCompile(`[/\\]+`)

// unitAt is path[i], one UTF-16 code unit as a string ("" past the end, where JavaScript gives undefined, which equals
// no string): a half of an astral character, or a byte that is not part of valid UTF-8, is a string that equals none
// of the characters the original compares it with.
func unitAt(path string, i int) string {
	n := 0
	for j := 0; j < len(path); {
		r, size := utf8.DecodeRuneInString(path[j:])
		units := 1
		if r > 0xFFFF {
			units = 2
		}
		if i < n+units {
			if units == 2 || (r == utf8.RuneError && size == 1) {
				return "\uFFFD"
			}
			return string(r)
		}
		n += units
		j += size
	}
	return ""
}

// NormalizePath is the module, normalizePath(path, stripTrailing): path with every run of slashes and backslashes
// written as one slash, and a trailing one dropped unless stripTrailing is false; "\\" and "/" are "/". A path that
// begins with \\?\ or \\.\ (a Win32 namespace) keeps two leading slashes. It panics with a TypeError for a path that
// is no string.
func NormalizePath(path any, stripTrailing any) string {
	p, ok := path.(string)
	if !ok {
		panic(&TypeError{Message: "expected path to be a string"})
	}

	if p == `\` || p == "/" {
		return "/"
	}

	length := jsvalue.Len16(p)
	if length <= 1 {
		return p
	}

	// ensure that win32 namespaces has two leading slashes, so that the path is
	// handled properly by the win32 version of path.parse() after being normalized
	prefix := ""
	if length > 4 && unitAt(p, 3) == `\` {
		ch := unitAt(p, 2)
		if (ch == "?" || ch == ".") && strings.HasPrefix(p, `\\`) {
			p = p[2:]
			prefix = "//"
		}
	}

	segs := separators.Split(p, -1)
	if stripTrailing != false && segs[len(segs)-1] == "" {
		segs = segs[:len(segs)-1]
	}
	return prefix + strings.Join(segs, "/")
}
