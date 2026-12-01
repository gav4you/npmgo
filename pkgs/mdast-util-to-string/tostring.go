// Copyright (c) 2015 Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from mdast-util-to-string 4.0.0 (lib/index.js).

// Package mdastutiltostring is a Go translation of the npm package mdast-util-to-string@4.0.0
// (https://github.com/syntax-tree/mdast-util-to-string): it gets the text content of a node or a list of nodes. The
// original copyright notice and MIT license are preserved in LICENSE.
//
// Values are JavaScript values in npmgo's model, as the original takes any value (see unist-util-is): undefined is
// Undefined{}, null is nil, a number is a float64 (any Go number type is accepted), an object is an *Object, an array
// an *Array (a Go slice is accepted as an array that nothing else holds). The port makes the `in` checks and the
// property reads the original makes, in its order, and no others: a host object (internal/js's Haser and Getter) sees
// each of them. A list is read as the original reads it: its length again before each element, and its elements by
// index, so any value with a length (a string, an array-like object, a typed array) is read as a list.
//
// The package has one build (lib/index.js), which every export condition loads.
package mdastutiltostring

import (
	"strconv"
	"strings"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// Undefined is JavaScript's undefined.
	Undefined = jsvalue.Undefined
	// Object is an ordered JavaScript plain object.
	Object = jsvalue.Object
	// Array is a JavaScript array, held by reference.
	Array = jsvalue.Array
	// TypeError is JavaScript's TypeError, which ToString panics with where V8 throws one.
	TypeError = jsvalue.TypeError
	// RangeError is JavaScript's RangeError: V8's "Maximum call stack size exceeded" (see MaxDepth) and "Invalid array
	// length" (see MaxLength).
	RangeError = jsvalue.RangeError
)

// MaxDepth is the greatest number of nested calls from which ToString returns: with one more it panics with a
// *RangeError, V8's "Maximum call stack size exceeded". The original serializes a node's children, and a list's
// elements, by a call nested in the call for the node or the list, so a chain of MaxDepth nodes, each the only child of
// the one before, is the deepest that is serialized (as is a node inside MaxDepth-1 arrays), and a value that holds
// itself never returns. The original's recursion ends where V8's stack runs out, which on Node's main thread depends
// on how far V8 has compiled it: Node v25.9.0 returns from a node inside 3,515 nodes, or from an array of one node
// inside 3,126 arrays, in a fresh process, and from 10,411 nodes or 4,687 arrays once the probe of the design notes has
// run the recursion some hundred times; a worker thread's stack is four times as large by default. MaxDepth is above
// these, as dequal's is.
const MaxDepth = 25000

// MaxLength is the greatest number of elements of a list that ToString serializes: for a list with one more it
// panics with a *RangeError, V8's "Invalid array length", once it has read and serialized that element. The original
// keeps what it serializes of a list in an array until it joins it, and V8 has no array of more elements: Node v25.9.0
// returns for an array-like of 134,217,728 elements and throws for one of 134,217,729 (measured on win32-x64, for
// elements without text). Without the bound a list whose length is beyond what it holds (an array-like object's, or a
// host object's) would be read until memory ran out.
const MaxLength = 1 << 27

// ToString gets the text content of a node or a list of nodes (the original's toString(value, options)): it prefers
// the node's plain-text fields, otherwise serializes its children, and if the given value is an array, serializes the
// nodes in it.
//
// For an object (an array too), in this order: when it has a "value" property (the `in` operator), its value, as it is
// (not made a string), but "" for a node of type "html" when HTML is not included; when images' alt is included and
// it has an "alt" property whose value is truthy, that value; when it has "children", its children serialized as a
// list. Otherwise an array is serialized as a list, and anything else is "". A list's elements are serialized in turn
// and joined, as Array.prototype.join joins them (null and undefined as "", any other value as its string).
//
// options, which can be left out (it is the original's second argument), is an object with includeImageAlt (whether to
// use the alt of images; true by default) and includeHtml (whether to use the value of HTML; true by default): each is
// used only when it is a boolean (read again to be used, as the original reads it twice), and options that are falsy
// are none.
func ToString(value any, options ...any) any {
	includeImageAlt, includeHtml := any(true), any(true)
	if len(options) > 0 && js.Truthy(options[0]) {
		settings := options[0]
		if js.TypeOf(jsop.Get(settings, "includeImageAlt")) == "boolean" {
			includeImageAlt = jsop.Get(settings, "includeImageAlt")
		}
		if js.TypeOf(jsop.Get(settings, "includeHtml")) == "boolean" {
			includeHtml = jsop.Get(settings, "includeHtml")
		}
	}

	return one(value, includeImageAlt, includeHtml, 1, MaxLength)
}

// one serializes one node or several nodes; depth is the number of calls of one on the stack, this one included, and
// maxLength the bound of a list's elements (MaxLength).
func one(value, includeImageAlt, includeHtml any, depth, maxLength int) any {
	if depth > MaxDepth {
		panic(&RangeError{Message: "Maximum call stack size exceeded"})
	}

	if node(value) {
		if js.Has(value, "value") {
			if js.Same(jsop.Get(value, "type"), "html") && !js.Truthy(includeHtml) {
				return ""
			}
			return jsop.Get(value, "value")
		}

		if js.Truthy(includeImageAlt) && js.Has(value, "alt") && js.Truthy(jsop.Get(value, "alt")) {
			return jsop.Get(value, "alt")
		}

		if js.Has(value, "children") {
			return all(jsop.Get(value, "children"), includeImageAlt, includeHtml, depth, maxLength)
		}
	}

	if jsvalue.IsArray(value) {
		return all(value, includeImageAlt, includeHtml, depth, maxLength)
	}

	return ""
}

// all serializes a list of nodes: each element in turn, while its index is less than the list's length (read again
// before each element), joined. depth is the depth of the call of one that serializes the list, and maxLength the
// number of elements the original's array of results holds: the assignment of one more, `result[index] = one(...)`,
// throws V8's RangeError, after its right side has read and serialized the element.
func all(values, includeImageAlt, includeHtml any, depth, maxLength int) string {
	result := []any{}
	index := -1

	for {
		index++
		if !jsop.Less(float64(index), jsop.Get(values, "length")) {
			break
		}
		element := one(jsop.Get(values, strconv.Itoa(index)), includeImageAlt, includeHtml, depth+1, maxLength)
		if index == maxLength {
			panic(&RangeError{Message: "Invalid array length"})
		}
		// An empty string adds nothing to the join: it is counted (by its index), not kept, so that a list of a great
		// length whose elements have no text takes time, not memory.
		if s, isString := element.(string); !isString || s != "" {
			result = append(result, element)
		}
	}

	return join(result)
}

// join is result.join(""): null and undefined as "", any other value as its string ("" + value, which for the values
// of the model is the string that join makes; a symbol throws V8's TypeError).
func join(result []any) string {
	var out strings.Builder
	for _, v := range result {
		if !jsvalue.IsNullish(v) {
			out.WriteString(jsop.Add("", v).(string))
		}
	}
	return out.String()
}

// node reports whether value looks like a node: `Boolean(value && typeof value === 'object')`.
func node(value any) bool {
	return js.Truthy(value) && js.TypeOf(value) == "object"
}
