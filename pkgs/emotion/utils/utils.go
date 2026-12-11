// Copyright (c) Emotion team and other contributors. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from @emotion/utils 1.4.2 (dist/emotion-utils.cjs.js,
// dist/emotion-utils.browser.cjs.js and dist/emotion-utils.edge-light.cjs.js, built from src/index.ts).

// Package utils is a Go translation of the npm package @emotion/utils@1.4.2
// (https://github.com/emotion-js/emotion/tree/main/packages/utils): emotion's helpers that register and insert styles
// in a cache. The original copyright notice and MIT license are preserved in LICENSE.
//
// The package has three builds, which its export conditions choose:
//   - the default one (dist/emotion-utils.cjs.js, and its import build, which re-exports it), which reads whether there
//     is a document (typeof document !== 'undefined') when it is loaded;
//   - the "browser" one, built with isBrowser true;
//   - the "edge-light", "worker" and "workerd" one, built with isBrowser false.
//
// Each build is the same code with isBrowser fixed (the bundler removed what a constant made dead), so the default build
// without a document is the edge-light one, and with a document the browser one, as the parity tests check by running
// each build on the same calls. Load gives the module for isBrowser; Default is the module of a Node process, which has
// no document, and so are the package's functions; Browser and EdgeLight are the other builds.
//
// The values are JavaScript values in npmgo's model (see internal/js): the cache and the serialized styles are objects
// whose properties are read and assigned as JavaScript reads and assigns them (a host object's through its Get and
// Set), and cache.insert is called with the cache as this. classNames must be a string (it is split): any other value
// throws V8's TypeError, or panics with an Error that says it is not modelled where it has a split of its own.
package utils

import (
	"strings"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// TypeError is JavaScript's TypeError, which the functions panic with where V8 throws one.
	TypeError = jsvalue.TypeError
	// Error is the *jsvalue.Error that the functions panic with for what they do not model.
	Error = jsvalue.Error
)

// Module is a build of the module: getRegisteredStyles, registerStyles and insertStyles.
type Module struct{ isBrowser bool }

// Load is the module whose isBrowser is isBrowser.
func Load(isBrowser bool) *Module { return &Module{isBrowser: isBrowser} }

var (
	// Default is the module of a Node process: the default build without a document.
	Default = Load(false)
	// Browser is the "browser" build (and the default build where a document is defined).
	Browser = Load(true)
	// EdgeLight is the "edge-light", "worker" and "workerd" build.
	EdgeLight = Load(false)
)

// GetRegisteredStyles is getRegisteredStyles(registered, registeredStyles, classNames) of Default.
func GetRegisteredStyles(registered, registeredStyles, classNames any) string {
	return Default.GetRegisteredStyles(registered, registeredStyles, classNames)
}

// RegisterStyles is registerStyles(cache, serialized, isStringTag) of Default.
func RegisterStyles(cache, serialized, isStringTag any) {
	Default.RegisterStyles(cache, serialized, isStringTag)
}

// InsertStyles is insertStyles(cache, serialized, isStringTag) of Default.
func InsertStyles(cache, serialized, isStringTag any) any {
	return Default.InsertStyles(cache, serialized, isStringTag)
}

// GetRegisteredStyles is getRegisteredStyles(registered, registeredStyles, classNames): for each class name of
// classNames (split at spaces), registered's styles of it with ";" are pushed onto registeredStyles; the other names,
// each followed by a space, are the result.
func (m *Module) GetRegisteredStyles(registered, registeredStyles, classNames any) string {
	rawClassName := ""
	for _, className := range split(classNames) {
		if !jsvalue.IsUndefined(jsop.Get(registered, className)) {
			push := pushOf(registeredStyles) // registeredStyles.push is read before its argument is made
			push(jsop.Add(jsop.Get(registered, className), ";"))
		} else if className != "" {
			rawClassName += className + " "
		}
	}
	return rawClassName
}

// className is `${cache.key}-${serialized.name}`, as the build gives it (cache.key + "-" + serialized.name).
func className(cache, serialized any) any {
	return jsop.Add(jsop.Add(jsop.Get(cache, "key"), "-"), jsop.Get(serialized, "name"))
}

// RegisterStyles is registerStyles(cache, serialized, isStringTag).
func (m *Module) RegisterStyles(cache, serialized, isStringTag any) {
	className := className(cache, serialized)

	if ( // we only need to add the styles to the registered cache if the
	// class name could be used further down
	// the tree but if it's a string tag, we know it won't
	// so we don't have to add it to registered cache.
	// this improves memory usage since we can avoid storing the whole style string
	js.Same(isStringTag, false) || // we need to always store it if we're in compat mode and
		// in node since emotion-server relies on whether a style is in
		// the registered cache to know whether a style is global or not
		// also, note that this check will be dead code eliminated in the browser
		!m.isBrowser && !jsvalue.IsUndefined(jsop.Get(cache, "compat"))) &&
		jsvalue.IsUndefined(jsop.Get(jsop.Get(cache, "registered"), jsop.Key(className))) {
		set(jsop.Get(cache, "registered"), jsop.Key(className), jsop.Get(serialized, "styles"))
	}
}

// InsertStyles is insertStyles(cache, serialized, isStringTag): the styles for server rendering, a string, or undefined
// where there are none (always, in the browser build).
func (m *Module) InsertStyles(cache, serialized, isStringTag any) any {
	m.RegisterStyles(cache, serialized, isStringTag)
	className := className(cache, serialized)

	if jsvalue.IsUndefined(jsop.Get(jsop.Get(cache, "inserted"), jsop.Key(jsop.Get(serialized, "name")))) {
		var stylesForSSR any = ""
		current := serialized

		for {
			insert := jsop.Get(cache, "insert")
			var selector any = ""
			if js.Same(serialized, current) {
				selector = jsop.Add(".", className)
			}
			maybeStyles := jsop.Call(insert, cache, "cache.insert", selector, current, jsop.Get(cache, "sheet"), true)

			if !m.isBrowser && !jsvalue.IsUndefined(maybeStyles) {
				stylesForSSR = jsop.Add(stylesForSSR, maybeStyles)
			}

			current = jsop.Get(current, "next")
			if jsvalue.IsUndefined(current) {
				break
			}
		}

		if !m.isBrowser && jsvalue.Len16(stylesForSSR.(string)) != 0 {
			return stylesForSSR
		}
	}
	return jsvalue.Undefined{}
}

// split is classNames.split(' ').
func split(classNames any) []string {
	if s, ok := classNames.(string); ok {
		return strings.Split(s, " ")
	}
	if jsvalue.IsNullish(classNames) {
		panic(js.ReadError(classNames, "split"))
	}
	if js.IsFunction(jsop.Get(classNames, "split")) {
		panic(&Error{Message: "@emotion/utils: a split method of the class names' own is not modelled"})
	}
	panic(js.NotAFunction("classNames.split"))
}

// pushOf is the read of registeredStyles.push, which JavaScript makes before it evaluates the call's argument: what
// the call then does with the value (an array's own push, or a push method of the value's, called with it as this;
// V8's TypeError for a value whose push is no function, when it is called).
func pushOf(registeredStyles any) func(value any) {
	if a, ok := registeredStyles.(*jsvalue.Array); ok && a != nil {
		return func(value any) { a.Push(value) }
	}
	if jsvalue.IsNullish(registeredStyles) {
		panic(js.ReadError(registeredStyles, "push"))
	}
	if jsvalue.IsArray(registeredStyles) {
		panic(&Error{Message: "@emotion/utils: push onto a Go slice is not modelled (give a *jsvalue.Array)"})
	}
	method := jsop.Get(registeredStyles, "push")
	return func(value any) { jsop.Call(method, registeredStyles, "registeredStyles.push", value) }
}

// set is the assignment o[key] = value of strict code: a plain object's (*jsvalue.Object) or a host object's (its Set),
// V8's TypeError for null, undefined and the primitives, and an Error that says it is not modelled for an object that
// the model cannot hold the property on (an array, a function, a Map, ...).
func set(o any, key string, value any) {
	switch x := o.(type) {
	case *jsvalue.Object:
		if x != nil {
			x.Put(key, value)
			return
		}
	case interface{ Set(string, any) }:
		if !jsvalue.IsNull(o) {
			x.Set(key, value)
			return
		}
	}
	if jsvalue.IsNullish(o) {
		panic(js.SetError(o, key))
	}
	if js.IsObject(o) {
		panic(&Error{Message: "@emotion/utils: an assignment to cache.registered of this kind is not modelled"})
	}
	panic(js.TypeError("Cannot create property '" + key + "' on " + js.TypeOf(o) + " '" + js.Describe(o) + "'"))
}
