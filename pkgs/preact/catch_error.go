// Copyright (c) 2015-present Jason Miller. MIT License; see LICENSE.
// Translated to Go by the npmgo contributors from preact 10.28.4, src/diff/catch-error.js (the behaviour of
// dist/preact.js).

package preact

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// catchError finds the closest error boundary to a thrown error and calls it; it rethrows the error when no
// boundary handles it.
func catchError(err any, vnode *VNode, oldVNode *VNode, errorInfo any) {
	// handled is declared once, as in JavaScript: a component that has neither getDerivedStateFromError nor
	// componentDidCatch sees the value the component below it left.
	handled := false
	for {
		if vnode == nil {
			panic(js.ReadError(nil, "__"))
		}
		if vnode = vnode.Parent; vnode == nil {
			break
		}
		component := vnode.Component
		if component == nil || component.ProcessingException != nil {
			continue
		}
		thrown, threw := try(func() {
			if gdsfe := getDerivedStateFromError(component.Constructor); gdsfe != nil {
				component.SetState(gdsfe(err))
				handled = component.Dirty
			}

			if component.ComponentDidCatch != nil {
				info := errorInfo
				if !js.Truthy(info) {
					info = &jsvalue.Object{}
				}
				component.ComponentDidCatch(err, info)
				handled = component.Dirty
			}
		})
		if threw {
			err = thrown
			continue
		}
		// This is an error boundary. Mark it as having bailed out, and whether it was mid-hydration.
		if handled {
			component.PendingError = component
			return
		}
	}
	Throw(err)
}

// getDerivedStateFromError is ctor.getDerivedStateFromError for a component's constructor (nil when absent).
func getDerivedStateFromError(ctor any) func(err any) any {
	switch c := ctor.(type) {
	case *Class:
		return c.GetDerivedStateFromErrorOf()
	case *Func:
		if f, ok := c.Statics["getDerivedStateFromError"]; ok && !jsvalue.IsNullish(f) {
			return func(err any) any { return js.Call(f, "i.getDerivedStateFromError", err) }
		}
	}
	return nil
}
