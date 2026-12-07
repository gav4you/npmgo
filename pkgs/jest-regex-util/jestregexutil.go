// Copyright (c) Meta Platforms, Inc. and affiliates. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from jest-regex-util 29.6.3 (build/index.js).

// Package jestregexutil is a Go translation of the npm package jest-regex-util@29.6.3
// (https://github.com/jestjs/jest/tree/main/packages/jest-regex-util): it escapes strings and paths for use in regular
// expressions. The original copyright notice and MIT license are preserved in LICENSE.
//
// The package has one build (build/index.js), which every export condition loads. It reads the path module's sep at
// each call: the functions read Sep, the sep of this process ("\\" on Windows, "/" elsewhere), and ForSep gives them
// for a sep.
//
// The strings are changed with String.prototype.replace, so each argument must be a string: any other value throws
// V8's TypeError ("string.replace is not a function"), or panics with an Error that says it is not modelled where the
// value has a replace of its own (an object's own method, which the original would call). The expressions are
// translated to Go code that matches as V8 matches them over the UTF-16 code units of the string.
package jestregexutil

import (
	"runtime"
	"unicode/utf16"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// TypeError is JavaScript's TypeError, which the functions panic with where V8 throws one.
	TypeError = jsvalue.TypeError
	// Error is the *jsvalue.Error that the functions panic with for what they do not model.
	Error = jsvalue.Error
)

// Sep is the path module's sep in this process: "\\" on Windows, "/" elsewhere.
var Sep = func() string {
	if runtime.GOOS == "windows" {
		return "\\"
	}
	return "/"
}()

// Functions are the module's functions for a sep.
type Functions struct{ sep string }

// ForSep gives the module's functions as they are when the path module's sep is sep.
func ForSep(sep string) Functions { return Functions{sep} }

// EscapePathForRegex is escapePathForRegex(dir) in this process.
func EscapePathForRegex(dir any) string { return ForSep(Sep).EscapePathForRegex(dir) }

// EscapeStrForRegex is escapeStrForRegex(string).
func EscapeStrForRegex(str any) string { return ForSep(Sep).EscapeStrForRegex(str) }

// ReplacePathSepForRegex is replacePathSepForRegex(string) in this process.
func ReplacePathSepForRegex(str any) any { return ForSep(Sep).ReplacePathSepForRegex(str) }

// EscapePathForRegex is escapePathForRegex(dir).
func (f Functions) EscapePathForRegex(dir any) string {
	if f.sep == "\\" {
		// Replace "\" with "/" so it's not escaped by escapeStrForRegex.
		// replacePathSepForRegex will convert it back.
		dir = replaceAll(dir, "dir", '\\', "/")
	}
	return f.ReplacePathSepForRegex(f.EscapeStrForRegex(dir)).(string)
}

// EscapeStrForRegex is escapeStrForRegex(string): string.replace(/[[\]{}()*+?.\\^$|]/g, '\\$&').
func (Functions) EscapeStrForRegex(str any) string {
	s := units(str, "string")
	out := make([]uint16, 0, len(s))
	for _, u := range s {
		if special(u) || u == '\\' {
			out = append(out, '\\')
		}
		out = append(out, u)
	}
	return decode(out)
}

// special reports whether u is one of [ ] { } ( ) * + ? . ^ $ |.
func special(u uint16) bool {
	switch u {
	case '[', ']', '{', '}', '(', ')', '*', '+', '?', '.', '^', '$', '|':
		return true
	}
	return false
}

// lineTerminator reports whether u is one that the expression's . does not match.
func lineTerminator(u uint16) bool { return u == '\n' || u == '\r' || u == 0x2028 || u == 0x2029 }

// ReplacePathSepForRegex is replacePathSepForRegex(string): with sep "\\", string.replace(/(\/|(.)?\\(?![[\]{}()*+?.^$|\\]))/g,
// (_match, _, p2) => (p2 && p2 !== '\\' ? `${p2}\\\\` : '\\\\')), a string; with another sep, the argument itself,
// whatever value it is.
func (f Functions) ReplacePathSepForRegex(str any) any {
	if f.sep != "\\" {
		return str
	}
	s := units(str, "string")
	// notEscaping is the lookahead (?![[\]{}()*+?.^$|\\]) at i: no special character or backslash there.
	notEscaping := func(i int) bool { return i >= len(s) || !(special(s[i]) || s[i] == '\\') }
	out := make([]uint16, 0, len(s))
	for i := 0; i < len(s); {
		// the first alternative: a slash
		if s[i] == '/' {
			out = append(out, '\\', '\\')
			i++
			continue
		}
		// the second, (.)? taken: one character that is no line terminator, a backslash, the lookahead
		if !lineTerminator(s[i]) && i+1 < len(s) && s[i+1] == '\\' && notEscaping(i+2) {
			if p2 := s[i]; p2 != '\\' {
				out = append(out, p2)
			}
			out = append(out, '\\', '\\')
			i += 2
			continue
		}
		// the second, (.)? left out: a backslash, the lookahead
		if s[i] == '\\' && notEscaping(i+1) {
			out = append(out, '\\', '\\')
			i++
			continue
		}
		out = append(out, s[i])
		i++
	}
	return decode(out)
}

// units are the UTF-16 code units of a string argument; any other value throws as its replace call does (expr is the
// argument's name).
func units(v any, expr string) []uint16 {
	s, ok := v.(string)
	if !ok {
		noReplace(v, expr)
	}
	return utf16.Encode([]rune(s))
}

// noReplace panics as v.replace(...) does for a value that is no string.
func noReplace(v any, expr string) {
	if jsvalue.IsNullish(v) {
		panic(js.ReadError(v, "replace"))
	}
	if js.IsFunction(jsop.Get(v, "replace")) {
		panic(&Error{Message: "jest-regex-util: a replace method of the " + expr + "'s own is not modelled"})
	}
	panic(js.NotAFunction(expr + ".replace"))
}

// replaceAll is v.replace(/c/g, with) for a string v.
func replaceAll(v any, expr string, c uint16, with string) string {
	s := units(v, expr)
	w := utf16.Encode([]rune(with))
	out := make([]uint16, 0, len(s))
	for _, u := range s {
		if u == c {
			out = append(out, w...)
		} else {
			out = append(out, u)
		}
	}
	return decode(out)
}

func decode(u []uint16) string { return string(utf16.Decode(u)) }
