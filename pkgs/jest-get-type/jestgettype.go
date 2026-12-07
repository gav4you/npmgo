// Copyright (c) Meta Platforms, Inc. and affiliates. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from jest-get-type 29.6.3 (build/index.js).

// Package jestgettype is a Go translation of the npm package jest-get-type@29.6.3
// (https://github.com/jestjs/jest/tree/main/packages/jest-get-type): the type of a value, with the edge cases of typeof
// (arrays, null, RegExps, Maps, Sets and Dates) told apart. The original copyright notice and MIT license are preserved
// in LICENSE.
//
// The package has one build (build/index.js), which its one export condition loads.
//
// Values are JavaScript values in npmgo's model (see internal/js). A value's constructor is what the original
// compares: a *jsvalue.RegExp's is RegExp, a *jsvalue.Map's Map, a *jsvalue.Set's Set and a *jsvalue.Date's Date;
// any other object's is read as its constructor property (internal/jsop's read: a host object's Get), which no value
// of the model can make one of those four constructors.
package jestgettype

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// Undefined is JavaScript's undefined.
	Undefined = jsvalue.Undefined
	// Error is JavaScript's Error, which GetType panics with for a value of no type (which the model has none of).
	Error = jsvalue.Error
)

// constructor is one of the four built-in constructors that getType compares a value's constructor with.
type constructor struct{ name string }

var (
	regExpConstructor = &constructor{"RegExp"}
	mapConstructor    = &constructor{"Map"}
	setConstructor    = &constructor{"Set"}
	dateConstructor   = &constructor{"Date"}
)

// constructorOf is value.constructor.
func constructorOf(value any) any {
	switch value.(type) {
	case *jsvalue.RegExp:
		return regExpConstructor
	case *jsvalue.Map:
		return mapConstructor
	case *jsvalue.Set:
		return setConstructor
	case *jsvalue.Date:
		return dateConstructor
	}
	return jsop.Get(value, "constructor")
}

// GetType is the original's getType(value): "undefined", "null", "array", "boolean", "function", "number", "string",
// "bigint", "regexp", "map", "set", "date", "object" or "symbol". An object's constructor is read once for each
// comparison, as the original reads it.
func GetType(value any) string {
	if jsvalue.IsUndefined(value) {
		return "undefined"
	} else if jsvalue.IsNull(value) {
		return "null"
	} else if jsvalue.IsArray(value) {
		return "array"
	} else if js.TypeOf(value) == "boolean" {
		return "boolean"
	} else if js.TypeOf(value) == "function" {
		return "function"
	} else if js.TypeOf(value) == "number" {
		return "number"
	} else if js.TypeOf(value) == "string" {
		return "string"
	} else if js.TypeOf(value) == "bigint" {
		return "bigint"
	} else if js.TypeOf(value) == "object" {
		if !jsvalue.IsNullish(value) {
			if constructorOf(value) == regExpConstructor {
				return "regexp"
			} else if constructorOf(value) == mapConstructor {
				return "map"
			} else if constructorOf(value) == setConstructor {
				return "set"
			} else if constructorOf(value) == dateConstructor {
				return "date"
			}
		}
		return "object"
	} else if js.TypeOf(value) == "symbol" {
		return "symbol"
	}
	panic(&Error{Message: "value of unknown type: " + jsvalue.ToString(value)})
}

// IsPrimitive is the original's isPrimitive(value), Object(value) !== value: whether value is no object (undefined,
// null, a boolean, a number, a string, a symbol or a BigInt).
func IsPrimitive(value any) bool { return !js.IsObject(value) }
