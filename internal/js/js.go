// Package js holds the JavaScript semantics the preact port needs beyond internal/jsvalue: strict and loose
// equality in which a function is identified by its function object (a Go closure by its closure object, so
// each evaluation of a function literal that captures variables is a new function, as each evaluation of a
// JavaScript function expression is), property reads, `in` and calls with V8's TypeErrors, for-in enumeration
// and the for-in copy preact's assign() makes.
//
// Values follow internal/jsvalue's model: undefined is jsvalue.Undefined{}, null is nil (or a nil pointer, func,
// map or slice), numbers are any Go number type, *big.Int is a BigInt, jsvalue.Symbol a symbol, *jsvalue.Object a
// plain object, slices and *jsvalue.Array arrays, Go funcs and values whose JSTypeOf method reports "function"
// functions. Host objects (DOM nodes, events, style declarations) implement Getter, and Haser for `in`.
//
// Written for the preact port (MIT, Copyright (c) 2026 npmgo contributors).
package js

import (
	"math"
	"math/big"
	"reflect"
	"strconv"
	"strings"
	"unicode/utf16"
	"unsafe"

	"github.com/gav4you/npmgo/internal/jsnum"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// Getter is an object with properties a program reads by name (obj[name]): a host object such as a DOM node.
type Getter interface{ Get(name string) any }

// Haser answers the `in` operator (name in obj) for a host object.
type Haser interface{ Has(name string) bool }

// Keyser lists an object's own enumerable string keys in for-in order.
type Keyser interface{ Keys() []string }

// Undefined is JavaScript's undefined.
var Undefined = jsvalue.Undefined{}

// TypeError returns a JavaScript TypeError with V8's message.
func TypeError(msg string) *jsvalue.TypeError { return &jsvalue.TypeError{Message: msg} }

// funcPtr returns the function object of a Go func value: the closure object (or, for a function that
// captures nothing, the static object the compiler emits for it).
func funcPtr(f any) unsafe.Pointer {
	type eface struct{ typ, data unsafe.Pointer }
	return (*eface)(unsafe.Pointer(&f)).data
}

// IsNullish is v == null.
func IsNullish(v any) bool { return jsvalue.IsNullish(v) }

// IsUndefined is v === undefined.
func IsUndefined(v any) bool { return jsvalue.IsUndefined(v) }

// TypeOf is typeof v.
func TypeOf(v any) string {
	if jsvalue.IsUndefined(v) {
		return "undefined"
	}
	return jsvalue.TypeOf(v)
}

// IsFunction is typeof v == 'function'.
func IsFunction(v any) bool { return TypeOf(v) == "function" }

// Truthy is ToBoolean.
func Truthy(v any) bool { return jsvalue.Truthy(v) }

// kind is the ECMAScript type of v: undefined, null, boolean, number, string, symbol, bigint or object
// (functions included).
func kind(v any) string {
	if jsvalue.IsUndefined(v) {
		return "undefined"
	}
	if jsvalue.IsNull(v) {
		return "null"
	}
	switch t := jsvalue.TypeOf(v); t {
	case "function":
		return "object"
	default:
		return t
	}
}

// IsObject reports whether v is an object or a function (not a primitive, null or undefined).
func IsObject(v any) bool { return kind(v) == "object" }

// Same is v === w. Objects compare by identity (jsvalue.Identical): pointers by address, Go funcs by function
// object, slices by their first element's address and length (so two empty slices at one address are the same
// array: Go cannot tell them apart; *jsvalue.Array has identity), and a Go struct value as == compares it, or part
// by part where == cannot (a NaN in it is the same as a NaN there, so the value is the same as itself).
func Same(a, b any) bool {
	if jsvalue.IsNumber(a) || jsvalue.IsNumber(b) {
		if !jsvalue.IsNumber(a) || !jsvalue.IsNumber(b) {
			return false
		}
		return jsvalue.Float(a) == jsvalue.Float(b)
	}
	na, nb := jsvalue.IsNull(a), jsvalue.IsNull(b)
	if na || nb {
		return na && nb
	}
	switch x := a.(type) {
	case string:
		y, ok := b.(string)
		return ok && x == y
	case bool:
		y, ok := b.(bool)
		return ok && x == y
	case jsvalue.Undefined:
		_, ok := b.(jsvalue.Undefined)
		return ok
	case *big.Int:
		y, ok := b.(*big.Int)
		return ok && x.Cmp(y) == 0
	case jsvalue.Symbol:
		y, ok := b.(jsvalue.Symbol)
		return ok && x == y
	}
	return jsvalue.Identical(a, b)
}

// Loose is v == w (the Abstract Equality Comparison).
func Loose(a, b any) bool {
	ta, tb := kind(a), kind(b)
	if ta == tb {
		return Same(a, b)
	}
	nullish := func(t string) bool { return t == "undefined" || t == "null" }
	if nullish(ta) || nullish(tb) {
		return nullish(ta) && nullish(tb)
	}
	switch {
	case ta == "number" && tb == "string":
		return jsvalue.Float(a) == jsvalue.StringToNumber(b.(string))
	case ta == "string" && tb == "number":
		return jsvalue.StringToNumber(a.(string)) == jsvalue.Float(b)
	case ta == "bigint" && tb == "string":
		n, ok := stringToBigInt(b.(string))
		return ok && a.(*big.Int).Cmp(n) == 0
	case ta == "string" && tb == "bigint":
		return Loose(b, a)
	case ta == "boolean":
		return Loose(boolNumber(a.(bool)), b)
	case tb == "boolean":
		return Loose(a, boolNumber(b.(bool)))
	case ta == "object" && tb != "object":
		return Loose(toPrimitive(a), b)
	case tb == "object" && ta != "object":
		return Loose(a, toPrimitive(b))
	case ta == "bigint" && tb == "number":
		return bigEqualsNumber(a.(*big.Int), jsvalue.Float(b))
	case ta == "number" && tb == "bigint":
		return bigEqualsNumber(b.(*big.Int), jsvalue.Float(a))
	}
	return false
}

func boolNumber(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// toPrimitive is ToPrimitive(v, default) for the modelled objects: their string form (valueOf of an ordinary
// object returns the object itself, so toString decides).
func toPrimitive(v any) any { return jsvalue.ToString(v) }

func stringToBigInt(s string) (*big.Int, bool) {
	t := jsvalue.Trim(s)
	if t == "" {
		return new(big.Int), true
	}
	base := 10
	if len(t) > 2 && t[0] == '0' {
		switch t[1] {
		case 'x', 'X':
			base = 16
		case 'o', 'O':
			base = 8
		case 'b', 'B':
			base = 2
		}
		if base != 10 {
			t = t[2:]
		}
	}
	if base == 10 && (strings.HasPrefix(t, "+") || strings.HasPrefix(t, "-")) {
		if len(t) == 1 {
			return nil, false
		}
	} else if strings.ContainsAny(t, "+-") {
		return nil, false
	}
	n, ok := new(big.Int).SetString(t, base)
	return n, ok
}

func bigEqualsNumber(x *big.Int, f float64) bool {
	if math.IsNaN(f) || math.IsInf(f, 0) || f != math.Trunc(f) {
		return false
	}
	bf := new(big.Float).SetInt(x)
	return bf.Cmp(big.NewFloat(f)) == 0
}

// Describe renders v as V8 does in its TypeErrors ("Cannot use 'in' operator to search for 'x' in <v>", "Cannot create
// property 'x' on symbol '<v>'"): String(v), but for a symbol whose description is longer than 128 UTF-16 code units,
// of which V8 writes the first 56 and the last 56 with "...<omitted>..." between them (Node v25.9.0; a string is
// written whole whatever its length). V8 cuts at a code unit, so a cut between the two halves of an astral character
// leaves it a lone surrogate, which a Go string holds as U+FFFD.
func Describe(v any) string {
	if symbol, ok := v.(jsvalue.Symbol); ok {
		if units := utf16.Encode([]rune(symbol.Description())); len(units) > 128 {
			return "Symbol(" + string(utf16.Decode(units[:56])) + "...<omitted>..." +
				string(utf16.Decode(units[len(units)-56:])) + ")"
		}
	}
	return jsvalue.String(v)
}

// ReadError is V8's TypeError for reading property key of null or undefined.
func ReadError(v any, key string) *jsvalue.TypeError {
	what := "undefined"
	if jsvalue.IsNull(v) {
		what = "null"
	}
	return TypeError("Cannot read properties of " + what + " (reading '" + key + "')")
}

// SetError is V8's TypeError for setting property key on null or undefined.
func SetError(v any, key string) *jsvalue.TypeError {
	what := "undefined"
	if jsvalue.IsNull(v) {
		what = "null"
	}
	return TypeError("Cannot set properties of " + what + " (setting '" + key + "')")
}

// NotAFunction is V8's TypeError for calling a value that is not a function; expr is the callee's source text
// (in preact's minified build, as V8 prints it).
func NotAFunction(expr string) *jsvalue.TypeError { return TypeError(expr + " is not a function") }

// NotCallable is V8's TypeError for a value that is not callable where V8 has no source text of the call: a
// callback given to a built-in such as Array.prototype.map. V8 then describes the value (BuildDefaultCallSite):
// its typeof, followed by a string in double quotes (its first 100 UTF-16 code units, then "<...>"), null, true,
// false or a number: "undefined is not a function", "number 5 is not a function", "object is not a function".
func NotCallable(v any) *jsvalue.TypeError {
	site := TypeOf(v)
	switch x := v.(type) {
	case string:
		if units := utf16.Encode([]rune(x)); len(units) > 100 {
			site += " \"" + string(utf16.Decode(units[:100])) + "<...>\""
		} else {
			site += " \"" + x + "\""
		}
	case bool:
		if x {
			site += " true"
		} else {
			site += " false"
		}
	default:
		if jsvalue.IsNull(v) {
			site += " null"
		} else if jsvalue.IsNumber(v) {
			site += " " + jsnum.String(jsvalue.Float(v))
		}
	}
	return TypeError(site + " is not a function")
}

// Is is Object.is(a, b) (SameValue): Same, except that NaN is NaN and +0 is not -0.
func Is(a, b any) bool {
	if jsvalue.IsNumber(a) && jsvalue.IsNumber(b) {
		x, y := jsvalue.Float(a), jsvalue.Float(b)
		if math.IsNaN(x) || math.IsNaN(y) {
			return math.IsNaN(x) && math.IsNaN(y)
		}
		return x == y && math.Signbit(x) == math.Signbit(y)
	}
	return Same(a, b)
}

// ObjectPrototypeNames are the properties every ordinary object inherits from Object.prototype. Nothing may change the
// map after the package starts: goroutines read it without a lock, and the function values of its names are made from
// it then (builtins), so that a name added later would read as null.
var ObjectPrototypeNames = map[string]bool{
	"constructor": true, "__defineGetter__": true, "__defineSetter__": true, "hasOwnProperty": true,
	"__lookupGetter__": true, "__lookupSetter__": true, "isPrototypeOf": true, "propertyIsEnumerable": true,
	"toString": true, "valueOf": true, "__proto__": true, "toLocaleString": true,
}

// arrayPrototypeNames are the properties of Array.prototype (V8, Node v25).
var arrayPrototypeNames = map[string]bool{
	"length": true, "constructor": true, "at": true, "concat": true, "copyWithin": true, "fill": true,
	"find": true, "findIndex": true, "findLast": true, "findLastIndex": true, "lastIndexOf": true, "pop": true,
	"push": true, "reverse": true, "shift": true, "unshift": true, "slice": true, "sort": true, "splice": true,
	"includes": true, "indexOf": true, "join": true, "keys": true, "entries": true, "values": true,
	"forEach": true, "filter": true, "flat": true, "flatMap": true, "map": true, "every": true, "some": true,
	"reduce": true, "reduceRight": true, "toLocaleString": true, "toString": true, "toReversed": true,
	"toSorted": true, "toSpliced": true, "with": true,
}

// functionPrototypeNames are the properties every function has or inherits from Function.prototype.
var functionPrototypeNames = map[string]bool{
	"length": true, "name": true, "arguments": true, "caller": true, "constructor": true, "apply": true,
	"bind": true, "call": true, "toString": true,
}

// Builtin is a built-in function read from a prototype (Object.prototype.toString, ...): a function value
// that the port does not call.
type Builtin struct{ Name string }

// JSTypeOf reports "function".
func (*Builtin) JSTypeOf() string { return "function" }

// builtins holds the function value of each property in ObjectPrototypeNames. They are made when the package starts,
// so every read of one gives the same function (as each read of Object.prototype.toString does), and nothing writes the
// map afterwards: goroutines can read through it at once. The model has no prototypes, so __proto__ has a function
// value like the other eleven, where JavaScript gives an object its prototype (Object.prototype, an object to typeof).
var builtins = func() map[string]*Builtin {
	m := make(map[string]*Builtin, len(ObjectPrototypeNames))
	for name := range ObjectPrototypeNames {
		m[name] = &Builtin{Name: name}
	}
	return m
}()

// builtin is the function value of name, one of ObjectPrototypeNames.
func builtin(name string) *Builtin { return builtins[name] }

// Get is v[key] for the modelled values; it panics with V8's TypeError for null and undefined.
func Get(v any, key string) any {
	switch x := v.(type) {
	case jsvalue.Undefined, nil:
		panic(ReadError(v, key))
	case *jsvalue.Object:
		if x == nil {
			panic(ReadError(nil, key))
		}
		if val, ok := x.Lookup(key); ok {
			return val
		}
		if ObjectPrototypeNames[key] {
			return builtin(key)
		}
		return Undefined
	case string:
		if key == "length" {
			return float64(jsvalue.Len16(x))
		}
		if n, ok := jsvalue.ArrayIndex(key); ok {
			units := utf16Units(x)
			if n < uint64(len(units)) {
				return unitString(units[n])
			}
		}
		return Undefined
	case *jsvalue.Error:
		return errorProp(v, x.Message, "Error", key)
	case *jsvalue.TypeError:
		return errorProp(v, x.Message, "TypeError", key)
	case *jsvalue.RangeError:
		return errorProp(v, x.Message, "RangeError", key)
	case Getter:
		if jsvalue.IsNull(v) {
			panic(ReadError(nil, key))
		}
		return x.Get(key)
	}
	if jsvalue.IsNull(v) {
		panic(ReadError(nil, key))
	}
	if jsvalue.IsArray(v) {
		items := jsvalue.Items(v)
		if key == "length" {
			return float64(len(items))
		}
		if n, ok := jsvalue.ArrayIndex(key); ok {
			if n < uint64(len(items)) {
				return items[n]
			}
		}
		return Undefined
	}
	if key == "length" {
		// a function's length: the parameters a Go func declares (a variadic one is a rest parameter)
		if t := reflect.TypeOf(v); t.Kind() == reflect.Func {
			n := t.NumIn()
			if t.IsVariadic() {
				n--
			}
			return float64(n)
		}
	}
	return Undefined
}

func utf16Units(s string) []uint16 {
	var out []uint16
	for _, r := range s {
		if r > 0xFFFF {
			r -= 0x10000
			out = append(out, uint16(0xD800+(r>>10)), uint16(0xDC00+(r&0x3FF)))
		} else {
			out = append(out, uint16(r))
		}
	}
	return out
}

func unitString(u uint16) string {
	if u >= 0xD800 && u <= 0xDFFF {
		return "�" // a lone surrogate cannot be held by a Go string
	}
	return string(rune(u))
}

// Has is the `in` operator (key in v); it panics with V8's TypeError when v is not an object.
func Has(v any, key string) bool {
	if !IsObject(v) {
		panic(TypeError("Cannot use 'in' operator to search for '" + key + "' in " + Describe(v)))
	}
	switch x := v.(type) {
	case *jsvalue.Object:
		return x.Has(key) || ObjectPrototypeNames[key]
	case Haser:
		return x.Has(key)
	}
	if jsvalue.IsArray(v) {
		if n, ok := jsvalue.ArrayIndex(key); ok {
			return n < uint64(len(jsvalue.Items(v)))
		}
		return arrayPrototypeNames[key] || ObjectPrototypeNames[key]
	}
	if IsFunction(v) {
		return functionPrototypeNames[key] || ObjectPrototypeNames[key]
	}
	return ObjectPrototypeNames[key]
}

// ForIn lists the keys a for-in loop over v visits: the own enumerable string keys of an object, the indices
// of a string or an array, nothing for null, undefined and the other primitives.
func ForIn(v any) []string {
	switch x := v.(type) {
	case jsvalue.Undefined, nil, bool, jsvalue.Symbol, *big.Int:
		return nil
	case *jsvalue.Object:
		return x.Keys()
	case string:
		return indices(jsvalue.Len16(x))
	case Keyser:
		if jsvalue.IsNull(v) {
			return nil
		}
		return x.Keys()
	}
	if jsvalue.IsNumber(v) || jsvalue.IsNull(v) {
		return nil
	}
	if jsvalue.IsArray(v) {
		return indices(len(jsvalue.Items(v)))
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

// Assign is preact's assign(obj, props): for (let i in props) obj[i] = props[i].
func Assign(obj *jsvalue.Object, props any) *jsvalue.Object {
	for _, k := range ForIn(props) {
		obj.Put(k, Get(props, k))
	}
	return obj
}

// Set is the assignment v[key] = value on an object the port models: a *jsvalue.Object (assignment semantics:
// an own __proto__ is overwritten, otherwise __proto__ creates nothing) or a host object with a Set method.
// Assigning to a primitive does nothing (preact's builds are sloppy-mode scripts); null and undefined throw.
func Set(v any, key string, value any) {
	switch x := v.(type) {
	case jsvalue.Undefined, nil:
		panic(SetError(v, key))
	case *jsvalue.Object:
		if x == nil {
			panic(SetError(nil, key))
		}
		x.Put(key, value)
		return
	case interface{ Set(string, any) }:
		if jsvalue.IsNull(v) {
			panic(SetError(nil, key))
		}
		x.Set(key, value)
		return
	}
	if jsvalue.IsNull(v) {
		panic(SetError(nil, key))
	}
}

// Call calls fn with args as JavaScript calls a function (missing arguments are undefined); expr is the callee's
// source text for the TypeError when fn is not callable.
func Call(fn any, expr string, args ...any) any {
	if !IsFunction(fn) {
		panic(NotAFunction(expr))
	}
	r, ok := jsvalue.Call(fn, args...)
	if !ok {
		panic(NotAFunction(expr))
	}
	return r
}

// ToString is "" + v.
func ToString(v any) string { return jsvalue.ToString(v) }

// Identity returns a comparable key for an object's identity that keeps the object alive while the key is
// held: a Go func's function object, a pointer itself.
func Identity(v any) any {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Func {
		return funcPtr(v)
	}
	if rv.IsValid() && rv.Type().Comparable() {
		return v
	}
	return nil
}

// Number is a float64 in V8's String() form, for messages.
func Number(f float64) string { return jsnum.String(f) }

// errorProp reads a property of an error object: its message and name (an error's stack, a V8 stack trace, is
// not modelled and reads undefined). The properties every object inherits read as an object's, with the same function
// values: JavaScript gives an error Error.prototype's toString, its own constructor and, as __proto__, its own
// prototype, none of which is modelled.
func errorProp(v any, message, name, key string) any {
	if jsvalue.IsNull(v) {
		panic(ReadError(nil, key))
	}
	switch key {
	case "message":
		return message
	case "name":
		return name
	}
	if ObjectPrototypeNames[key] {
		return builtin(key)
	}
	return Undefined
}
