// Copyright (c) 2018 Jed Watson. MIT License (see pkgs/classnames/LICENSE).
// Translated to Go by the npmgo contributors from classnames 2.5.1 (index.js, bind.js, dedupe.js).

// Package tostring holds what the three builds of classnames share: the check of an object's toString,
// `arg.toString !== Object.prototype.toString && !arg.toString.toString().includes('[native code]')`, and the call
// arg.toString(), with V8's TypeErrors.
//
// A value's toString is read as JavaScript reads it: a *jsvalue.Object's own toString, or Object.prototype.toString,
// which a Map and a Set also inherit, as any other Go value (a map, a struct) does; Date, RegExp, error and typed-array (a []byte is a Uint8Array) objects have
// built-in methods of their own; a host object's is read through its Get. A function's source text decides whether it
// is "[native code]": a built-in function's (internal/js's Builtin, a *jsfunc.Func whose Native is set) holds it, the
// source of a function written in JavaScript does not, and a Go func or a *jsfunc.Func that is not Native is taken for
// one written in JavaScript (Go has no source text to give).
package tostring

import (
	"math/big"
	"strings"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsnum"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// ObjectToString is Object.prototype.toString.
var ObjectToString = js.Get(jsvalue.NewObject(), "toString")

// builtinToString is the toString method of a kind of built-in object other than Object.prototype's (the value only
// matters by being a native function that differs from it).
var builtinToString = map[string]*jsfunc.Func{}

func init() {
	for _, name := range []string{"Date", "RegExp", "Error", "TypedArray", "Array", "Function"} {
		f := jsfunc.New("toString", 0, func(this any, args ...any) any {
			panic(&jsvalue.Error{Message: "classnames: " + name + ".prototype.toString is not modelled"})
		})
		f.Native = true
		builtinToString[name] = f
	}
}

// Source is the string of a built-in function read from Object.prototype (Function.prototype.toString of it): the
// property's name is the function's, but for constructor, which is Object; and "[object Object]" for __proto__, which
// is Object.prototype itself.
func Source(b *js.Builtin) string {
	switch b.Name {
	case "__proto__":
		return "[object Object]"
	case "constructor":
		return "function Object() { [native code] }"
	}
	return "function " + b.Name + "() { [native code] }"
}

// Get is v.toString, for a value of type "object".
func Get(v any) any {
	switch v.(type) {
	case *jsvalue.Map, *jsvalue.Set:
		return ObjectToString
	case *jsvalue.Date:
		return builtinToString["Date"]
	case *jsvalue.RegExp:
		return builtinToString["RegExp"]
	case *jsvalue.Error, *jsvalue.TypeError, *jsvalue.RangeError:
		return builtinToString["Error"]
	case []byte, *jsvalue.TypedArray:
		return builtinToString["TypedArray"]
	}
	if jsvalue.IsArray(v) {
		return builtinToString["Array"]
	}
	switch v.(type) {
	case *jsvalue.Object, js.Getter:
		return jsop.Get(v, "toString")
	}
	// any other Go value is an object with no properties of its own (a Go map, a struct)
	return ObjectToString
}

// native reports whether fn, a function, has "[native code]" in its source text.
func native(fn any) bool {
	switch f := fn.(type) {
	case *js.Builtin:
		return true
	case *jsfunc.Func:
		return f.Native
	}
	return false
}

// Custom is `arg.toString !== Object.prototype.toString && !arg.toString.toString().includes('[native code]')`, for an
// arg of type "object" whose toString is ts; expr is the source text of arg ("arg", "object") for V8's TypeErrors.
func Custom(arg any, expr string) bool {
	ts := Get(arg)
	if ts == ObjectToString {
		return false
	}
	// arg.toString is read again for the call arg.toString.toString()
	return !includesNative(callToString(Get(arg), expr+".toString"), expr+".toString.toString(...).includes")
}

// callToString is v.toString() for the value v that expr is the source text of: the source text of a function, the
// string of a primitive (Number.prototype.toString and the others), the result of an object's own toString.
func callToString(v any, expr string) any {
	switch x := v.(type) {
	case jsvalue.Undefined, nil:
		panic(js.ReadError(v, "toString"))
	case string:
		return x
	case bool, *big.Int:
		return jsvalue.ToString(x)
	case jsvalue.Symbol:
		return x.String()
	}
	if jsvalue.IsNull(v) {
		panic(js.ReadError(nil, "toString"))
	}
	if jsvalue.IsNumber(v) {
		return jsnum.String(jsvalue.Float(v))
	}
	if js.IsFunction(v) {
		if native(v) {
			return "function () { [native code] }"
		}
		return "function () {}"
	}
	return Call(v, expr)
}

// Call is v.toString() for an object v whose source text is expr: its toString method called with v as this, V8's
// TypeError when that is no function.
func Call(v any, expr string) any {
	ts := Get(v)
	if ts == ObjectToString {
		switch v.(type) {
		case *jsvalue.Map, *jsvalue.Set:
			return jsvalue.ToString(v)
		}
		return "[object Object]"
	}
	if f, ok := ts.(*jsfunc.Func); ok && f.Native {
		for name, b := range builtinToString {
			if b == f {
				switch name {
				case "Array", "TypedArray", "RegExp", "Error":
					return jsvalue.ToString(v)
				}
			}
		}
	}
	return jsop.Call(ts, v, expr+".toString")
}

// includesNative is s.includes('[native code]') for the value s that expr's callee is: String.prototype.includes on a
// string, Array.prototype.includes on an array, %TypedArray%.prototype.includes on a typed array, V8's TypeError for a
// value that has no includes method.
func includesNative(s any, expr string) bool {
	switch x := s.(type) {
	case string:
		return strings.Contains(x, "[native code]")
	case []byte, *jsvalue.TypedArray:
		return false
	case jsvalue.Undefined, nil:
		panic(js.ReadError(s, "includes"))
	}
	if jsvalue.IsNull(s) {
		panic(js.ReadError(nil, "includes"))
	}
	if jsvalue.IsArray(s) {
		for _, item := range jsvalue.Items(s) {
			if item == "[native code]" {
				return true
			}
		}
		return false
	}
	method := jsop.Get(s, "includes")
	if !js.IsFunction(method) {
		panic(js.NotAFunction(expr))
	}
	return jsvalue.Truthy(jsop.Call(method, s, expr, "[native code]"))
}
