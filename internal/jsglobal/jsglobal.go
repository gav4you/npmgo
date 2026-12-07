// Package jsglobal holds the global constructors of JavaScript as function values in npmgo's model of JavaScript values
// (see internal/js), so that the ports that compare a value's constructor with one of them (value.constructor ===
// Uint8Array, primitiveConstructors[schema.name] == schema, a.constructor === RegExp) and the tests that give them as
// values share one function for each; with what a value's constructor is (ConstructorOf) and its
// Object.prototype.toString tag (Tag).
//
// The constructors are not callable here: called, they panic with an Error that says so (the ports compare them, and
// never call them).
//
// Written for the small-utils-3 batch (MIT, Copyright (c) 2026 npmgo contributors).
package jsglobal

import (
	"math/big"
	"reflect"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jspromise"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// Names are the names of the constructors, in a fixed order.
var Names = []string{"Object", "Function", "Array", "String", "Number", "Boolean", "Symbol", "BigInt", "Date", "RegExp",
	"Map", "Set", "Error", "TypeError", "RangeError", "Promise", "ArrayBuffer", "DataView"}

var constructors = map[string]*jsfunc.Func{}

func init() {
	for k := jsvalue.Int8Array; k <= jsvalue.BigUint64Array; k++ {
		Names = append(Names, k.String())
	}
	for _, n := range Names {
		f := jsfunc.New(n, 1, func(any, ...any) any {
			panic(&jsvalue.Error{Message: "jsglobal: the constructor " + n + " is not modelled"})
		})
		f.Native = true
		constructors[n] = f
	}
}

// Get is the global constructor of that name (nil for a name of none).
func Get(name string) *jsfunc.Func { return constructors[name] }

// NameOf is the name of a global constructor, or "" for a value that is none.
func NameOf(v any) string {
	if f, ok := v.(*jsfunc.Func); ok {
		for n, c := range constructors {
			if c == f {
				return n
			}
		}
	}
	return ""
}

// ConstructorOf is v.constructor as JavaScript reads it for the modelled values: an own constructor property of a
// plain object, a function object or a host object (through its Get), and otherwise the constructor of the value's
// kind (Object for a plain object and for a Go value of another kind, such as a map). Null and undefined throw V8's
// TypeError.
func ConstructorOf(v any) any {
	switch x := v.(type) {
	case jsvalue.Undefined, nil:
		panic(js.ReadError(v, "constructor"))
	case string:
		return constructors["String"]
	case bool:
		return constructors["Boolean"]
	case jsvalue.Symbol:
		return constructors["Symbol"]
	case *big.Int:
		if x != nil {
			return constructors["BigInt"]
		}
	case *jsvalue.Object:
		if x != nil {
			if c, ok := x.Lookup("constructor"); ok {
				return c
			}
			return constructors["Object"]
		}
	case *jsfunc.Func:
		if x != nil {
			if c, ok := x.Props.Lookup("constructor"); ok {
				return c
			}
			return constructors["Function"]
		}
	case []byte:
		return constructors["Uint8Array"]
	case *jsvalue.TypedArray:
		if x != nil {
			return constructors[x.Kind().String()]
		}
	case *jsvalue.ArrayBuffer:
		if x != nil {
			return constructors["ArrayBuffer"]
		}
	case *jsvalue.DataView:
		if x != nil {
			return constructors["DataView"]
		}
	case *jsvalue.Map:
		if x != nil {
			return constructors["Map"]
		}
	case *jsvalue.Set:
		if x != nil {
			return constructors["Set"]
		}
	case *jsvalue.Date:
		if x != nil {
			return constructors["Date"]
		}
	case *jsvalue.RegExp:
		if x != nil {
			return constructors["RegExp"]
		}
	case *jsvalue.Error:
		if x != nil {
			return constructors["Error"]
		}
	case *jsvalue.TypeError:
		if x != nil {
			return constructors["TypeError"]
		}
	case *jsvalue.RangeError:
		if x != nil {
			return constructors["RangeError"]
		}
	case *jspromise.Promise:
		if x != nil {
			return constructors["Promise"]
		}
	case js.Getter:
		if !jsvalue.IsNull(v) {
			return x.Get("constructor")
		}
	}
	if jsvalue.IsNull(v) {
		panic(js.ReadError(nil, "constructor"))
	}
	if jsvalue.IsNumber(v) {
		return constructors["Number"]
	}
	if jsvalue.IsArray(v) {
		return constructors["Array"]
	}
	if js.IsFunction(v) {
		if reflect.TypeOf(v).Kind() == reflect.Func {
			return constructors["Function"]
		}
		return jsop.Get(v, "constructor")
	}
	return constructors["Object"]
}

// Tag is Object.prototype.toString.call(v): "[object " + the tag of the value's kind + "]" ("Undefined", "Null",
// "Array", "Function", "Error", "Boolean", "Number", "String", "Date", "RegExp", and the Symbol.toStringTag of a Map, a
// Set, a Promise, a Symbol, a BigInt, an ArrayBuffer, a DataView and a typed array; "Object" for any other object, a
// host object included).
func Tag(v any) string {
	tag := "Object"
	switch x := v.(type) {
	case jsvalue.Undefined:
		tag = "Undefined"
	case nil:
		tag = "Null"
	case string:
		tag = "String"
	case bool:
		tag = "Boolean"
	case jsvalue.Symbol:
		tag = "Symbol"
	case *big.Int:
		tag = "BigInt"
		if x == nil {
			tag = "Null"
		}
	case []byte:
		tag = "Uint8Array"
	case *jsvalue.TypedArray:
		tag = x.Kind().String()
	case *jsvalue.ArrayBuffer:
		tag = "ArrayBuffer"
	case *jsvalue.DataView:
		tag = "DataView"
	case *jsvalue.Map:
		tag = "Map"
	case *jsvalue.Set:
		tag = "Set"
	case *jsvalue.Date:
		tag = "Date"
	case *jsvalue.RegExp:
		tag = "RegExp"
	case *jsvalue.Error, *jsvalue.TypeError, *jsvalue.RangeError:
		tag = "Error"
	case *jspromise.Promise:
		tag = "Promise"
	default:
		switch {
		case jsvalue.IsNull(v):
			tag = "Null"
		case jsvalue.IsNumber(v):
			tag = "Number"
		case jsvalue.IsArray(v):
			tag = "Array"
		case js.IsFunction(v):
			tag = "Function"
		}
	}
	return "[object " + tag + "]"
}
