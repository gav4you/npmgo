// Package jsjson is JSON.stringify(value, replacer, space) as ECMA-262 specifies it and V8 runs it (Node v25.9.0), over
// npmgo's model of JavaScript values (see internal/js): a replacer function called with the holder as this, a replacer
// array of property names, the indentation of a number or a string space, toJSON methods, and V8's TypeErrors (a BigInt,
// a circular structure, with V8's description of the circle) and its RangeError past MaxDepth. It is what the ports of
// json-stringify-safe and fast-safe-stringify call where the originals call JSON.stringify; jsvalue.JSONStringify is the
// replacer-less JSON.stringify of the React and preact ports, which this package leaves as it is.
//
// The values are read as JavaScript reads them:
//   - an object's properties are its own enumerable string keys in order (a *jsvalue.Object's Keys; a host object's
//     OwnPropertyKeys filtered by HasOwnProperty, which logs as a Proxy's ownKeys and getOwnPropertyDescriptor traps
//     do; a typed array's indices, a []byte's too), each read by internal/jsop's Get (a host's through its Get);
//   - an array (jsvalue.IsArray) is serialized by index; a function (typeof "function") is no value, as undefined and
//     a symbol are;
//   - toJSON is read from each object and BigInt (a property of the value's own, or a Date's toJSON, which gives the
//     date's ISO string, or null for an invalid date); a Map, a Set, a RegExp, an Error, an ArrayBuffer and a DataView
//     have no enumerable properties ("{}");
//   - the wrapper objects of primitives (new Number(1)) are not modelled, so a replacer array's elements and space are
//     read as primitives;
//   - the model has no prototypes: a replacer array that names "__proto__" reads, in JavaScript, the prototype of each
//     object (and writes it: "__proto__":{"__proto__":null} for a plain object); here the name reads as the function
//     that internal/js gives every inherited name, which is no value, so the key is left out. An own "__proto__"
//     property is a property like any other.
//
// A Go value of any other kind (a map, a struct) is an object with no properties.
//
// Written for the small-utils-3 batch (MIT, Copyright (c) 2026 npmgo contributors).
package jsjson

import (
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsnum"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// MaxDepth bounds the nesting of objects and arrays that Stringify follows: past it, it panics with V8's RangeError
// "Maximum call stack size exceeded", as V8 runs out of stack on values nested some thousands deep.
const MaxDepth = 25000

// ConstructorNamer is a value of a port's own type that is an instance of a class: its constructor's name, which V8's
// description of a circular structure gives ("object with constructor 'Element'").
type ConstructorNamer interface{ JSConstructorName() string }

// keyLister is a host object whose keys a Proxy's ownKeys trap lists.
type keyLister interface {
	OwnPropertyKeys() []string
	HasOwnProperty(key string) bool
}

// Keyser is a value of a port's own type that lists its own enumerable string keys (Object.keys).
type Keyser interface{ Keys() []string }

type frame struct {
	key   any // the key the object was reached by: a string, or an int index of an array
	value any
	array bool
}

type state struct {
	replacerFunction any
	propertyList     []string
	hasList          bool
	gap              string
	hasGap           bool // V8 writes line breaks and ": " for any gap, an empty one too (a space between 0 and 1)
	indent           string
	stack            []frame
}

// Stringify is JSON.stringify(value, replacer, space): the JSON text and true, or false where JSON.stringify returns
// undefined (for undefined, a function or a symbol, or what a replacer or toJSON turns into one).
func Stringify(value, replacer, space any) (string, bool) {
	st := &state{}
	if js.IsObject(replacer) {
		if js.IsFunction(replacer) {
			st.replacerFunction = replacer
		} else if jsvalue.IsArray(replacer) {
			st.hasList = true
			seen := map[string]bool{}
			n := toLength(jsop.Get(replacer, "length"))
			for k := 0; k < n; k++ {
				v := jsop.Get(replacer, strconv.Itoa(k))
				var item string
				switch {
				case isString(v):
					item = v.(string)
				case jsvalue.IsNumber(v):
					item = jsvalue.ToString(v)
				default:
					continue
				}
				if !seen[item] {
					seen[item] = true
					st.propertyList = append(st.propertyList, item)
				}
			}
		}
	}
	if jsvalue.IsNumber(space) {
		// V8's JsonStringifier::InitializeGap, which is not the specification's ToIntegerOrInfinity: any number above 0
		// makes a gap, of min(space, 10) spaces truncated to a whole number, so a space between 0 and 1 gives the
		// line breaks and the ": " of an indented text with an indentation of no spaces.
		if f := jsvalue.Float(space); f > 0 {
			st.hasGap = true
			st.gap = strings.Repeat(" ", int(math.Min(f, 10)))
		}
	} else if s, ok := space.(string); ok {
		units := utf16.Encode([]rune(s))
		if len(units) > 10 {
			units = units[:10]
		}
		st.gap = string(utf16.Decode(units))
		st.hasGap = len(units) > 0
	}
	wrapper := jsvalue.NewObject()
	wrapper.Set("", value)
	return st.serializeProperty("", wrapper, 0)
}

func isString(v any) bool { _, ok := v.(string); return ok }

func toIntegerOrInfinity(f float64) float64 {
	if math.IsNaN(f) {
		return 0
	}
	return math.Trunc(f)
}

// toLength is ToLength(v) for the lengths of the modelled arrays.
func toLength(v any) int {
	f := toIntegerOrInfinity(jsvalue.ToNumber(v))
	if f <= 0 {
		return 0
	}
	return int(math.Min(f, 1<<53-1))
}

// keyValue is the key as the replacer and toJSON get it: a string (an array's index as its string).
func keyValue(key any) string {
	if i, ok := key.(int); ok {
		return strconv.Itoa(i)
	}
	return key.(string)
}

// serializeProperty is SerializeJSONProperty(state, key, holder).
func (st *state) serializeProperty(key any, holder any, depth int) (string, bool) {
	value := jsop.Get(holder, keyValue(key))
	if js.IsObject(value) || isBigInt(value) {
		toJSON := getToJSON(value)
		if js.IsFunction(toJSON) {
			value = callToJSON(toJSON, value, keyValue(key))
		}
	}
	if st.replacerFunction != nil {
		value = jsop.Call(st.replacerFunction, holder, "replacer", keyValue(key), value)
	}
	switch x := value.(type) {
	case nil:
		return "null", true
	case bool:
		if x {
			return "true", true
		}
		return "false", true
	case string:
		return jsvalue.JSONQuote(x), true
	case jsvalue.Undefined, jsvalue.Symbol:
		return "", false
	case *big.Int:
		if x != nil {
			panic(js.TypeError("Do not know how to serialize a BigInt"))
		}
	}
	if jsvalue.IsNumber(value) {
		f := jsvalue.Float(value)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return "null", true
		}
		return jsnum.String(f), true
	}
	if jsvalue.IsNull(value) {
		return "null", true
	}
	if js.IsFunction(value) {
		return "", false
	}
	if depth >= MaxDepth {
		panic(&jsvalue.RangeError{Message: "Maximum call stack size exceeded"})
	}
	if jsvalue.IsArray(value) {
		return st.serializeArray(key, value, depth+1), true
	}
	return st.serializeObject(key, value, depth+1), true
}

func isBigInt(v any) bool { b, ok := v.(*big.Int); return ok && b != nil }

// getToJSON is GetV(value, "toJSON"): an own property, or a Date's built-in toJSON.
func getToJSON(value any) any {
	if _, ok := value.(*jsvalue.Date); ok {
		return dateToJSON
	}
	if isBigInt(value) {
		return jsvalue.Undefined{}
	}
	return jsop.Get(value, "toJSON")
}

// dateToJSON stands for Date.prototype.toJSON.
var dateToJSON = &builtinToJSON{}

type builtinToJSON struct{ _ byte }

// JSTypeOf reports "function".
func (*builtinToJSON) JSTypeOf() string { return "function" }

// callToJSON is Call(toJSON, value, [key]).
func callToJSON(toJSON, value any, key string) any {
	if toJSON == dateToJSON {
		t := value.(*jsvalue.Date).GetTime()
		if math.IsNaN(t) || math.IsInf(t, 0) {
			return nil
		}
		return jsnum.ISOString(t)
	}
	return jsop.Call(toJSON, value, "toJSON", key)
}

// enter pushes an object being serialized, or panics with V8's TypeError for a circular structure.
func (st *state) enter(key, value any, array bool) {
	for i, f := range st.stack {
		if js.Same(f.value, value) {
			panic(js.TypeError(st.circularMessage(key, i)))
		}
	}
	st.stack = append(st.stack, frame{key, value, array})
}

func (st *state) leave() { st.stack = st.stack[:len(st.stack)-1] }

// constructorName is the name of the value's constructor, as V8's circular message gives it.
func constructorName(f frame) string {
	if n, ok := f.value.(ConstructorNamer); ok {
		return n.JSConstructorName()
	}
	if f.array {
		return "Array"
	}
	return "Object"
}

// circularMessage is V8's JsonStringifier::ConstructCircularStructureErrorMessage: the object the circle starts at, at
// most two lines after it, an ellipsis, the last line, and the key that closes the circle.
func (st *state) circularMessage(lastKey any, start int) string {
	const prefixCount, postfixCount = 2, 1
	ctor := func(f frame) string { return "object with constructor '" + constructorName(f) + "'" }
	keyText := func(k any) string {
		if i, ok := k.(int); ok {
			return "index " + strconv.Itoa(i)
		}
		if k.(string) == "" {
			return "<anonymous>"
		}
		return "property '" + k.(string) + "'"
	}
	var b strings.Builder
	b.WriteString("Converting circular structure to JSON")
	index := start
	b.WriteString("\n    --> starting at " + ctor(st.stack[index]))
	index++
	prefixEnd := min(len(st.stack), index+prefixCount)
	for ; index < prefixEnd; index++ {
		b.WriteString("\n    |     " + keyText(st.stack[index].key) + " -> " + ctor(st.stack[index]))
	}
	if len(st.stack) > index+postfixCount {
		b.WriteString("\n    |     ...")
	}
	index = max(index, len(st.stack)-postfixCount)
	for ; index < len(st.stack); index++ {
		b.WriteString("\n    |     " + keyText(st.stack[index].key) + " -> " + ctor(st.stack[index]))
	}
	b.WriteString("\n    --- " + keyText(lastKey) + " closes the circle")
	return b.String()
}

// objectKeys is EnumerableOwnProperties(value, key): the own enumerable string keys.
func objectKeys(value any) []string {
	switch x := value.(type) {
	case *jsvalue.Object:
		return x.Keys()
	case []byte:
		return indices(len(x))
	case *jsvalue.TypedArray:
		return indices(x.Length())
	case keyLister:
		out := []string{}
		for _, k := range x.OwnPropertyKeys() {
			if x.HasOwnProperty(k) {
				out = append(out, k)
			}
		}
		return out
	case Keyser:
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

// serializeObject is SerializeJSONObject(state, value).
func (st *state) serializeObject(key, value any, depth int) string {
	st.enter(key, value, false)
	stepback := st.indent
	st.indent += st.gap
	var keys []string
	if st.hasList {
		keys = st.propertyList
	} else {
		keys = objectKeys(value)
	}
	partial := []string{}
	for _, p := range keys {
		strP, ok := st.serializeProperty(p, value, depth)
		if !ok {
			continue
		}
		member := jsvalue.JSONQuote(p) + ":"
		if st.hasGap {
			member += " "
		}
		partial = append(partial, member+strP)
	}
	var final string
	switch {
	case len(partial) == 0:
		final = "{}"
	case !st.hasGap:
		final = "{" + strings.Join(partial, ",") + "}"
	default:
		separator := ",\n" + st.indent
		final = "{\n" + st.indent + strings.Join(partial, separator) + "\n" + stepback + "}"
	}
	st.leave()
	st.indent = stepback
	return final
}

// serializeArray is SerializeJSONArray(state, value).
func (st *state) serializeArray(key, value any, depth int) string {
	st.enter(key, value, true)
	stepback := st.indent
	st.indent += st.gap
	partial := []string{}
	n := toLength(jsop.Get(value, "length"))
	for index := 0; index < n; index++ {
		strP, ok := st.serializeProperty(index, value, depth)
		if !ok {
			strP = "null"
		}
		partial = append(partial, strP)
	}
	var final string
	switch {
	case len(partial) == 0:
		final = "[]"
	case !st.hasGap:
		final = "[" + strings.Join(partial, ",") + "]"
	default:
		separator := ",\n" + st.indent
		final = "[\n" + st.indent + strings.Join(partial, separator) + "\n" + stepback + "]"
	}
	st.leave()
	st.indent = stepback
	return final
}
