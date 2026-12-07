// Copyright (c) 2018 Jed Watson. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from classnames 2.5.1 (index.js).

// Package classnames is a Go translation of the npm package classnames@2.5.1 (https://github.com/JedWatson/classnames):
// it joins class names from strings, numbers, objects and arrays. The original copyright notice and MIT license are
// preserved in LICENSE.
//
// The package's "." entry point (index.js) is this package; its "./bind" and "./dedupe" entry points are
// pkgs/classnames/bind and pkgs/classnames/dedupe. The module is the function classNames, with itself as its default
// property (classNames.default), which Go has no use for.
//
// Values are JavaScript values in npmgo's model (see internal/js): a string, a number (any Go number type), an array
// ([]any or *jsvalue.Array), an object, whose own keys a for-in loop lists (internal/jsop's ForIn), and an object with
// a toString of its own (see pkgs/classnames/internal/tostring), whose result is used; other values give nothing.
package classnames

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/pkgs/classnames/internal/tostring"
)

type (
	// RangeError is JavaScript's RangeError, which ClassNames panics with past MaxDepth.
	RangeError = jsvalue.RangeError
	// TypeError is JavaScript's TypeError, which ClassNames panics with where the original throws one.
	TypeError = jsvalue.TypeError
)

// MaxDepth bounds the arrays in arrays that ClassNames follows: past it, it panics with V8's RangeError "Maximum call
// stack size exceeded", as the original runs out of stack on an array that holds itself (V8 does at a depth of some
// thousands, by what it has compiled).
const MaxDepth = 25000

// ClassNames is the module, classNames(...args): the class names of each truthy argument, joined with spaces. A
// string or a number is itself, an array the class names of its elements, an object with a toString of its own what
// that gives, any other object its own keys whose values are truthy.
func ClassNames(args ...any) string { return classNames(args, 1) }

func classNames(arguments []any, depth int) string {
	if depth > MaxDepth {
		panic(&RangeError{Message: "Maximum call stack size exceeded"})
	}
	classes := ""

	for i := 0; i < len(arguments); i++ {
		arg := arguments[i]
		if jsvalue.Truthy(arg) {
			classes = appendClass(classes, parseValue(arg, depth))
		}
	}

	return classes
}

func parseValue(arg any, depth int) any {
	if t := js.TypeOf(arg); t == "string" || t == "number" {
		return arg
	}

	if js.TypeOf(arg) != "object" {
		return ""
	}

	if jsvalue.IsArray(arg) {
		return classNames(jsvalue.Items(arg), depth+1)
	}

	if tostring.Custom(arg, "arg") {
		return tostring.Call(arg, "arg")
	}

	classes := ""

	for _, key := range jsop.ForIn(arg) {
		if hasOwn(arg, key) && jsvalue.Truthy(jsop.Get(arg, key)) {
			classes = appendClass(classes, key)
		}
	}

	return classes
}

// hasOwn is hasOwn.call(arg, key) for a key that a for-in loop over arg lists, which is an own key of each value
// internal/jsop's ForIn lists keys of.
func hasOwn(arg any, key string) bool {
	if h, ok := arg.(interface{ HasOwnProperty(string) bool }); ok {
		return h.HasOwnProperty(key)
	}
	return true
}

func appendClass(value string, newClass any) string {
	if !jsvalue.Truthy(newClass) {
		return value
	}

	if value != "" {
		return jsop.Add(value+" ", newClass).(string)
	}

	return jsop.Add(value, newClass).(string)
}
