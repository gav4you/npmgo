// Written for the Go translation of dequal 2.0.3 by the npmgo contributors: the Go forms of the JavaScript values that
// Dequal compares (see the package documentation), from npmgo's internal model of JavaScript values.

package dequal

import (
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/pkgs/dequal/internal/jsops"
)

// MaxDepth is the depth of recursion at which Dequal and lite.Dequal panic with a *RangeError, V8's "Maximum call stack
// size exceeded": 25,000 nested calls, which a cyclic value always reaches. It is above the depth at which V8's stack
// runs out on Node's main thread (measured in Node v25.9.0 at about 2,600 to 12,500 levels of nesting, by the kind of
// value and by how V8 has compiled dequal by then), and below the deepest a worker thread reaches, whose stack is
// four times as large by default (about 10,400 to 49,800 levels).
const MaxDepth = jsops.MaxDepth

type (
	// Unsupported is what Dequal and lite.Dequal panic with when they must look inside a Go value that has no
	// counterpart in the model of JavaScript values (a struct, a Go map, a []byte): an error, whose Type is the value's
	// Go type.
	Unsupported = jsops.Unsupported
	// Undefined is JavaScript's undefined.
	Undefined = jsvalue.Undefined
	// Object is an ordered JavaScript plain object.
	Object = jsvalue.Object
	// Symbol is a JavaScript symbol.
	Symbol = jsvalue.Symbol
	// RegExp is a JavaScript regular expression: its source and flags properties.
	RegExp = jsvalue.RegExp
	// Date is a JavaScript Date.
	Date = jsvalue.Date
	// Map is a JavaScript Map.
	Map = jsvalue.Map
	// Set is a JavaScript Set.
	Set = jsvalue.Set
	// ArrayBuffer is a JavaScript ArrayBuffer.
	ArrayBuffer = jsvalue.ArrayBuffer
	// DataView is a JavaScript DataView.
	DataView = jsvalue.DataView
	// TypedArray is a JavaScript typed array.
	TypedArray = jsvalue.TypedArray
	// TypedArrayKind is the constructor of a typed array.
	TypedArrayKind = jsvalue.TypedArrayKind
	// Error is a JavaScript Error.
	Error = jsvalue.Error
	// TypeError is a JavaScript TypeError.
	TypeError = jsvalue.TypeError
	// RangeError is a JavaScript RangeError.
	RangeError = jsvalue.RangeError
)

// The typed-array constructors.
const (
	Int8Array         = jsvalue.Int8Array
	Uint8Array        = jsvalue.Uint8Array
	Uint8ClampedArray = jsvalue.Uint8ClampedArray
	Int16Array        = jsvalue.Int16Array
	Uint16Array       = jsvalue.Uint16Array
	Int32Array        = jsvalue.Int32Array
	Uint32Array       = jsvalue.Uint32Array
	Float16Array      = jsvalue.Float16Array
	Float32Array      = jsvalue.Float32Array
	Float64Array      = jsvalue.Float64Array
	BigInt64Array     = jsvalue.BigInt64Array
	BigUint64Array    = jsvalue.BigUint64Array
)

// Obj builds an *Object from alternating key, value arguments: Obj("a", 1, "b", []any{2}).
func Obj(kv ...any) *Object { return jsvalue.NewObject(kv...) }

// NewSymbol is Symbol(description): a new symbol, unlike every other.
func NewSymbol(description string) Symbol { return jsvalue.NewSymbol(description) }

// NewDate is new Date(t) for a number t (milliseconds since 1970-01-01T00:00:00Z).
func NewDate(t float64) *Date { return jsvalue.NewDate(t) }

// NewMap is new Map([[k1, v1], [k2, v2], ...]), from alternating keys and values.
func NewMap(kv ...any) *Map { return jsvalue.NewMap(kv...) }

// NewSet is new Set([a, b, c]).
func NewSet(items ...any) *Set { return jsvalue.NewSet(items...) }

// NewArrayBuffer returns an ArrayBuffer whose bytes are data (the slice itself, not a copy).
func NewArrayBuffer(data []byte) *ArrayBuffer { return jsvalue.NewArrayBuffer(data) }

// NewDataView is new DataView(buffer, byteOffset, byteLength), byteLength optional.
func NewDataView(buffer *ArrayBuffer, byteOffset int, byteLength ...int) *DataView {
	return jsvalue.NewDataView(buffer, byteOffset, byteLength...)
}

// NewTypedArray is new Kind(buffer, byteOffset, length), length optional.
func NewTypedArray(kind TypedArrayKind, buffer *ArrayBuffer, byteOffset int, length ...int) *TypedArray {
	return jsvalue.NewTypedArray(kind, buffer, byteOffset, length...)
}
