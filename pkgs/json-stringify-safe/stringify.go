// Copyright (c) Isaac Z. Schlueter and Contributors. ISC License (see LICENSE).
// Translated to Go by the npmgo contributors from json-stringify-safe 5.0.1 (stringify.js).

// Package jsonstringifysafe is a Go translation of the npm package json-stringify-safe@5.0.1
// (https://github.com/isaacs/json-stringify-safe): JSON.stringify that writes a reference to an object it is inside
// ("[Circular ~.a.b]") where JSON.stringify would throw. The original copyright notice and ISC license are preserved in
// LICENSE.
//
// The package has one build (stringify.js), which every export condition loads. Its module is Stringify, with
// GetSerialize (the serializer, a replacer function for JSON.stringify) as its getSerialize.
//
// JSON.stringify is internal/jsjson's: the serializer is called with the holder of each value as this, as JavaScript
// calls a replacer. The values are JavaScript values in npmgo's model (see internal/js); identity is strict equality
// (js.Same). The original is sloppy code: the serializer called with this undefined or null sees globalThis
// (jsfunc.GlobalThis), which it keeps on its stack and gives the replacer (a primitive this, which sloppy code wraps in
// an object, is kept as it is: the wrappers are not modelled).
package jsonstringifysafe

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsjson"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// TypeError is JavaScript's TypeError, which Stringify panics with where V8 throws one.
	TypeError = jsvalue.TypeError
	// Error is the *jsvalue.Error that the functions panic with for what they do not model.
	Error = jsvalue.Error
)

// Stringify is the module, stringify(obj, replacer, spaces, cycleReplacer): JSON.stringify(obj, serializer(replacer,
// cycleReplacer), spaces), a string or undefined.
func Stringify(obj, replacer, spaces, cycleReplacer any) any {
	s, ok := jsjson.Stringify(obj, GetSerialize(replacer, cycleReplacer), spaces)
	if !ok {
		return jsvalue.Undefined{}
	}
	return s
}

// indexOf is list.indexOf(v).
func indexOf(list []any, v any) int {
	for i, x := range list {
		if js.Same(x, v) {
			return i
		}
	}
	return -1
}

// call is f.call(this, args...): a function's call, or, for a value that is no function, V8's TypeError for reading
// its call (expr is the value's source text).
func call(f any, expr string, this any, args ...any) any {
	if js.IsFunction(f) {
		return jsop.Call(f, this, expr, args...)
	}
	if js.IsFunction(jsop.Get(f, "call")) {
		panic(&Error{Message: "json-stringify-safe: a call method of the " + expr + "'s own is not modelled"})
	}
	panic(js.NotAFunction(expr + ".call"))
}

// GetSerialize is getSerialize(replacer, cycleReplacer): the serializer, a function (key, value) that keeps the stack
// of the objects JSON.stringify is inside (by the this it is called with) and their keys, gives cycleReplacer's value
// for a value of that stack (by default "[Circular ~]" for the first and "[Circular ~.keys]" for the others), and then
// replacer's value, if there is a replacer.
func GetSerialize(replacer, cycleReplacer any) *jsfunc.Func {
	var stack, keys []any

	if jsvalue.IsNullish(cycleReplacer) {
		cycleReplacer = jsfunc.New("", 2, func(_ any, args ...any) any {
			value := arg(args, 1)
			if js.Same(stack[0], value) {
				return "[Circular ~]"
			}
			n := indexOf(stack, value)
			// keys.slice(0, n): n -1 is all of keys but the last
			end := n
			if end < 0 {
				end = len(keys) + end
			}
			end = max(min(end, len(keys)), 0)
			return "[Circular ~." + jsvalue.Join(keys[:end], ".") + "]"
		})
	}

	return jsfunc.New("", 2, func(this any, args ...any) any {
		this = jsfunc.SloppyThis(this) // stringify.js is sloppy code: undefined or null this is globalThis
		key, value := arg(args, 0), arg(args, 1)
		if len(stack) > 0 {
			thisPos := indexOf(stack, this)
			if thisPos != -1 {
				stack = stack[:thisPos+1]
			} else {
				stack = append(stack, this)
			}
			if thisPos != -1 {
				keys = append(keys[:min(thisPos, len(keys))], key)
			} else {
				keys = append(keys, key)
			}
			if indexOf(stack, value) != -1 {
				value = call(cycleReplacer, "cycleReplacer", this, key, value)
			}
		} else {
			stack = append(stack, value)
		}

		if jsvalue.IsNullish(replacer) {
			return value
		}
		return call(replacer, "replacer", this, key, value)
	})
}

func arg(args []any, i int) any {
	if i < len(args) {
		return args[i]
	}
	return jsvalue.Undefined{}
}
