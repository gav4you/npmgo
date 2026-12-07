// Copyright (c) Sindre Sorhus <sindresorhus@gmail.com> (sindresorhus.com). MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from object-assign 4.1.1 (index.js).

// Package objectassign is a Go translation of the npm package object-assign@4.1.1
// (https://github.com/sindresorhus/object-assign): an Object.assign ponyfill. The original copyright notice and MIT
// license are preserved in LICENSE.
//
// The package has one build (index.js), which every export condition loads. Its export is
// `shouldUseNative() ? Object.assign : function (target, source) {...}`: shouldUseNative checks that Object.assign
// exists and that the engine has none of three old V8 bugs of the order of keys, which no engine Node runs on has. So
// the module is Object.assign itself (the parity tests check that the export is that very function), which is
// ObjectAssign; the ponyfill, which the module is only where Object.assign is missing, is Ponyfill (the parity tests
// record it by loading the module with Object.assign deleted).
//
// Values are JavaScript values in npmgo's model (see internal/js). The keys of a source are its own enumerable keys,
// string keys in JavaScript's order and then symbol keys: a *jsvalue.Object's, an array's or a []any's indices, a
// string's indices (one per UTF-16 code unit), a typed array's indices (a []byte is a Uint8Array), a *jsfunc.Func's own
// properties, a host object's (through OwnPropertyKeys and HasOwnProperty, as a Proxy's ownKeys and getOwnPropertyDescriptor); a Map, a Set, a Date, a RegExp, an error and a Go func have none. A
// target is a *jsvalue.Object (a "__proto__" key is the assignment of its prototype, which the model does not keep, as
// in jsvalue's Put), a *jsvalue.Array (an index, at most MaxGap past its end), a []any (an index within it), a []byte
// (an index: the value converted to a byte as a Uint8Array converts it, and ignored past its end), a *jsfunc.Func or a
// host object with a Set; an assignment that the model cannot make (another key or another kind of target, and a
// target that is a primitive, which JavaScript wraps in an object) panics with an *Error that says it is not
// modelled.
package objectassign

import (
	"math"
	"strconv"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// TypeError is JavaScript's TypeError, which the functions panic with for a target that is null or undefined.
	TypeError = jsvalue.TypeError
	// Error is the *jsvalue.Error that the functions panic with for what the model does not hold.
	Error = jsvalue.Error
)

// MaxGap is the greatest number of elements that an assignment past the end of a *jsvalue.Array adds before the one it
// assigns (as undefined elements; JavaScript leaves holes there).
const MaxGap = 1 << 16

func notModelled(what string) *Error {
	return &Error{Message: "object-assign: " + what + " is not modelled"}
}

// key is a property key: a string or a jsvalue.Symbol.
type key = any

// ownEnumerableKeys lists the own enumerable keys of from (ToObject(from)), string keys first.
func ownEnumerableKeys(from any) []key {
	var out []key
	switch x := from.(type) {
	case *jsvalue.Object:
		for _, k := range x.Keys() {
			out = append(out, k)
		}
		for _, s := range x.SymbolKeys() {
			out = append(out, s)
		}
		return out
	case string:
		for i := 0; i < jsvalue.Len16(x); i++ {
			out = append(out, strconv.Itoa(i))
		}
		return out
	case []byte:
		for i := range x {
			out = append(out, strconv.Itoa(i))
		}
		return out
	case *jsvalue.TypedArray:
		for i := 0; i < x.Length(); i++ {
			out = append(out, strconv.Itoa(i))
		}
		return out
	case *jsfunc.Func:
		for _, k := range x.Keys() {
			out = append(out, k)
		}
		return out
	case ownKeyser:
		for _, k := range x.OwnPropertyKeys() {
			out = append(out, k)
		}
		return out
	}
	if jsvalue.IsArray(from) {
		for i := range jsvalue.Items(from) {
			out = append(out, strconv.Itoa(i))
		}
	}
	return out
}

// ownKeyser is a host object: OwnPropertyKeys is its [[OwnPropertyKeys]] (a Proxy's ownKeys), and HasOwnProperty its
// [[GetOwnProperty]] (a Proxy's getOwnPropertyDescriptor), which tells whether a key is own and enumerable.
type ownKeyser interface {
	OwnPropertyKeys() []string
	HasOwnProperty(key string) bool
}

// enumerable is whether from's own key k is enumerable: asked of a host object (Object.assign asks before it reads
// each key), and true of the other values' keys that ownEnumerableKeys lists.
func enumerable(from any, k key) bool {
	if h, ok := from.(ownKeyser); ok {
		if s, ok := k.(string); ok {
			return h.HasOwnProperty(s)
		}
	}
	return true
}

// get is from[k].
func get(from any, k key) any {
	if s, ok := k.(jsvalue.Symbol); ok {
		if o, ok := from.(*jsvalue.Object); ok {
			return o.GetSymbol(s)
		}
		return jsvalue.Undefined{}
	}
	return jsop.Get(from, k.(string))
}

// toUint8 is ToUint8(ToNumber(v)): the byte a Uint8Array stores for v.
func toUint8(v any) byte {
	f := jsvalue.ToNumber(v)
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0
	}
	return byte(int64(math.Mod(math.Trunc(f), 256)+256) % 256)
}

// set is the assignment to[k] = v, which throws where it fails (Object.assign's Set(to, key, v, true)).
func set(to any, k key, v any) {
	if s, ok := k.(jsvalue.Symbol); ok {
		if o, ok := to.(*jsvalue.Object); ok {
			o.SetSymbol(s, v)
			return
		}
		panic(notModelled("an assignment of a symbol key to a target of this kind"))
	}
	name := k.(string)
	switch t := to.(type) {
	case *jsvalue.Object:
		t.Put(name, v)
		return
	case *jsvalue.Array:
		if n, ok := jsvalue.ArrayIndex(name); ok && n <= uint64(t.Len())+MaxGap {
			t.SetAt(int(n), v)
			return
		}
	case []any:
		if n, ok := jsvalue.ArrayIndex(name); ok && n < uint64(len(t)) {
			t[n] = v
			return
		}
	case []byte:
		if n, ok := jsvalue.ArrayIndex(name); ok {
			b := toUint8(v)
			if n < uint64(len(t)) {
				t[n] = b
			}
			return
		}
	case *jsfunc.Func:
		if name != "name" && name != "length" {
			t.Set(name, v)
			return
		}
	case interface{ Set(string, any) }:
		if !jsvalue.IsNull(to) {
			t.Set(name, v)
			return
		}
	}
	panic(notModelled("an assignment of " + strconv.Quote(name) + " to a " + js.TypeOf(to) + " target of this kind"))
}

// toObject is ToObject(target) for a target: null and undefined throw msg; a primitive is not modelled.
func toObject(target any, msg string) any {
	if jsvalue.IsNullish(target) {
		panic(&TypeError{Message: msg})
	}
	switch js.TypeOf(target) {
	case "object", "function":
		return target
	}
	panic(notModelled("a " + js.TypeOf(target) + " target (JavaScript wraps it in an object)"))
}

// ObjectAssign is the module, Object.assign(target, ...sources): the own enumerable properties of each source that is
// not null or undefined, assigned to target in order (string keys, then symbol keys), and target. It panics with V8's
// TypeError for a target that is null or undefined.
func ObjectAssign(target any, sources ...any) any {
	to := toObject(target, "Cannot convert undefined or null to object")
	for _, source := range sources {
		if jsvalue.IsNullish(source) {
			continue
		}
		for _, k := range ownEnumerableKeys(source) {
			if enumerable(source, k) {
				set(to, k, get(source, k))
			}
		}
	}
	return to
}

// Ponyfill is the original's function(target, source), the module where Object.assign is missing: for each argument
// after target, the keys that a for-in loop lists and that are its own, then its own enumerable symbol keys, assigned
// to target; null and undefined arguments are empty objects (Object(null)). It panics with a TypeError for a target
// that is null or undefined.
func Ponyfill(target any, sources ...any) any {
	to := toObject(target, "Object.assign cannot be called with null or undefined")

	for s := 0; s < len(sources); s++ {
		from := sources[s]
		if jsvalue.IsNullish(from) {
			from = jsvalue.NewObject()
		}

		if h, ok := from.(ownKeyser); ok {
			// a for-in loop over a Proxy: its ownKeys, then for each key its getOwnPropertyDescriptor (the loop's
			// check that the key is still there and enumerable) before the body runs; then getOwnPropertySymbols,
			// which asks ownKeys again (a host object has no symbol keys)
			for _, k := range h.OwnPropertyKeys() {
				if !h.HasOwnProperty(k) {
					continue
				}
				if h.HasOwnProperty(k) {
					set(to, k, get(from, k))
				}
			}
			h.OwnPropertyKeys()
			continue
		}

		for _, k := range forIn(from) {
			if hasOwnProperty(from, k) {
				set(to, k, get(from, k))
			}
		}

		if o, ok := from.(*jsvalue.Object); ok {
			for _, symbol := range o.SymbolKeys() {
				set(to, symbol, o.GetSymbol(symbol))
			}
		}
	}

	return to
}

// forIn lists the keys a for-in loop over Object(from) visits: its own enumerable string keys (no value of the model
// inherits an enumerable one).
func forIn(from any) []string {
	var out []string
	for _, k := range ownEnumerableKeys(from) {
		if s, ok := k.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// hasOwnProperty is hasOwnProperty.call(from, k) for a key that forIn lists, which is an own key of from.
func hasOwnProperty(from any, k string) bool {
	if h, ok := from.(interface{ HasOwnProperty(string) bool }); ok {
		return h.HasOwnProperty(k)
	}
	return true
}
