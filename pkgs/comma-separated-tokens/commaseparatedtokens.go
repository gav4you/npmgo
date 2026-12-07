// Copyright (c) 2016 Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from comma-separated-tokens 2.0.3 (index.js).

// Package commaseparatedtokens is a Go translation of the npm package comma-separated-tokens@2.0.3
// (https://github.com/wooorm/comma-separated-tokens): it parses and serializes comma-separated tokens. The original
// copyright notice and MIT license are preserved in LICENSE.
//
// The package has one build (index.js, an ES module), which every export condition loads.
//
// Values are JavaScript values in npmgo's model (see internal/js). Stringify reads values.length and the last element
// (internal/jsop's read), spreads values into a new array when that element is "" (an array's elements, a string's
// characters, a typed array's elements; a []byte is a Uint8Array), and calls join on it: Array.prototype.join for an
// array, %TypedArray%.prototype.join for a typed array, or the value's own join method (a *jsvalue.Object's, or a host
// object's, called with the value as this).
package commaseparatedtokens

import (
	"math/big"
	"strings"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsnum"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// TypeError is JavaScript's TypeError, which Stringify panics with for values it cannot read, spread or join.
type TypeError = jsvalue.TypeError

// Parse is the original's parse(value): String(value || ”) split at commas, each token trimmed; a last token that
// is empty is dropped.
func Parse(value any) []string {
	tokens := []string{}
	if !jsvalue.Truthy(value) {
		value = ""
	}
	input := jsvalue.String(value)
	index := strings.IndexByte(input, ',')
	start := 0
	end := false

	for !end {
		if index == -1 {
			index = len(input)
			end = true
		}

		token := jsvalue.Trim(input[start:index])

		if token != "" || !end {
			tokens = append(tokens, token)
		}

		start = index + 1
		index = -1
		if start <= len(input) {
			if i := strings.IndexByte(input[start:], ','); i >= 0 {
				index = start + i
			}
		}
	}

	return tokens
}

// Stringify is the original's stringify(values, options): values joined with "," between a space (unless
// options.padLeft is false) after it and one (when options.padRight is truthy) before it, then trimmed; a last empty
// value adds a trailing separator. It panics with V8's TypeErrors for values that it cannot read, spread or join.
func Stringify(values any, options any) string {
	var settings any = options
	if !jsvalue.Truthy(options) {
		settings = jsvalue.NewObject()
	}

	// Ensure the last empty entry is seen.
	var input any = values
	length := jsop.Get(values, "length")
	if _, isBigInt := length.(*big.Int); isBigInt {
		panic(js.TypeError("Cannot mix BigInt and other types, use explicit conversions"))
	}
	last := jsop.Get(values, jsnum.String(jsvalue.ToNumber(length)-1))
	if last == "" {
		input = spread(values, "values")
		input.(*jsvalue.Array).Push("")
	}

	sep := ""
	if jsvalue.Truthy(jsop.Get(settings, "padRight")) {
		sep = " "
	}
	sep += ","
	if jsop.Get(settings, "padLeft") != false {
		sep += " "
	}
	joined := join(input, sep, "input.join")
	s, ok := joined.(string)
	if !ok {
		if jsvalue.IsNullish(joined) {
			panic(js.ReadError(joined, "trim"))
		}
		panic(js.NotAFunction("input.join(...).trim"))
	}
	return jsvalue.Trim(s)
}

// spread is [...values]: an array's elements, a string's characters (code points), a typed array's elements; V8's
// TypeError for a value that is not iterable (expr is its source text).
func spread(values any, expr string) *jsvalue.Array {
	out := jsvalue.NewArray()
	switch x := values.(type) {
	case string:
		for _, r := range x {
			out.Push(string(r))
		}
		return out
	case []byte:
		for _, b := range x {
			out.Push(float64(b))
		}
		return out
	case *jsvalue.TypedArray:
		for i := 0; i < x.Length(); i++ {
			out.Push(x.At(i))
		}
		return out
	}
	if jsvalue.IsArray(values) {
		out.Push(jsvalue.Items(values)...)
		return out
	}
	panic(js.TypeError(expr + " is not iterable"))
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
