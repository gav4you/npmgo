// Copyright (c) 2017 Evgeny Poberezkin. Copyright (c) 2013 James Halliday. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from fast-json-stable-stringify 2.1.0 (index.js).

// Package fastjsonstablestringify is a Go translation of the npm package fast-json-stable-stringify@2.1.0
// (https://github.com/epoberezkin/fast-json-stable-stringify): JSON.stringify with the keys of each object sorted, by
// default or by a comparator of the caller's. The original copyright notice and MIT license are preserved in LICENSE.
//
// The package has one build (index.js), which every export condition loads.
//
// Values are JavaScript values in npmgo's model (see internal/js). A value's toJSON is read and called as JavaScript
// does (an object's own, a host object's through its Get, a Date's built-in one, which gives its time in ISO format or
// null); an object's keys are its own enumerable string keys (Object.keys: a *jsvalue.Object's, a typed array's
// indices, a host object's through OwnPropertyKeys and HasOwnProperty; a Map, a Set, a RegExp and an error have none).
// The keys are sorted by Array.prototype.sort as V8 runs it (internal/jssort): by UTF-16 code units, or by the
// comparator opts.cmp, which is called as V8 calls a comparator, with the same pairs in the same order.
package fastjsonstablestringify

import (
	"math"
	"math/big"
	"strconv"
	"time"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsnum"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jssort"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// TypeError is JavaScript's TypeError, which Stringify panics with for a circular structure, a BigInt, and where
	// the original throws one otherwise.
	TypeError = jsvalue.TypeError
	// RangeError is JavaScript's RangeError, which Stringify panics with past MaxDepth.
	RangeError = jsvalue.RangeError
	// Undefined is JavaScript's undefined, which Stringify returns for a value JSON has no text for.
	Undefined = jsvalue.Undefined
)

// MaxDepth bounds the nested calls of Stringify: past it, it panics with V8's RangeError "Maximum call stack size
// exceeded", as the original runs out of stack on an array that holds itself (V8 does at a depth of some thousands, by
// what it has compiled).
const MaxDepth = 25000

// dateToJSON stands for Date.prototype.toJSON.
var dateToJSON = func() *jsfunc.Func {
	f := jsfunc.New("toJSON", 1, func(this any, args ...any) any {
		return dateJSON(this.(*jsvalue.Date))
	})
	f.Native = true
	return f
}()

// get is node[key], with the toJSON a Date inherits.
func get(node any, key string) any {
	if _, ok := node.(*jsvalue.Date); ok && key == "toJSON" {
		return dateToJSON
	}
	return jsop.Get(node, key)
}

// dateJSON is Date.prototype.toJSON: null for an invalid date, its toISOString otherwise.
func dateJSON(d *jsvalue.Date) any {
	t := d.GetTime()
	if math.IsNaN(t) || math.IsInf(t, 0) {
		return nil
	}
	tm := time.UnixMilli(int64(t)).UTC()
	year := tm.Year()
	var y string
	switch {
	case year >= 0 && year <= 9999:
		y = pad(year, 4)
	case year < 0:
		y = "-" + pad(-year, 6)
	default:
		y = "+" + pad(year, 6)
	}
	return y + "-" + pad(int(tm.Month()), 2) + "-" + pad(tm.Day(), 2) + "T" + pad(tm.Hour(), 2) + ":" +
		pad(tm.Minute(), 2) + ":" + pad(tm.Second(), 2) + "." + pad(tm.Nanosecond()/1e6, 3) + "Z"
}

func pad(n, width int) string {
	s := strconv.Itoa(n)
	for len(s) < width {
		s = "0" + s
	}
	return s
}

// objectKeys is Object.keys(node) for an object.
func objectKeys(node any) []any {
	var keys []string
	switch x := node.(type) {
	case *jsvalue.Object:
		keys = x.Keys()
	case []byte:
		keys = indices(len(x))
	case *jsvalue.TypedArray:
		keys = indices(x.Length())
	case interface {
		OwnPropertyKeys() []string
		HasOwnProperty(key string) bool
	}:
		for _, k := range x.OwnPropertyKeys() {
			if x.HasOwnProperty(k) {
				keys = append(keys, k)
			}
		}
	}
	out := make([]any, len(keys))
	for i, k := range keys {
		out[i] = k
	}
	return out
}

func indices(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = strconv.Itoa(i)
	}
	return out
}

// toNumber is ToNumber of a comparator's result.
func toNumber(v any) float64 {
	if _, isBigInt := v.(*big.Int); isBigInt {
		panic(js.TypeError("Cannot convert a BigInt value to a number"))
	}
	return jsvalue.ToNumber(v)
}

// compareDefault is Array.prototype.sort's comparison of two strings: by UTF-16 code units.
func compareDefault(x, y any) float64 {
	a, b := x.(string), y.(string)
	switch {
	case jsop.Less(a, b):
		return -1
	case jsop.Less(b, a):
		return 1
	}
	return 0
}

// Stringify is the module, stringify(data, opts): the JSON text of data with the keys of each object sorted, or
// undefined where JSON has none. opts is an object with cmp (a comparator of {key, value} pairs) and cycles (a boolean:
// whether an object met again inside itself is "__cycle__" rather than a TypeError), or a comparator itself. It panics
// with V8's TypeErrors for a circular structure (without cycles), a BigInt, and a comparator that is no function.
func Stringify(data any, opts any) any {
	if !jsvalue.Truthy(opts) {
		opts = jsvalue.NewObject()
	}
	if js.IsFunction(opts) {
		opts = jsvalue.NewObject("cmp", opts)
	}
	cycles := false
	if js.TypeOf(jsop.Get(opts, "cycles")) == "boolean" {
		cycles = jsop.Get(opts, "cycles").(bool)
	}

	var cmp any = jsop.Get(opts, "cmp")
	if jsvalue.Truthy(cmp) {
		f := jsop.Get(opts, "cmp")
		cmp = func(node any) func(a, b any) float64 {
			return func(a, b any) float64 {
				aobj := jsvalue.NewObject("key", a, "value", jsop.Get(node, a.(string)))
				bobj := jsvalue.NewObject("key", b, "value", jsop.Get(node, b.(string)))
				return toNumber(jsop.Call(f, jsvalue.Undefined{}, "f", aobj, bobj))
			}
		}
	}

	var seen []any
	var stringify func(node any, depth int) any
	stringify = func(node any, depth int) any {
		if depth > MaxDepth {
			panic(&RangeError{Message: "Maximum call stack size exceeded"})
		}
		if jsvalue.Truthy(node) && jsvalue.Truthy(get(node, "toJSON")) && js.IsFunction(get(node, "toJSON")) {
			node = jsop.Call(get(node, "toJSON"), node, "node.toJSON")
		}

		if jsvalue.IsUndefined(node) {
			return Undefined{}
		}
		if jsvalue.IsNumber(node) {
			f := jsvalue.Float(node)
			if math.IsNaN(f) || math.IsInf(f, 0) {
				return "null"
			}
			return jsnum.String(f)
		}
		if js.TypeOf(node) != "object" {
			switch x := node.(type) {
			case string:
				return jsvalue.JSONQuote(x)
			case bool:
				return strconv.FormatBool(x)
			case *big.Int:
				panic(js.TypeError("Do not know how to serialize a BigInt"))
			}
			return Undefined{}
		}

		if jsvalue.IsArray(node) {
			out := "["
			items := jsvalue.Items(node)
			for i := 0; i < len(items); i++ {
				if i != 0 {
					out += ","
				}
				if s, ok := stringify(jsop.Get(node, strconv.Itoa(i)), depth+1).(string); ok && s != "" {
					out += s
				} else {
					out += "null"
				}
			}
			return out + "]"
		}

		if jsvalue.IsNull(node) {
			return "null"
		}

		for _, s := range seen {
			if js.Same(s, node) {
				if cycles {
					return jsvalue.JSONQuote("__cycle__")
				}
				panic(js.TypeError("Converting circular structure to JSON"))
			}
		}

		seen = append(seen, node)
		seenIndex := len(seen) - 1
		keys := objectKeys(node)
		switch c := cmp.(type) {
		case func(node any) func(a, b any) float64:
			jssort.Sort(keys, c(node))
		default:
			if !jsvalue.Truthy(c) {
				if !jsvalue.IsUndefined(c) {
					panic(js.TypeError("The comparison function must be either a function or undefined: " + jsvalue.String(c)))
				}
				jssort.Sort(keys, compareDefault)
			}
		}
		out := ""
		for i := 0; i < len(keys); i++ {
			key := keys[i].(string)
			value := stringify(jsop.Get(node, key), depth+1)

			s, ok := value.(string)
			if !ok || s == "" {
				continue
			}
			if out != "" {
				out += ","
			}
			out += jsvalue.JSONQuote(key) + ":" + s
		}
		seen = append(seen[:seenIndex], seen[seenIndex+1:]...)
		return "{" + out + "}"
	}
	return stringify(data, 1)
}
