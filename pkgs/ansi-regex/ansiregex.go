// Copyright (c) Sindre Sorhus <sindresorhus@gmail.com> (sindresorhus.com). MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from ansi-regex 5.0.1 (index.js).

// Package ansiregex is a Go translation of the npm package ansi-regex@5.0.1 (https://github.com/chalk/ansi-regex):
// a regular expression for matching ANSI escape codes. The original copyright notice and MIT license are preserved in
// LICENSE.
//
// The package has one build (index.js), which every export condition loads.
//
// The expression is the original's, written for Go's regexp with JavaScript's meaning: its atoms are ASCII, \d is
// [0-9] in both, and its classes and the code units U+001B, U+009B and U+0007 are single characters in both, so that
// on a Go string it matches what JavaScript's matches on the same characters. It has no assertion, no capturing group
// and no match of it is empty or starts with a low surrogate (the first atom is [\u001B\u009B]), as internal/jsregexp
// needs.
package ansiregex

import (
	"regexp"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsregexp"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// RegExp is the JavaScript RegExp that AnsiRegex returns: its Source, Flags and LastIndex, Exec and Test, and
	// Regexp, the Go expression.
	RegExp = jsregexp.RegExp
	// Match is what RegExp.Exec returns.
	Match = jsregexp.Match
	// Undefined is JavaScript's undefined.
	Undefined = jsvalue.Undefined
	// TypeError is JavaScript's TypeError, which AnsiRegex panics with where the original throws one.
	TypeError = jsvalue.TypeError
)

// Source is the source of the expression, the original's pattern as JavaScript gives it.
const Source = `[\u001B\u009B][[\]()#;?]*(?:(?:(?:(?:;[-a-zA-Z\d\/#&.:=?%@~_]+)*|[a-zA-Z\d]+(?:;[-a-zA-Z\d\/#&.:=?%@~_]*)*)?\u0007)|(?:(?:\d{1,4}(?:;\d{0,4})*)?[\dA-PR-TZcf-ntqry=><~]))`

// pattern is Source in Go's syntax: the \u escapes as \x{...}, the literal [ of the first class and the / of the
// others without the escapes JavaScript needs there.
const pattern = `[\x{1B}\x{9B}][\[\]()#;?]*(?:(?:(?:(?:;[-a-zA-Z\d/#&.:=?%@~_]+)*|[a-zA-Z\d]+(?:;[-a-zA-Z\d/#&.:=?%@~_]*)*)?\x{07})|(?:(?:\d{1,4}(?:;\d{0,4})*)?[\dA-PR-TZcf-ntqry=><~]))`

// expression is pattern compiled. A Go regexp is safe for concurrent use and has no state; each RegExp that
// AnsiRegex returns has its own lastIndex.
var expression = regexp.MustCompile(pattern)

// AnsiRegex is the original's ansiRegex({onlyFirst = false} = {}): a new RegExp of the pattern, global (flags "g")
// unless onlyFirst is truthy (flags "").
//
// options is the original's one parameter: absent or undefined is {}; null panics with V8's TypeError, as the
// original's destructuring throws; any other value has its onlyFirst read (internal/jsop's property read: undefined
// for a primitive, a host object's Get), and undefined there is false. Arguments after the first are ignored.
func AnsiRegex(options ...any) *RegExp {
	var opts any = Undefined{}
	if len(options) > 0 {
		opts = options[0]
	}
	var onlyFirst any = false
	if !jsvalue.IsUndefined(opts) {
		if jsvalue.IsNull(opts) {
			panic(js.ReadError(nil, "onlyFirst"))
		}
		if v := jsop.Get(opts, "onlyFirst"); !jsvalue.IsUndefined(v) {
			onlyFirst = v
		}
	}
	flags := "g"
	if jsvalue.Truthy(onlyFirst) {
		flags = ""
	}
	return jsregexp.New(Source, flags, expression)
}
