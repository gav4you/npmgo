// Copyright (c) 2016 Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from space-separated-tokens 2.0.2 (index.js).

// Package spaceseparatedtokens is a Go translation of the npm package space-separated-tokens@2.0.2
// (https://github.com/wooorm/space-separated-tokens): it parses and serializes space-separated tokens. The original
// copyright notice and MIT license are preserved in LICENSE.
//
// The package has one build (index.js, an ES module), which every export condition loads.
//
// Values are JavaScript values in npmgo's model (see internal/js). Stringify calls values.join(' '): Array.prototype.join
// for an array, %TypedArray%.prototype.join for a typed array (a []byte is a Uint8Array), or the value's own join
// method (a *jsvalue.Object's, or a host object's, called with the value as this).
package spaceseparatedtokens

import (
	"regexp"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// TypeError is JavaScript's TypeError, which Stringify panics with for values that have no join method.
type TypeError = jsvalue.TypeError

var whitespace = regexp.MustCompile(`[ \t\n\r\f]+`)

// Parse is the original's parse(value): String(value || ”), trimmed, split at runs of spaces, tabs, line feeds,
// carriage returns and form feeds; no tokens for an empty string.
func Parse(value any) []string {
	if !jsvalue.Truthy(value) {
		value = ""
	}
	input := jsvalue.Trim(jsvalue.String(value))
	if input == "" {
		return []string{}
	}
	return whitespace.Split(input, -1)
}

// Stringify is the original's stringify(values): values.join(' '), trimmed. It panics with V8's TypeError for values
// that have no join method, or whose join gives no string.
func Stringify(values any) string {
	joined := join(values, " ", "values.join")
	s, ok := joined.(string)
	if !ok {
		if jsvalue.IsNullish(joined) {
			panic(js.ReadError(joined, "trim"))
		}
		panic(js.NotAFunction("values.join(...).trim"))
	}
	return jsvalue.Trim(s)
}

// join is the method call values.join(sep), with V8's TypeErrors (expr is the callee's source text): Array.prototype.join
// on an array, %TypedArray%.prototype.join on a typed array, and the own join method of an object or a host object.
func join(values any, sep, expr string) any {
	if jsvalue.IsNullish(values) {
		panic(js.ReadError(values, "join"))
	}
	switch x := values.(type) {
	case []byte:
		items := make([]any, len(x))
		for i, b := range x {
			items[i] = float64(b)
		}
		return jsvalue.Join(items, sep)
	case *jsvalue.TypedArray:
		items := make([]any, x.Length())
		for i := range items {
			items[i] = x.At(i)
		}
		return jsvalue.Join(items, sep)
	case string, bool, jsvalue.Symbol:
		panic(js.NotAFunction(expr))
	}
	if jsvalue.IsArray(values) {
		return jsvalue.JoinArray(values, sep)
	}
	if jsvalue.IsNumber(values) || js.TypeOf(values) == "bigint" {
		panic(js.NotAFunction(expr))
	}
	method := jsop.Get(values, "join")
	return jsop.Call(method, values, expr, sep)
}
