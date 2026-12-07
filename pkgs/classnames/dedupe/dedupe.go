// Copyright (c) 2018 Jed Watson. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from classnames 2.5.1 (dedupe.js).

// Package dedupe is a Go translation of the "./dedupe" entry point of the npm package classnames@2.5.1
// (https://github.com/JedWatson/classnames): classNames that lists each class name once, a later falsy value of an
// object removing it. The original copyright notice and MIT license are preserved in LICENSE.
//
// The class names are kept as the keys of an object with no Object.prototype in its chain (a StorageObject), in
// JavaScript's order of keys: names that are array indices ("0", "1", ...) first, in numeric order, then the others in
// the order they were first set. Values are as in pkgs/classnames: a string is split at runs of white space (\s), a
// number is its string.
package dedupe

import (
	"regexp"
	"strings"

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

// MaxDepth bounds the arrays in arrays that ClassNames follows, as pkgs/classnames' MaxDepth does.
const MaxDepth = 25000

// space is /\s+/: JavaScript's white space and line terminators.
var space = regexp.MustCompile(`[\t\n\v\f\r \x{00a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}]+`)

func parseArray(resultSet *jsvalue.Object, array []any, depth int) {
	if depth > MaxDepth {
		panic(&RangeError{Message: "Maximum call stack size exceeded"})
	}
	length := len(array)

	for i := 0; i < length; i++ {
		parse(resultSet, array[i], depth)
	}
}

func parseNumber(resultSet *jsvalue.Object, num any) {
	resultSet.Set(jsvalue.ToString(num), true)
}

func parseObject(resultSet *jsvalue.Object, object any) {
	if tostring.Custom(object, "object") {
		setKey(resultSet, tostring.Call(object, "object"), true)
		return
	}

	for _, k := range jsop.ForIn(object) {
		if hasOwn(object, k) {
			// set value to false instead of deleting it to avoid changing object structure
			resultSet.Set(k, jsvalue.Truthy(jsop.Get(object, k)))
		}
	}
}

// setKey is resultSet[key] = value: a symbol key is a property that the for-in loop of ClassNames does not list.
func setKey(resultSet *jsvalue.Object, key any, value any) {
	if s, ok := key.(jsvalue.Symbol); ok {
		resultSet.SetSymbol(s, value)
		return
	}
	resultSet.Set(jsvalue.ToString(key), value)
}

// hasOwn is hasOwn.call(object, k) for a key that a for-in loop over object lists, which is an own key of each value
// internal/jsop's ForIn lists keys of.
func hasOwn(object any, key string) bool {
	if h, ok := object.(interface{ HasOwnProperty(string) bool }); ok {
		return h.HasOwnProperty(key)
	}
	return true
}

func parseString(resultSet *jsvalue.Object, str string) {
	array := space.Split(str, -1)
	length := len(array)

	for i := 0; i < length; i++ {
		resultSet.Set(array[i], true)
	}
}

func parse(resultSet *jsvalue.Object, arg any, depth int) {
	if !jsvalue.Truthy(arg) {
		return
	}
	argType := js.TypeOf(arg)

	if argType == "string" {
		// 'foo bar'
		parseString(resultSet, arg.(string))
	} else if jsvalue.IsArray(arg) {
		// ['foo', 'bar', ...]
		parseArray(resultSet, jsvalue.Items(arg), depth+1)
	} else if argType == "object" {
		// { 'foo': true, ... }
		parseObject(resultSet, arg)
	} else if argType == "number" {
		// '130'
		parseNumber(resultSet, arg)
	}
}

// ClassNames is the module, classNames(...args): the class names of the arguments, each once, joined with spaces, in
// the order of the keys of the set that holds them; a falsy value of an object's key removes that name.
func ClassNames(args ...any) string {
	classSet := jsvalue.NewObject()
	parseArray(classSet, args, 1)

	list := []string{}

	for _, k := range classSet.Keys() {
		if jsvalue.Truthy(classSet.Get(k)) {
			list = append(list, k)
		}
	}

	return strings.Join(list, " ")
}
