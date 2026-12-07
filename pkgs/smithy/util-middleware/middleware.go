// Copyright 2021 Amazon.com, Inc. or its affiliates. All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0
//
// Translated to Go by the npmgo contributors from @smithy/util-middleware 4.2.11 (dist-cjs/index.js; dist-es/
// getSmithyContext.js and normalizeProvider.js are the same code).

// Package utilmiddleware is a Go translation of the npm package @smithy/util-middleware@4.2.11
// (https://github.com/smithy-lang/smithy-typescript): the Smithy context of a middleware handler's context, and a
// provider made from a value or a function. The original copyright notice and Apache License 2.0 are preserved in
// LICENSE.
//
// Values are JavaScript values in npmgo's model (internal/jsvalue). Promises are internal/jspromise's, on the microtask
// queue the caller gives (jsloop.Virtual is one): create and use them on the goroutine that runs that queue.
//
// The package has one build: Node loads dist-cjs (its "main"), bundlers dist-es (its "module"), which is the same code;
// it has no "exports", "browser" or "react-native" field.
package utilmiddleware

import (
	"github.com/gav4you/npmgo/internal/jsloop"
	"github.com/gav4you/npmgo/internal/jspromise"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/jsx"
	"github.com/gav4you/npmgo/pkgs/smithy/types"
)

// GetSmithyContext is getSmithyContext(context): context[SMITHY_CONTEXT_KEY] when it is truthy, otherwise a new object
// assigned to it (context[SMITHY_CONTEXT_KEY] = {}) and returned. The original is strict-mode code: the read panics
// with V8's TypeError for null and undefined, and the assignment for a primitive ("Cannot create property
// '__smithy_context' on number '5'"). The assignment is kept on a *jsvalue.Object and on a host object with a Set
// method; on any other object the model has (an array, a function) it is not kept, so a second call makes another
// object, where JavaScript finds the first.
func GetSmithyContext(context any) any {
	if v := jsx.Get(context, types.SMITHY_CONTEXT_KEY); jsvalue.Truthy(v) {
		return v
	}
	o := jsvalue.NewObject()
	jsx.Set(context, types.SMITHY_CONTEXT_KEY, o)
	return o
}

// NormalizeProvider is normalizeProvider(input): a function is returned as it is (any Go func, or a value whose typeof
// is "function"); for anything else it makes promisified = Promise.resolve(input) on q, once, and returns a provider
// that returns that promise at every call (a func() *jspromise.Promise).
func NormalizeProvider(q jsloop.Microtasks, input any) any {
	if jsvalue.TypeOf(input) == "function" {
		return input
	}
	promisified := jspromise.Resolve(q, input)
	return func() *jspromise.Promise { return promisified }
}
