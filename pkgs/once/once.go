// Copyright (c) Isaac Z. Schlueter and Contributors. ISC License (see LICENSE).
// Translated to Go by the npmgo contributors from once 1.4.0 (once.js).

// Package once is a Go translation of the npm package once@1.4.0 (https://github.com/isaacs/once): it wraps a function
// so that it runs once, later calls returning its first result (or, with strict, throwing). The original copyright
// notice and ISC license are preserved in LICENSE.
//
// The package has one build (once.js), which every export condition loads. It depends on wrappy (pkgs/wrappy): the
// module is wrappy(once), a *jsfunc.Func with a property strict, wrappy(onceStrict). Once and Strict call them.
//
// once.js also gives once a property proto, a once-function that adds once and onceStrict to Function.prototype; it is
// assigned after wrappy has copied once's properties to the module, so no program can reach it (the module has only
// strict), and it is not ported.
//
// Values are JavaScript values in npmgo's model (see internal/js). The function that once returns is a *jsfunc.Func
// with the own properties called and value (onceStrict's: onceError and called), which a program may read and change;
// the wrapper then gives it the own enumerable properties of the call's last argument (see pkgs/wrappy). It calls fn
// with its this (globalThis, jsfunc.GlobalThis, for undefined and null: once.js is sloppy code; a primitive this, which
// JavaScript wraps in an object, is given as it is) and arguments, by fn.apply: a function is a Go func, a *jsfunc.Func or any value internal/js calls a
// function; another value throws V8's TypeError when the function is called, but an object whose own apply is a
// function, which JavaScript calls with the arguments object, is not modelled (an *Error says so).
package once

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/pkgs/wrappy"
)

type (
	// Error is JavaScript's Error, which a strict function panics with when it is called again.
	Error = jsvalue.Error
	// TypeError is JavaScript's TypeError, which the functions panic with where the original throws one.
	TypeError = jsvalue.TypeError
)

// apply is fn.apply(this, arguments).
func apply(fn any, this any, arguments []any) any {
	if js.IsFunction(fn) {
		return jsop.Call(fn, this, "fn.apply", arguments...)
	}
	method := jsop.Get(fn, "apply")
	if !js.IsFunction(method) {
		panic(js.NotAFunction("fn.apply"))
	}
	panic(&Error{Message: "once: an own apply method (called with the arguments object) is not modelled"})
}

func once(fn any) any {
	var f *jsfunc.Func
	f = jsfunc.New("f", 0, func(this any, arguments ...any) any {
		if jsvalue.Truthy(f.Get("called")) {
			return f.Get("value")
		}
		f.Set("called", true)
		value := apply(fn, jsfunc.SloppyThis(this), arguments) // once.js is sloppy code
		f.Set("value", value)
		return value
	})
	f.Set("called", false)
	return f
}

func onceStrict(fn any) any {
	var f *jsfunc.Func
	f = jsfunc.New("f", 0, func(this any, arguments ...any) any {
		if jsvalue.Truthy(f.Get("called")) {
			message := ""
			if m := f.Get("onceError"); !jsvalue.IsUndefined(m) {
				message = jsvalue.ToString(m)
			}
			panic(&Error{Message: message})
		}
		f.Set("called", true)
		value := apply(fn, jsfunc.SloppyThis(this), arguments) // once.js is sloppy code
		f.Set("value", value)
		return value
	})
	name := jsop.Get(fn, "name")
	if !jsvalue.Truthy(name) {
		name = "Function wrapped with `once`"
	}
	f.Set("onceError", jsop.Add(name, " shouldn't be called more than once"))
	f.Set("called", false)
	return f
}

// Module is the module, wrappy(once), with its property strict, wrappy(onceStrict).
var Module = func() *jsfunc.Func {
	m := wrappy.Wrappy(jsfunc.New("once", 1, func(this any, args ...any) any { return once(arg(args, 0)) })).(*jsfunc.Func)
	m.Set("strict", wrappy.Wrappy(jsfunc.New("onceStrict", 1, func(this any, args ...any) any { return onceStrict(arg(args, 0)) })))
	return m
}()

func arg(args []any, i int) any {
	if i < len(args) {
		return args[i]
	}
	return jsvalue.Undefined{}
}

// Once is require('once')(...args): once(fn) for the first argument fn, a function that calls fn the first time it is
// called (with its this and arguments) and returns that result every time; the wrapper gives it the own properties of
// the last argument (fn itself when it is the only one).
func Once(args ...any) any { return Module.CallJS(args...) }

// Strict is require('once').strict(...args): as Once, but a call after the first panics with an Error whose message is
// the function's onceError ("<fn's name> shouldn't be called more than once").
func Strict(args ...any) any { return jsop.Call(Module.Get("strict"), Module, "once.strict", args...) }
