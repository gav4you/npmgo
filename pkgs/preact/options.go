// Copyright (c) 2015-present Jason Miller. MIT License; see LICENSE.
// Translated to Go by the npmgo contributors from preact 10.28.4, src/options.js and the Options type of
// src/internal.d.ts.

package preact

import (
	"github.com/gav4you/npmgo/internal/jspromise"
)

// OptionsType is the type of preact's options object: the functions preact calls at each stage of rendering,
// which preact/hooks, preact/compat, preact/debug, preact/devtools and plugins replace, each calling the one it
// replaced. A nil field is absent. The JavaScript names are given with the dist build's mangled names in
// brackets.
type OptionsType struct {
	// Vnode is options.vnode: called with every vnode createElement (and jsx) makes.
	Vnode func(vnode *VNode)
	// Diff is options._diff (__b): called before a vnode is diffed.
	Diff func(vnode *VNode)
	// Render is options._render (__r): called before a component renders.
	Render func(vnode *VNode)
	// Diffed is options.diffed: called after a vnode is diffed.
	Diffed func(vnode *VNode)
	// Commit is options._commit (__c): called with the root vnode and the components with callbacks to run,
	// before they run.
	Commit func(root *VNode, commitQueue []*Component)
	// Unmount is options.unmount: called before a vnode is unmounted.
	Unmount func(vnode *VNode)
	// Root is options._root (__): called by render with the vnode and the container.
	Root func(vnode any, parentDom Node)
	// Hook is options._hook (__h): called by preact/hooks with the component, the hook's index and its kind.
	Hook func(component *Component, index int, kind int)
	// CatchError is options._catchError (__e): it finds the error boundary for an error thrown while rendering
	// vnode, or rethrows it. preact installs its own.
	CatchError func(err any, vnode *VNode, oldVNode *VNode, errorInfo any)
	// Event is options.event: called with each event before the handler (it returns the event to pass).
	Event func(e any) any
	// DebounceRendering is options.debounceRendering: schedules a flush of the render queue (default: a
	// microtask).
	DebounceRendering func(cb func())
	// RequestAnimationFrame is options.requestAnimationFrame: schedules preact/hooks' effects after a paint.
	RequestAnimationFrame func(cb func())
	// UseDebugValue is options.useDebugValue.
	UseDebugValue func(value any)
	// HydrationMismatch is options._hydrationMismatch (__m).
	HydrationMismatch func(vnode *VNode, excessDomChildren []Node)
	// SkipEffects is options._skipEffects (__s): preact/hooks registers no effects while it is set.
	SkipEffects bool
	// Attr is options.attr, read by preact/jsx-runtime's jsxAttr.
	Attr func(name string, value any) any
	// AddHookName is options._addHookName (__a), called by preact/devtools' addHookName.
	AddHookName func(name any)
	// TestPreviousDebounce and TestDrainQueue are options.__test__previousDebounce (t) and
	// options.__test__drainQueue (o), kept there by preact/test-utils.
	TestPreviousDebounce func(cb func())
	TestDrainQueue       func()
}

// Options is preact's options object.
var Options = &OptionsType{}

func init() { Options.CatchError = catchError }

// try runs f as a JavaScript try block: it returns the thrown value when f throws (panics).
func try(f func()) (thrown any, threw bool) {
	defer func() {
		if r := recover(); r != nil {
			thrown, threw = jspromise.Caught(r), true
		}
	}()
	f()
	return nil, false
}

// Throw throws v as a JavaScript exception (a panic; null is wrapped so that it survives panic, and Caught
// recovers it).
func Throw(v any) {
	if v == nil {
		jspromise.Throw(nil)
	}
	panic(v)
}

// Caught returns the JavaScript value a recovered panic stands for.
func Caught(recovered any) any { return jspromise.Caught(recovered) }
