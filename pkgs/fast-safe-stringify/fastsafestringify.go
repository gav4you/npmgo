// Copyright (c) 2016 David Mark Clements. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from fast-safe-stringify 2.1.1 (index.js).

// Package fastsafestringify is a Go translation of the npm package fast-safe-stringify@2.1.1
// (https://github.com/davidmarkclements/fast-safe-stringify): JSON.stringify that writes "[Circular]" where a value
// refers to an object it is inside, and "[...]" past a depth or an edge limit, and a stable variant with sorted keys.
// The original copyright notice and MIT license are preserved in LICENSE.
//
// The package has one build (index.js), which every export condition loads. Its module is Stringify, with Stable (also
// its stableStringify) and itself as its default.
//
// As the original does, it first walks the value and replaces each circular reference (and each object past a limit)
// in its parent with a string, then calls JSON.stringify (internal/jsjson's), and then restores what it replaced, in
// the reverse order. The stable variant also replaces each object below the top with a copy of it whose keys are
// sorted (by UTF-16 code units). An error that JSON.stringify throws (a BigInt, a replacer or toJSON that throws, a
// circle that the walk did not see because a toJSON or a replacer made it) gives the JSON string "[unable to serialize,
// circular reference is too complex to analyze]" instead.
//
// The parts of the original for accessor properties are not ported: the model has no accessor properties (a getter),
// so setReplace always assigns (never redefines a property, nor leaves the value to the replacerStack of a getter that
// cannot be redefined), and replaceGetterValues is never called. A replaced value is assigned as JavaScript assigns it:
// a plain object's and a host object's property (its Set, which a hostx logs), an array's element; the parent of a
// replaced value of another kind panics with an Error that says it is not modelled.
//
// The walk and the restoring go through the module's shared lists (arr), as in the original: Stringify and Stable are
// not safe for use by several goroutines at once.
package fastsafestringify

import (
	"math"
	"sort"
	"strconv"
	"unicode/utf16"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsjson"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// TypeError is JavaScript's TypeError, which the functions panic with where V8 throws one.
	TypeError = jsvalue.TypeError
	// Error is the *jsvalue.Error that the functions panic with for what they do not model.
	Error = jsvalue.Error
)

const (
	limitReplaceNode    = "[...]"
	circularReplaceNode = "[Circular]"
)

// part is an entry of arr: a property of parent that was replaced, and its value before.
type part struct {
	parent any
	key    any // a string, or an int index of an array
	value  any
}

// arr is the module's list of the replaced properties, which each call restores and empties.
var arr []part

// options is defaultOptions() or the caller's.
func defaultOptions() any {
	return jsvalue.NewObject(
		"depthLimit", float64(1<<53-1),
		"edgesLimit", float64(1<<53-1),
	)
}

// unserializable is the result of a JSON.stringify that throws.
const unserializable = `"[unable to serialize, circular reference is too complex to analyze]"`

// Stringify is the module, stringify(obj, replacer, spacer, options): a string, or undefined where JSON.stringify gives
// undefined.
func Stringify(obj, replacer, spacer any, options ...any) any {
	opts := optionsOf(options)
	decirc(obj, "", 0, nil, jsvalue.Undefined{}, 0, opts)
	return stringifyRestoring(obj, replacer, spacer)
}

// Stable is stringify.stable(obj, replacer, spacer, options) (deterministicStringify): Stringify with the keys of each
// object sorted.
func Stable(obj, replacer, spacer any, options ...any) any {
	opts := optionsOf(options)
	tmp := deterministicDecirc(obj, "", 0, nil, jsvalue.Undefined{}, 0, opts)
	if !jsvalue.Truthy(tmp) {
		tmp = obj
	}
	return stringifyRestoring(tmp, replacer, spacer)
}

func optionsOf(options []any) any {
	if len(options) == 0 || jsvalue.IsUndefined(options[0]) {
		return defaultOptions()
	}
	return options[0]
}

// stringifyRestoring is the try/catch/finally of the original: JSON.stringify of obj, or the unserializable string for
// a JavaScript error it throws, and then the replaced properties restored.
func stringifyRestoring(obj, replacer, spacer any) (res any) {
	defer func() {
		for len(arr) != 0 {
			p := arr[len(arr)-1]
			arr = arr[:len(arr)-1]
			assign(p.parent, p.key, p.value)
		}
	}()
	defer func() {
		if r := recover(); r != nil {
			if !isJSError(r) {
				panic(r)
			}
			res = unserializable
		}
	}()
	s, ok := jsjson.Stringify(obj, replacer, spacer)
	if !ok {
		return jsvalue.Undefined{}
	}
	return s
}

// isJSError reports whether a panic is a JavaScript exception (which catch (_) catches), not a failure of Go.
func isJSError(r any) bool {
	switch r.(type) {
	case *jsvalue.Error, *jsvalue.TypeError, *jsvalue.RangeError:
		return true
	}
	return false
}

// assign is parent[key] = value.
func assign(parent, key, value any) {
	switch p := parent.(type) {
	case *jsvalue.Array:
		if i, ok := key.(int); ok && p != nil && i < p.Len() {
			p.SetAt(i, value)
			return
		}
	case *jsvalue.Object:
		if p != nil {
			p.Put(jsop.Key(key), value)
			return
		}
	case interface{ Set(string, any) }:
		if !jsvalue.IsNull(parent) {
			p.Set(jsop.Key(key), value)
			return
		}
	}
	if jsvalue.IsNullish(parent) {
		panic(js.SetError(parent, jsop.Key(key)))
	}
	panic(&Error{Message: "fast-safe-stringify: an assignment to a value of this kind is not modelled"})
}

// setReplace replaces the value val of parent's property k with replace (Object.getOwnPropertyDescriptor(parent, k)
// first: parent must be an object, and k its own property).
func setReplace(replace, val, k, parent any) {
	ownPropertyDescriptor(parent, k)
	assign(parent, k, replace)
	arr = append(arr, part{parent, k, val})
}

// ownPropertyDescriptor is Object.getOwnPropertyDescriptor(parent, k) where its result's get is read: V8's TypeErrors
// for a parent of null or undefined and for no such own property (the result is then undefined).
func ownPropertyDescriptor(parent, k any) {
	if jsvalue.IsNullish(parent) {
		panic(js.TypeError("Cannot convert undefined or null to object"))
	}
	if h, ok := parent.(interface{ HasOwnProperty(string) bool }); ok {
		if !h.HasOwnProperty(jsop.Key(k)) {
			panic(js.ReadError(jsvalue.Undefined{}, "get"))
		}
	}
}

// typeofObject is typeof val === 'object' && val !== null.
func typeofObject(val any) bool { return js.TypeOf(val) == "object" && !js.Same(val, nil) }

// limit reports whether n > options[name], where options[name] is not undefined.
func limit(options any, name string, n float64) bool {
	return js.TypeOf(jsop.Get(options, name)) != "undefined" && jsop.Greater(n, jsop.Get(options, name))
}

// objectKeys is Object.keys(val) of an object that is no array.
func objectKeys(val any) []string {
	switch x := val.(type) {
	case *jsvalue.Object:
		return x.Keys()
	case []byte:
		return indices(len(x))
	case *jsvalue.TypedArray:
		return indices(x.Length())
	case interface {
		OwnPropertyKeys() []string
		HasOwnProperty(key string) bool
	}:
		out := []string{}
		for _, k := range x.OwnPropertyKeys() {
			if x.HasOwnProperty(k) {
				out = append(out, k)
			}
		}
		return out
	case interface{ Keys() []string }:
		return x.Keys()
	}
	return nil
}

func indices(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = strconv.Itoa(i)
	}
	return out
}

// arrayLength is val.length of an array.
func arrayLength(val any) int {
	f := jsvalue.ToNumber(jsop.Get(val, "length"))
	if math.IsNaN(f) || f <= 0 {
		return 0
	}
	return int(f)
}

// MaxDepth bounds the nesting the walks follow: past it, they panic with V8's RangeError "Maximum call stack size
// exceeded", as V8 runs out of stack on values nested some thousands deep.
const MaxDepth = 25000

func overflow(depth float64) {
	if depth > MaxDepth {
		panic(&jsvalue.RangeError{Message: "Maximum call stack size exceeded"})
	}
}

func decirc(val, k any, edgeIndex float64, stack []any, parent any, depth float64, options any) {
	depth++
	overflow(depth)
	if typeofObject(val) {
		for i := range stack {
			if js.Same(stack[i], val) {
				setReplace(circularReplaceNode, val, k, parent)
				return
			}
		}

		if limit(options, "depthLimit", depth) {
			setReplace(limitReplaceNode, val, k, parent)
			return
		}

		if limit(options, "edgesLimit", edgeIndex+1) {
			setReplace(limitReplaceNode, val, k, parent)
			return
		}

		stack = append(stack, val)
		// Optimize for Arrays. Big arrays could kill the performance otherwise!
		if jsvalue.IsArray(val) {
			for i := 0; i < arrayLength(val); i++ {
				decirc(jsop.Get(val, strconv.Itoa(i)), i, float64(i), stack, val, depth, options)
			}
		} else {
			keys := objectKeys(val)
			for i, key := range keys {
				decirc(jsop.Get(val, key), key, float64(i), stack, val, depth, options)
			}
		}
	}
}

// hasToJSON is the original's try { if (typeof val.toJSON === 'function') return } catch (_) { return }: whether the
// walk leaves val alone, because it has a toJSON function (a property of the value's own, or a Date's
// Date.prototype.toJSON) or because the read of its toJSON throws (a host object's Get that panics with a JavaScript
// error).
func hasToJSON(val any) (leave bool) {
	if _, ok := val.(*jsvalue.Date); ok {
		return true
	}
	defer func() {
		if r := recover(); r != nil {
			if !isJSError(r) {
				panic(r)
			}
			leave = true
		}
	}()
	return js.TypeOf(jsop.Get(val, "toJSON")) == "function"
}

// compareFunction is the stable variant's order of keys: by UTF-16 code units.
func compareFunction(a, b string) int {
	x, y := utf16.Encode([]rune(a)), utf16.Encode([]rune(b))
	for i := 0; i < len(x) && i < len(y); i++ {
		if x[i] != y[i] {
			if x[i] < y[i] {
				return -1
			}
			return 1
		}
	}
	return len(x) - len(y)
}

// deterministicDecirc is the stable variant's walk: it gives the sorted copy of a top-level object that is no array
// (and undefined otherwise).
func deterministicDecirc(val, k any, edgeIndex float64, stack []any, parent any, depth float64, options any) any {
	depth++
	overflow(depth)
	if typeofObject(val) {
		for i := range stack {
			if js.Same(stack[i], val) {
				setReplace(circularReplaceNode, val, k, parent)
				return jsvalue.Undefined{}
			}
		}
		if hasToJSON(val) {
			return jsvalue.Undefined{}
		}

		if limit(options, "depthLimit", depth) {
			setReplace(limitReplaceNode, val, k, parent)
			return jsvalue.Undefined{}
		}

		if limit(options, "edgesLimit", edgeIndex+1) {
			setReplace(limitReplaceNode, val, k, parent)
			return jsvalue.Undefined{}
		}

		stack = append(stack, val)
		// Optimize for Arrays. Big arrays could kill the performance otherwise!
		if jsvalue.IsArray(val) {
			for i := 0; i < arrayLength(val); i++ {
				deterministicDecirc(jsop.Get(val, strconv.Itoa(i)), i, float64(i), stack, val, depth, options)
			}
		} else {
			// Create a temporary object in the required way
			tmp := jsvalue.NewObject()
			keys := objectKeys(val)
			sort.SliceStable(keys, func(i, j int) bool { return compareFunction(keys[i], keys[j]) < 0 })
			for i, key := range keys {
				deterministicDecirc(jsop.Get(val, key), key, float64(i), stack, val, depth, options)
				tmp.Put(key, jsop.Get(val, key))
			}
			if !jsvalue.IsUndefined(parent) {
				arr = append(arr, part{parent, k, val})
				assign(parent, k, tmp)
			} else {
				return tmp
			}
		}
	}
	return jsvalue.Undefined{}
}
