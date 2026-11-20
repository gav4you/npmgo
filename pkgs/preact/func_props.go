// Copyright (c) 2015-present Jason Miller. MIT License; see LICENSE.
// Written for the Go port by the npmgo contributors: the properties preact keeps on functions.

package preact

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// FuncProps is a function value that can hold properties, as JavaScript functions are objects. preact keeps a
// function ref's cleanup on it (ref._unmount, __u) and an event handler's attach time (handler._attached, t).
// A plain Go func cannot: preact keeps those in side tables instead (see Listeners and refCleanups).
type FuncProps interface {
	FuncProp(name string) any
	SetFuncProp(name string, value any)
}

// GetFuncProp reads v[name] for a value that holds properties (a FuncProps function, a *Func or a plain
// object); ok is false for a value that cannot hold them (a Go func). A primitive's property reads as in
// JavaScript.
func GetFuncProp(v any, name string) (value any, ok bool) {
	switch x := v.(type) {
	case FuncProps:
		if !jsvalue.IsNull(v) {
			return x.FuncProp(name), true
		}
	case *jsvalue.Object:
		if x != nil {
			return js.Get(x, name), true
		}
	case *Func:
		if x != nil {
			if p, ok := x.Statics[name]; ok {
				return p, true
			}
			return jsvalue.Undefined{}, true
		}
	case string, bool, float64:
		return js.Get(v, name), true
	}
	return nil, false
}

// SetFuncProp is v[name] = value for a value that holds properties; it reports false for a value that cannot
// (a Go func). An assignment to a primitive does nothing (preact's builds are sloppy-mode scripts).
func SetFuncProp(v any, name string, value any) bool {
	switch x := v.(type) {
	case FuncProps:
		if !jsvalue.IsNull(v) {
			x.SetFuncProp(name, value)
			return true
		}
	case *jsvalue.Object:
		if x != nil {
			x.Put(name, value)
			return true
		}
	case *Func:
		if x != nil {
			if x.Statics == nil {
				x.Statics = map[string]any{}
			}
			x.Statics[name] = value
			return true
		}
	case string, bool, float64:
		return true
	}
	return false
}

// attachedOf is handler._attached (t): the event clock when the handler was attached. JavaScript keeps it on the
// handler function; for a Go func, which cannot hold it, the node's listener table keeps it by event key.
func attachedOf(handler any, l *Listeners, key string) any {
	if v, ok := GetFuncProp(handler, "t"); ok {
		return v
	}
	if l != nil {
		return l.attachedOf(key)
	}
	return jsvalue.Undefined{}
}

// setAttached is handler._attached = at.
func setAttached(handler any, l *Listeners, key string, at any) {
	if SetFuncProp(handler, "t", at) {
		return
	}
	if l != nil {
		l.setAttached(key, at)
	}
}

// CallMethod is the method call this.name(args...) for the function fn that the property holds: a function value
// that takes a receiver (a ThisCaller) gets this, a plain Go func has none. expr is the call's source text, for
// V8's TypeError when fn is not a function. preact calls these as methods: a function ref's cleanup
// (ref._unmount()), a Consumer's children (props.children(value)), a provider's sub, a thenable's then, and, in
// the other entry points, an effect, a reducer and useErrorBoundary's callback (of their hook slot), a store's
// getSnapshot (of the store instance) and a prop type checker (of the propTypes object).
func CallMethod(fn, this any, expr string, args ...any) any {
	if t, ok := fn.(ThisCaller); ok && !jsvalue.IsNull(fn) {
		return t.CallThis(this, args...)
	}
	return js.Call(fn, expr, args...)
}
