// Copyright (c) 2012 James Halliday, Josh Duff, and other contributors. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from deepmerge 4.3.1 (dist/cjs.js).

// Package deepmerge is a Go translation of the npm package deepmerge@4.3.1 (https://github.com/TehShrike/deepmerge): it
// merges the enumerable properties of two or more objects deeply. The original copyright notice and MIT license are
// preserved in LICENSE.
//
// The package's "main" is dist/cjs.js, which is this package. It is index.js bundled with is-mergeable-object (which
// index.js requires, and which is no dependency of the package: the bundle holds it); index.js itself is no entry point.
//
// Values are JavaScript values in npmgo's model (see internal/js). The options object is read and written as the
// original does: its arrayMerge, isMergeableObject and cloneUnlessOtherwiseSpecified properties are assigned (on a
// *jsvalue.Object, or a host object through its Set), and its functions are called with it as this (arrayMerge,
// isMergeableObject, customMerge) or with no this (a customMerge's result). A function is a Go func, a *jsfunc.Func or
// any value internal/js calls a function; the functions of the original that the options hold (the default arrayMerge
// and isMergeableObject, cloneUnlessOtherwiseSpecified, deepmerge itself as a merge function) are *jsfunc.Func values,
// so that a program can call them. The keys of an object are its own enumerable string keys (Object.keys), then its own
// enumerable symbol keys: a *jsvalue.Object's, an array's indices, a string's indices, a typed array's indices (a []byte
// is a Uint8Array), a *jsfunc.Func's own properties, a host object's through OwnPropertyKeys and HasOwnProperty; Map,
// Set, Date, RegExp and error objects have none. `key in target` is internal/js's Has (with the properties every
// object inherits). The merged objects are new *jsvalue.Object and *jsvalue.Array values; an assignment of the key
// "__proto__" to one is the assignment of its prototype, which the model does not keep (as in jsvalue's Put).
package deepmerge

import (
	"strconv"
	"sync/atomic"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// Error is JavaScript's Error, which All panics with for an argument that is no array.
	Error = jsvalue.Error
	// TypeError is JavaScript's TypeError, which the functions panic with where the original throws one.
	TypeError = jsvalue.TypeError
	// RangeError is JavaScript's RangeError, which the functions panic with past MaxDepth.
	RangeError = jsvalue.RangeError
)

// MaxDepth bounds the nested merges: past it, the functions panic with V8's RangeError "Maximum call stack size
// exceeded", as the original runs out of stack on values that hold themselves (V8 does at a depth of some thousands, by
// what it has compiled).
//
// The merges that one call makes of itself (an object's values, an array's elements, the default merge function of a
// key and the default arrayMerge) are counted from that call, whatever other goroutines do. A function of the caller
// (a custom arrayMerge, the function a customMerge gives, an isMergeableObject) that calls back into the package
// begins a count of its own, as the package cannot follow a call through it: for those, MaxDepth also bounds the calls
// of the exported functions and of the function values (deepmerge, the default arrayMerge,
// cloneUnlessOtherwiseSpecified) that are running at one time, on every goroutine together.
const MaxDepth = 25000

func overflow() *RangeError { return &RangeError{Message: "Maximum call stack size exceeded"} }

// entries counts the calls in flight of the exported functions and of the function values.
var entries atomic.Int64

func enter() {
	if entries.Add(1) > MaxDepth {
		entries.Add(-1)
		panic(overflow())
	}
}

func leave() { entries.Add(-1) }

// isMergeableObject is the bundled is-mergeable-object: a non-null object that is no RegExp, no Date and no React
// element.
func isMergeableObject(value any) bool {
	return isNonNullObject(value) && !isSpecial(value)
}

func isNonNullObject(value any) bool {
	return jsvalue.Truthy(value) && js.TypeOf(value) == "object"
}

func isSpecial(value any) bool {
	switch value.(type) {
	case *jsvalue.RegExp, *jsvalue.Date:
		return true
	}
	return isReactElement(value)
}

// reactElementType is Symbol.for('react.element').
var reactElementType = jsvalue.SymbolFor("react.element")

func isReactElement(value any) bool {
	return js.Same(jsop.Get(value, "$$typeof"), reactElementType)
}

func emptyTarget(val any) any {
	if jsvalue.IsArray(val) {
		return jsvalue.NewArray()
	}
	return jsvalue.NewObject()
}

// call calls the function fn with this, as JavaScript calls f.call(this, ...args) (expr is the callee's source text).
func call(fn any, this any, expr string, args ...any) any {
	return jsop.Call(fn, this, expr, args...)
}

// depth, in the functions below, is the number of nested merges that the call is in (see MaxDepth).

func cloneUnlessOtherwiseSpecified(value any, options any, depth int) any {
	if !js.Same(jsop.Get(options, "clone"), false) &&
		jsvalue.Truthy(call(jsop.Get(options, "isMergeableObject"), options, "options.isMergeableObject", value)) {
		return deepmerge(emptyTarget(value), value, options, depth+1)
	}
	return value
}

func defaultArrayMerge(target, source, options any, depth int) any {
	out := jsvalue.NewArray()
	for _, element := range concat(target, source) {
		out.Push(cloneUnlessOtherwiseSpecified(element, options, depth))
	}
	return out
}

// concat is target.concat(source) for an array target: its elements, then source's when source is an array (a
// spreadable value), or source itself otherwise.
func concat(target, source any) []any {
	if !jsvalue.IsArray(target) {
		if jsvalue.IsNullish(target) {
			panic(js.ReadError(target, "concat"))
		}
		panic(js.NotAFunction("target.concat"))
	}
	items := append([]any(nil), jsvalue.Items(target)...)
	if jsvalue.IsArray(source) {
		return append(items, jsvalue.Items(source)...)
	}
	return append(items, source)
}

// deepmergeFunc is deepmerge as a function value (getMergeFunction's result, which is called with no this).
var deepmergeFunc *jsfunc.Func

// defaultArrayMergeFunc, isMergeableObjectFunc and cloneFunc are the original's functions as values, which deepmerge
// assigns to the options.
var defaultArrayMergeFunc, isMergeableObjectFunc, cloneFunc *jsfunc.Func

// The function values are called by a function of the caller's (the package itself calls the functions they stand
// for): each call is an entry, and counts its merges from 1.
func init() {
	deepmergeFunc = jsfunc.New("deepmerge", 3, func(this any, args ...any) any {
		enter()
		defer leave()
		return deepmerge(arg(args, 0), arg(args, 1), arg(args, 2), 1)
	})
	defaultArrayMergeFunc = jsfunc.New("defaultArrayMerge", 3, func(this any, args ...any) any {
		enter()
		defer leave()
		return defaultArrayMerge(arg(args, 0), arg(args, 1), arg(args, 2), 1)
	})
	isMergeableObjectFunc = jsfunc.New("isMergeableObject", 1, func(this any, args ...any) any {
		return isMergeableObject(arg(args, 0))
	})
	cloneFunc = jsfunc.New("cloneUnlessOtherwiseSpecified", 2, func(this any, args ...any) any {
		enter()
		defer leave()
		return cloneUnlessOtherwiseSpecified(arg(args, 0), arg(args, 1), 1)
	})
}

func arg(args []any, i int) any {
	if i < len(args) {
		return args[i]
	}
	return jsvalue.Undefined{}
}

func getMergeFunction(key any, options any) any {
	if !jsvalue.Truthy(jsop.Get(options, "customMerge")) {
		return deepmergeFunc
	}
	customMerge := call(jsop.Get(options, "customMerge"), options, "options.customMerge", key)
	if js.IsFunction(customMerge) {
		return customMerge
	}
	return deepmergeFunc
}

// getKeys is Object.keys(target).concat(getEnumerableOwnPropertySymbols(target)).
func getKeys(target any) []any {
	var out []any
	switch x := target.(type) {
	case jsvalue.Undefined, nil:
		panic(js.TypeError("Cannot convert undefined or null to object"))
	case *jsvalue.Object:
		if x == nil {
			panic(js.TypeError("Cannot convert undefined or null to object"))
		}
		for _, k := range x.Keys() {
			out = append(out, k)
		}
		for _, s := range x.SymbolKeys() {
			out = append(out, s)
		}
		return out
	case string:
		return indices(jsvalue.Len16(x))
	case []byte:
		return indices(len(x))
	case *jsvalue.TypedArray:
		return indices(x.Length())
	case *jsfunc.Func:
		for _, k := range x.Keys() {
			out = append(out, k)
		}
		return out
	case interface {
		OwnPropertyKeys() []string
		HasOwnProperty(key string) bool
	}:
		// Object.keys asks ownKeys and then each key's descriptor; Object.getOwnPropertySymbols asks ownKeys again
		for _, k := range x.OwnPropertyKeys() {
			if x.HasOwnProperty(k) {
				out = append(out, k)
			}
		}
		x.OwnPropertyKeys()
		return out
	}
	if jsvalue.IsNull(target) {
		panic(js.TypeError("Cannot convert undefined or null to object"))
	}
	if jsvalue.IsArray(target) {
		return indices(len(jsvalue.Items(target)))
	}
	return out
}

func indices(n int) []any {
	out := make([]any, n)
	for i := range out {
		out[i] = strconv.Itoa(i)
	}
	return out
}

// get is v[key] for a string or symbol key.
func get(v any, key any) any {
	if s, ok := key.(jsvalue.Symbol); ok {
		if o, ok := v.(*jsvalue.Object); ok {
			return o.GetSymbol(s)
		}
		return jsvalue.Undefined{}
	}
	return jsop.Get(v, key.(string))
}

// propertyIsOnObject is `property in object`, false where that throws (object is no object).
func propertyIsOnObject(object any, property any) (on bool) {
	if !js.IsObject(object) {
		return false
	}
	if s, ok := property.(jsvalue.Symbol); ok {
		if o, ok := object.(*jsvalue.Object); ok {
			_, has := o.LookupSymbol(s)
			return has
		}
		return false
	}
	return js.Has(object, property.(string))
}

// hasOwnEnumerable is Object.hasOwnProperty.call(target, key) && Object.propertyIsEnumerable.call(target, key).
func hasOwnEnumerable(target any, key any) bool {
	if s, ok := key.(jsvalue.Symbol); ok {
		if o, ok := target.(*jsvalue.Object); ok {
			_, has := o.LookupSymbol(s)
			return has
		}
		return false
	}
	k := key.(string)
	switch x := target.(type) {
	case *jsvalue.Object:
		return x.Has(k)
	case *jsfunc.Func:
		// a function's name and length are its own, but not enumerable
		return x != nil && x.Props.Has(k)
	case interface{ HasOwnProperty(string) bool }:
		// hasOwnProperty and propertyIsEnumerable each ask the descriptor
		return x.HasOwnProperty(k) && x.HasOwnProperty(k)
	}
	for _, own := range getKeys(target) {
		if own == key {
			return true
		}
	}
	return false
}

// propertyIsUnsafe protects from prototype poisoning and unexpected merging up the prototype chain: a key is unsafe
// when it is on target (in it) but is no own enumerable property.
func propertyIsUnsafe(target any, key any) bool {
	return propertyIsOnObject(target, key) && !hasOwnEnumerable(target, key)
}

// put is destination[key] = value.
func put(destination *jsvalue.Object, key any, value any) {
	if s, ok := key.(jsvalue.Symbol); ok {
		destination.SetSymbol(s, value)
		return
	}
	destination.Put(key.(string), value)
}

func mergeObject(target, source, options any, depth int) any {
	destination := jsvalue.NewObject()
	if jsvalue.Truthy(call(jsop.Get(options, "isMergeableObject"), options, "options.isMergeableObject", target)) {
		for _, key := range getKeys(target) {
			put(destination, key, cloneUnlessOtherwiseSpecified(get(target, key), options, depth))
		}
	}
	for _, key := range getKeys(source) {
		if propertyIsUnsafe(target, key) {
			continue
		}

		if propertyIsOnObject(target, key) &&
			jsvalue.Truthy(call(jsop.Get(options, "isMergeableObject"), options, "options.isMergeableObject", get(source, key))) {
			merge := getMergeFunction(key, options)
			t, s := get(target, key), get(source, key)
			if f, ok := merge.(*jsfunc.Func); ok && f == deepmergeFunc {
				// deepmerge itself: the nested merge is counted from this call
				put(destination, key, deepmerge(t, s, options, depth+1))
			} else {
				put(destination, key, call(merge, jsvalue.Undefined{}, "getMergeFunction(...)", t, s, options))
			}
		} else {
			put(destination, key, cloneUnlessOtherwiseSpecified(get(source, key), options, depth))
		}
	}
	return destination
}

// set is options[key] = value: on an object or a host object; an assignment to a primitive does nothing (the module is
// strict, so JavaScript throws for one, which a primitive options object could only meet as a number, a string, a
// boolean or a symbol: not modelled, it panics).
func set(options any, key string, value any) {
	switch o := options.(type) {
	case *jsvalue.Object:
		o.Put(key, value)
		return
	case interface{ Set(string, any) }:
		o.Set(key, value)
		return
	}
	if js.IsObject(options) {
		panic(&Error{Message: "deepmerge: an assignment to options of this kind is not modelled"})
	}
	panic(js.TypeError("Cannot create property '" + key + "' on " + js.TypeOf(options) + " '" + js.Describe(options) + "'"))
}

func deepmerge(target, source, options any, depth int) any {
	if depth > MaxDepth {
		panic(overflow())
	}
	if !jsvalue.Truthy(options) {
		options = jsvalue.NewObject()
	}
	am := jsop.Get(options, "arrayMerge")
	if !jsvalue.Truthy(am) {
		am = defaultArrayMergeFunc
	}
	set(options, "arrayMerge", am)
	im := jsop.Get(options, "isMergeableObject")
	if !jsvalue.Truthy(im) {
		im = isMergeableObjectFunc
	}
	set(options, "isMergeableObject", im)
	// cloneUnlessOtherwiseSpecified is added to `options` so that custom arrayMerge()
	// implementations can use it. The caller may not replace it.
	set(options, "cloneUnlessOtherwiseSpecified", cloneFunc)

	sourceIsArray := jsvalue.IsArray(source)
	targetIsArray := jsvalue.IsArray(target)
	sourceAndTargetTypesMatch := sourceIsArray == targetIsArray

	if !sourceAndTargetTypesMatch {
		return cloneUnlessOtherwiseSpecified(source, options, depth)
	} else if sourceIsArray {
		arrayMerge := jsop.Get(options, "arrayMerge")
		if f, ok := arrayMerge.(*jsfunc.Func); ok && f == defaultArrayMergeFunc {
			// the default arrayMerge: its merges are counted from this call
			return defaultArrayMerge(target, source, options, depth)
		}
		return call(arrayMerge, options, "options.arrayMerge", target, source, options)
	}
	return mergeObject(target, source, options, depth)
}

// Deepmerge is the module, deepmerge(target, source, options): a new value with the enumerable properties of target and
// source merged deeply (source's winning), arrays concatenated (options.arrayMerge); values that options.clone (unless
// false) and options.isMergeableObject allow are cloned. options.customMerge(key) may give the merge function of a key.
func Deepmerge(target, source, options any) any {
	enter()
	defer leave()
	return deepmerge(target, source, options, 1)
}

// All is deepmerge.all(array, options): the elements of array merged into a new object in turn. It panics with an
// Error for an array that is no array.
func All(array any, options any) any {
	if !jsvalue.IsArray(array) {
		panic(&Error{Message: "first argument should be an array"})
	}
	enter()
	defer leave()
	var prev any = jsvalue.NewObject()
	for _, next := range jsvalue.Items(array) {
		prev = deepmerge(prev, next, options, 1)
	}
	return prev
}
