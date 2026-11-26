// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-util-resolve-all 2.0.1 (index.js).

// Package micromarkutilresolveall is a Go translation of the npm package micromark-util-resolve-all@2.0.1
// (https://github.com/micromark/micromark/tree/main/packages/micromark-util-resolve-all): it calls the resolveAll of
// each construct, once per resolver. The original copyright notice and MIT license are preserved in LICENSE.
//
// The package has one build (index.js), which every export condition loads.
package micromarkutilresolveall

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// TypeError is JavaScript's TypeError, which ResolveAll panics with where the original throws one: for a nil
// construct (JavaScript's null), whose resolveAll the original cannot read.
type TypeError = jsvalue.TypeError

// ResolveAll calls all `resolveAll`s.
//
// It calls the ResolveAll of each construct in order, skipping constructs without one and resolvers already called
// (resolvers are compared by identity, as JavaScript compares functions: see micromark-util-types' Resolver), and
// passes each the events the one before returned, starting with events. It returns the events the last one returned.
//
// constructs is read as it is when ResolveAll is called. The original reads the array's length again before each
// construct, so a resolver that adds a construct to that array has it called too, which a Go slice cannot show.
func ResolveAll(constructs []*micromarkutiltypes.Construct, events *[]*micromarkutiltypes.Event,
	context *micromarkutiltypes.TokenizeContext) *[]*micromarkutiltypes.Event {
	called := []micromarkutiltypes.Resolver{}
	index := -1

	for index++; index < len(constructs); index++ {
		if constructs[index] == nil {
			// constructs[index].resolveAll of null.
			panic(&TypeError{Message: "Cannot read properties of null (reading 'resolveAll')"})
		}
		resolve := constructs[index].ResolveAll

		if resolve != nil && !includes(called, resolve) {
			events = resolve(events, context)
			called = append(called, resolve)
		}
	}

	return events
}

// includes is called.includes(resolve): whether called holds the same function.
func includes(called []micromarkutiltypes.Resolver, resolve micromarkutiltypes.Resolver) bool {
	for _, c := range called {
		if js.Same(c, resolve) {
			return true
		}
	}
	return false
}
