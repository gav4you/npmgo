// Copyright (c) 2015 Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from unist-util-is 6.0.1 (lib/index.js).

// Package unistutilis is a Go translation of the npm package unist-util-is@6.0.1
// (https://github.com/syntax-tree/unist-util-is): it checks if a node passes a test. The original copyright notice and
// MIT license are preserved in LICENSE.
//
// Values are JavaScript values in npmgo's model, as the original takes any value: undefined is Undefined{}, null is
// nil, a number is a float64 (any Go number type is accepted), an object is an *Object, an array an *Array (a Go slice
// is accepted as an array that nothing else holds). A node is anything that is an object and has a "type" property; a
// parent is a node with "children".
//
// A test is one of:
//   - nil or Undefined{}: any node passes (Convert returns one check for both);
//   - a string: a node passes when its type is that string;
//   - an object (anything typeof calls "object" but an array): a node passes when, for each key a for-in loop over the
//     test lists, the node's property and the test's are strictly equal (===);
//   - an array of tests: a node passes when it passes any of them, tried in order;
//   - a function, called as test(node, index, parent) with this: a node passes when it returns a truthy value. A Go
//     func is called by jsvalue.Call (missing arguments are undefined) and gets no this. A value of another Go type is
//     a function when its JSTypeOf method reports "function" (jsvalue's TypeOfer): it gets this if it has a CallThis
//     method (a ThisCaller), and is called without it if it has CallJS alone (jsvalue's Caller). Without that JSTypeOf
//     it is an object, and so a props test, whatever else it can do. A *Check, which Convert makes, is such a function
//     too.
//
// Anything else (a number, a boolean, a symbol, a BigInt) is no test, and Is and Convert panic with an *Error. Every
// error the original throws, the port panics with: an *Error with the original's message, or V8's TypeError or
// RangeError for what the engine throws. A panic of a test function passes through.
//
// The package has one build (lib/index.js), which every export condition loads.
package unistutilis

import (
	"math"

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
	// Error is JavaScript's Error, which Is and Convert panic with where the original throws one.
	Error = jsvalue.Error
	// TypeError is JavaScript's TypeError, which the port panics with where V8 throws one.
	TypeError = jsvalue.TypeError
	// RangeError is JavaScript's RangeError: V8's "Maximum call stack size exceeded" (see MaxDepth).
	RangeError = jsvalue.RangeError
	// ThisCaller is a function value that receives this: test.call(this, node, index, parent) gives it this. It is a
	// function only if it also has a JSTypeOf method that reports "function".
	ThisCaller = jsop.ThisCaller
)

// MaxDepth is the depth of nesting of array tests at which Convert (and Is, which calls it) panics with a *RangeError,
// V8's "Maximum call stack size exceeded": Convert calls itself on each element of an array test, and the MaxDepth+1th
// nested call panics. A test that holds itself reaches it. The original's recursion ends where V8's stack runs out:
// on Node's main thread, Node v25.9.0 converts tests nested in about 4,700 to 17,300 arrays, by how V8 has compiled
// convert by then, and a worker thread's stack is four times as large by default. MaxDepth is above the first and
// below the second, as dequal's is.
const MaxDepth = 25000

// stackOverflow is V8's RangeError when its stack runs out.
func stackOverflow() *RangeError { return &RangeError{Message: "Maximum call stack size exceeded"} }

// arg is the i-th argument of a call, undefined when it is missing.
func arg(args []any, i int) any {
	if i < len(args) {
		return args[i]
	}
	return Undefined{}
}

// Check is a check that Convert makes: a JavaScript function, check(node, index, parent), which tells whether node is
// a node and passes the test. Each call of Convert makes a new one, but for a nil or undefined test, for which it
// returns the same check every time (the original's function ok, which passes anything, even what is not a node).
//
// Unlike Is, a check does not validate index and parent. A check made from a function test passes on index only when
// it is a number (undefined otherwise) and parent only when it is truthy (undefined otherwise).
//
// As a JavaScript value a check is a function with the length and the name of the original's (see Get).
type Check struct {
	call func(this, value, index, parent any) bool
}

// Get reads a property of the check as JavaScript reads a function's (internal/js's Getter): its length, 3 for
// function check(value, index, parent) and 0 for function ok() (the check of no test), and its name, "check" or "ok".
// Any other property reads as undefined. A check that is a node's children has a length, then: the original walks
// three children that are not there, and so does the port.
func (c *Check) Get(key string) any {
	switch key {
	case "length":
		if c == ok {
			return 0.0
		}
		return 3.0
	case "name":
		if c == ok {
			return "ok"
		}
		return "check"
	}
	return Undefined{}
}

// Call is check(node, index, parent): the check called as a plain function (this is undefined).
func (c *Check) Call(node, index, parent any) bool { return c.call(Undefined{}, node, index, parent) }

// CallThis is check.call(this, node, index, parent): the check called with this, which it passes on to the test
// functions it calls. A missing argument is undefined; arguments after the third are not used. The result is a bool.
func (c *Check) CallThis(this any, args ...any) any {
	return c.call(this, arg(args, 0), arg(args, 1), arg(args, 2))
}

// CallJS is the check called with no this, as jsvalue.Call calls a function.
func (c *Check) CallJS(args ...any) any { return c.CallThis(Undefined{}, args...) }

// JSTypeOf reports "function".
func (*Check) JSTypeOf() string { return "function" }

// testFunction is a test function of the original's own (any, all, type) or one it was given (called with this):
// whatever it returns, castFactory's check makes a boolean of.
type testFunction func(this, node, index, parent any) any

// Is checks if node is a node and whether it passes the given test.
//
// args are, in order, the original's test, index, parent and context; a missing one is undefined:
//   - test: a check for a specific node (see the package documentation);
//   - index: the node's position in its parent, nil, undefined or a number that is not negative and not +Infinity
//     (NaN and -0 pass), or Is panics with an *Error "Expected positive finite index";
//   - parent: the node's parent, nil, undefined or a node with truthy children, or Is panics with an *Error "Expected
//     parent node"; with an index, a parent must be given, and the other way round ("Expected both parent and index");
//   - context: the this the test functions get.
//
// It converts the test first, so a test that is no test panics before index and parent are looked at. It returns
// false for anything that is not a node, without calling the test.
func Is(node any, args ...any) bool {
	test, index, parent, context := arg(args, 0), arg(args, 1), arg(args, 2), arg(args, 3)
	check := Convert(test)

	if !jsvalue.IsNullish(index) &&
		(js.TypeOf(index) != "number" ||
			jsvalue.Float(index) < 0 ||
			jsvalue.Float(index) == math.Inf(1)) {
		panic(&Error{Message: "Expected positive finite index"})
	}

	if !jsvalue.IsNullish(parent) &&
		(!Is(parent) || !js.Truthy(jsop.Get(parent, "children"))) {
		panic(&Error{Message: "Expected parent node"})
	}

	if jsvalue.IsNullish(parent) != jsvalue.IsNullish(index) {
		panic(&Error{Message: "Expected both parent and index"})
	}

	if looksLikeANode(node) {
		return check.call(context, node, index, parent)
	}
	return false
}

// Convert generates a check from a test (see the package documentation): a function to call on many nodes, which
// checks less than Is (index and parent are not validated). It panics with an *Error "Expected function, string, or
// object as test" for anything that is no test, also inside an array test, which it converts when it is called.
func Convert(test any) *Check { return convert(test, 0) }

// convert is Convert at a depth of nested calls (see MaxDepth).
func convert(test any, depth int) *Check {
	if depth >= MaxDepth {
		panic(stackOverflow())
	}

	if jsvalue.IsNullish(test) {
		return ok
	}

	if js.IsFunction(test) {
		return castFactory(func(this, node, index, parent any) any {
			// testFunction.call(this, value, index, parent)
			return jsop.Call(test, this, "testFunction.call", node, index, parent)
		})
	}

	if js.TypeOf(test) == "object" {
		if jsvalue.IsArray(test) {
			return anyFactory(test, depth)
		}
		return propertiesFactory(test)
	}

	if s, isString := test.(string); isString {
		return typeFactory(s)
	}

	panic(&Error{Message: "Expected function, string, or object as test"})
}

// anyFactory converts each test of an array, then checks that a node passes any of them.
func anyFactory(tests any, depth int) *Check {
	var checks []*Check
	index := -1

	for index++; jsop.Less(float64(index), jsop.Get(tests, "length")); index++ {
		checks = append(checks, convert(jsop.Get(tests, jsop.Key(float64(index))), depth+1))
	}

	// any(...parameters): castFactory calls it with the node, index and parent.
	return castFactory(func(this, node, index, parent any) any {
		for index2 := 0; index2 < len(checks); index2++ {
			if checks[index2].call(this, node, index, parent) {
				return true
			}
		}
		return false
	})
}

// propertiesFactory turns an object into a test for a node with certain fields: the keys a for-in loop over the
// object lists when the check runs, each compared with ===.
func propertiesFactory(check any) *Check {
	return castFactory(func(this, node, index, parent any) any {
		// all(node)
		for _, key := range jsop.ForIn(check) {
			if !js.Same(jsop.Get(node, key), jsop.Get(check, key)) {
				return false
			}
		}
		return true
	})
}

// typeFactory turns a string into a test for a node with a certain type.
func typeFactory(check string) *Check {
	return castFactory(func(this, node, index, parent any) any {
		// type(node): node && node.type === check
		if !js.Truthy(node) {
			return node
		}
		return js.Same(jsop.Get(node, "type"), check)
	})
}

// castFactory turns a test function into a check of a node that passes it: Boolean(looksLikeANode(value) &&
// testFunction.call(this, value, typeof index === 'number' ? index : undefined, parent || undefined)).
func castFactory(testFunction testFunction) *Check {
	return &Check{call: func(this, value, index, parent any) bool {
		if !looksLikeANode(value) {
			return false
		}
		var i any = Undefined{}
		if js.TypeOf(index) == "number" {
			i = index
		}
		p := parent
		if !js.Truthy(parent) {
			p = Undefined{}
		}
		return js.Truthy(testFunction(this, value, i, p))
	}}
}

// ok is the check of a nil or undefined test: function ok() { return true }.
var ok = &Check{call: func(this, value, index, parent any) bool { return true }}

// looksLikeANode is value !== null && typeof value === 'object' && 'type' in value.
func looksLikeANode(value any) bool {
	return !jsvalue.IsNull(value) && js.TypeOf(value) == "object" && js.Has(value, "type")
}
