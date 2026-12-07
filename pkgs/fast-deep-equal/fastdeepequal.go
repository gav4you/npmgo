// Copyright (c) 2017 Evgeny Poberezkin. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from fast-deep-equal 3.1.3 (index.js).

// Package fastdeepequal is a Go translation of the npm package fast-deep-equal@3.1.3
// (https://github.com/epoberezkin/fast-deep-equal): deep equality of JSON-like values, RegExps and objects with a
// valueOf or toString of their own. The original copyright notice and MIT license are preserved in LICENSE.
//
// The package's "main" is index.js, which is this package and loads no other file. The package also has react.js,
// es6/index.js and es6/react.js, which a program loads only by their paths (the package has no "exports"): they are
// the subpackages react, es6 and es6/react (added in the small-utils-3 batch).
//
// Values are JavaScript values in npmgo's model (see internal/js). An object's constructor is read as JavaScript reads
// it: a *jsvalue.Object's own constructor property, or Object; an array's is Array, a Uint8Array's (a []byte) and a
// typed array's their kind's, a Map's, a Set's, a Date's, a RegExp's and an error's their own; a host object's is read
// through its Get. So are valueOf and toString: an object's own, or the built-in ones (a Date has its own valueOf, its
// time value; a typed array and an error their own toString). An own valueOf or toString is called with the object as
// this; the built-in Object.prototype.valueOf gives the object itself.
package fastdeepequal

import (
	"math"
	"strconv"
	"strings"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// RangeError is JavaScript's RangeError, which Equal panics with past MaxDepth.
	RangeError = jsvalue.RangeError
	// TypeError is JavaScript's TypeError, which Equal panics with where the original throws one.
	TypeError = jsvalue.TypeError
)

// MaxDepth bounds the nested calls of Equal: past it, it panics with V8's RangeError "Maximum call stack size
// exceeded", as the original runs out of stack on values that hold themselves (V8 does at a depth of some thousands,
// by what it has compiled).
const MaxDepth = 25000

var (
	objectConstructor = js.Get(jsvalue.NewObject(), "constructor")
	objectValueOf     = js.Get(jsvalue.NewObject(), "valueOf")
	objectToString    = js.Get(jsvalue.NewObject(), "toString")
	constructors      = map[string]*jsfunc.Func{}
	dateValueOf       = native("valueOf")
	ownToString       = map[string]*jsfunc.Func{}
)

func native(name string) *jsfunc.Func {
	f := jsfunc.New(name, 0, func(any, ...any) any {
		panic(&jsvalue.Error{Message: "fast-deep-equal: the built-in " + name + " is not modelled"})
	})
	f.Native = true
	return f
}

func init() {
	for _, name := range []string{"Array", "RegExp", "Date", "Map", "Set", "Error", "TypeError", "RangeError",
		"Uint8Array", "ArrayBuffer", "DataView"} {
		constructors[name] = native(name)
	}
	for kind := jsvalue.Int8Array; kind <= jsvalue.BigUint64Array; kind++ {
		constructors[kind.String()] = native(kind.String())
	}
	for _, name := range []string{"Error", "TypedArray", "RegExp", "Date"} {
		ownToString[name] = native("toString")
	}
}

// get is v[key], with the properties that the built-in objects inherit: constructor, valueOf and toString.
func get(v any, key string) any {
	builtin := func(constructor string, toString string, valueOf any) any {
		switch key {
		case "constructor":
			return constructors[constructor]
		case "valueOf":
			return valueOf
		case "toString":
			if toString == "" {
				return objectToString
			}
			return ownToString[toString]
		}
		return jsop.Get(v, key)
	}
	switch x := v.(type) {
	case *jsvalue.RegExp:
		switch key {
		case "source":
			return x.Source
		case "flags":
			// the flags getter lists them in this order
			flags := ""
			for _, f := range "dgimsuvy" {
				if strings.ContainsRune(x.Flags, f) {
					flags += string(f)
				}
			}
			return flags
		}
		return builtin("RegExp", "RegExp", objectValueOf)
	case *jsvalue.Date:
		return builtin("Date", "Date", dateValueOf)
	case *jsvalue.Map:
		return builtin("Map", "", objectValueOf)
	case *jsvalue.Set:
		return builtin("Set", "", objectValueOf)
	case *jsvalue.Error:
		return builtin("Error", "Error", objectValueOf)
	case *jsvalue.TypeError:
		return builtin("TypeError", "Error", objectValueOf)
	case *jsvalue.RangeError:
		return builtin("RangeError", "Error", objectValueOf)
	case []byte:
		return builtin("Uint8Array", "TypedArray", objectValueOf)
	case *jsvalue.TypedArray:
		return builtin(x.Kind().String(), "TypedArray", objectValueOf)
	case *jsvalue.ArrayBuffer:
		return builtin("ArrayBuffer", "", objectValueOf)
	case *jsvalue.DataView:
		return builtin("DataView", "", objectValueOf)
	}
	if jsvalue.IsArray(v) {
		if key == "constructor" {
			return constructors["Array"]
		}
		return jsop.Get(v, key)
	}
	switch v.(type) {
	case *jsvalue.Object, js.Getter:
		return jsop.Get(v, key)
	}
	// any other Go value is an object with no properties of its own (a Go map, a struct), which inherits Object's
	if js.ObjectPrototypeNames[key] {
		return js.Get(jsvalue.NewObject(), key)
	}
	return jsop.Get(v, key)
}

// call is the method call v[name]() (expr is the callee's source text): a built-in method answered here, an own one
// called with v as this, V8's TypeError for a value that is no function.
func call(v any, name, expr string) any {
	method := get(v, name)
	switch method {
	case objectValueOf:
		return v
	case objectToString:
		return jsvalue.ToString(v)
	case dateValueOf:
		return v.(*jsvalue.Date).GetTime()
	case ownToString["Error"], ownToString["TypedArray"], ownToString["RegExp"]:
		return jsvalue.ToString(v)
	}
	return jsop.Call(method, v, expr)
}

// objectKeys is Object.keys(v) for an object: its own enumerable string keys (a host object's through
// OwnPropertyKeys and HasOwnProperty, as a Proxy's ownKeys and getOwnPropertyDescriptor).
func objectKeys(v any) []string {
	switch x := v.(type) {
	case *jsvalue.Object:
		return x.Keys()
	case *jsfunc.Func:
		return x.Keys()
	case []byte:
		return indices(len(x))
	case *jsvalue.TypedArray:
		return indices(x.Length())
	case interface {
		OwnPropertyKeys() []string
		HasOwnProperty(key string) bool
	}:
		out := []string{}
		for _, k := range x.OwnPropertyKeys() {
			if x.HasOwnProperty(k) {
				out = append(out, k)
			}
		}
		return out
	}
	if jsvalue.IsArray(v) {
		return indices(len(jsvalue.Items(v)))
	}
	return []string{}
}

func indices(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = strconv.Itoa(i)
	}
	return out
}

// hasOwnProperty is Object.prototype.hasOwnProperty.call(v, key).
func hasOwnProperty(v any, key string) bool {
	switch x := v.(type) {
	case *jsvalue.Object:
		return x.Has(key)
	case interface{ HasOwnProperty(string) bool }:
		return x.HasOwnProperty(key)
	}
	for _, k := range objectKeys(v) {
		if k == key {
			return true
		}
	}
	return false
}

// Equal is the module, equal(a, b): whether a and b are deeply equal: the same value (===), two NaNs, or two objects of
// the same constructor that are arrays with equal elements, RegExps with the same source and flags, objects with an own
// valueOf (or toString) that give the same, or objects with the same own keys whose values are equal.
func Equal(a, b any) bool { return equal(a, b, 1) }

func equal(a, b any, depth int) bool {
	if depth > MaxDepth {
		panic(&RangeError{Message: "Maximum call stack size exceeded"})
	}
	if js.Same(a, b) {
		return true
	}

	if jsvalue.Truthy(a) && jsvalue.Truthy(b) && js.TypeOf(a) == "object" && js.TypeOf(b) == "object" {
		if !js.Same(get(a, "constructor"), get(b, "constructor")) {
			return false
		}

		if jsvalue.IsArray(a) {
			length := jsop.Get(a, "length")
			if !js.Loose(length, jsop.Get(b, "length")) {
				return false
			}
			for i := int(jsvalue.ToNumber(length)) - 1; i >= 0; i-- {
				k := strconv.Itoa(i)
				if !equal(jsop.Get(a, k), jsop.Get(b, k), depth+1) {
					return false
				}
			}
			return true
		}

		if js.Same(get(a, "constructor"), constructors["RegExp"]) {
			return js.Same(get(a, "source"), get(b, "source")) && js.Same(get(a, "flags"), get(b, "flags"))
		}
		if !js.Same(get(a, "valueOf"), objectValueOf) {
			return js.Same(call(a, "valueOf", "a.valueOf"), call(b, "valueOf", "b.valueOf"))
		}
		if !js.Same(get(a, "toString"), objectToString) {
			return js.Same(call(a, "toString", "a.toString"), call(b, "toString", "b.toString"))
		}

		keys := objectKeys(a)
		length := len(keys)
		if length != len(objectKeys(b)) {
			return false
		}

		for i := length - 1; i >= 0; i-- {
			if !hasOwnProperty(b, keys[i]) {
				return false
			}
		}

		for i := length - 1; i >= 0; i-- {
			key := keys[i]

			if !equal(jsop.Get(a, key), jsop.Get(b, key), depth+1) {
				return false
			}
		}

		return true
	}

	// true if both NaN, false otherwise
	return isNaN(a) && isNaN(b)
}

// isNaN is v !== v.
func isNaN(v any) bool { return jsvalue.IsNumber(v) && math.IsNaN(jsvalue.Float(v)) }
