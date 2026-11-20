// Copyright (c) 2015-present Jason Miller. MIT License; see LICENSE.
// Written for the Go port by the npmgo contributors: the thenables preact meets (a component throws one to
// suspend; preact/compat's lazy takes a loader that returns one).

package preact

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jspromise"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// Promise is a JavaScript promise (ECMAScript semantics: reactions run as microtasks on the queue it belongs
// to). NewPromise, ResolvedPromise and RejectedPromise make them on CurrentHost's microtask queue.
type Promise = jspromise.Promise

// Thenable is a non-promise value with a then method.
type Thenable = jspromise.Thenable

// NewPromise is new Promise(executor), on CurrentHost.
func NewPromise(executor func(resolve, reject func(any))) *Promise {
	return jspromise.New(host(), executor)
}

// thenFunc is the then method of a promise or thenable, as a value.
type thenFunc struct{ target any }

// JSTypeOf reports "function".
func (*thenFunc) JSTypeOf() string { return "function" }

// ThenOf is value.then: a function for a *Promise or a Thenable, otherwise the value's then property.
func ThenOf(v any) any {
	switch v.(type) {
	case *jspromise.Promise, jspromise.Thenable:
		if !jsvalue.IsNull(v) {
			return &thenFunc{v}
		}
	}
	return getProp(v, "then")
}

// CallThen is value.then(onFulfilled, onRejected); expr names the callee in V8's TypeError when value has no
// then method.
func CallThen(v any, onFulfilled, onRejected func(any), expr string) {
	switch p := v.(type) {
	case *jspromise.Promise:
		if p != nil {
			p.Then(func(x any) any { onFulfilled(x); return jsvalue.Undefined{} },
				func(r any) any { onRejected(r); return jsvalue.Undefined{} })
			return
		}
	case jspromise.Thenable:
		if !jsvalue.IsNull(v) {
			p.Then(onFulfilled, onRejected)
			return
		}
	}
	CallMethod(getProp(v, "then"), v, expr, onFulfilled, onRejected)
}

// CallJS calls the then method: then(onFulfilled, onRejected) on the promise or thenable (a non-function handler
// passes the value through). It returns the promise then returns.
func (t *thenFunc) CallJS(args ...any) any {
	handler := func(i int) func(any) any {
		if i >= len(args) || !js.IsFunction(args[i]) {
			return nil
		}
		f := args[i]
		return func(x any) any { return js.Call(f, "n", x) }
	}
	switch p := t.target.(type) {
	case *jspromise.Promise:
		return p.Then(handler(0), handler(1))
	case jspromise.Thenable:
		onF, onR := handler(0), handler(1)
		wrap := func(h func(any) any) func(any) {
			if h == nil {
				return func(any) {}
			}
			return func(x any) { h(x) }
		}
		p.Then(wrap(onF), wrap(onR))
	}
	return jsvalue.Undefined{}
}
