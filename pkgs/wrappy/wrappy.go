// Copyright (c) Isaac Z. Schlueter and Contributors. ISC License (see LICENSE).
// Translated to Go by the npmgo contributors from wrappy 1.0.2 (wrappy.js).

// Package wrappy is a Go translation of the npm package wrappy@1.0.2 (https://github.com/npm/wrappy): it wraps a
// function that returns a callback so that the callback it returns keeps the own properties of the one it was given.
// The original copyright notice and ISC license are preserved in LICENSE.
//
// The package has one build (wrappy.js), which every export condition loads.
//
// Values are JavaScript values in npmgo's model (see internal/js). A function is a Go func, a *jsfunc.Func (a function
// object with own properties) or any value internal/js calls a function; the wrapper that Wrappy returns is a
// *jsfunc.Func, which gets the own enumerable properties of fn (Object.keys), and calls fn with its this when fn takes
// one (internal/jsop's ThisCaller): wrappy.js is sloppy code, so a this that is undefined or null is globalThis
// (jsfunc.GlobalThis), and a primitive this, which JavaScript wraps in an object, is given as it is (the wrapper objects
// are not modelled). The keys of a callback are its own enumerable keys (Object.keys): a *jsfunc.Func's
// and a *jsvalue.Object's own properties, an array's and a string's indices (a string's one per UTF-16 code unit), a
// host object's (through OwnPropertyKeys and HasOwnProperty); a primitive has none. They can be copied onto a returned
// *jsfunc.Func only: a returned Go func cannot hold properties, and copying any onto one panics with an *Error that
// says it is not modelled.
package wrappy

import (
	"strconv"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// TypeError is JavaScript's TypeError, which Wrappy panics with for an fn that is no function.
	TypeError = jsvalue.TypeError
	// Error is the *jsvalue.Error that the wrapper panics with for an assignment the model cannot make.
	Error = jsvalue.Error
)

// ObjectKeys is Object.keys(v): its own enumerable string keys, V8's TypeError for null and undefined.
func ObjectKeys(v any) []string {
	switch x := v.(type) {
	case jsvalue.Undefined, nil:
		panic(js.TypeError("Cannot convert undefined or null to object"))
	case *jsfunc.Func:
		return x.Keys()
	case *jsvalue.Object:
		return x.Keys()
	case string:
		return indices(jsvalue.Len16(x))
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
	}
	if jsvalue.IsNull(v) {
		panic(js.TypeError("Cannot convert undefined or null to object"))
	}
	if jsvalue.IsArray(v) {
		return indices(len(jsvalue.Items(v)))
	}
	return []string{}
}

func indices(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = strconv.Itoa(i)
	}
	return out
}

// assign is the assignment ret[k] = value onto a function.
func assign(ret any, k string, value any) {
	if f, ok := ret.(*jsfunc.Func); ok {
		f.Set(k, value)
		return
	}
	panic(&Error{Message: "wrappy: a property of a function of this kind is not modelled (" + strconv.Quote(k) + ")"})
}

// Wrappy is the module, wrappy(fn, cb): with both fn and cb truthy, wrappy(fn)(cb); otherwise a wrapper of fn that
// calls fn with its this and arguments and, when fn returns a function other than its last argument (the callback),
// copies the callback's own enumerable properties onto it. The wrapper has fn's own enumerable properties. It panics
// with a TypeError "need wrapper function" for an fn that is no function.
func Wrappy(fn any, cb ...any) any {
	var callback any = jsvalue.Undefined{}
	if len(cb) > 0 {
		callback = cb[0]
	}
	if jsvalue.Truthy(fn) && jsvalue.Truthy(callback) {
		return jsop.Call(Wrappy(fn), jsvalue.Undefined{}, "wrappy(...)", callback)
	}

	if !js.IsFunction(fn) {
		panic(&TypeError{Message: "need wrapper function"})
	}

	wrapper := jsfunc.New("wrapper", 0, func(this any, arguments ...any) any {
		args := make([]any, len(arguments))
		for i := 0; i < len(args); i++ {
			args[i] = arguments[i]
		}
		// wrappy.js is sloppy code: a call with this undefined or null runs with globalThis
		ret := jsop.Call(fn, jsfunc.SloppyThis(this), "fn.apply", args...)
		var cb any = jsvalue.Undefined{}
		if len(args) > 0 {
			cb = args[len(args)-1]
		}
		if js.IsFunction(ret) && !js.Same(ret, cb) {
			for _, k := range ObjectKeys(cb) {
				assign(ret, k, jsop.Get(cb, k))
			}
		}
		return ret
	})

	for _, k := range ObjectKeys(fn) {
		wrapper.Set(k, jsop.Get(fn, k))
	}

	return wrapper
}
