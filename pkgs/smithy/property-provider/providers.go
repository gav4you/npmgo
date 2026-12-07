// Copyright 2018-2020 Amazon.com, Inc. or its affiliates. All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0
//
// Translated to Go by the npmgo contributors from @smithy/property-provider 4.2.11 (dist-cjs/index.js; dist-es/
// chain.js, fromStatic.js and memoize.js are the same code).

// Package propertyprovider is a Go translation of the npm package @smithy/property-provider@4.2.11
// (https://github.com/smithy-lang/smithy-typescript): providers (functions that return a promise of a value, such as
// credentials), chained, static and memoized, and the errors a provider rejects with. The original copyright notice
// and Apache License 2.0 are preserved in LICENSE.
//
// Values are JavaScript values in npmgo's model (internal/jsvalue). A provider is any function value: a Go func of any
// signature (called as JavaScript calls a function, see jsvalue.Call; a panic is a throw, see jspromise.Throw), whose
// result may be a *jspromise.Promise, a jspromise.Thenable or any other value. Promises are internal/jspromise's, on
// the microtask queue the caller gives (jsloop.Virtual is one): create and use them on the goroutine that runs that
// queue. The original's async functions are translated step by step, so that each await costs the microtask turns it
// costs in V8 and the reactions run in V8's order.
//
// An object whose then property is a function is a thenable to JavaScript; here only a jspromise.Thenable is (the
// limit is internal/jspromise's).
//
// The package has one build: Node loads dist-cjs (its "main"), bundlers dist-es (its "module"), which is the same code;
// it has no "exports", "browser" or "react-native" field.
package propertyprovider

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsloop"
	"github.com/gav4you/npmgo/internal/jspromise"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/jsx"
)

// async runs body as the body of an async function: synchronously until its first await, with ret for return and
// throw for a throw; a panic in the body is a throw. It returns the function's promise.
func async(q jsloop.Microtasks, body func(ret, throw func(any))) *jspromise.Promise {
	return jspromise.New(q, body)
}

// await is `await v` in an async function: the rest of the body, rest, runs in a microtask once Promise.resolve(v)
// settles, with its value (ok) or its reason (!ok); a panic in rest is a throw of the function.
func await(q jsloop.Microtasks, v any, throw func(any), rest func(value any, ok bool)) {
	jspromise.Resolve(q, v).Then(
		func(x any) any { resume(throw, func() { rest(x, true) }); return jsvalue.Undefined{} },
		func(r any) any { resume(throw, func() { rest(r, false) }); return jsvalue.Undefined{} })
}

// resume runs part of an async function's body after an await: a panic in it is a throw of the function.
func resume(throw func(any), f func()) {
	defer func() {
		if r := recover(); r != nil {
			throw(jspromise.Caught(r))
		}
	}()
	f()
}

// try runs f and reports what it threw (a panic), if anything.
func try(f func()) (thrown any, threw bool) {
	defer func() {
		if r := recover(); r != nil {
			thrown, threw = jspromise.Caught(r), true
		}
	}()
	f()
	return nil, false
}

// Chain is chain(...providers): an async provider that tries the providers in order. It rejects with a
// ProviderError, "No providers in chain", when there are none. Each provider is called (a value that is no function
// throws V8's TypeError, "provider is not a function") and awaited; the first value is the result. A provider that
// throws or rejects with an error whose tryNextLink is truthy (err?.tryNextLink) passes to the next; any other error
// is the rejection at once; when the last passes, the rejection is the last error.
func Chain(q jsloop.Microtasks, providers ...any) func() *jspromise.Promise {
	providers = append([]any(nil), providers...)
	return func() *jspromise.Promise {
		return async(q, func(ret, throw func(any)) {
			if len(providers) == 0 {
				throw(NewProviderError("No providers in chain"))
				return
			}
			var lastProviderError any = jsvalue.Undefined{}
			var next func(i int)
			catch := func(i int, err any) {
				lastProviderError = err
				if !jsvalue.IsNullish(err) && jsvalue.Truthy(jsx.Get(err, "tryNextLink")) {
					next(i + 1)
					return
				}
				throw(err)
			}
			next = func(i int) {
				if i == len(providers) {
					throw(lastProviderError)
					return
				}
				provider := providers[i]
				var v any
				if err, threw := try(func() { v = js.Call(provider, "provider") }); threw {
					catch(i, err)
					return
				}
				await(q, v, throw, func(credentials any, ok bool) {
					if ok {
						ret(credentials)
						return
					}
					catch(i, credentials)
				})
			}
			next(0)
		})
	}
}

// FromStatic is fromStatic(staticValue): a provider that returns Promise.resolve(staticValue) at each call (the value
// itself when it is a promise, otherwise a new promise).
func FromStatic(q jsloop.Microtasks, staticValue any) func() *jspromise.Promise {
	return func() *jspromise.Promise { return jspromise.Resolve(q, staticValue) }
}

// Memoize is memoize(provider, isExpired, requiresRefresh), with isExpired and requiresRefresh in args (missing is
// undefined): a provider that calls provider once and gives its value to every caller, until it is refreshed.
//
// Calls share one pending call of provider (pending, while it is truthy) and the last value (resolved). A call with
// options?.forceRefresh truthy, or before any value, awaits the shared call. Without isExpired (undefined, exactly)
// that is all. With it, a call then returns the value as it is once it is constant; when requiresRefresh is truthy and
// requiresRefresh(value) is falsy the value becomes constant; when isExpired(value) is truthy, the shared call is
// awaited again and the value it leaves is returned. Each function value that is no function throws V8's
// TypeError ("isExpired is not a function"), as a rejection.
func Memoize(q jsloop.Microtasks, provider any, args ...any) func(options any) *jspromise.Promise {
	isExpired := arg(args, 0)
	requiresRefresh := arg(args, 1)
	var resolved, pending any = jsvalue.Undefined{}, jsvalue.Undefined{}
	hasResult := false
	isConstant := false
	coalesceProvider := func() *jspromise.Promise {
		return async(q, func(ret, throw func(any)) {
			if !jsvalue.Truthy(pending) {
				pending = js.Call(provider, "provider")
			}
			await(q, pending, throw, func(value any, ok bool) {
				pending = jsvalue.Undefined{} // finally
				if !ok {
					throw(value)
					return
				}
				resolved = value
				hasResult = true
				isConstant = false
				ret(resolved)
			})
		})
	}
	if jsvalue.IsUndefined(isExpired) {
		return func(options any) *jspromise.Promise {
			return async(q, func(ret, throw func(any)) {
				if !hasResult || forceRefresh(options) {
					await(q, coalesceProvider(), throw, func(value any, ok bool) {
						if !ok {
							throw(value)
							return
						}
						resolved = value
						ret(resolved)
					})
					return
				}
				ret(resolved)
			})
		}
	}
	return func(options any) *jspromise.Promise {
		return async(q, func(ret, throw func(any)) {
			rest := func() {
				if isConstant {
					ret(resolved)
					return
				}
				if jsvalue.Truthy(requiresRefresh) && !jsvalue.Truthy(js.Call(requiresRefresh, "requiresRefresh", resolved)) {
					isConstant = true
					ret(resolved)
					return
				}
				if jsvalue.Truthy(js.Call(isExpired, "isExpired", resolved)) {
					await(q, coalesceProvider(), throw, func(value any, ok bool) {
						if !ok {
							throw(value)
							return
						}
						ret(resolved)
					})
					return
				}
				ret(resolved)
			}
			if !hasResult || forceRefresh(options) {
				await(q, coalesceProvider(), throw, func(value any, ok bool) {
					if !ok {
						throw(value)
						return
					}
					resolved = value
					rest()
				})
				return
			}
			rest()
		})
	}
}

// forceRefresh is options?.forceRefresh, as a truth value.
func forceRefresh(options any) bool {
	return !jsvalue.IsNullish(options) && jsvalue.Truthy(jsx.Get(options, "forceRefresh"))
}
