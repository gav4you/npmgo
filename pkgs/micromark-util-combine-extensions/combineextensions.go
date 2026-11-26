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
// whose Add is the add the original reads; an *Object's own "add" serves too.
//
// Where the original reads the keys or the add of a value, the port reads those of an *Object, an array, a Code (a
// number or null), a primitive or a func, and a *Construct's Add. Any other Go value there panics with *Unsupported:
// a struct or a Go map; the model's other objects (a Map or a Date, of which for-in would list nothing, and a typed
// array, of which it would list the indices); a *Construct as a hook's value, and a non-empty string as one (for-in
// would list the construct's properties and the string's characters).
//
// The model has no prototypes: for-in lists own keys only, and a result does not carry the prototypes that the
// original's assignments to "__proto__" keys install (CombineHtmlExtensions says what they do within a call).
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
	// add of a null or undefined element of an array of constructs, and, in CombineHtmlExtensions, an assignment
	// that a function installed as a prototype refuses (see CombineHtmlExtensions).
	TypeError = jsvalue.TypeError
)

// Unsupported is what the functions panic with when they must read the keys or a property of a Go value that they do
// not read those of (see the package comment), or follow one as a prototype: an error, whose Type is the value's Go
// type.
type Unsupported struct{ Type string }

func (u *Unsupported) Error() string {
	return "micromark-util-combine-extensions: cannot read the keys or the properties of a Go value of type " + u.Type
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
//
// The original sets them by assignment (left[type] = right[type]), and an assignment to "__proto__" is not like the
// others: where the extension has that as an own key, as JSON.parse makes one, it changes the prototype of the
// combined record to the key's value (an object or null; any other value changes nothing) and adds no key. The model
// has no prototypes, but what the new prototype does to the assignments that follow in the same call is kept (see
// prototypes): after a function, the token types "name", "length", "caller" and "arguments" panic with the original's
// TypeError; after null, or an object with an own "__proto__", a later "__proto__" is an own key like any other. The
// same holds one level up, for a hook "__proto__", whose record becomes the prototype of the result. A Go value that
// is neither an *Object, an array, a func, a primitive nor null panics with *Unsupported where it would become a
// prototype.
func CombineHtmlExtensions(htmlExtensions []*micromarkutiltypes.HtmlExtension) *micromarkutiltypes.HtmlExtension {
	handlers := micromarkutiltypes.NewObject()
	protos := prototypes{}
	index := -1

	for index++; index < len(htmlExtensions); index++ {
		htmlExtension(protos, handlers, htmlExtensions[index])
	}

	return handlers
}

// htmlExtension merges extension into all.
func htmlExtension(protos prototypes, all *Object, extension *micromarkutiltypes.HtmlExtension) {
	for _, hook := range forIn(extension) {
		// const maybe = hasOwnProperty.call(all, hook) ? all[hook] : undefined
		// const left = maybe || (all[hook] = {})
		//
		// all's own values are objects this function made, so maybe is one or undefined; left is the new object
		// whether or not the assignment made it an own property of all.
		var left *Object
		if all.Has(hook) {
			left = all.Get(hook).(*Object)
		} else {
			left = micromarkutiltypes.NewObject()
			protos.assign(all, hook, left)
		}
		right := get(extension, hook)

		if truthy(right) {
			for _, typ := range forIn(right) {
				protos.assign(left, typ, get(right, typ))
			}
		}
	}
}

// prototypes holds, for one call of CombineHtmlExtensions, the prototype of each object the call made (the result and
// its records) whose prototype an assignment to "__proto__" has changed: null (a nullPrototype), an *Object, an array
// or a func. An object that is not in the map still has Object.prototype. The prototypes are kept for the one thing
// they change during the call, what a later assignment to the object does; the result does not carry them.
type prototypes map[*Object]any

// nullPrototype is the prototype null.
type nullPrototype struct{}

// assign is the original's assignment o[key] = value, in strict mode (the original is a module), for an object o that
// CombineHtmlExtensions made. An own property is set. Otherwise JavaScript looks for the property along o's prototype
// chain, and what it finds first decides:
//   - nothing, or a data property that can be written: o gets an own property. Every property of an *Object (an own
//     "__proto__" too), of an array, and of Object.prototype, Array.prototype and Function.prototype is one, but for
//     those below;
//   - Object.prototype's "__proto__", an accessor: its setter changes o's prototype (setPrototype), and o gets no
//     property. A prototype of null ends the chain before Object.prototype, and one with an own "__proto__" comes
//     before it: after either, the assignment makes an own property "__proto__";
//   - a function's own "name" and "length", which cannot be written, and Function.prototype's accessors "caller" and
//     "arguments", whose setter throws: a TypeError, with V8's message.
//
// A Go func stands for an ordinary function (a class also refuses "prototype", and V8 names an async or a generator
// function in the first message).
func (p prototypes) assign(o *Object, key string, value any) {
	if o.Has(key) {
		o.Set(key, value)
		return
	}
	for proto, changed := p[o]; changed; {
		switch x := proto.(type) {
		case nullPrototype:
			o.Set(key, value)
			return
		case *Object:
			if x.Has(key) {
				o.Set(key, value)
				return
			}
			// x is the caller's object, whose prototype is Object.prototype, or a record this call made.
			proto, changed = p[x]
		default:
			if isFunction(x) {
				switch key {
				case "name", "length":
					panic(&TypeError{Message: "Cannot assign to read only property '" + key + "' of object '[object Object]'"})
				case "caller", "arguments":
					panic(&TypeError{Message: "'caller', 'callee', and 'arguments' properties may not be accessed on " +
						"strict mode functions or the arguments objects for calls to them"})
				}
			}
			// The other properties of a function and of an array are data properties that can be written, and so
			// are those of Function.prototype and Array.prototype, which come next; then comes Object.prototype.
			changed = false
		}
	}
	if key == "__proto__" {
		p.setPrototype(o, value)
		return
	}
	o.Set(key, value)
}

// setPrototype is the setter of Object.prototype's "__proto__", called on o: an object or null becomes o's prototype,
// and any other value (undefined or a primitive) changes nothing. A Go value whose properties assign does not know (it
// is neither an *Object, an array, a func, a primitive nor null) panics with *Unsupported.
func (p prototypes) setPrototype(o *Object, value any) {
	if c, ok := value.(micromarkutiltypes.Code); ok {
		if !c.IsNull() {
			return // a number
		}
		value = nil
	}
	_, object := value.(*Object)
	switch {
	case jsvalue.IsNull(value):
		p[o] = nullPrototype{}
	case object || jsvalue.IsArray(value) || isFunction(value):
		p[o] = value
	case jsvalue.IsUndefined(value) || primitive(value):
		// Neither an object nor null: the setter does nothing.
	default:
		panic(unsupported(value))
	}
}

// ownObject is the original's
//
//	const maybe = hasOwnProperty.call(all, hook) ? all[hook] : undefined
//	const left = maybe || (all[hook] = {})
//
// in syntaxExtension. all's values are objects that function made, so maybe is one or undefined. For the key
// "__proto__" the assignment makes the new object all's prototype and adds no key, so each extension's "__proto__"
// hook gets a new object, as in the original. Put is the whole of both assignments of syntaxExtension (this one and
// left[code] = []): the prototypes they install are the records and arrays that function makes itself, which hold
// only data properties that can be written and leave Object.prototype's "__proto__" in reach, so that no later
// assignment does anything else (unlike those of htmlExtension, which install the caller's values: see prototypes).
func ownObject(all *Object, hook string) *Object {
	if all.Has(hook) {
		return all.Get(hook).(*Object)
	}
	left := micromarkutiltypes.NewObject()
	all.Put(hook, left)
	return left
}

// forIn lists the keys a for-in loop over v visits: an object's keys in order, an array's indices, and none for null,
// undefined, booleans, numbers, BigInts, symbols, functions and the empty string. Any other value panics with
// *Unsupported.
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
	if jsvalue.IsNullish(v) || keyless(v) {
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
	case jsvalue.IsArray(v) || keyless(v):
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

// primitive reports whether v is a boolean, a number, a string, a BigInt or a symbol.
func primitive(v any) bool {
	switch v.(type) {
	case bool, string, jsvalue.Symbol:
		return true
	}
	return jsvalue.IsNumber(v) || jsvalue.TypeOf(v) == "bigint"
}

// isFunction reports whether v is a function: a Go func (a nil one is null, which the callers test first).
func isFunction(v any) bool { return reflect.ValueOf(v).Kind() == reflect.Func }

// keyless reports whether v is a primitive or a function: values that have no keys for for-in and no "add" property
// (a function has no own enumerable property in the model).
func keyless(v any) bool { return primitive(v) || isFunction(v) }

func unsupported(v any) *Unsupported { return &Unsupported{Type: reflect.TypeOf(v).String()} }
