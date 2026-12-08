// Package jsx holds the JavaScript operations the @smithy ports need beyond internal/js and internal/jsop: property
// reads that know the typed arrays, DataViews and ArrayBuffers (their buffer, byteOffset and byteLength) and strings as
// UTF-16 (a lone surrogate held as its generalized UTF-8, see nodebuf.Units), the assignment of strict-mode code (which
// throws on a primitive), method calls with a this, the arithmetic and shift operators with V8's TypeErrors, and the
// constructors new Uint8Array(...), new ArrayBuffer(length) and DataView's setUint8.
//
// Values follow internal/jsvalue's model (see internal/js). A []byte is a Uint8Array over a buffer of its own bytes, at
// offset 0: its buffer is an *jsvalue.ArrayBuffer that shares its bytes (a new one at each read, so two reads are not
// the same object, where JavaScript gives the same ArrayBuffer twice).
//
// Written for the @smithy ports (MIT, Copyright (c) 2026 npmgo contributors).
package jsx

import (
	"math"
	"math/big"
	"strconv"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsnum"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/nodebuf"
)

// Undefined is JavaScript's undefined.
var Undefined = jsvalue.Undefined{}

// ThisCaller is a function that receives this (jsop.ThisCaller): a method call obj.m(...) gives it obj.
type ThisCaller = jsop.ThisCaller

// Get is v[key]. Beyond jsop.Get (internal/js's reads, with a typed array's length and elements), it reads a typed
// array's and a DataView's buffer, byteOffset and byteLength, an ArrayBuffer's byteLength, a []byte as a Uint8Array
// (see the package comment), and a string's length and elements in UTF-16 code units, a lone surrogate as its
// generalized UTF-8. It panics with V8's TypeError for null and undefined.
func Get(v any, key string) any {
	switch x := v.(type) {
	case string:
		units := nodebuf.Units(x)
		if key == "length" {
			return float64(len(units))
		}
		if n, ok := jsvalue.ArrayIndex(key); ok {
			if n < uint64(len(units)) {
				return nodebuf.FromUnits(units[n : n+1])
			}
			return Undefined
		}
	case *jsvalue.TypedArray:
		if x != nil {
			switch key {
			case "buffer":
				return x.Buffer()
			case "byteOffset":
				return float64(x.ByteOffset())
			case "byteLength":
				return float64(x.ByteLength())
			}
		}
	case []byte:
		switch key {
		case "buffer":
			return jsvalue.NewArrayBuffer(x)
		case "byteOffset":
			return 0.0
		case "byteLength":
			return float64(len(x))
		}
	case *jsvalue.DataView:
		if x == nil {
			panic(js.ReadError(nil, key))
		}
		switch key {
		case "buffer":
			return x.Buffer()
		case "byteOffset":
			return float64(x.ByteOffset())
		case "byteLength":
			return float64(x.ByteLength())
		}
		return Undefined
	case *jsvalue.ArrayBuffer:
		if x == nil {
			panic(js.ReadError(nil, key))
		}
		if key == "byteLength" {
			return float64(x.ByteLength())
		}
		return Undefined
	}
	return jsop.Get(v, key)
}

// Has is the `in` operator (key in v), internal/js's, with V8's TypeError when v is not an object.
func Has(v any, key string) bool { return js.Has(v, key) }

// IsView is ArrayBuffer.isView(v): a typed array (a []byte is a Uint8Array) or a DataView.
func IsView(v any) bool {
	switch x := v.(type) {
	case *jsvalue.TypedArray:
		return x != nil
	case *jsvalue.DataView:
		return x != nil
	case []byte:
		return true
	}
	return false
}

// Set is the assignment v[key] = value in strict-mode code: on a *jsvalue.Object (an own __proto__ is overwritten,
// otherwise __proto__ creates nothing) or a host object with a Set method. Strict-mode code throws V8's TypeError for
// a primitive ("Cannot create property 'k' on string 'abc'"), as for null and undefined.
func Set(v any, key string, value any) {
	switch v.(type) {
	case string, bool, jsvalue.Symbol, *big.Int:
		if !jsvalue.IsNull(v) {
			panic(createError(key, v))
		}
	}
	if jsvalue.IsNumber(v) {
		panic(createError(key, v))
	}
	js.Set(v, key, value)
}

// createError is V8's TypeError for creating a property on a primitive in strict-mode code.
func createError(key string, v any) *jsvalue.TypeError {
	return js.TypeError("Cannot create property '" + key + "' on " + jsvalue.TypeOf(v) + " '" + jsvalue.String(v) + "'")
}

// CallMethod is the method call recv[key](...args): this is recv for a ThisCaller, any other function is called
// without it (see jsop.Call). expr is the callee's source text, for V8's TypeError when the property is no function
// ("obj.m is not a function").
func CallMethod(recv any, key, expr string, args ...any) any {
	return jsop.Call(Get(recv, key), recv, expr, args...)
}

// ToNumber is JavaScript's ToNumber (unary +), with V8's TypeErrors for a BigInt and a symbol.
func ToNumber(v any) float64 { return jsvalue.ToNumber(v) }

// toNumeric is ToNumeric(v): a BigInt stays a BigInt, anything else is ToNumber's number (an object by its string,
// as internal/js converts objects).
func toNumeric(v any) any {
	if b, ok := v.(*big.Int); ok && b != nil {
		return b
	}
	return jsvalue.ToNumber(v)
}

var errMix = &jsvalue.TypeError{Message: "Cannot mix BigInt and other types, use explicit conversions"}

// Sub is a - b: both operands to numerics, left first; two BigInts subtract as BigInts, a BigInt with a number
// throws V8's TypeError.
func Sub(a, b any) any {
	x, y := toNumeric(a), toNumeric(b)
	bx, okx := x.(*big.Int)
	by, oky := y.(*big.Int)
	switch {
	case okx && oky:
		return new(big.Int).Sub(bx, by)
	case okx || oky:
		panic(&jsvalue.TypeError{Message: errMix.Message})
	}
	return x.(float64) - y.(float64)
}

// ShiftLeft is a << b on numbers (ToInt32 of a, the count modulo 32); a BigInt with a number throws V8's TypeError,
// and two BigInts are not modelled (none of the ports shifts one).
func ShiftLeft(a, b any) int32 {
	x, y := toNumeric(a), toNumeric(b)
	_, okx := x.(*big.Int)
	_, oky := y.(*big.Int)
	if okx || oky {
		panic(&jsvalue.TypeError{Message: errMix.Message})
	}
	return jsnum.ToInt32(x.(float64)) << (jsnum.ToUint32(y.(float64)) & 31)
}

// toIntegerOrInfinity is ToIntegerOrInfinity of a number.
func toIntegerOrInfinity(f float64) float64 {
	if math.IsNaN(f) {
		return 0
	}
	return math.Trunc(f) + 0 // -0 is 0
}

// maxIndex is 2^53-1, the greatest index ToIndex takes.
const maxIndex = 1<<53 - 1

// maxTypedArrayLength is the greatest length this package allocates for an ArrayBuffer or a typed array: 2^32-1. It
// is the model's limit, not V8's: V8 (Node v25.9.0, 64-bit) takes any length up to 2^53-1 and throws its RangeError
// "Array buffer allocation failed" when the memory is not to be had (new Uint8Array(2 ** 33) is made on a machine
// with the memory, and new Uint8Array(2 ** 37) throws on one without). A longer one panics here with that error,
// before anything is allocated.
const maxTypedArrayLength = 1<<32 - 1

// NewArrayBuffer is new ArrayBuffer(length): ToIndex(length), or V8's RangeError "Invalid array buffer length"; a
// length past maxTypedArrayLength is not allocated ("Array buffer allocation failed").
func NewArrayBuffer(length any) *jsvalue.ArrayBuffer {
	n := toIntegerOrInfinity(ToNumber(length))
	if n < 0 || n > maxIndex {
		panic(&jsvalue.RangeError{Message: "Invalid array buffer length"})
	}
	if n > maxTypedArrayLength {
		panic(&jsvalue.RangeError{Message: "Array buffer allocation failed"})
	}
	return jsvalue.NewArrayBuffer(make([]byte, int(n)))
}

// Uint8ArrayOf is new Uint8Array(buffer, byteOffset, length) (Undefined for a length left out): ToNumber of each
// argument, then nodebuf.Uint8View, which takes ToIndex of each with V8's RangeErrors.
func Uint8ArrayOf(buffer *jsvalue.ArrayBuffer, byteOffset, length any) *jsvalue.TypedArray {
	offset := ToNumber(byteOffset)
	if jsvalue.IsUndefined(length) {
		return nodebuf.Uint8View(buffer, offset, nil)
	}
	n := ToNumber(length)
	return nodebuf.Uint8View(buffer, offset, &n)
}

// NewUint8Array is new Uint8Array(v) with one argument that is no typed array or DataView (the @smithy ports never
// give it one):
//   - an ArrayBuffer: a view of the whole buffer (sharing its bytes);
//   - an array (an *jsvalue.Array or a Go slice other than []byte; JavaScript iterates it), a Set (its values) or a Map
//     (its entries, each an array of key and value): the values, each ToNumber'd and taken modulo 2^8;
//   - any other object: an array-like, whose length (ToLength of v.length) is read first, then each element v[i], as
//     above; a function's length is the parameters its Go func declares (see internal/js);
//   - a primitive: ToIndex(v) zeros ("Invalid typed array length: -1" for a negative number).
//
// A length past maxTypedArrayLength panics with V8's RangeError for memory it cannot allocate ("Array buffer
// allocation failed"), whatever the memory; a length up to it is allocated.
func NewUint8Array(v any) *jsvalue.TypedArray {
	if !js.IsObject(v) {
		number := ToNumber(v)
		n := toIntegerOrInfinity(number)
		if n < 0 || n > maxIndex {
			panic(&jsvalue.RangeError{Message: "Invalid typed array length: " + jsnum.String(number)})
		}
		if n > maxTypedArrayLength {
			panic(&jsvalue.RangeError{Message: "Array buffer allocation failed"})
		}
		return bytesView(make([]byte, int(n)))
	}
	switch x := v.(type) {
	case *jsvalue.ArrayBuffer:
		return jsvalue.NewTypedArray(jsvalue.Uint8Array, x, 0)
	case *jsvalue.Set:
		return fromValues(x.Values())
	case *jsvalue.Map:
		keys, values := x.Keys(), x.Values()
		entries := make([]any, len(keys))
		for i := range keys {
			entries[i] = []any{keys[i], values[i]}
		}
		return fromValues(entries)
	}
	if jsvalue.IsArray(v) {
		return fromValues(jsvalue.Items(v))
	}
	length := toLength(ToNumber(Get(v, "length")))
	if length > maxTypedArrayLength {
		panic(&jsvalue.RangeError{Message: "Array buffer allocation failed"})
	}
	b := make([]byte, int(length))
	for i := range b {
		b[i] = toUint8(ToNumber(Get(v, strconv.Itoa(i))))
	}
	return bytesView(b)
}

// fromValues is the typed array of a list: the array is made first, then each value is converted, in order.
func fromValues(values []any) *jsvalue.TypedArray {
	b := make([]byte, len(values))
	for i, v := range values {
		b[i] = toUint8(ToNumber(v))
	}
	return bytesView(b)
}

// bytesView is a Uint8Array over a new buffer of b.
func bytesView(b []byte) *jsvalue.TypedArray {
	return jsvalue.NewTypedArray(jsvalue.Uint8Array, jsvalue.NewArrayBuffer(b), 0)
}

// toLength is ToLength of a number: its integer part, clamped to 0..2^53-1.
func toLength(f float64) float64 {
	n := toIntegerOrInfinity(f)
	if n <= 0 {
		return 0
	}
	return math.Min(n, maxIndex)
}

// toUint8 is ToUint8: NaN and the infinities are 0, any other number its integer part modulo 2^8.
func toUint8(f float64) byte {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0
	}
	return byte(int64(math.Mod(math.Trunc(f), 256)+256) % 256)
}

// SetUint8 is dataView.setUint8(index, value): ToIndex(index) first (V8's RangeError "Offset is outside the bounds of
// the DataView" for a negative one), then ToNumber(value), then the bounds, then the byte ToUint8(value).
func SetUint8(view *jsvalue.DataView, index, value any) {
	i := toIntegerOrInfinity(ToNumber(index))
	outside := &jsvalue.RangeError{Message: "Offset is outside the bounds of the DataView"}
	if i < 0 || i > maxIndex {
		panic(outside)
	}
	b := toUint8(ToNumber(value))
	if i+1 > float64(view.ByteLength()) {
		panic(outside)
	}
	view.Buffer().Bytes()[view.ByteOffset()+int(i)] = b
}

// SetKey is the assignment obj[key] = value with a key of any value, made a property key when the assignment is made
// (after the value, as V8 does): a symbol is set as a symbol key, anything else by its string (see Set).
func SetKey(obj, key, value any) {
	if s, ok := key.(jsvalue.Symbol); ok {
		if o, isObject := obj.(*jsvalue.Object); isObject && o != nil {
			o.SetSymbol(s, value)
			return
		}
	}
	Set(obj, jsvalue.ToString(key), value)
}

// ForEach is the method call recv.forEach(fn) for a callback that takes (value, index or key, collection): an array's
// (an *jsvalue.Array: its length when the call starts, each element still there when it is reached; a Go slice: its
// elements), a Set's and a Map's (their entries when the call starts), a typed array's (its elements), or the method
// recv has, called with recv as this and the callback. expr is the callee's source text, for V8's TypeError when recv
// has no forEach function ("x.forEach is not a function").
func ForEach(recv any, expr string, fn func(value, index, collection any)) {
	switch x := recv.(type) {
	case *jsvalue.Array:
		if x != nil {
			n := x.Len()
			for k := 0; k < n; k++ {
				if k < x.Len() {
					fn(x.At(k), float64(k), x)
				}
			}
			return
		}
	case *jsvalue.Set:
		if x != nil {
			for _, v := range x.Values() {
				fn(v, v, x)
			}
			return
		}
	case *jsvalue.Map:
		if x != nil {
			keys, values := x.Keys(), x.Values()
			for i := range keys {
				fn(values[i], keys[i], x)
			}
			return
		}
	case *jsvalue.TypedArray:
		if x != nil {
			for k := 0; k < x.Length(); k++ {
				fn(x.At(k), float64(k), x)
			}
			return
		}
	case []byte:
		for k, b := range x {
			fn(float64(b), float64(k), x)
		}
		return
	}
	if jsvalue.IsArray(recv) {
		for k, v := range jsvalue.Items(recv) {
			fn(v, float64(k), recv)
		}
		return
	}
	callback := func(args ...any) any {
		at := func(i int) any {
			if i < len(args) {
				return args[i]
			}
			return Undefined
		}
		fn(at(0), at(1), at(2))
		return Undefined
	}
	jsop.Call(Get(recv, "forEach"), recv, expr, callback)
}

// OwnEnumerable lists the own enumerable properties of v, as Object.keys, Object.assign and the spread {...v} visit
// them: a *jsvalue.Object's string keys in order (with its symbol keys after them, in syms), a host object's Keys (read
// through its Get), an array's and a typed array's indices, a string's (each code unit), and none for anything else
// (null and undefined included; the spread copies nothing from them).
func OwnEnumerable(v any) (keys []string, values []any, syms []jsvalue.Symbol, symValues []any) {
	switch x := v.(type) {
	case *jsvalue.Object:
		if x == nil {
			return
		}
		for _, k := range x.Keys() {
			keys = append(keys, k)
			values = append(values, x.Get(k))
		}
		for _, s := range x.SymbolKeys() {
			syms = append(syms, s)
			symValues = append(symValues, x.GetSymbol(s))
		}
		return
	case string:
		units := nodebuf.Units(x)
		for i := range units {
			keys = append(keys, strconv.Itoa(i))
			values = append(values, nodebuf.FromUnits(units[i:i+1]))
		}
		return
	case *jsvalue.TypedArray, []byte:
		if jsvalue.IsNull(v) {
			return
		}
		n := int(ToNumber(Get(v, "length")))
		for i := 0; i < n; i++ {
			keys = append(keys, strconv.Itoa(i))
			values = append(values, Get(v, strconv.Itoa(i)))
		}
		return
	case js.Keyser:
		if jsvalue.IsNull(v) {
			return
		}
		for _, k := range x.Keys() {
			keys = append(keys, k)
			values = append(values, js.Get(v, k))
		}
		return
	}
	if jsvalue.IsArray(v) {
		for i, item := range jsvalue.Items(v) {
			keys = append(keys, strconv.Itoa(i))
			values = append(values, item)
		}
	}
	return
}

// OwnKeys is Object.keys(v): the own enumerable string keys OwnEnumerable lists, without reading a value (a host
// object's Get is not called).
func OwnKeys(v any) []string {
	switch x := v.(type) {
	case *jsvalue.Object:
		return x.Keys()
	case js.Keyser:
		if jsvalue.IsNull(v) {
			return nil
		}
		return x.Keys()
	}
	keys, _, _, _ := OwnEnumerable(v)
	return keys
}

// Spread is the object literal {...v}: a new object with v's own enumerable properties (see OwnEnumerable), defined
// (not assigned: a key "__proto__" is an own property).
func Spread(v any) *jsvalue.Object {
	o := jsvalue.NewObject()
	keys, values, syms, symValues := OwnEnumerable(v)
	for i, k := range keys {
		o.Set(k, values[i])
	}
	for i, s := range syms {
		o.SetSymbol(s, symValues[i])
	}
	return o
}
