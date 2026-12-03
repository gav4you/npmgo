// Copyright (c) 2016 Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from zwitch 2.0.4 (index.js).

// Package zwitch is a Go translation of the npm package zwitch@2.0.4 (https://github.com/wooorm/zwitch): it handles
// values based on a property. The original copyright notice and MIT license are preserved in LICENSE.
//
// Values are JavaScript values in npmgo's model, as the original takes any value (see unist-util-is): undefined is
// Undefined{}, null is nil, a number is a float64 (any Go number type is accepted), an object is an *Object, an array
// an *Array. The handlers are of the type H the switch is made with; a switch calls them as JavaScript calls a
// function (internal/jsop's Call): a value whose JSTypeOf method reports "function" and that has a CallThis method
// gets the switch's this, a Go func is called by jsvalue.Call (missing arguments are undefined), and anything else is
// no function. A handler that is nil (a nil func or pointer) is falsy, the original's undefined.
//
// The package has one build (index.js), which every export condition loads.
package zwitch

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
	// TypeError is JavaScript's TypeError, which a switch panics with where V8 throws one.
	TypeError = jsvalue.TypeError
)

// OwnPropertyHaser is a host object (internal/js's Getter) that answers hasOwnProperty, which a switch asks of the
// values it is called with: Object.prototype.hasOwnProperty.call(value, key). A host object without this method has no
// own properties to a switch (as a JavaScript Proxy without a getOwnPropertyDescriptor trap over an empty target).
type OwnPropertyHaser interface {
	HasOwnProperty(key string) bool
}

// Options is the configuration of a switch (the original's Options): the handler for values that do not have the key
// field (Invalid), the one for values whose key field is set to a value that is not in Handlers (Unknown), and the
// handlers by the value of that field. Each can be left out: a nil Handlers is {}, and a nil Invalid or Unknown is
// undefined, for which the switch calls nothing.
type Options[H any] struct {
	// Invalid is the handler to use for invalid values.
	Invalid H
	// Unknown is the handler to use for unknown values.
	Unknown H
	// Handlers are the handlers to use.
	Handlers map[string]H
}

// Switch is the function the original's zwitch returns, one(value, ...parameters), with its three properties: Handlers,
// Invalid and Unknown, which it reads each time it is called, so that what is assigned to them changes what it calls
// (Handlers is the map the options gave, not a copy: an entry added to that map is a handler too). As a JavaScript
// value it is a function (see Get, CallThis, CallJS and JSTypeOf).
type Switch[H any] struct {
	// Handlers are the handlers of the switch (the original's one.handlers). A nil map is null or undefined, for which
	// a call that looks a handler up panics with V8's TypeError.
	Handlers map[string]H
	// Invalid handles values that do not have the key field (the original's one.invalid).
	Invalid H
	// Unknown handles values that have the key field set to a value that is not in Handlers (the original's
	// one.unknown).
	Unknown H

	key string
}

// Zwitch makes a switch that handles values based on the field key (the original's zwitch(key, options)). options
// can be nil (the original's undefined).
func Zwitch[H any](key string, options *Options[H]) *Switch[H] {
	settings := options
	if settings == nil {
		settings = &Options[H]{}
	}

	one := &Switch[H]{key: key}
	one.Handlers = settings.Handlers
	if one.Handlers == nil {
		one.Handlers = map[string]H{}
	}
	one.Invalid = settings.Invalid
	one.Unknown = settings.Unknown
	return one
}

// Call handles one value, as the original's one(value, ...parameters) called as a plain function (this is undefined):
// see CallThis.
func (one *Switch[H]) Call(value any, parameters ...any) any {
	return one.call(Undefined{}, value, parameters)
}

// CallThis is one.call(this, value, ...parameters): it handles one value.
//
// Based on the bound key, a respective handler is called. If value is falsy or does not have an own property key,
// the Invalid handler is called. If the string of that property's value (String(value[key])) is not an own key of
// Handlers, the Unknown handler is called. All arguments, and this, are passed through to the handler, and its result
// is returned; when the handler is falsy, nothing is called and the result is undefined. A handler that is truthy but
// no function panics with V8's TypeError, "fn.call is not a function". A missing value is undefined.
func (one *Switch[H]) CallThis(this any, args ...any) any {
	var value any = Undefined{}
	var parameters []any
	if len(args) > 0 {
		value, parameters = args[0], args[1:]
	}
	return one.call(this, value, parameters)
}

// CallJS is the switch called with no this, as jsvalue.Call calls a function.
func (one *Switch[H]) CallJS(args ...any) any { return one.CallThis(Undefined{}, args...) }

// JSTypeOf reports "function".
func (*Switch[H]) JSTypeOf() string { return "function" }

// Get reads a property of the switch as JavaScript reads a function's (internal/js's Getter): its length, 1 for
// function one(value, ...parameters), its name, "one", and its three properties handlers, invalid and unknown (the
// fields, as Go values). Any other property reads as undefined.
func (one *Switch[H]) Get(key string) any {
	switch key {
	case "length":
		return 1.0
	case "name":
		return "one"
	case "handlers":
		if one.Handlers == nil {
			return nil
		}
		return one.Handlers
	case "invalid":
		return orUndefined(any(one.Invalid))
	case "unknown":
		return orUndefined(any(one.Unknown))
	}
	return Undefined{}
}

// orUndefined is a property's value: undefined for a nil handler (the original's property is undefined when the
// option was left out).
func orUndefined(v any) any {
	if jsvalue.IsNull(v) {
		return Undefined{}
	}
	return v
}

// call is the body of one(value, ...parameters) with this.
func (one *Switch[H]) call(this, value any, parameters []any) any {
	var fn any = one.Invalid
	handlers := one.Handlers

	if js.Truthy(value) && own(value, one.key) {
		id := stringOf(read(value, one.key))
		if handlers == nil {
			// own.call(handlers, id) of null or undefined.
			panic(js.TypeError("Cannot convert undefined or null to object"))
		}
		if handler, ok := handlers[id]; ok {
			fn = handler
		} else {
			fn = one.Unknown
		}
	}

	if js.Truthy(fn) {
		return jsop.Call(fn, this, "fn.call", append([]any{value}, parameters...)...)
	}
	return Undefined{}
}

// read is value[key] for a key that value has of its own: internal/jsop's read, but for the name of a function for
// which the model has none (a Go func), which is "", the name of a function expression that has none (the model's read
// gives undefined, which no function's own name is).
func read(value any, key string) any {
	v := jsop.Get(value, key)
	if key == "name" && js.IsUndefined(v) && js.IsFunction(value) {
		return ""
	}
	return v
}

// stringOf is String(v): a symbol's description in Symbol(...), anything else as "" + v (internal/jsop's string of a
// value, which joins an array that holds itself as JavaScript does).
func stringOf(v any) string {
	if s, ok := v.(jsvalue.Symbol); ok {
		return s.String()
	}
	return jsop.Add("", v).(string)
}

// own is Object.prototype.hasOwnProperty.call(value, key) for a value that is not null or undefined: an object's own
// keys; a string's indices and its length; an array's indices and its length; a typed array's indices (a []byte is a
// Uint8Array); a function's length and name (the model holds no other property of a function: a Go func has no
// prototype of its own, which a JavaScript function declared with `function` has, as an arrow function has none); a
// host object's HasOwnProperty, when it has one (see OwnPropertyHaser). A number, a boolean, a symbol and a BigInt have
// none, nor has anything else the model holds (a Map, a Set, a Date: they carry nothing that a program could add; nor
// an error or a RegExp, to which V8 gives an own stack, an own message when it was made with one, and an own lastIndex,
// none of which the model holds as a property).
func own(value any, key string) bool {
	switch x := value.(type) {
	case *jsvalue.Object:
		return x.Has(key)
	case string:
		return key == "length" || below(key, jsvalue.Len16(x))
	case []byte:
		return below(key, len(x))
	case *jsvalue.TypedArray:
		return x != nil && below(key, x.Length())
	case OwnPropertyHaser:
		return x.HasOwnProperty(key)
	}
	if jsvalue.IsArray(value) {
		return key == "length" || below(key, len(jsvalue.Items(value)))
	}
	if js.IsFunction(value) {
		return key == "length" || key == "name"
	}
	return false
}

// below reports whether key is an array index ("0", "1", ..., not "01" or "-1") below n.
func below(key string, n int) bool {
	i, ok := jsvalue.ArrayIndex(key)
	return ok && i < uint64(n)
}
