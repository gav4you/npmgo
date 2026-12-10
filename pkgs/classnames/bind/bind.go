// Copyright (c) 2018 Jed Watson. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from classnames 2.5.1 (bind.js).

// Package bind is a Go translation of the "./bind" entry point of the npm package classnames@2.5.1
// (https://github.com/JedWatson/classnames): classNames that maps each class name through this (classNames.bind(styles),
// for CSS modules). The original copyright notice and MIT license are preserved in LICENSE.
//
// The module is the function classNames, to be called with a this: Call(this, ...args) is classNames.call(this,
// ...args) (and classNames.bind(this) is Bind(this)); ClassNames(...args) is a call with no this (undefined, the
// module's code being strict). Values are as in pkgs/classnames; this is read with internal/jsop (this[name]): a plain
// object's own properties, and the functions it inherits from Object.prototype, which are class names as their source
// text ("function toString() { [native code] }"; constructor is Object). A this of another kind (an array, a function,
// a Map, a Set, a RegExp, a Date, an error, a typed array, a primitive) gives what internal/jsop reads of it (its
// elements, its length, an error's name and message), not the methods and accessors of its own prototype.
package bind

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/pkgs/classnames/internal/tostring"
)

type (
	// RangeError is JavaScript's RangeError, which Call panics with past MaxDepth.
	RangeError = jsvalue.RangeError
	// TypeError is JavaScript's TypeError, which Call panics with where the original throws one.
	TypeError = jsvalue.TypeError
)

// MaxDepth bounds the arrays in arrays that Call follows, as pkgs/classnames' MaxDepth does.
const MaxDepth = 25000

// ClassNames is classNames(...args) called with no this.
func ClassNames(args ...any) string { return Call(jsvalue.Undefined{}, args...) }

// Bind is classNames.bind(this): classNames with this bound.
func Bind(this any) func(args ...any) string {
	return func(args ...any) string { return Call(this, args...) }
}

// Call is classNames.call(this, ...args): the class names of each truthy argument, joined with spaces, each mapped
// through this when this is truthy (this[name], or the name itself where that is falsy).
func Call(this any, args ...any) string { return classNames(this, args, 1) }

func classNames(this any, arguments []any, depth int) string {
	if depth > MaxDepth {
		panic(&RangeError{Message: "Maximum call stack size exceeded"})
	}
	classes := ""

	for i := 0; i < len(arguments); i++ {
		arg := arguments[i]
		if jsvalue.Truthy(arg) {
			classes = appendClass(classes, parseValue(this, arg, depth))
		}
	}

	return classes
}

// mapped is `this && this[name] || name`.
func mapped(this any, name any) any {
	if jsvalue.Truthy(this) {
		if v := jsop.Get(this, jsvalue.ToString(name)); jsvalue.Truthy(v) {
			return v
		}
	}
	return name
}

func parseValue(this any, arg any, depth int) any {
	if t := js.TypeOf(arg); t == "string" || t == "number" {
		return mapped(this, arg)
	}

	if js.TypeOf(arg) != "object" {
		return ""
	}

	if jsvalue.IsArray(arg) {
		return classNames(this, jsvalue.Items(arg), depth+1)
	}

	if tostring.Custom(arg, "arg") {
		return tostring.Call(arg, "arg")
	}

	classes := ""

	for _, key := range jsop.ForIn(arg) {
		if hasOwn(arg, key) && jsvalue.Truthy(jsop.Get(arg, key)) {
			classes = appendClass(classes, mapped(this, key))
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
	if b, ok := newClass.(*js.Builtin); ok {
		// a property that this inherits from Object.prototype (its string is the function's source text)
		newClass = tostring.Source(b)
	}

	if value != "" {
		return jsop.Add(value+" ", newClass).(string)
	}

	return jsop.Add(value, newClass).(string)
}
