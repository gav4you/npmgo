// Copyright (c) Luke Edwards <luke.edwards05@gmail.com> (lukeed.com). MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from clsx 2.1.1 (dist/clsx.js, dist/clsx.mjs).

// Package clsx is a Go translation of the npm package clsx@2.1.1 (https://github.com/lukeed/clsx): it constructs
// className strings from strings, numbers, objects and arrays. The original copyright notice and MIT license are
// preserved in LICENSE.
//
// The package's "." entry point has two builds, dist/clsx.mjs (the "import" condition) and dist/clsx.js (the default),
// the same function minified twice; this package is both. Its "./lite" entry point is pkgs/clsx/lite.
//
// Values are JavaScript values in npmgo's model (see internal/js): a string, a number (any Go number type), an array
// ([]any or *jsvalue.Array), an object, whose keys a for-in loop lists (internal/jsop's ForIn: a *jsvalue.Object's own
// keys in JavaScript's order, the indices of a typed array or a []byte), and the other values, which give nothing.
package clsx

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsnum"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// Undefined is JavaScript's undefined.
	Undefined = jsvalue.Undefined
	// RangeError is JavaScript's RangeError, which Clsx panics with past MaxDepth.
	RangeError = jsvalue.RangeError
)

// MaxDepth bounds the arrays in arrays that Clsx follows: past it, it panics with V8's RangeError "Maximum call stack
// size exceeded", as the original runs out of stack on an array that holds itself (V8 does at a depth of some
// thousands, by what it has compiled).
const MaxDepth = 25000

// toVal is the original's r(e): a string or a number as its string, an array's truthy items that give a non-empty
// string, joined with spaces, an object's keys whose values are truthy, joined with spaces, and "" for anything else.
func toVal(mix any, depth int) string {
	if depth > MaxDepth {
		panic(&RangeError{Message: "Maximum call stack size exceeded"})
	}
	var k int
	var y string
	str := ""

	t := js.TypeOf(mix)
	if t == "string" || t == "number" {
		str += stringOf(mix)
	} else if t == "object" {
		if jsvalue.IsArray(mix) {
			length := int(jsvalue.ToNumber(jsop.Get(mix, "length")))
			for k = 0; k < length; k++ {
				if item := jsop.Get(mix, jsnum.String(float64(k))); jsvalue.Truthy(item) {
					if y = toVal(item, depth+1); y != "" {
						if str != "" {
							str += " "
						}
						str += y
					}
				}
			}
		} else {
			for _, key := range jsop.ForIn(mix) {
				if jsvalue.Truthy(jsop.Get(mix, key)) {
					if str != "" {
						str += " "
					}
					str += key
				}
			}
		}
	}

	return str
}

// stringOf is the string a string or a number gives when it is added to "".
func stringOf(v any) string { return jsop.Add("", v).(string) }

// Clsx is the original's clsx(...inputs) (its default export and its named export clsx): each truthy input that
// gives a non-empty string (toVal), joined with spaces.
func Clsx(inputs ...any) string {
	str := ""
	for i := 0; i < len(inputs); i++ {
		if tmp := inputs[i]; jsvalue.Truthy(tmp) {
			if x := toVal(tmp, 1); x != "" {
				if str != "" {
					str += " "
				}
				str += x
			}
		}
	}
	return str
}
