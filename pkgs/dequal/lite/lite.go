// Copyright (c) Luke Edwards <luke.edwards05@gmail.com> (lukeed.com). MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from dequal 2.0.3 (lite/index.js; lite/index.mjs is the same code).

// Package lite is a Go translation of the "dequal/lite" entry point of the npm package dequal@2.0.3
// (lite/index.js): dequal without its branches for Sets, Maps, ArrayBuffers, DataViews and typed arrays. The values
// it compares, and the types that build them, are package dequal's; see its documentation.
//
// What leaving those branches out does, as in the original: a Set, a Map, an ArrayBuffer or a DataView is compared
// as an object with no own enumerable keys, so any two Sets are equal, and so are any two Maps, any two ArrayBuffers
// and any two DataViews (a Set and a Map are not: their constructors differ); a typed array is compared as an object
// whose keys are its element indices, so its elements are compared with dequal (a Float64Array holding NaN equals its
// copy, which it does not for dequal). It panics as package dequal's Dequal does: with *dequal.Unsupported for a Go
// value outside the model, and with a *dequal.RangeError at dequal.MaxDepth levels of recursion.
package lite

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/pkgs/dequal/internal/jsops"
)

// is reports ctor === c for a built-in constructor c. (ctor can be any value: a plain object's own "constructor"
// property, which may be a slice or a func, for which Go's == would panic.)
func is(ctor any, c *jsops.Constructor) bool {
	x, ok := ctor.(*jsops.Constructor)
	return ok && x == c
}

// Dequal is dequal(foo, bar) of dequal/lite.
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
