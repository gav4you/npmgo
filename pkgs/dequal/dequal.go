// Copyright (c) Luke Edwards <luke.edwards05@gmail.com> (lukeed.com). MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from dequal 2.0.3 (dist/index.js; dist/index.mjs is the same code).

// Package dequal is a Go translation of the npm package dequal@2.0.3 (https://github.com/lukeed/dequal): a deep
// equality check of two JavaScript values. The original copyright notice and MIT license are preserved in LICENSE.
// Dequal is the package's main export (dist/index.js); package lite is its "dequal/lite" entry point.
//
// # Values
//
// Dequal compares JavaScript values as npmgo models them in Go:
//
//	JS                         Go
//	undefined                  Undefined{}
//	null                       nil, or a nil pointer, func or map
//	boolean, string            bool, string
//	number                     any Go integer or float type (as a float64)
//	bigint                     *big.Int
//	symbol                     Symbol (NewSymbol)
//	plain object               *Object (Obj), its own enumerable string keys in JavaScript's order
//	array                      []any, any other slice but []byte, or the internal *jsvalue.Array
//	function                   a Go func (each closure is its own function), or a value whose JSTypeOf method
//	                           reports "function"
//	RegExp                     *RegExp, with Source and Flags as JavaScript's source and flags properties give them
//	                           (new RegExp('a/b') has the source a\/b; the flags are in canonical order: "gi")
//	Date                       *Date (NewDate)
//	Map, Set                   *Map (NewMap), *Set (NewSet)
//	ArrayBuffer, DataView      *ArrayBuffer (NewArrayBuffer), *DataView (NewDataView)
//	typed arrays               *TypedArray (NewTypedArray), of the 12 kinds of Node v25 (Float16Array included)
//	Error, TypeError, RangeError  *Error, *TypeError, *RangeError
//
// Two values are the same value (===) as in JavaScript: numbers by value (NaN is not NaN, -0 is 0), strings, booleans
// and BigInts by value, symbols by identity, and objects by identity (pointers by address, Go funcs by function object,
// slices by their first element's address and their length, so two empty slices are the same array: Go cannot tell
// them apart).
//
// What the model leaves out: prototype chains (an object made by Object.create(proto), with inherited enumerable
// properties, or with a null prototype), class instances, boxed primitives (new Number(1)), holes in arrays, extra
// properties on arrays, functions, Maps, Sets, Dates, RegExps, typed arrays and the rest (m.foo = 1), non-enumerable
// and symbol-keyed properties, getters, Proxies, Node's Buffer and other subclasses of the built-ins, SharedArrayBuffer,
// and resizable or detached buffers. A Go value with no counterpart in the model (a struct, a Go map, a []byte) makes
// Dequal panic with *Unsupported when it must look inside it, rather than answer for a value JavaScript does not
// have; it is still equal to itself, as === needs no model, where Go can tell that it is itself: a pointer, a map, and
// a struct or an array that Go's == compares. (One that holds a slice, a map or a func cannot be told from another,
// and == itself panics when it meets one in an interface field.)
//
// # Behaviour kept from the original
//
//   - Values with different constructors are never equal: [] and {} differ, and so do an Error and a TypeError with the
//     same message. A plain object's own "constructor" property is its constructor, compared with ===, so
//     {constructor: 'x'} equals {constructor: 'x'}, but two objects whose constructor properties are different objects
//     (even equal ones) do not equal each other.
//   - Primitives are equal only when === holds, except NaN, which equals NaN. -0 equals 0.
//   - Dates compare their time values (two invalid Dates differ: NaN !== NaN), RegExps their source and flags.
//   - Arrays compare their lengths and elements, from the last; objects their own enumerable keys and values, so two
//     errors with different messages are equal (message and stack are not enumerable).
//   - A Set or Map entry that is an object matches the first entry of the other with an equal value (key); Map values
//     are then compared with the other's value for that key, read with get, so {a: undefined} and {b: undefined} as
//     one-entry Maps are equal (the missing key reads undefined).
//   - ArrayBuffers compare their bytes; DataViews their bytes as getInt8 reads them; typed arrays their elements with
//     === (a Float64Array holding NaN is not equal to its copy; -0 equals 0).
//   - A cyclic value recurses without end: V8 throws RangeError: Maximum call stack size exceeded where its stack runs
//     out, and Dequal panics with the same *RangeError at MaxDepth (25,000) levels of recursion. On Node's main thread
//     V8's stack runs out at about 2,600 to 12,500 levels of nesting, so a finite value nested more deeply than that,
//     but within MaxDepth, is compared here where Node throws. A worker thread has a larger stack and compares values
//     nested up to about 49,800 levels deep: one nested more deeply than MaxDepth panics here where a worker compares
//     it.
package dequal

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/pkgs/dequal/internal/jsops"
)

// find is find(iter, tar, key): the first key of the Map or Set iter (iter.keys(), a Set's values) that is
// dequal(key, tar), or undefined.
func find(iter any, tar any, depth int) any {
	var keys []any
	if m, ok := iter.(*jsvalue.Map); ok {
		keys = m.Keys()
	} else {
		keys = iter.(*jsvalue.Set).Values()
	}
	for _, key := range keys {
		if dequal(key, tar, depth) {
			return key
		}
	}
	return jsvalue.Undefined{}
}

// is reports ctor === c for a built-in constructor c. (ctor can be any value: a plain object's own "constructor"
// property, which may be a slice or a func, for which Go's == would panic.)
func is(ctor any, c *jsops.Constructor) bool {
	x, ok := ctor.(*jsops.Constructor)
	return ok && x == c
}

// Dequal is dequal(foo, bar): whether foo and bar are deeply equal, by the rules in the package documentation.
func Dequal(foo, bar any) bool { return dequal(foo, bar, 0) }

func dequal(foo, bar any, depth int) bool {
	depth = jsops.Deeper(depth)
	var ctor any
	if js.Same(foo, bar) {
		return true
	}

	if jsvalue.Truthy(foo) && jsvalue.Truthy(bar) {
		ctor = jsops.ConstructorOf(foo)
		if js.Same(ctor, jsops.ConstructorOf(bar)) {
			if is(ctor, jsops.Date) {
				return js.Same(foo.(*jsvalue.Date).GetTime(), bar.(*jsvalue.Date).GetTime())
			}
			if is(ctor, jsops.RegExp) {
				return foo.(*jsvalue.RegExp).String() == bar.(*jsvalue.RegExp).String()
			}

			if is(ctor, jsops.Array) {
				fa, ba := jsvalue.Items(foo), jsvalue.Items(bar)
				n := len(fa)
				if n == len(ba) {
					// while (len-- && dequal(foo[len], bar[len]));
					for {
						n--
						if n < 0 || !dequal(fa[n], ba[n], depth) {
							break
						}
					}
				}
				return n == -1
			}

			if is(ctor, jsops.Set) {
				fs, bs := foo.(*jsvalue.Set), bar.(*jsvalue.Set)
				if fs.Size() != bs.Size() {
					return false
				}
				for _, tmp := range fs.Values() {
					if jsvalue.Truthy(tmp) && jsops.IsObjectType(tmp) {
						tmp = find(bs, tmp, depth)
						if !jsvalue.Truthy(tmp) {
							return false
						}
					}
					if !bs.Has(tmp) {
						return false
					}
				}
				return true
			}

			if is(ctor, jsops.Map) {
				fm, bm := foo.(*jsvalue.Map), bar.(*jsvalue.Map)
				if fm.Size() != bm.Size() {
					return false
				}
				values := fm.Values()
				for i, tmp := range fm.Keys() {
					if jsvalue.Truthy(tmp) && jsops.IsObjectType(tmp) {
						tmp = find(bm, tmp, depth)
						if !jsvalue.Truthy(tmp) {
							return false
						}
					}
					if !dequal(values[i], bm.Get(tmp), depth) {
						return false
					}
				}
				return true
			}

			if is(ctor, jsops.ArrayBuffer) {
				foo = jsvalue.NewTypedArray(jsvalue.Uint8Array, foo.(*jsvalue.ArrayBuffer), 0)
				bar = jsvalue.NewTypedArray(jsvalue.Uint8Array, bar.(*jsvalue.ArrayBuffer), 0)
			} else if is(ctor, jsops.DataView) {
				fv, bv := foo.(*jsvalue.DataView), bar.(*jsvalue.DataView)
				n := fv.ByteLength()
				if n == bv.ByteLength() {
					// while (len-- && foo.getInt8(len) === bar.getInt8(len));
					for {
						n--
						if n < 0 || fv.GetInt8(n) != bv.GetInt8(n) {
							break
						}
					}
				}
				return n == -1
			}

			if jsops.IsView(foo) {
				n := jsops.ByteLength(foo)
				if n == jsops.ByteLength(bar) {
					// while (len-- && foo[len] === bar[len]); (past the last element, both read undefined)
					for {
						n--
						if n < 0 || !js.Same(jsops.Index(foo, n), jsops.Index(bar, n)) {
							break
						}
					}
				}
				return n == -1
			}

			if !jsvalue.Truthy(ctor) || jsops.IsObjectType(foo) {
				n := 0
				for _, k := range jsops.ForIn(foo) {
					if jsops.HasOwn(foo, k) {
						n++
						if !jsops.HasOwn(bar, k) {
							return false
						}
					}
					if !jsops.In(bar, k) || !dequal(jsops.Get(foo, k), jsops.Get(bar, k), depth) {
						return false
					}
				}
				return len(jsops.Keys(bar)) == n
			}
		}
	}

	return jsops.IsNaN(foo) && jsops.IsNaN(bar)
}
