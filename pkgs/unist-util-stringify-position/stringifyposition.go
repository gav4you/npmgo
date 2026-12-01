// Copyright (c) 2016 Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from unist-util-stringify-position 4.0.0 (lib/index.js).

// Package unistutilstringifyposition is a Go translation of the npm package unist-util-stringify-position@4.0.0
// (https://github.com/syntax-tree/unist-util-stringify-position): it serializes the positional info of a point, a
// position (start and end points) or a node. The original copyright notice and MIT license are preserved in LICENSE.
//
// Values are JavaScript values in npmgo's model, as the original takes any value (see unist-util-is): undefined is
// Undefined{}, null is nil, a number is a float64 (any Go number type is accepted), an object is an *Object, an array
// an *Array. The port makes the `in` checks and the property reads the original makes, in its order, and no others: a
// host object (internal/js's Haser and Getter) sees each of them.
//
// The package has one build (lib/index.js), which every export condition loads.
package unistutilstringifyposition

import (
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
)

// StringifyPosition serializes the positional info of a node, a position or a point (the original's
// stringifyPosition): "ls:cs-le:ce" for a node or a position and "l:c" for a point, where l stands for line, c for
// column, s for start and e for end; "" for a value that is neither a node, a position nor a point.
//
// A value is a node when it has a "position" or a "type" property (its position is then serialized), a position when it
// has a "start" or an "end", and a point when it has a "line" or a "column" (the `in` operator: inherited properties
// count). Only an object is any of them: null, a primitive and a function give "". A line or a column that is not a
// number, or is 0 or NaN, is serialized as 1; any other number as JavaScript writes it.
func StringifyPosition(value any) string {
	// Nothing.
	if !js.Truthy(value) || js.TypeOf(value) != "object" {
		return ""
	}

	// Node.
	if js.Has(value, "position") || js.Has(value, "type") {
		return position(jsop.Get(value, "position"))
	}

	// Position.
	if js.Has(value, "start") || js.Has(value, "end") {
		return position(value)
	}

	// Point.
	if js.Has(value, "line") || js.Has(value, "column") {
		return point(value)
	}

	// ?
	return ""
}

// point serializes a point: `index(point && point.line) + ':' + index(point && point.column)`.
func point(point any) string {
	return index(and(point, "line")) + ":" + index(and(point, "column"))
}

// position serializes a position: `point(pos && pos.start) + '-' + point(pos && pos.end)`.
func position(pos any) string {
	return point(and(pos, "start")) + "-" + point(and(pos, "end"))
}

// and is `v && v[key]`: v itself when it is falsy, otherwise its property key.
func and(v any, key string) any {
	if !js.Truthy(v) {
		return v
	}
	return jsop.Get(v, key)
}

// index is `value && typeof value === 'number' ? value : 1`, as the string the + that joins it makes of it.
func index(value any) string {
	if js.Truthy(value) && js.TypeOf(value) == "number" {
		return js.ToString(value)
	}
	return "1"
}
