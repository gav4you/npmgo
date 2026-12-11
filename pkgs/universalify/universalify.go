// Copyright (c) 2017, Ryan Zimmerman <opensrc@ryanzim.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from universalify 2.0.1 (index.js).

// Package universalify is a Go translation of the npm package universalify@2.0.1
// (https://github.com/RyanZim/universalify): it makes a function that takes a callback, or one that returns a promise,
// work both ways. The original copyright notice and MIT license are preserved in LICENSE.
//
// The package has one build (index.js), which every export condition loads.
//
// The promises are internal/jspromise's, on the microtask queue q that FromCallback and FromPromise take (JavaScript
// has one queue; a Go program passes the one it runs). The wrappers are functions (*Wrapper) with the name of the
// function they wrap, whatever value fn.name is, which they call with their this and their arguments, by fn.apply as
// the original does: a function's own apply is called (a *jsfunc.Func with an apply property), a function without one
// is called with this, and any other value throws V8's TypeError.
//
// A rejection that nothing handles: where fromPromise's wrapper passes the result of fn to a callback that throws, the
// promise that then() gives is rejected, and nothing can handle it. Node reports it ('unhandledRejection') once the
// microtask queue is empty, and by default ends the process. The port reports it to q's UnhandledRejection where q has
// one (jsloop.Virtual's, which reports it as Node does), and otherwise panics with the reason in the microtask, as
// Node's default raises it. A promise that FromCallback's wrapper returns is the caller's to handle.
//
// A promise resolved with a JavaScript object that has a then method is not adopted (jspromise adopts its own promises
// and Go values of its Thenable interface).
package universalify

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsloop"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jspromise"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// TypeError is JavaScript's TypeError, which the wrappers panic with where V8 throws one.
	TypeError = jsvalue.TypeError
	// Error is the *jsvalue.Error that the wrappers panic with for what they do not model.
	Error = jsvalue.Error
)

// Wrapper is a function that FromCallback or FromPromise returns: a JavaScript function of length 0 whose name is its
// Name (the wrapped function's name when it was wrapped, any value: undefined for a value that has none).
type Wrapper struct {
	Name any
	call func(this any, args ...any) any
}

// JSTypeOf reports "function".
func (w *Wrapper) JSTypeOf() string { return "function" }

// CallThis calls the wrapper with this, as w.call(this, ...args) does.
func (w *Wrapper) CallThis(this any, args ...any) any { return w.call(this, args...) }

// CallJS calls the wrapper with this undefined.
func (w *Wrapper) CallJS(args ...any) any { return w.call(jsvalue.Undefined{}, args...) }

// Get reads a property of the wrapper: its name and length; the properties every function inherits read as
// internal/jsfunc's functions do.
func (w *Wrapper) Get(key string) any {
	switch key {
	case "name":
		return w.Name
	case "length":
		return 0.0
	}
	return jsfunc.New("", 0, nil).Get(key)
}

// Has is the `in` operator.
func (w *Wrapper) Has(key string) bool {
	return key == "name" || key == "length" || jsfunc.New("", 0, nil).Has(key)
}

// apply is fn.apply(this, args).
func apply(fn, this any, args []any) any {
	if f, ok := fn.(*jsfunc.Func); ok && f != nil {
		if own, ok := f.Props.Lookup("apply"); ok {
			if !js.IsFunction(own) {
				panic(js.NotAFunction("fn.apply"))
			}
			return jsop.Call(own, fn, "fn.apply", this, jsvalue.NewArray(args...))
		}
	}
	if js.IsFunction(fn) {
		return jsop.Call(fn, this, "fn", args...)
	}
	if jsvalue.IsNullish(fn) {
		panic(js.ReadError(fn, "apply"))
	}
	if js.IsFunction(jsop.Get(fn, "apply")) {
		panic(&Error{Message: "universalify: an apply method of an object's own is not modelled"})
	}
	panic(js.NotAFunction("fn.apply"))
}

// FromCallback is fromCallback(fn): a function that calls fn with its arguments where the last is a function (the
// callback), and otherwise returns a promise of q that a callback added to the arguments settles (rejected for an
// error that is not null or undefined, fulfilled with the result otherwise).
func FromCallback(q jsloop.Microtasks, fn any) *Wrapper {
	name := jsop.Get(fn, "name")
	return &Wrapper{Name: name, call: func(this any, args ...any) any {
		if len(args) > 0 && js.IsFunction(args[len(args)-1]) {
			apply(fn, this, args)
			return jsvalue.Undefined{}
		}
		return jspromise.New(q, func(resolve, reject func(any)) {
			// args.push(...) on the wrapper's own array (...args): the caller's slice is not written past its length
			args = append(args[:len(args):len(args)], jsfunc.New("", 2, func(_ any, a ...any) any {
				err, res := arg(a, 0), arg(a, 1)
				if !jsvalue.IsNullish(err) {
					reject(err)
				} else {
					resolve(res)
				}
				return jsvalue.Undefined{}
			}))
			apply(fn, this, args)
		})
	}}
}

// FromPromise is fromPromise(fn): a function that returns fn's result where its last argument is no function, and
// otherwise calls fn without that callback and passes the settlement of the promise fn returns to it (cb(null,
// result) or cb(reason)).
func FromPromise(q jsloop.Microtasks, fn any) *Wrapper {
	name := jsop.Get(fn, "name")
	return &Wrapper{Name: name, call: func(this any, args ...any) any {
		var cb any = jsvalue.Undefined{}
		if len(args) > 0 {
			cb = args[len(args)-1]
		}
		if !js.IsFunction(cb) {
			return apply(fn, this, args)
		}
		args = args[:len(args)-1]
		then(q, apply(fn, this, args), jsfunc.New("", 1, func(_ any, a ...any) any {
			return jsop.Call(cb, jsvalue.Undefined{}, "cb", nil, arg(a, 0))
		}), cb)
		return jsvalue.Undefined{}
	}}
}

// then is p.then(onFulfilled, onRejected) for the value p that fn.apply gave: a promise's then (whose promise nothing
// handles), or a then method of the value's own, called with p as this; V8's TypeError for a value with no then.
func then(q jsloop.Microtasks, p, onFulfilled, onRejected any) {
	if promise, ok := p.(*jspromise.Promise); ok && promise != nil {
		derived := promise.Then(
			func(v any) any { return jsop.Call(onFulfilled, jsvalue.Undefined{}, "onFulfilled", v) },
			func(r any) any { return jsop.Call(onRejected, jsvalue.Undefined{}, "cb", r) },
		)
		derived.Catch(func(reason any) any {
			if u, ok := q.(interface{ UnhandledRejection(reason any) }); ok {
				u.UnhandledRejection(reason)
				return jsvalue.Undefined{}
			}
			// a microtask of its own, as a panic in a handler would only reject the promise of this catch
			q.QueueMicrotask(func() { panic(reason) })
			return jsvalue.Undefined{}
		})
		return
	}
	if jsvalue.IsNullish(p) {
		panic(js.ReadError(p, "then"))
	}
	method := jsop.Get(p, "then")
	if !js.IsFunction(method) {
		panic(js.NotAFunction("fn.apply(...).then"))
	}
	jsop.Call(method, p, "fn.apply(...).then", onFulfilled, onRejected)
}

func arg(args []any, i int) any {
	if i < len(args) {
		return args[i]
	}
	return jsvalue.Undefined{}
}
