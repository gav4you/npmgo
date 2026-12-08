// Copyright 2018-2020 Amazon.com, Inc. or its affiliates. All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0
//
// Translated to Go by the npmgo contributors from @smithy/property-provider 4.2.11 (dist-cjs/index.js; dist-es/
// ProviderError.js, CredentialsProviderError.js and TokenProviderError.js are the same code).

package propertyprovider

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/jsx"
	"github.com/gav4you/npmgo/internal/nodebuf"
)

// The classes of the package's errors, as the constructor of a *ProviderError names them. Each is a subclass of
// Error; CredentialsProviderError and TokenProviderError are subclasses of ProviderError.
const (
	ClassProviderError            = "ProviderError"
	ClassCredentialsProviderError = "CredentialsProviderError"
	ClassTokenProviderError       = "TokenProviderError"
)

// ProviderError is an instance of the original's ProviderError, CredentialsProviderError or TokenProviderError (its
// Constructor): a JavaScript error with own properties. Its enumerable own properties, in order, are the class fields
// name and tryNextLink, then what Object.assign added (From); its message is an own property that is not enumerable
// (Error's), present unless the constructor was given undefined. V8 also gives every error an own stack, which is not
// modelled: it reads undefined, and an assignment to it (From) is kept as V8 keeps it, as no enumerable property.
//
// It is a host object (internal/js's Getter, Haser and Keyser), so JavaScript readings of it (chain's err?.tryNextLink,
// From's source) see the original's properties.
type ProviderError struct {
	class      string
	props      *jsvalue.Object // enumerable own properties
	message    any             // the own non-enumerable message
	hasMessage bool
	stack      any // what was assigned to stack, if anything
	hasStack   bool
}

// NewProviderError is new ProviderError(message, options), with options in args (missing or undefined is true):
//   - a boolean options is tryNextLink, with no logger;
//   - an object (not null) gives logger (options.logger) and tryNextLink (options.tryNextLink ?? true), read in that
//     order;
//   - anything else leaves tryNextLink true and no logger.
//
// Then Error's constructor makes message a string (unless it is undefined; a symbol panics with V8's TypeError), the
// fields name and tryNextLink are set, and logger?.debug?.(`@smithy/property-provider ${tryNextLink ? "->" : "(!)"}
// ${message}`) is called with logger as this (message's string is made again; a debug that is no function panics with
// V8's TypeError, "logger?.debug is not a function").
func NewProviderError(message any, args ...any) *ProviderError {
	return newError(ClassProviderError, message, arg(args, 0))
}

// NewCredentialsProviderError is new CredentialsProviderError(message, options): NewProviderError's steps, then the
// class's own name.
func NewCredentialsProviderError(message any, args ...any) *ProviderError {
	return newError(ClassCredentialsProviderError, message, arg(args, 0))
}

// NewTokenProviderError is new TokenProviderError(message, options): NewProviderError's steps, then the class's own
// name.
func NewTokenProviderError(message any, args ...any) *ProviderError {
	return newError(ClassTokenProviderError, message, arg(args, 0))
}

func newError(class string, message, options any) *ProviderError {
	if jsvalue.IsUndefined(options) {
		options = true
	}
	var logger any = jsvalue.Undefined{}
	var tryNextLink any = true
	if b, ok := options.(bool); ok {
		tryNextLink = b
	} else if !jsvalue.IsNullish(options) && jsvalue.TypeOf(options) == "object" {
		logger = jsx.Get(options, "logger")
		tryNextLink = jsx.Get(options, "tryNextLink")
		if jsvalue.IsNullish(tryNextLink) {
			tryNextLink = true
		}
	}
	e := &ProviderError{class: ClassProviderError, props: jsvalue.NewObject()}
	if !jsvalue.IsUndefined(message) { // super(message)
		e.message, e.hasMessage = jsvalue.ToString(message), true
	}
	e.props.Set("name", "ProviderError")
	e.props.Set("tryNextLink", jsvalue.Undefined{})
	e.props.Set("tryNextLink", tryNextLink)
	if !jsvalue.IsNullish(logger) {
		if debug := jsx.Get(logger, "debug"); !jsvalue.IsNullish(debug) {
			arrow := "(!)"
			if jsvalue.Truthy(tryNextLink) {
				arrow = "->"
			}
			text := "@smithy/property-provider " + arrow + " " + jsvalue.ToString(message)
			jsop.Call(debug, logger, "logger?.debug", text)
		}
	}
	if class != ClassProviderError { // the subclass's field, after ProviderError's constructor
		e.class = class
		e.props.Set("name", class)
	}
	return e
}

// From is ProviderError.from(error, options): Object.assign(new ProviderError(error.message, options), error). Reading
// error.message panics with V8's TypeError for null and undefined. Object.assign copies error's own enumerable
// properties in order (a *jsvalue.Object's, a *ProviderError's, a host object's keys, an array's or a typed array's
// elements, a string's characters; a Go error has none), each by
// assignment: name, tryNextLink and message replace the instance's own values (a message that the instance does not
// have becomes an enumerable property); a "__proto__" key would set the prototype, which is not modelled, and creates
// no property.
func From(err any, args ...any) *ProviderError { return from(ClassProviderError, err, arg(args, 0)) }

// CredentialsProviderErrorFrom is CredentialsProviderError.from(error, options): From with a
// CredentialsProviderError (the static method's `new this`).
func CredentialsProviderErrorFrom(err any, args ...any) *ProviderError {
	return from(ClassCredentialsProviderError, err, arg(args, 0))
}

// TokenProviderErrorFrom is TokenProviderError.from(error, options): From with a TokenProviderError.
func TokenProviderErrorFrom(err any, args ...any) *ProviderError {
	return from(ClassTokenProviderError, err, arg(args, 0))
}

func from(class string, err, options any) *ProviderError {
	e := newError(class, jsx.Get(err, "message"), options)
	assign(e, err)
	return e
}

// assign is Object.assign(e, source) (source is not null or undefined, as From read its message).
func assign(e *ProviderError, source any) {
	switch s := source.(type) {
	case *jsvalue.Object:
		for _, k := range s.Keys() {
			e.put(k, s.Get(k))
		}
		for _, sym := range s.SymbolKeys() {
			e.props.SetSymbol(sym, s.GetSymbol(sym))
		}
	case *ProviderError:
		for _, k := range s.props.Keys() {
			e.put(k, s.props.Get(k))
		}
		for _, sym := range s.props.SymbolKeys() {
			e.props.SetSymbol(sym, s.props.GetSymbol(sym))
		}
	case string:
		units := nodebuf.Units(s)
		for i := range units {
			e.put(jsvalue.ToString(i), nodebuf.FromUnits(units[i:i+1]))
		}
	case *jsvalue.TypedArray, []byte:
		n := int(jsx.ToNumber(jsx.Get(source, "length")))
		for i := 0; i < n; i++ {
			key := jsvalue.ToString(i)
			e.put(key, jsx.Get(source, key))
		}
	default:
		if jsvalue.IsArray(source) {
			for i, v := range jsvalue.Items(source) {
				e.put(jsvalue.ToString(i), v)
			}
			return
		}
		if k, ok := source.(js.Keyser); ok && !jsvalue.IsNull(source) {
			for _, key := range k.Keys() {
				e.put(key, js.Get(source, key))
			}
		}
	}
}

// put is the assignment e[key] = value.
func (e *ProviderError) put(key string, value any) {
	switch {
	case key == "message" && e.hasMessage:
		e.message = value
	case key == "stack":
		e.stack, e.hasStack = value, true
	default:
		e.props.Put(key, value)
	}
}

// Constructor is the name of the error's class: ClassProviderError, ClassCredentialsProviderError or
// ClassTokenProviderError. Every one is an instance of ProviderError (and of Error).
func (e *ProviderError) Constructor() string { return e.class }

// Name is error.name.
func (e *ProviderError) Name() any { return e.Get("name") }

// Message is error.message: the own message, or "" (Error.prototype's) when it has none.
func (e *ProviderError) Message() any { return e.Get("message") }

// TryNextLink is error.tryNextLink.
func (e *ProviderError) TryNextLink() any { return e.Get("tryNextLink") }

// Error is the error's message as a string.
func (e *ProviderError) Error() string { return jsvalue.String(e.Message()) }

// Get reads the error's property name: an own property, then what it inherits (Error.prototype's message "", and
// what every object inherits). Its stack is not modelled and reads undefined unless one was assigned.
func (e *ProviderError) Get(name string) any {
	if v, ok := e.props.Lookup(name); ok {
		return v
	}
	switch name {
	case "message":
		if e.hasMessage {
			return e.message
		}
		return ""
	case "stack":
		if e.hasStack {
			return e.stack
		}
		return jsvalue.Undefined{}
	}
	return js.Get(jsvalue.NewObject(), name)
}

// Has is the `in` check of name.
func (e *ProviderError) Has(name string) bool {
	return e.props.Has(name) || name == "message" || name == "stack" || js.ObjectPrototypeNames[name]
}

// Keys lists the enumerable own string keys, in order (Object.keys).
func (e *ProviderError) Keys() []string { return e.props.Keys() }

// SymbolKeys lists the own symbol keys From copied, in order.
func (e *ProviderError) SymbolKeys() []jsvalue.Symbol { return e.props.SymbolKeys() }

// GetSymbol reads an own symbol-keyed property.
func (e *ProviderError) GetSymbol(s jsvalue.Symbol) any { return e.props.GetSymbol(s) }

// HasOwnMessage reports whether the error has an own message: Error's constructor sets one (not enumerable) unless
// given undefined, and From's Object.assign makes one (enumerable) on an error without it, when its source has a
// message key.
func (e *ProviderError) HasOwnMessage() bool { return e.hasMessage || e.props.Has("message") }

func arg(args []any, i int) any {
	if i < len(args) {
		return args[i]
	}
	return jsvalue.Undefined{}
}
