// Copyright (c) Emotion team and other contributors. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from @emotion/memoize 0.9.0 (dist/emotion-memoize.cjs.dev.js, the same
// code as dist/emotion-memoize.cjs.prod.js and dist/emotion-memoize.esm.js).

// Package memoize is a Go translation of the npm package @emotion/memoize@0.9.0
// (https://github.com/emotion-js/emotion/tree/main/packages/memoize): a memoizer of functions of one argument. The
// original copyright notice and MIT license are preserved in LICENSE.
//
// The package's require build (dist/emotion-memoize.cjs.js) loads its production build when process.env.NODE_ENV is
// "production" and its development build otherwise; the two are the same code, and its import build
// (dist/emotion-memoize.cjs.mjs) re-exports the require build's default. Its default export is Memoize.
//
// The cache is an object with no prototype (Object.create(null)), keyed by the argument's property key: a symbol by
// itself, any other value by its string (so 1 and "1" share an entry, and every plain object is "[object Object]"). A
// cached value of undefined is no entry: the function is called again.
package memoize

import (
	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// TypeError is JavaScript's TypeError, which a memoized function panics with where V8 throws one (fn not a function).
type TypeError = jsvalue.TypeError

// Memoize is the module's default export, memoize(fn): a function (a *jsfunc.Func of length 1 and no name) that gives
// fn(arg) for each arg, calling fn once for each key whose value is not undefined. Like the JavaScript function, it may
// be called again from fn (a recursive memoized function), and is not safe for use by several goroutines at once.
func Memoize(fn any) *jsfunc.Func {
	cache := map[string]any{}
	symbols := map[jsvalue.Symbol]any{}
	return jsfunc.New("", 1, func(_ any, args ...any) any {
		arg := any(jsvalue.Undefined{})
		if len(args) > 0 {
			arg = args[0]
		}
		get := func() any {
			if s, ok := arg.(jsvalue.Symbol); ok {
				if v, ok := symbols[s]; ok {
					return v
				}
				return jsvalue.Undefined{}
			}
			if v, ok := cache[jsvalue.ToString(arg)]; ok {
				return v
			}
			return jsvalue.Undefined{}
		}
		if jsvalue.IsUndefined(get()) {
			v := jsop.Call(fn, jsvalue.Undefined{}, "fn", arg)
			if s, ok := arg.(jsvalue.Symbol); ok {
				symbols[s] = v
			} else {
				cache[jsvalue.ToString(arg)] = v
			}
		}
		return get()
	})
}
