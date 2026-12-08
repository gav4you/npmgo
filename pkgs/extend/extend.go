// Copyright (c) 2014 Stefan Thomas. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from extend 3.0.2 (index.js).

// Package extend is a Go translation of the npm package extend@3.0.2 (https://github.com/justmoon/node-extend): a
// port of jQuery.extend, which copies the properties of objects into a target, deeply when asked. The original
// copyright notice and MIT license are preserved in LICENSE.
//
// The package has one build (index.js), which every export condition loads.
//
// Values are JavaScript values in npmgo's model (see internal/js). A plain object is a *jsvalue.Object, an array a
// *jsvalue.Array (a []any is an array that cannot grow), a host object one with a Get (its properties are read through
// it, and its own-property checks through HasOwnProperty). The sources' keys are those a for-in loop lists
// (internal/jsop's ForIn: an object's own keys in JavaScript's order, the indices of an array, a string or a typed
// array). The clones that a deep extend makes are a *jsvalue.Object and a *jsvalue.Array. A Go func is a function
// expression: where the original reads the prototype of an object's constructor, a Go func has one, an object without
// an own isPrototypeOf (an arrow function, which has no prototype, has no Go form).
//
// Not modelled (Extend panics with an *Error that says so): an assignment to a target that cannot hold the property
// (a function, a Map, a Set, a Date, a RegExp, an error, a typed array, a host object, a name that is no index on an
// array, an index more than MaxGap past the end of a *jsvalue.Array, an index past the end of a []any), and the
// __proto__ of a source that is not a *jsvalue.Object. An index past the end of a *jsvalue.Array leaves undefined
// elements before it, where JavaScript leaves holes (which read as undefined, but which for-in and Object.keys skip).
package extend

import (
	"reflect"
	"strconv"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// Undefined is JavaScript's undefined.
	Undefined = jsvalue.Undefined
	// RangeError is JavaScript's RangeError, which Extend panics with past MaxDepth.
	RangeError = jsvalue.RangeError
	// Error is the *jsvalue.Error that Extend panics with for what it does not model.
	Error = jsvalue.Error
)

// MaxDepth bounds the nested calls of a deep extend: past it, Extend panics with V8's RangeError "Maximum call stack
// size exceeded", as the original runs out of stack on a source that holds itself (V8 does at a depth of some
// thousands, by what it has compiled).
const MaxDepth = 25000

// MaxGap is the greatest number of elements that an assignment past the end of an array adds before the one it
// assigns (as undefined elements; JavaScript leaves holes there): a greater gap, which only an object with an index far
// past its other keys asks for, is not modelled.
const MaxGap = 1 << 16

// objectConstructor is Object, the constructor every plain object inherits (internal/js's function value), and
// objectPrototype Object.prototype, which has an own isPrototypeOf. functionPrototype stands for the prototype of a Go
// func: a function expression's own prototype object, which has no own isPrototypeOf.
var (
	objectConstructor = js.Get(jsvalue.NewObject(), "constructor")
	objectPrototype   = &struct{ name string }{"Object.prototype"}
	functionPrototype = &struct{ name string }{"a function's prototype"}
)

// get is v[key]: Object.prototype for Object's prototype, a prototype object for a Go func's, internal/jsop's read
// otherwise (a host object answers for its own prototype).
func get(v any, key string) any {
	if key == "prototype" {
		if v == objectConstructor {
			return objectPrototype
		}
		if rv := reflect.ValueOf(v); rv.IsValid() && rv.Kind() == reflect.Func && !rv.IsNil() {
			return functionPrototype
		}
	}
	return jsop.Get(v, key)
}

// hasOwn is Object.prototype.hasOwnProperty.call(v, key).
func hasOwn(v any, key string) bool {
	if v == objectPrototype {
		return js.ObjectPrototypeNames[key]
	}
	switch x := v.(type) {
	case *jsvalue.Object:
		return x.Has(key)
	case interface{ HasOwnProperty(string) bool }:
		return x.HasOwnProperty(key)
	case string:
		if key == "length" {
			return true
		}
		n, ok := jsvalue.ArrayIndex(key)
		return ok && n < uint64(jsvalue.Len16(x))
	case []byte:
		n, ok := jsvalue.ArrayIndex(key)
		return ok && n < uint64(len(x))
	}
	if jsvalue.IsArray(v) {
		if key == "length" {
			return true
		}
		n, ok := jsvalue.ArrayIndex(key)
		return ok && n < uint64(len(jsvalue.Items(v)))
	}
	return false
}

// isArray is Array.isArray.
func isArray(v any) bool { return jsvalue.IsArray(v) }

// tagIsObject is Object.prototype.toString.call(v) === '[object Object]': a plain object or a host object (a Proxy of
// one, whose tag is its target's).
func tagIsObject(v any) bool {
	switch v.(type) {
	case *jsvalue.Object:
		return true
	case *jsvalue.Error, *jsvalue.TypeError, *jsvalue.RangeError, *jsvalue.Map, *jsvalue.Set, *jsvalue.Date,
		*jsvalue.RegExp, *jsvalue.TypedArray, *jsvalue.ArrayBuffer, *jsvalue.DataView:
		return false
	case js.Getter:
		return !js.IsFunction(v)
	}
	return false
}

func isPlainObject(obj any) bool {
	if !jsvalue.Truthy(obj) || !tagIsObject(obj) {
		return false
	}

	hasOwnConstructor := hasOwn(obj, "constructor")
	hasIsPrototypeOf := false
	if jsvalue.Truthy(get(obj, "constructor")) {
		if jsvalue.Truthy(get(get(obj, "constructor"), "prototype")) {
			hasIsPrototypeOf = hasOwn(get(get(obj, "constructor"), "prototype"), "isPrototypeOf")
		}
	}
	// Not own constructor property must be Object
	if jsvalue.Truthy(get(obj, "constructor")) && !hasOwnConstructor && !hasIsPrototypeOf {
		return false
	}

	// Own properties are enumerated firstly, so to speed up,
	// if last one is own, then all properties are own.
	keys := jsop.ForIn(obj)
	if len(keys) == 0 {
		return true
	}
	return hasOwn(obj, keys[len(keys)-1])
}

func notModelled(what string) *Error {
	return &Error{Message: "extend: " + what + " is not modelled"}
}

// setProperty is the original's setProperty(target, {name, newValue}): an own property defined for the name
// "__proto__", an assignment otherwise.
func setProperty(target any, name string, newValue any) {
	switch t := target.(type) {
	case *jsvalue.Object:
		if name == "__proto__" {
			t.Set(name, newValue)
		} else {
			t.Put(name, newValue)
		}
		return
	case *jsvalue.Array:
		if n, ok := jsvalue.ArrayIndex(name); ok && n <= uint64(t.Len())+MaxGap {
			t.SetAt(int(n), newValue)
			return
		}
	case []any:
		if n, ok := jsvalue.ArrayIndex(name); ok && n < uint64(len(t)) {
			t[n] = newValue
			return
		}
	}
	panic(notModelled("an assignment of " + strconv.Quote(name) + " to a " + jsvalue.TypeOf(target) + " target of this kind"))
}

// getProperty is the original's getProperty(obj, name): undefined for "__proto__" unless it is an own property, and
// then its value; obj[name] otherwise.
func getProperty(obj any, name string) any {
	if name == "__proto__" {
		if !hasOwn(obj, name) {
			return Undefined{}
		}
		if o, ok := obj.(*jsvalue.Object); ok {
			return o.Get(name)
		}
		panic(notModelled("the own __proto__ of a value that is no plain object"))
	}

	return get(obj, name)
}

// Extend is the original's extend([deep,] target, ...sources): each source's properties copied into target, which it
// returns. A first argument that is a boolean is deep (and the target the second, or a new object when that is
// falsy); a target that is null, undefined or no object is a new object. Sources that are null or undefined are
// skipped; a property whose value is target itself, or undefined, is not copied; with deep true, a property whose value
// is a plain object or an array is extended into the target's own value of that kind, or into a new one.
func Extend(arguments ...any) any { return extend(arguments, 1) }

func extend(arguments []any, depth int) any {
	if depth > MaxDepth {
		panic(&RangeError{Message: "Maximum call stack size exceeded"})
	}
	var options, src, copy, clone any
	copyIsArray := false
	var target any = Undefined{}
	if len(arguments) > 0 {
		target = arguments[0]
	}
	i := 1
	length := len(arguments)
	var deep any = false

	// Handle a deep copy situation
	if js.TypeOf(target) == "boolean" {
		deep = target
		target = Undefined{}
		if len(arguments) > 1 {
			target = arguments[1]
		}
		if !jsvalue.Truthy(target) {
			target = jsvalue.NewObject()
		}
		// skip the boolean and the target
		i = 2
	}
	if jsvalue.IsNullish(target) || (js.TypeOf(target) != "object" && js.TypeOf(target) != "function") {
		target = jsvalue.NewObject()
	}

	for ; i < length; i++ {
		options = arguments[i]
		// Only deal with non-null/undefined values
		if !jsvalue.IsNullish(options) {
			// Extend the base object
			for _, name := range jsop.ForIn(options) {
				src = getProperty(target, name)
				copy = getProperty(options, name)

				// Prevent never-ending loop
				if !js.Same(target, copy) {
					// Recurse if we're merging plain objects or arrays
					if jsvalue.Truthy(deep) && jsvalue.Truthy(copy) && (isPlainObject(copy) || func() bool {
						copyIsArray = isArray(copy)
						return copyIsArray
					}()) {
						if copyIsArray {
							copyIsArray = false
							if jsvalue.Truthy(src) && isArray(src) {
								clone = src
							} else {
								clone = jsvalue.NewArray()
							}
						} else {
							if jsvalue.Truthy(src) && isPlainObject(src) {
								clone = src
							} else {
								clone = jsvalue.NewObject()
							}
						}

						// Never move original objects, clone them
						setProperty(target, name, extend([]any{deep, clone, copy}, depth+1))

						// Don't bring in undefined values
					} else if !jsvalue.IsUndefined(copy) {
						setProperty(target, name, copy)
					}
				}
			}
		}
	}

	// Return the modified object
	return target
}
