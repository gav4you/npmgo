// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-util-combine-extensions 2.0.1 (index.js).

// Package micromarkutilcombineextensions is a Go translation of the npm package
// micromark-util-combine-extensions@2.0.1
// (https://github.com/micromark/micromark/tree/main/packages/micromark-util-combine-extensions): it combines several
// syntax extensions into one, and several HTML extensions into one. The original copyright notice and MIT license are
// preserved in LICENSE.
//
// The package has one build (index.js), which every export condition loads.
//
// Extensions are JavaScript plain objects, *micromarkutiltypes.Object here (Extension, HtmlExtension), and the
// combined ones are new objects of the same kind, whose keys come in JavaScript's order. The functions read the
// extensions as the original does with for-in and property reads: the keys of an object (an array's are its
// indices), and the elements of an array (an *Array or a Go slice). A construct is a *micromarkutiltypes.Construct,
// whose Add is the add the original reads; an *Object's own "add" serves too. A value outside npmgo's model of
// JavaScript values where the original reads keys or a property (a Go struct or map, or a string, whose characters
// for-in would list), panics with *Unsupported.
package micromarkutilcombineextensions

import (
	"math"
	"reflect"
	"strconv"

	"github.com/gav4you/npmgo/internal/jsvalue"
	micromarkutilchunked "github.com/gav4you/npmgo/pkgs/micromark-util-chunked"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

type (
	// Object is micromark-util-types' Object.
	Object = micromarkutiltypes.Object
	// Array is micromark-util-types' Array.
	Array = micromarkutiltypes.Array
	// TypeError is JavaScript's TypeError, which the functions panic with where the original throws one: reading the
	// add of a null or undefined element of an array of constructs.
	TypeError = jsvalue.TypeError
)

// Unsupported is what the functions panic with when they must read the keys or a property of a Go value that has no
// counterpart in npmgo's model of JavaScript values: an error, whose Type is the value's Go type.
type Unsupported struct{ Type string }

func (u *Unsupported) Error() string {
	return "micromark-util-combine-extensions: a Go value of type " + u.Type +
		" is not a JavaScript value of npmgo's model"
}

// CombineExtensions combines multiple syntax extensions into one.
//
// For each hook of each extension (document, flow, text, ...), in order, and each character code of the hook's
// record, the constructs are added to the combined list for that code: those whose add is "after" after the
// constructs already there, the others before them, in their order. Every value of the result's records is an
// *Array.
func CombineExtensions(extensions []*micromarkutiltypes.Extension) *micromarkutiltypes.NormalizedExtension {
	all := micromarkutiltypes.NewObject()
	index := -1

	for index++; index < len(extensions); index++ {
		syntaxExtension(all, extensions[index])
	}

	return all
}

// syntaxExtension merges extension into all.
func syntaxExtension(all *Object, extension *micromarkutiltypes.Extension) {
	for _, hook := range forIn(extension) {
		left := ownObject(all, hook)
		right := get(extension, hook)

		if truthy(right) {
			for _, code := range forIn(right) {
				var existing *Array
				if !left.Has(code) {
					existing = micromarkutiltypes.NewArray()
					// left[code] = []. For the key "__proto__" the assignment makes the array left's prototype, which
					// left[code] then reads: existing either way.
					left.Put(code, existing)
				} else {
					existing = left.Get(code).(*Array)
				}
				value := get(right, code)
				var list []any
				switch {
				case jsvalue.IsArray(value):
					list = jsvalue.Items(value)
				case truthy(value):
					list = []any{value}
				}
				constructs(existing, list)
			}
		}
	}
}

// constructs merges list into existing (both lists of constructs), changing existing.
func constructs(existing *Array, list []any) {
	index := -1
	before := []any{}

	for index++; index < len(list); index++ {
		if add(list[index]) == "after" {
			existing.Push(list[index])
		} else {
			before = append(before, list[index])
		}
	}

	micromarkutilchunked.Splice(existing.Ref(), 0, 0, &before)
}

// CombineHtmlExtensions combines multiple HTML extensions into one.
//
// For each hook (enter, exit) of each extension, in order, each handler is set in the combined record for its token
// type, so that a later extension's handler replaces an earlier one's.
func CombineHtmlExtensions(htmlExtensions []*micromarkutiltypes.HtmlExtension) *micromarkutiltypes.HtmlExtension {
	handlers := micromarkutiltypes.NewObject()
	index := -1

	for index++; index < len(htmlExtensions); index++ {
		htmlExtension(handlers, htmlExtensions[index])
	}

	return handlers
}

// htmlExtension merges extension into all.
func htmlExtension(all *Object, extension *micromarkutiltypes.HtmlExtension) {
	for _, hook := range forIn(extension) {
		left := ownObject(all, hook)
		right := get(extension, hook)

		if truthy(right) {
			for _, typ := range forIn(right) {
				left.Put(typ, get(right, typ))
			}
		}
	}
}

// ownObject is the original's
//
//	const maybe = hasOwnProperty.call(all, hook) ? all[hook] : undefined
//	const left = maybe || (all[hook] = {})
//
// all's values are objects these functions made, so maybe is one or undefined. For the key "__proto__" the assignment
// makes the new object all's prototype and adds no key, so each extension's "__proto__" hook gets a new object, as in
// the original.
func ownObject(all *Object, hook string) *Object {
	if all.Has(hook) {
		return all.Get(hook).(*Object)
	}
	left := micromarkutiltypes.NewObject()
	all.Put(hook, left)
	return left
}

// forIn lists the keys a for-in loop over v visits: an object's keys in order, an array's indices, and none for null,
// undefined, booleans, numbers, BigInts, symbols and functions. Any other value panics with *Unsupported.
func forIn(v any) []string {
	switch x := v.(type) {
	case *Object:
		return x.Keys() // a nil *Object (null) has none
	case micromarkutiltypes.Code:
		return nil // a number or null
	case string:
		if x != "" {
			panic(unsupported(v)) // for-in would list the indices of its UTF-16 code units
		}
		return nil
	}
	if jsvalue.IsArray(v) {
		keys := make([]string, len(jsvalue.Items(v)))
		for i := range keys {
			keys[i] = strconv.Itoa(i)
		}
		return keys
	}
	if jsvalue.IsNullish(v) || primitive(v) {
		return nil
	}
	panic(unsupported(v))
}

// get is v[key] for a key forIn listed.
func get(v any, key string) any {
	if o, ok := v.(*Object); ok {
		return o.Get(key)
	}
	i, _ := strconv.Atoi(key)
	return jsvalue.Items(v)[i]
}

// add is list[index].add for an element of an array of constructs: a Construct's Add, an object's own "add" (a
// string, or "" for any other value), and "" (undefined) for a primitive, an array or a function, which have no add.
// Reading it from null or undefined panics with JavaScript's TypeError.
func add(v any) string {
	switch x := v.(type) {
	case *micromarkutiltypes.Construct:
		if x != nil {
			return x.Add
		}
	case *Object:
		if x != nil {
			s, _ := x.Get("add").(string)
			return s
		}
	case micromarkutiltypes.Code:
		if !x.IsNull() {
			return ""
		}
		v = nil
	}
	switch {
	case jsvalue.IsUndefined(v):
		panic(&TypeError{Message: "Cannot read properties of undefined (reading 'add')"})
	case jsvalue.IsNull(v):
		panic(&TypeError{Message: "Cannot read properties of null (reading 'add')"})
	case jsvalue.IsArray(v) || primitive(v):
		return ""
	}
	panic(unsupported(v))
}

// truthy is ToBoolean(v), with a micromark Code as the number or null it is.
func truthy(v any) bool {
	if c, ok := v.(micromarkutiltypes.Code); ok {
		return !c.IsNull() && c.Value() != 0 && !math.IsNaN(c.Value())
	}
	return jsvalue.Truthy(v)
}

// primitive reports whether v is a boolean, a number, a string, a BigInt, a symbol or a function: values that have no
// keys for for-in and no "add" property (a function has no own enumerable property in the model).
func primitive(v any) bool {
	switch v.(type) {
	case bool, string, jsvalue.Symbol:
		return true
	}
	if jsvalue.IsNumber(v) || jsvalue.TypeOf(v) == "bigint" {
		return true
	}
	return reflect.ValueOf(v).Kind() == reflect.Func
}

func unsupported(v any) *Unsupported { return &Unsupported{Type: reflect.TypeOf(v).String()} }
