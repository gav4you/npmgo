// Copyright 2012-2015, Yahoo Inc. Copyrights licensed under the New BSD License (see LICENSE).
// Written for the port of istanbul-lib-coverage 3.2.2 by the npmgo contributors: the JavaScript operations the
// original performs on the values it is given.

package istanbullibcoverage

import (
	"math"
	"math/big"
	"strconv"
	"unicode/utf16"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// NullObject is an object made with no prototype (Object.create(null)), as the original makes a coverage map's data
// and getLineCoverage's map: its own properties are those of the embedded *jsvalue.Object, and it inherits nothing
// (a read of "constructor" or "toString" gives undefined).
type NullObject struct{ *jsvalue.Object }

// NewNullObject is Object.create(null).
func NewNullObject() *NullObject { return &NullObject{jsvalue.NewObject()} }

// Get reads an own property, or undefined.
func (o *NullObject) Get(key string) any { return o.Object.Get(key) }

// Set is an assignment: an own property (a key "__proto__" too, as an object with no prototype has no __proto__
// accessor).
func (o *NullObject) Set(key string, value any) { o.Object.Set(key, value) }

// get is v[key].
func get(v any, key string) any { return jsop.Get(v, key) }

// set is the assignment v[key] = value of strict code.
func set(v any, key string, value any) {
	switch x := v.(type) {
	case *jsvalue.Object:
		if x != nil {
			x.Put(key, value)
			return
		}
	case *NullObject:
		if x != nil {
			x.Set(key, value)
			return
		}
	case *jsvalue.Array:
		if x != nil {
			if n, ok := jsvalue.ArrayIndex(key); ok && int(n) < x.Len() {
				x.SetAt(int(n), value)
				return
			}
		}
	case interface{ Set(string, any) }:
		if !jsvalue.IsNull(v) {
			x.Set(key, value)
			return
		}
	}
	if jsvalue.IsNullish(v) {
		panic(js.SetError(v, key))
	}
	if js.IsObject(v) {
		panic(&Error{Message: "istanbul-lib-coverage: an assignment to a value of this kind is not modelled"})
	}
	panic(js.TypeError("Cannot create property '" + key + "' on " + js.TypeOf(v) + " '" + js.Describe(v) + "'"))
}

// del is the delete operator of strict code on an object's property.
func del(v any, key string) {
	switch x := v.(type) {
	case *jsvalue.Object:
		if x != nil {
			x.Delete(key)
			return
		}
	case *NullObject:
		if x != nil {
			x.Delete(key)
			return
		}
	case interface{ Delete(string) bool }:
		if !jsvalue.IsNull(v) {
			x.Delete(key)
			return
		}
	}
	panic(&Error{Message: "istanbul-lib-coverage: a deletion from a value of this kind is not modelled"})
}

// keyer lists a host object's keys, as a Proxy's ownKeys and getOwnPropertyDescriptor traps do.
type keyer interface {
	OwnPropertyKeys() []string
	HasOwnProperty(key string) bool
}

// keys is Object.keys(v): V8's TypeError for null and undefined.
func keys(v any) []string {
	switch x := v.(type) {
	case jsvalue.Undefined, nil:
		panic(js.TypeError("Cannot convert undefined or null to object"))
	case string:
		out := []string{}
		for i := range utf16.Encode([]rune(x)) {
			out = append(out, strconv.Itoa(i))
		}
		return out
	case *jsvalue.Object:
		if x != nil {
			return x.Keys()
		}
	case *NullObject:
		if x != nil {
			return x.Keys()
		}
	case keyer:
		out := []string{}
		for _, k := range x.OwnPropertyKeys() {
			if x.HasOwnProperty(k) {
				out = append(out, k)
			}
		}
		return out
	case interface{ Keys() []string }:
		if !jsvalue.IsNull(v) {
			return x.Keys()
		}
	case []byte:
		return indexKeys(len(x))
	case *jsvalue.TypedArray:
		if x != nil {
			return indexKeys(x.Length())
		}
	}
	if jsvalue.IsNull(v) {
		panic(js.TypeError("Cannot convert undefined or null to object"))
	}
	if jsvalue.IsArray(v) {
		return indexKeys(len(jsvalue.Items(v)))
	}
	return []string{}
}

func indexKeys(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = strconv.Itoa(i)
	}
	return out
}

// entries is Object.entries(v): each own enumerable key with its value (a host object's keys listed, and then each
// key's descriptor and value read in turn, as EnumerableOwnProperties reads a Proxy's).
func entries(v any) [][2]any {
	var ks []string
	if h, ok := v.(keyer); ok && !jsvalue.IsNull(v) {
		out := [][2]any{}
		for _, k := range h.OwnPropertyKeys() {
			if h.HasOwnProperty(k) {
				out = append(out, [2]any{k, get(v, k)})
			}
		}
		return out
	}
	ks = keys(v)
	out := make([][2]any, len(ks))
	for i, k := range ks {
		out[i] = [2]any{k, get(v, k)}
	}
	return out
}

// values is Object.values(v).
func values(v any) []any {
	es := entries(v)
	out := make([]any, len(es))
	for i, e := range es {
		out[i] = e[1]
	}
	return out
}

// joinKeys is Object.keys(obj).join(',').
func joinKeys(obj any) string {
	out := ""
	for i, k := range keys(obj) {
		if i > 0 {
			out += ","
		}
		out += k
	}
	return out
}

// numeric is ToNumeric(v): a float64, or a *big.Int.
func numeric(v any) any {
	if b, ok := v.(*big.Int); ok && b != nil {
		return b
	}
	return jsvalue.ToNumber(v)
}

// arith is a op b for -, * and / on numbers, V8's TypeError for a BigInt with a number (a BigInt with a BigInt is not
// modelled: the original makes none).
func arith(a, b any, op byte) float64 {
	x, y := numeric(a), numeric(b)
	_, xBig := x.(*big.Int)
	_, yBig := y.(*big.Int)
	if xBig || yBig {
		if xBig != yBig {
			panic(js.TypeError("Cannot mix BigInt and other types, use explicit conversions"))
		}
		panic(&Error{Message: "istanbul-lib-coverage: arithmetic of two BigInts is not modelled"})
	}
	p, q := x.(float64), y.(float64)
	switch op {
	case '-':
		return p - q
	case '*':
		return p * q
	}
	return p / q
}

// percent is lib/percent.js, percent(covered, total).
func percent(covered, total any) float64 {
	if jsop.Greater(total, 0.0) {
		tmp := arith(arith(100000.0, covered, '*'), total, '/')
		return math.Floor(tmp/10) / 100
	}
	return 100.0
}

// typeofObject is typeof v === 'object'.
func typeofObject(v any) bool { return js.TypeOf(v) == "object" }

// spreadValues is the spread of v in a call (f(...v)): an array's elements, a string's code points; V8's TypeError for
// a value that is not iterable (expr is its source text).
func spreadValues(v any, expr string) []any {
	switch x := v.(type) {
	case string:
		out := []any{}
		for _, r := range x {
			out = append(out, string(r))
		}
		return out
	case []byte:
		out := make([]any, len(x))
		for i, b := range x {
			out[i] = float64(b)
		}
		return out
	}
	if jsvalue.IsArray(v) {
		return jsvalue.Items(v)
	}
	if jsvalue.IsNullish(v) {
		panic(js.TypeError(expr + " is not iterable (cannot read property " + jsvalue.ToString(v) + ")"))
	}
	if !js.IsObject(v) || js.TypeOf(v) == "object" {
		panic(js.TypeError("Spread syntax requires ...iterable[Symbol.iterator] to be a function"))
	}
	panic(&Error{Message: "istanbul-lib-coverage: the spread of a value of this kind is not modelled"})
}

// arrayMethod panics as v.name(...) does for a value that is no array (expr is the value's source text).
func arrayMethod(v any, name, expr string) {
	if jsvalue.IsNullish(v) {
		panic(js.ReadError(v, name))
	}
	if js.IsFunction(get(v, name)) {
		panic(&Error{Message: "istanbul-lib-coverage: a " + name + " method of the value's own is not modelled"})
	}
	panic(js.NotAFunction(expr + "." + name))
}
