// Copyright (c) 2015-present Jason Miller. MIT License; see LICENSE.
// Translated to Go by the npmgo contributors from preact 10.28.4, test-utils/src/index.js (the behaviour of
// test-utils/dist/testUtils.js).

// Package testutils is preact/test-utils (also preact/compat/test-utils): act, setupRerender and teardown, which
// flush preact's pending renders and effects synchronously in tests.
package testutils

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jspromise"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/modstate"
	"github.com/gav4you/npmgo/pkgs/preact"
)

var options = preact.Options

// actDepth is the depth of nested calls to Act.
var actDepth int

func init() { modstate.Register(func() { actDepth = 0 }) }

// SetupRerender sets up a rerender function that drains the queue of pending renders: it makes
// options.debounceRendering keep the scheduled flush (options.__test__drainQueue) instead of scheduling it, and
// returns a function that runs it.
func SetupRerender() func() any {
	options.TestPreviousDebounce = options.DebounceRendering
	fresh := new(int) // a new function each time, as JavaScript makes one
	options.DebounceRendering = func(cb func()) {
		_ = fresh
		options.TestDrainQueue = cb
	}
	return func() any {
		if options.TestDrainQueue != nil {
			options.TestDrainQueue()
		}
		return jsvalue.Undefined{}
	}
}

// isThenable reports whether value has a then method.
func isThenable(value any) bool {
	return !jsvalue.IsNullish(value) && js.IsFunction(preact.ThenOf(value))
}

// then is value.then(onFulfilled, onRejected) and returns what it returns.
func then(value any, onFulfilled, onRejected func(any) any) any {
	if p, ok := value.(*jspromise.Promise); ok && p != nil {
		return p.Then(onFulfilled, onRejected)
	}
	return preact.CallMethod(preact.ThenOf(value), value, "i.then", onFulfilled, onRejected)
}

// resolved is Promise.resolve().
func resolved() *jspromise.Promise {
	return jspromise.Resolve(preact.CurrentHost, jsvalue.Undefined{})
}

// Act runs a test function and flushes all effects and rerenders after invoking it. It returns a promise which
// resolves at once if the callback is synchronous, or when the callback's result resolves if it is asynchronous.
// If calls to Act are nested, a flush happens only when the outermost call returns.
func Act(cb any) any {
	actDepth++
	if actDepth > 1 {
		// In the inner call, we just execute the callback and return since the infrastructure for flushing has
		// already been set up. If an exception occurs, the outermost `act` will handle cleanup.
		var out any
		thenable := false
		if thrown, threw := try(func() {
			result := js.Call(cb, "u")
			if isThenable(result) {
				thenable = true
				out = then(result,
					func(any) any { actDepth--; return jsvalue.Undefined{} },
					func(e any) any { actDepth--; preact.Throw(e); return nil })
			}
		}); threw {
			actDepth--
			preact.Throw(thrown)
		}
		if thenable {
			return out
		}
		actDepth--
		return resolved()
	}

	previousRequestAnimationFrame := options.RequestAnimationFrame
	rerender := SetupRerender()

	var flushes, toFlush []func()

	// Override requestAnimationFrame so we can flush pending hooks.
	options.RequestAnimationFrame = func(fc func()) { flushes = append(flushes, fc) }

	var err any
	finish := func() {
		func() {
			defer Teardown()
			thrown, threw := try(func() {
				rerender()
				for len(flushes) > 0 {
					toFlush = flushes
					flushes = nil

					for _, x := range toFlush {
						x()
					}
					rerender()
				}
			})
			if threw && !js.Truthy(err) {
				err = thrown
			}
		}()

		options.RequestAnimationFrame = previousRequestAnimationFrame
		actDepth--
	}

	var result any
	if thrown, threw := try(func() { result = js.Call(cb, "u") }); threw {
		err = thrown
	}

	if isThenable(result) {
		return then(result,
			func(any) any { finish(); return jsvalue.Undefined{} },
			func(e any) any { finish(); preact.Throw(e); return nil })
	}

	// nb. If the callback is synchronous, effects must be flushed before
	// `act` returns, so that the caller does not have to await the result,
	// even though React recommends this.
	finish()
	if js.Truthy(err) {
		preact.Throw(err)
	}
	return resolved()
}

// Teardown tears down the test environment and resets preact's internal state: it flushes any pending updates
// left over by a test and restores options.debounceRendering.
func Teardown() {
	if options.TestDrainQueue != nil {
		// Flush any pending updates leftover by test
		drain := options.TestDrainQueue
		drain()
		options.TestDrainQueue = nil
	}

	if options.TestPreviousDebounce != nil {
		options.DebounceRendering = options.TestPreviousDebounce
		options.TestPreviousDebounce = nil
	} else {
		options.DebounceRendering = nil
	}
}

// try runs f as a JavaScript try block: it returns the thrown value when f throws.
func try(f func()) (thrown any, threw bool) {
	defer func() {
		if r := recover(); r != nil {
			thrown, threw = preact.Caught(r), true
		}
	}()
	f()
	return nil, false
}
