// Copyright 2018-2020 Amazon.com, Inc. or its affiliates. All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0
//
// Translated to Go by the npmgo contributors from @smithy/querystring-parser 4.2.11 (dist-cjs/index.js;
// dist-es/index.js is the same code).

// Package querystringparser is a Go translation of the npm package @smithy/querystring-parser@4.2.11
// (https://github.com/smithy-lang/smithy-typescript): a query string to an object of its parameters. The original
// copyright notice and Apache License 2.0 are preserved in LICENSE.
//
// Values are JavaScript values in npmgo's model (internal/jsvalue). Strings are Go strings; a lone surrogate is held
// as its generalized UTF-8 (see nodebuf.Units). Where the original throws, Go panics with the JavaScript error.
//
// The result is an ordinary JavaScript object, and the original tests and assigns its keys as JavaScript does: `key
// in query` also finds what the object inherits ("toString", "constructor", "__proto__"), and an assignment to
// "__proto__" sets its prototype. *Query models that object with its prototype (see Query).
//
// The package has one build: Node loads dist-cjs (its "main"), bundlers dist-es (its "module"), which is the same code;
// it has no "exports", "browser" or "react-native" field.
package querystringparser

import (
	"strings"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/jsx"
	"github.com/gav4you/npmgo/internal/nodebuf"
)

// Prototype is an object that a value of the result can hold but the model has no other value for: Object.prototype
// itself (what `query["__proto__"]` reads before the prototype changes).
type Prototype struct{ name string }

// String is the object's name, "Object.prototype".
func (p *Prototype) String() string { return p.name }

// ObjectPrototype is Object.prototype.
var ObjectPrototype = &Prototype{"Object.prototype"}

// ArrayMethod is a function of Array.prototype (Array.prototype.push, or Array itself as its constructor), which a
// key of the result reads once the result's prototype is an array.
type ArrayMethod struct{ Name string }

// JSTypeOf reports "function".
func (*ArrayMethod) JSTypeOf() string { return "function" }

// arrayPrototypeNames are the properties of Array.prototype (V8, Node v25.9.0), each the same function value at every
// read ("length", which is 0 on Array.prototype, is always an array's own here).
var arrayPrototypeNames = func() map[string]*ArrayMethod {
	m := map[string]*ArrayMethod{}
	for _, name := range strings.Split("constructor,at,concat,copyWithin,fill,find,findIndex,findLast,"+
		"findLastIndex,lastIndexOf,pop,push,reverse,shift,unshift,slice,sort,splice,includes,indexOf,join,keys,entries,"+
		"values,forEach,filter,flat,flatMap,map,every,some,reduce,reduceRight,toReversed,toSorted,toSpliced,with,"+
		"toLocaleString,toString", ",") {
		m[name] = &ArrayMethod{name}
	}
	return m
}()

// Query is the object ParseQueryString returns: its own properties (string keys, in JavaScript's order, with
// values that are strings, nil for null, and *jsvalue.Array of them) and its prototype. The prototype is
// Object.prototype until a key "__proto__" is met, which makes it an array ([Object.prototype, value], the array a
// later "__proto__" pushes onto) whose own prototype is Array.prototype. It is a host object (internal/js's Getter,
// Haser and Keyser): Get and Has read through the prototype as JavaScript does.
type Query struct {
	own   *jsvalue.Object
	proto *jsvalue.Array // nil: Object.prototype
}

// Own returns the own properties (the object itself, not a copy).
func (q *Query) Own() *jsvalue.Object { return q.own }

// Proto returns the prototype: ObjectPrototype, or the *jsvalue.Array a "__proto__" key made it.
func (q *Query) Proto() any {
	if q.proto == nil {
		return ObjectPrototype
	}
	return q.proto
}

// Keys lists the own keys, in order.
func (q *Query) Keys() []string { return q.own.Keys() }

// Has is the `in` check (key in query): an own key, or one the prototype chain has.
func (q *Query) Has(key string) bool {
	if q.own.Has(key) {
		return true
	}
	if q.proto != nil {
		if n, ok := jsvalue.ArrayIndex(key); ok && n < uint64(q.proto.Len()) {
			return true
		}
		if key == "length" || arrayPrototypeNames[key] != nil {
			return true
		}
	}
	return js.ObjectPrototypeNames[key]
}

// Get is query[key]: an own value, then the prototype's (an element or the length of the prototype array, a function
// of Array.prototype), then Object.prototype's (its functions; "__proto__" reads the prototype).
func (q *Query) Get(key string) any {
	if v, ok := q.own.Lookup(key); ok {
		return v
	}
	if key == "__proto__" {
		return q.Proto()
	}
	if q.proto != nil {
		if n, ok := jsvalue.ArrayIndex(key); ok && n < uint64(q.proto.Len()) {
			return q.proto.At(int(n))
		}
		if key == "length" {
			return float64(q.proto.Len())
		}
		if m := arrayPrototypeNames[key]; m != nil {
			return m
		}
	}
	return js.Get(jsvalue.NewObject(), key)
}

// set is the assignment query[key] = value: to "__proto__" (never an own key here) it sets the prototype to an array
// (the only object the original assigns there); anything else is an own property.
func (q *Query) set(key string, value any) {
	if key == "__proto__" && !q.own.Has(key) {
		if a, ok := value.(*jsvalue.Array); ok {
			q.proto = a
		}
		return
	}
	q.own.Set(key, value)
}

// ParseQueryString is parseQueryString(querystring). A leading "?" is removed (querystring.replace(/^\?/, "")); then,
// unless that leaves "", the string is split at "&", and each pair at "=": its key is the first part and its value the
// second (null when there is none; a third part is dropped), each passed through decodeURIComponent (the value only
// when it is not ""), which panics with a *jsvalue.URIError ("URI malformed") for a malformed escape. A key met for
// the first time (`in` the object, which also finds the keys it inherits) is set to its value; a key whose value is an
// array gets the value pushed; any other key becomes [old value, value], its old value read through the prototype
// (Object.prototype.toString for "toString"; for "__proto__", whose assignment makes that array the prototype,
// Object.prototype).
//
// A querystring that is not a string is used through its methods, as JavaScript would: querystring.replace(re, ""),
// with a *jsvalue.RegExp, then the result's split, and each pair's (see split); null and undefined, and a value without
// the method, panic with V8's TypeErrors.
func ParseQueryString(querystring any) *Query {
	query := &Query{own: jsvalue.NewObject()}
	querystring = replaceQuestionMark(querystring)
	if !jsvalue.Truthy(querystring) {
		return query
	}
	for _, pair := range split(querystring, "&", "querystring.split", false) {
		parts := split(pair, "=", "pair.split", true)
		var key, value any = jsvalue.Undefined{}, nil
		if len(parts) > 0 {
			key = parts[0]
		}
		if len(parts) > 1 && !jsvalue.IsUndefined(parts[1]) {
			value = parts[1]
		}
		key = decodeURIComponent(key)
		if jsvalue.Truthy(value) {
			value = decodeURIComponent(value)
		}
		k := key.(string)
		switch {
		case !query.Has(k):
			query.set(k, value)
		case isArray(query.Get(k)):
			query.Get(k).(*jsvalue.Array).Push(value)
		default:
			query.set(k, jsvalue.NewArray(query.Get(k), value))
		}
	}
	return query
}

// isArray is Array.isArray of a value of the result.
func isArray(v any) bool {
	a, ok := v.(*jsvalue.Array)
	return ok && a != nil
}

// questionMark is the regular expression /^\?/, as replace is given it.
var questionMark = &jsvalue.RegExp{Source: `^\?`}

// replaceQuestionMark is querystring.replace(/^\?/, "").
func replaceQuestionMark(querystring any) any {
	if s, ok := querystring.(string); ok {
		return strings.TrimPrefix(s, "?")
	}
	return jsx.CallMethod(querystring, "replace", "querystring.replace", questionMark, "")
}

// split is s.split(sep): String.prototype.split for a string. For any other value its split method is called and the
// result iterated (an array, a string by code points, a Set, a Map's entries, a typed array's elements); V8's
// TypeError when there is no split function or the result is not iterable: "querystring.split is not a function or its
// return value is not iterable" for the for-of over the pairs, and for the destructuring of a pair the same message
// when there is no function, or "number 7 is not iterable (cannot read property Symbol(Symbol.iterator))" for a result
// that is not iterable.
func split(s any, sep, expr string, destructure bool) []any {
	if str, ok := s.(string); ok {
		parts := strings.Split(str, sep)
		out := make([]any, len(parts))
		for i, p := range parts {
			out[i] = p
		}
		return out
	}
	callError := &jsvalue.TypeError{Message: expr + " is not a function or its return value is not iterable"}
	method := jsx.Get(s, "split")
	if !js.IsFunction(method) {
		panic(callError)
	}
	result := jsx.CallMethod(s, "split", expr, sep)
	items, ok := iterate(result)
	if !ok {
		if destructure {
			panic(&jsvalue.TypeError{Message: notIterable(result) + " is not iterable (cannot read property Symbol(Symbol.iterator))"})
		}
		panic(callError)
	}
	return items
}

// iterate lists what a for-of loop over v visits, for the iterables of the model; ok is false for a value that is not
// iterable.
func iterate(v any) (items []any, ok bool) {
	switch x := v.(type) {
	case string:
		units := nodebuf.Units(x)
		for i := 0; i < len(units); i++ {
			n := 1
			if units[i] >= 0xD800 && units[i] <= 0xDBFF && i+1 < len(units) && units[i+1] >= 0xDC00 && units[i+1] <= 0xDFFF {
				n = 2
			}
			items = append(items, nodebuf.FromUnits(units[i:i+n]))
			i += n - 1
		}
		return items, true
	case *jsvalue.Set:
		if x != nil {
			return x.Values(), true
		}
	case *jsvalue.Map:
		if x != nil {
			keys, values := x.Keys(), x.Values()
			for i := range keys {
				items = append(items, jsvalue.NewArray(keys[i], values[i]))
			}
			return items, true
		}
	case *jsvalue.TypedArray, []byte:
		if !jsvalue.IsNull(v) {
			n := int(jsx.ToNumber(jsx.Get(v, "length")))
			for i := 0; i < n; i++ {
				items = append(items, jsx.Get(v, jsvalue.ToString(i)))
			}
			return items, true
		}
	}
	if jsvalue.IsArray(v) {
		return jsvalue.Items(v), true
	}
	return nil, false
}

// notIterable is how V8 names a value that is not iterable in its TypeError: the type, and the value of a number or a
// boolean ("number 7", "boolean true"), "object null" for null.
func notIterable(v any) string {
	switch x := v.(type) {
	case bool:
		return "boolean " + jsvalue.ToString(x)
	case nil:
		return "object null"
	}
	if jsvalue.IsNumber(v) {
		return "number " + jsvalue.ToString(v)
	}
	if jsvalue.IsNull(v) {
		return "object null"
	}
	return jsvalue.TypeOf(v)
}

// decodeURIComponent is the global decodeURIComponent(v): v's string (a symbol panics with V8's TypeError), decoded,
// or a *jsvalue.URIError for a malformed escape.
func decodeURIComponent(v any) string {
	s, err := jsvalue.DecodeURIComponent(jsvalue.ToString(v))
	if err != nil {
		panic(err)
	}
	return s
}
