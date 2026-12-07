// Copyright (c) Sindre Sorhus <sindresorhus@gmail.com> (sindresorhus.com). MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from slash 3.0.0 (index.js).

// Package slash is a Go translation of the npm package slash@3.0.0 (https://github.com/sindresorhus/slash): it
// converts Windows backslash paths to slash paths. The original copyright notice and MIT license are preserved in
// LICENSE.
//
// The package has one build (index.js), which every export condition loads.
package slash

import (
	"regexp"
	"strings"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// Undefined is JavaScript's undefined.
	Undefined = jsvalue.Undefined
	// TypeError is JavaScript's TypeError, which Slash panics with where V8 throws one.
	TypeError = jsvalue.TypeError
	// Error is the *jsvalue.Error that Slash panics with for what it does not model.
	Error = jsvalue.Error
)

// The original's expressions, written for Go's regexp with JavaScript's meaning: /^\\\\\?\\/ is the literal prefix
// \\?\, and /[^\u0000-\u0080]+/ a character above U+0080 (a byte that is not part of valid UTF-8 is U+FFFD to Go's
// regexp, as a lone surrogate, which JavaScript's class also matches, cannot be in a Go string).
var (
	extendedLengthPath = regexp.MustCompile(`^\\\\\?\\`)
	nonASCII           = regexp.MustCompile(`[^\x{0}-\x{80}]+`)
)

// Slash is the original's function: path as it is when it starts with \\?\ (an extended-length path) or has a
// character above U+0080, and otherwise path.replace(/\\/g, '/').
//
// path is any value: the two tests read its string (RegExp.prototype.test converts its argument: a symbol panics with
// V8's TypeError), and the replace is a method call. A string has every backslash replaced; null and undefined panic
// with V8's TypeError at the read of replace, and any other value that the tests leave to it with "path.replace is not
// a function" where its replace is no function (an object's own replace that is a function is not modelled: Slash
// panics with an *Error that says so).
func Slash(path any) any {
	str := jsvalue.ToString(path)
	isExtendedLengthPath := extendedLengthPath.MatchString(str)
	hasNonASCII := nonASCII.MatchString(str)

	if isExtendedLengthPath || hasNonASCII {
		return path
	}

	if s, ok := path.(string); ok {
		return strings.ReplaceAll(s, `\`, "/")
	}
	if jsvalue.IsNullish(path) {
		panic(js.ReadError(path, "replace"))
	}
	if !js.IsFunction(jsop.Get(path, "replace")) {
		panic(js.NotAFunction("path.replace"))
	}
	panic(&Error{Message: "slash: a replace method of the path's own is not modelled"})
}
