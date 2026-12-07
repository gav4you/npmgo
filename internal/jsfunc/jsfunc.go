// Package jsfunc is a JavaScript function object in npmgo's model of JavaScript values (see internal/js): a callable
// value with own properties, which the ports of once and wrappy make and copy properties onto, and which the parity
// tests of the small-utils-2 batch script.
//
// A *Func is a function to typeof (JSTypeOf), is called with a this (internal/jsop's ThisCaller) or without one
// (jsvalue's Caller: this is then undefined), and holds own properties in a *jsvalue.Object: internal/js reads them
// through Get, assigns them through Set, and lists them through Keys. Its name and length are not own enumerable
// properties (as a JavaScript function's are not), and read as Name and Length; the other properties every function
// inherits (apply, call, bind, toString, ...) read as internal/js's built-in function values.
//
// Written for the small-utils-2 batch (MIT, Copyright (c) 2026 npmgo contributors).
package jsfunc

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// GlobalThis stands for globalThis, the global object, which a function of sloppy (non-strict) code gets as its this
// when it is called with this undefined or null (SloppyThis). The model has no global object's properties: it is only
// a value of its own.
var GlobalThis = &Global{}

// Global is the type of GlobalThis.
type Global struct{ _ byte }

// SloppyThis is the this that a function of sloppy code sees for the this it is called with: globalThis for undefined
// and null. (A primitive this, which sloppy code sees as an object that wraps it, is given as it is: the wrapper objects
// are not modelled.)
func SloppyThis(this any) any {
	if jsvalue.IsNullish(this) {
		return GlobalThis
	}
	return this
}

// Func is a JavaScript function object.
type Func struct {
	// Name and Length are the function's name and length properties.
	Name   string
	Length int
	// Native reports whether the function's source text is "function name() { [native code] }" (a built-in or bound
	// function), which a program can tell by Function.prototype.toString; a function written in JavaScript has its
	// own source text, which no Go value holds.
	Native bool
	// Call is the function's body, called with this and the arguments.
	Call func(this any, args ...any) any
	// Props are the own enumerable string-keyed properties, in JavaScript's order.
	Props *jsvalue.Object
}

// New returns a function object of name and length whose body is call, with no own properties.
func New(name string, length int, call func(this any, args ...any) any) *Func {
	return &Func{Name: name, Length: length, Call: call, Props: jsvalue.NewObject()}
}

// JSTypeOf reports "function".
func (f *Func) JSTypeOf() string { return "function" }

// CallThis calls the function with this, as f.call(this, ...args) does.
func (f *Func) CallThis(this any, args ...any) any { return f.Call(this, args...) }

// CallJS calls the function without a this (undefined), as a plain call f(...args) in strict code does.
func (f *Func) CallJS(args ...any) any { return f.Call(jsvalue.Undefined{}, args...) }

// Get reads property key: an own property, then name and length, then what every function inherits.
func (f *Func) Get(key string) any {
	if v, ok := f.Props.Lookup(key); ok {
		return v
	}
	switch key {
	case "name":
		return f.Name
	case "length":
		return float64(f.Length)
	}
	if js.Has(func() {}, key) {
		// a property of Function.prototype or Object.prototype: internal/js's built-in value for Object.prototype's,
		// a function value for the others (apply, bind, call), which the ports never call
		if js.ObjectPrototypeNames[key] {
			return js.Get(jsvalue.NewObject(), key)
		}
		return protoFunc(key)
	}
	return jsvalue.Undefined{}
}

// Has is the `in` operator.
func (f *Func) Has(key string) bool { return f.Props.Has(key) || js.Has(func() {}, key) }

// HasOwnProperty is Object.prototype.hasOwnProperty.call(f, key): an own enumerable property, name or length.
func (f *Func) HasOwnProperty(key string) bool {
	return f.Props.Has(key) || key == "name" || key == "length"
}

// Set is the assignment f[key] = value: an own property (an assignment to name or length, which are not writable,
// does nothing, as in sloppy code; in strict code it throws, which the ports never do).
func (f *Func) Set(key string, value any) {
	if key == "name" || key == "length" {
		return
	}
	f.Props.Set(key, value)
}

// Keys lists the own enumerable string keys (Object.keys).
func (f *Func) Keys() []string { return f.Props.Keys() }

// protoFuncs are the function values of Function.prototype's methods, one per name, so that each read of one gives
// the same value.
var protoFuncs = map[string]*Func{}

func init() {
	for _, name := range []string{"apply", "bind", "call", "constructor"} {
		protoFuncs[name] = &Func{Name: name, Native: true, Props: jsvalue.NewObject(), Call: func(any, ...any) any {
			panic(&jsvalue.Error{Message: "jsfunc: Function.prototype." + name + " is not modelled"})
		}}
	}
}

func protoFunc(key string) any {
	if f, ok := protoFuncs[key]; ok {
		return f
	}
	return jsvalue.Undefined{}
}
