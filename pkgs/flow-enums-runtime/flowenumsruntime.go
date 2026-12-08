// Copyright (c) Facebook, Inc. and its affiliates. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from flow-enums-runtime 0.0.6 (index.js).

// Package flowenumsruntime is a Go translation of the npm package flow-enums-runtime@0.0.6
// (https://github.com/facebook/flow/tree/main/packages/flow-enums-runtime): the runtime of Flow Enums, frozen objects
// of members with the methods isValid, cast, members and getName. The original copyright notice and MIT license are
// preserved in LICENSE.
//
// The package has one build (index.js), which every export condition loads; its module is the function Enum, with
// Enum.Mirrored (both frozen).
//
// An enum is an *Enum: its own properties (non-enumerable, in Object.getOwnPropertyNames' order, symbol keys apart),
// and its prototype's methods, as Go methods called with the enum as this (Object.getPrototypeOf(E).isValid.call(E,
// x)). A program that reads E.isValid reads the enum's own property of that name when it has one, as Get gives it:
// the methods here are the prototype's, as cast calls this.isValid (a member named isValid is what cast calls). The
// prototype's methods called with another this, which the original allows, have no Go form.
//
// Values are JavaScript values in npmgo's model (see internal/js).
package flowenumsruntime

import (
	"sync"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// Undefined is JavaScript's undefined.
	Undefined = jsvalue.Undefined
	// TypeError is JavaScript's TypeError, which the functions panic with where V8 throws one.
	TypeError = jsvalue.TypeError
)

// Enum is an enum object that Enum or Mirrored made.
type Enum struct {
	mirrored bool
	props    *jsvalue.Object // the own properties, which the original defines non-enumerable

	once       sync.Once
	reverseMap *jsvalue.Map
}

// hasOwnProperty is Object.prototype.hasOwnProperty.call(v, key) for the keys a for-in loop gives.
func hasOwnProperty(v any, key string) bool {
	switch x := v.(type) {
	case *jsvalue.Object:
		return x.Has(key)
	case interface{ HasOwnProperty(string) bool }:
		return x.HasOwnProperty(key)
	}
	// the indices of a string, an array or a typed array, which for-in lists, are own properties
	return true
}

// defineProperty is Object.defineProperty(o, key, {value}) on the enum being made: a new property, or the same
// value again (SameValue); another value panics with V8's TypeError, as a property defined without writable or
// configurable cannot be redefined. The message names the key as V8 writes it: a string whole, and a symbol as
// internal/js's Describe gives it (a description longer than 128 UTF-16 code units is shortened).
func (e *Enum) defineProperty(key, value any) {
	if s, ok := key.(jsvalue.Symbol); ok {
		if old, exists := e.props.LookupSymbol(s); exists {
			if !js.Is(old, value) {
				panic(&TypeError{Message: "Cannot redefine property: " + js.Describe(s)})
			}
			return
		}
		e.props.SetSymbol(s, value)
		return
	}
	k := jsvalue.ToString(key)
	if old, exists := e.props.Lookup(k); exists {
		if !js.Is(old, value) {
			panic(&TypeError{Message: "Cannot redefine property: " + k})
		}
		return
	}
	e.props.Set(k, value)
}

// New is the module's function, Enum(members): an enum whose properties are the own enumerable properties of members
// (its for-in keys that hasOwnProperty finds), each with its value.
func New(members any) *Enum {
	o := &Enum{props: jsvalue.NewObject()}
	for _, k := range jsop.ForIn(members) {
		if hasOwnProperty(members, k) {
			// Create non-enumerable properties.
			o.defineProperty(k, jsop.Get(members, k))
		}
	}
	return o
}

// Mirrored is Enum.Mirrored(members): a mirrored enum (a string enum with no member initializers), each of members'
// elements (members.length of them, read by index) a property whose value is itself. Reading length of null or
// undefined panics with V8's TypeError, and so does an element whose key is already a property of another value
// ("Cannot redefine property").
func Mirrored(members any) *Enum {
	o := &Enum{mirrored: true, props: jsvalue.NewObject()}
	length := jsop.Get(members, "length")
	for i := 0.0; jsop.Less(i, length); i++ {
		// Value is same as key. Also, non-enumerable.
		key := jsop.Get(members, js.Number(i))
		value := jsop.Get(members, js.Number(i))
		o.defineProperty(key, value)
	}
	return o
}

// OwnPropertyNames is Object.getOwnPropertyNames(E): the enum's own string keys, index keys first.
func (e *Enum) OwnPropertyNames() []string { return e.props.Keys() }

// Get is E[key]: the own property of a key (a symbol, or a value made a string), or the prototype's method of that
// name (isValid, cast, members, getName: a function value, here the method bound to the enum), or undefined (the
// prototype has no prototype of its own).
func (e *Enum) Get(key any) any {
	if s, ok := key.(jsvalue.Symbol); ok {
		if v, exists := e.props.LookupSymbol(s); exists {
			return v
		}
		return Undefined{}
	}
	k := jsvalue.ToString(key)
	if v, exists := e.props.Lookup(k); exists {
		return v
	}
	switch k {
	case "isValid":
		return func(x any) bool { return e.IsValid(x) }
	case "cast":
		return func(x any) any { return e.Cast(x) }
	case "members":
		return func() []any { return e.Members() }
	case "getName":
		return func(value any) any { return e.GetName(value) }
	}
	return Undefined{}
}

// getReverseMap is the original's getReverseMap(enumObject): a Map from each own property's value to its name, made
// once for each enum (the original keeps it in a WeakMap), in the order of Object.getOwnPropertyNames (a value found
// again keeps its first place and gets the later name).
func (e *Enum) getReverseMap() *jsvalue.Map {
	e.once.Do(func() {
		newReverseMap := jsvalue.NewMap()
		for _, name := range e.props.Keys() {
			newReverseMap.Set(e.props.Get(name), name)
		}
		e.reverseMap = newReverseMap
	})
	return e.reverseMap
}

// IsValid is the prototype's isValid(x): whether x is the value of a member (SameValueZero), and for a mirrored enum
// whether x is a string that is an own property's name.
func (e *Enum) IsValid(x any) bool {
	if e.mirrored {
		if s, ok := x.(string); ok {
			return e.props.Has(s)
		}
		return false
	}
	return e.getReverseMap().Has(x)
}

// Cast is the prototype's cast(x), this.isValid(x) ? x : undefined. this.isValid is the enum's own property of that
// name when it has one, which is called (with the enum as this) when it is a function and panics with V8's TypeError
// when it is not.
func (e *Enum) Cast(x any) any {
	var valid bool
	if own, exists := e.props.Lookup("isValid"); exists {
		valid = jsvalue.Truthy(jsop.Call(own, e, "this.isValid", x))
	} else {
		valid = e.IsValid(x)
	}
	if valid {
		return x
	}
	return Undefined{}
}

// Members is the prototype's members(): the values of the reverse map's keys (the members' values, each once), and
// for a mirrored enum the own properties' names. The original returns an iterator over them; this is what it gives.
func (e *Enum) Members() []any {
	if e.mirrored {
		names := e.props.Keys()
		out := make([]any, len(names))
		for i, n := range names {
			out[i] = n
		}
		return out
	}
	return e.getReverseMap().Keys()
}

// GetName is the prototype's getName(value): the name of the member whose value is value (SameValueZero), or
// undefined; for a mirrored enum, value itself.
func (e *Enum) GetName(value any) any {
	if e.mirrored {
		return value
	}
	return e.getReverseMap().Get(value)
}
