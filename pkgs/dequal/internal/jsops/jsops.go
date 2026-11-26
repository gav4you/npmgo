// Package jsops holds the JavaScript operations that dequal and dequal/lite perform on a value, over npmgo's model of
// JavaScript values (internal/jsvalue): v.constructor, typeof, ArrayBuffer.isView, for-in, hasOwnProperty, the `in`
// operator, a property read and Object.keys. It covers the values that package dequal documents, and panics on any
// other Go value rather than guess what JavaScript would do with it.
//
// Written for the Go translation of dequal 2.0.3 (MIT, Copyright (c) 2026 npmgo contributors).
package jsops

import (
	"math"
	"math/big"
	"reflect"
	"strconv"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// Constructor is a built-in constructor, the value of v.constructor for the values of the model that do not override
// it. Each is one pointer, so === tells them apart (js.Same compares pointers by address).
type Constructor struct{ Name string }

// JSTypeOf reports "function".
func (*Constructor) JSTypeOf() string { return "function" }

// The built-in constructors.
var (
	Object      = &Constructor{"Object"}
	Array       = &Constructor{"Array"}
	Function    = &Constructor{"Function"}
	Number      = &Constructor{"Number"}
	String      = &Constructor{"String"}
	Boolean     = &Constructor{"Boolean"}
	BigInt      = &Constructor{"BigInt"}
	Symbol      = &Constructor{"Symbol"}
	Date        = &Constructor{"Date"}
	RegExp      = &Constructor{"RegExp"}
	Map         = &Constructor{"Map"}
	Set         = &Constructor{"Set"}
	ArrayBuffer = &Constructor{"ArrayBuffer"}
	DataView    = &Constructor{"DataView"}
	Error       = &Constructor{"Error"}
	TypeError   = &Constructor{"TypeError"}
	RangeError  = &Constructor{"RangeError"}
)

// typedArrays holds the constructor of each kind of typed array, by kind.
var typedArrays = func() map[jsvalue.TypedArrayKind]*Constructor {
	m := map[jsvalue.TypedArrayKind]*Constructor{}
	for k := jsvalue.Int8Array; k <= jsvalue.BigUint64Array; k++ {
		m[k] = &Constructor{k.String()}
	}
	return m
}()

// Unsupported is the panic value for a Go value that has no JavaScript counterpart in the model.
type Unsupported struct{ Type string }

func (u *Unsupported) Error() string {
	return "dequal: a Go value of type " + u.Type + " is not a JavaScript value of npmgo's model (see package dequal)"
}

func unsupported(v any) *Unsupported { return &Unsupported{Type: reflect.TypeOf(v).String()} }

// ConstructorOf is v.constructor for a truthy value v (dequal reads it only after `foo && bar`). A plain object's own
// "constructor" property comes first, as in JavaScript ({constructor: 1}.constructor is 1). It panics with
// *Unsupported for a value outside the model.
func ConstructorOf(v any) any {
	switch x := v.(type) {
	case bool:
		return Boolean
	case string:
		return String
	case *big.Int:
		return BigInt
	case jsvalue.Symbol:
		return Symbol
	case *jsvalue.Object:
		if c, ok := x.Lookup("constructor"); ok {
			return c
		}
		return Object
	case *jsvalue.RegExp:
		return RegExp
	case *jsvalue.Date:
		return Date
	case *jsvalue.Map:
		return Map
	case *jsvalue.Set:
		return Set
	case *jsvalue.ArrayBuffer:
		return ArrayBuffer
	case *jsvalue.DataView:
		return DataView
	case *jsvalue.TypedArray:
		return typedArrays[x.Kind()]
	case *jsvalue.Error:
		return Error
	case *jsvalue.TypeError:
		return TypeError
	case *jsvalue.RangeError:
		return RangeError
	}
	switch {
	case jsvalue.IsNumber(v):
		return Number
	case jsvalue.IsArray(v):
		return Array
	case jsvalue.TypeOf(v) == "function":
		return Function
	}
	panic(unsupported(v))
}

// IsObjectType is typeof v === 'object'.
func IsObjectType(v any) bool { return jsvalue.TypeOf(v) == "object" }

// IsNaN is v !== v: true for NaN only.
func IsNaN(v any) bool { return jsvalue.IsNumber(v) && math.IsNaN(jsvalue.Float(v)) }

// IsView is ArrayBuffer.isView(v): a typed array or a DataView.
func IsView(v any) bool {
	switch v.(type) {
	case *jsvalue.TypedArray, *jsvalue.DataView:
		return true
	}
	return false
}

// ByteLength is v.byteLength for a typed array or a DataView.
func ByteLength(v any) int {
	if a, ok := v.(*jsvalue.TypedArray); ok {
		return a.ByteLength()
	}
	return v.(*jsvalue.DataView).ByteLength()
}

// Index is v[i] for a typed array and a non-negative integer i: the element, or undefined past the end.
func Index(v any, i int) any { return v.(*jsvalue.TypedArray).At(i) }

// indices lists "0" to "n-1", the keys of a typed array's elements.
func indices(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = strconv.Itoa(i)
	}
	return out
}

// elementIndex reports whether k is the key of an element of the typed array a, and which: a canonical numeric string
// that is an integer from 0 to a.Length()-1. (A typed array answers for such keys itself, never from its prototype.)
func elementIndex(a *jsvalue.TypedArray, k string) (int, bool) {
	n, ok := jsvalue.ArrayIndex(k)
	if !ok || n >= uint64(a.Length()) {
		return 0, false
	}
	return int(n), true
}

// ForIn lists the keys a for-in loop over v visits, for the objects of the model that reach the generic branch of
// dequal or dequal/lite: a plain object's own keys (the model has no inherited enumerable properties), a typed array's
// element indices, and nothing for an error, a Map, a Set, an ArrayBuffer or a DataView, whose own properties are not
// enumerable (and which carry no others in the model). Arrays, Dates and RegExps have branches of their own in both.
func ForIn(v any) []string {
	switch x := v.(type) {
	case *jsvalue.Object:
		return x.Keys()
	case *jsvalue.TypedArray:
		return indices(x.Length())
	case *jsvalue.Error, *jsvalue.TypeError, *jsvalue.RangeError, *jsvalue.Map, *jsvalue.Set, *jsvalue.ArrayBuffer,
		*jsvalue.DataView:
		return nil
	}
	panic(unsupported(v))
}

// Keys is Object.keys(v): the same keys as ForIn, since the model's objects inherit nothing enumerable.
func Keys(v any) []string { return ForIn(v) }

// HasOwn is Object.prototype.hasOwnProperty.call(v, k) for a key k that ForIn gave for an object of v's kind.
func HasOwn(v any, k string) bool {
	switch x := v.(type) {
	case *jsvalue.Object:
		return x.Has(k)
	case *jsvalue.TypedArray:
		_, ok := elementIndex(x, k)
		return ok
	}
	panic(unsupported(v))
}

// In is k in v, for a key k that ForIn gave for an object of v's kind: an own property, or for a plain object one of
// Object.prototype's (toString, constructor, ...).
func In(v any, k string) bool {
	switch x := v.(type) {
	case *jsvalue.Object:
		return x.Has(k) || js.ObjectPrototypeNames[k]
	case *jsvalue.TypedArray:
		_, ok := elementIndex(x, k)
		return ok
	}
	panic(unsupported(v))
}

// Get is v[k], for a key k that ForIn gave for an object of v's kind and In found in v.
func Get(v any, k string) any {
	switch x := v.(type) {
	case *jsvalue.Object:
		return x.Get(k)
	case *jsvalue.TypedArray:
		if i, ok := elementIndex(x, k); ok {
			return x.At(i)
		}
		return jsvalue.Undefined{}
	}
	panic(unsupported(v))
}

// MaxDepth bounds dequal's recursion. A cyclic value (an object that contains itself) makes dequal recurse without
// end: V8 throws a RangeError where its stack runs out, while a Go stack would grow to its 1 GB limit and end the
// program. The RangeError is raised at this depth instead, as a recoverable panic.
//
// Where V8's stack runs out depends on the thread's stack size and on how V8 has compiled dequal by then. Measured in
// Node v25.9.0 (win32-x64) by bisection, each probe in a new process, the deepest nesting that still compares is, on
// the main thread with the default stack size, about 2,600 levels for nested Sets and Map keys in a process's first
// call (5,000 to 6,000 for nested arrays, objects and Map values) and up to about 12,500 for nested arrays once V8
// has optimised the function; in a worker thread, whose stack is 4 MB by default, about 10,400 to 49,800. MaxDepth is
// above the main thread's limit, so every value the original compares there is compared here. A worker thread (or a
// larger --stack-size) compares values nested more deeply than MaxDepth, which panic here. A level costs about 0.5 KB
// of Go stack (0.65 KB through a Set or a Map key): a cyclic value takes 16 MB of stack before it panics at this
// depth, and would take 64 MB at a bound of 100,000, which is above the worker's limit.
const MaxDepth = 25000

// Deeper returns depth+1, the depth of a nested call, or panics with V8's RangeError at MaxDepth.
func Deeper(depth int) int {
	if depth >= MaxDepth {
		panic(&jsvalue.RangeError{Message: "Maximum call stack size exceeded"})
	}
	return depth + 1
}
