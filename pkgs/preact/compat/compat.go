// Copyright (c) 2015-present Jason Miller. MIT License; see LICENSE.
// Translated to Go by the npmgo contributors from preact 10.28.4, compat/src/index.js, compat/src/render.js,
// compat/src/util.js, compat/src/Children.js, compat/src/hooks.js and compat/client.js (the behaviour of
// compat/dist/compat.js).
//
// UseSyncExternalStore is translated from compat/src/hooks.js, which the original describes as "taken from
// https://github.com/facebook/react/blob/main/packages/use-sync-external-store/src/useSyncExternalStoreShimClient.js#L84
// on a high level this cuts out the warnings, ... and attempts a smaller implementation". React's
// use-sync-external-store (1.6.0) carries this notice:
//
//	MIT License
//
//	Copyright (c) Meta Platforms, Inc. and affiliates.
//
//	Permission is hereby granted, free of charge, to any person obtaining a copy
//	of this software and associated documentation files (the "Software"), to deal
//	in the Software without restriction, including without limitation the rights
//	to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
//	copies of the Software, and to permit persons to whom the Software is
//	furnished to do so, subject to the following conditions:
//
//	The above copyright notice and this permission notice shall be included in all
//	copies or substantial portions of the Software.
//
//	THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
//	IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
//	FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
//	AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
//	LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
//	OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
//	SOFTWARE.

// Package compat is preact/compat: the React compatibility layer (React's names, prop normalisation, memo,
// forwardRef, Suspense and lazy, SuspenseList, portals, PureComponent, Children). Importing it installs its option
// hooks on preact.Options and its changes to Component.prototype, as loading the module does, in the order the
// dist build applies them. It imports preact/hooks, whose API it re-exports.
package compat

import (
	"regexp"
	"strings"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/modstate"
	"github.com/gav4you/npmgo/pkgs/preact"
	"github.com/gav4you/npmgo/pkgs/preact/hooks"
)

// Version is the React version compat reports (to trick libraries into thinking it is React).
const Version = "18.3.1"

var options = preact.Options

// REACT_ELEMENT_TYPE is Symbol.for('react.element'), the $$typeof of every vnode.
var REACT_ELEMENT_TYPE = jsvalue.SymbolFor("react.element")

// REACT_FORWARD_SYMBOL is Symbol.for('react.forward_ref'), the $$typeof of forwardRef's components.
var REACT_FORWARD_SYMBOL = jsvalue.SymbolFor("react.forward_ref")

var (
	oldDiffHook       func(*preact.VNode)
	oldCatchError     func(err any, vnode, oldVNode *preact.VNode, errorInfo any)
	oldUnmount        func(*preact.VNode)
	oldEventHook      func(e any) any
	oldVNodeHook      func(*preact.VNode)
	oldBeforeRender   func(*preact.VNode)
	oldDiffed         func(*preact.VNode)
	currentComponent  *preact.Component // only needed for react-relay
	currentUndefined  = true            // currentComponent is undefined until the first render, null after a diff
	componentPrototyp = &preact.ComponentPrototype
)

// The option hooks are installed in the order of the dist build's modules: forwardRef's _diff, Suspense's
// _catchError and unmount, then render.js's Component.prototype changes, event, vnode, _render and diffed.
func init() {
	oldDiffHook = options.Diff
	options.Diff = forwardRefDiff

	oldCatchError = options.CatchError
	options.CatchError = suspenseCatchError
	oldUnmount = options.Unmount
	options.Unmount = suspenseUnmount

	// Some libraries like `react-virtualized` explicitly check for this.
	componentPrototyp.IsReactComponent = &jsvalue.Object{}
	// `UNSAFE_*` lifecycle hooks: componentWillMount, componentWillReceiveProps and componentWillUpdate read
	// their UNSAFE_ aliases when an instance has no own method of that name.
	componentPrototyp.CompatAliases = true

	oldEventHook = options.Event
	options.Event = eventHook
	oldVNodeHook = options.Vnode
	options.Vnode = vnodeHook
	oldBeforeRender = options.Render
	options.Render = func(vnode *preact.VNode) {
		if oldBeforeRender != nil {
			oldBeforeRender(vnode)
		}
		currentComponent, currentUndefined = vnode.Component, false
	}
	oldDiffed = options.Diffed
	options.Diffed = diffedHook

	modstate.Register(func() { currentComponent, currentUndefined = nil, true })
}

// --- util.js

// assign copies the enumerable properties of props onto obj.
func assign(obj *jsvalue.Object, props any) *jsvalue.Object { return js.Assign(obj, props) }

// shallowDiffers reports whether two objects have a different shape or values.
func shallowDiffers(a, b any) bool {
	for _, i := range js.ForIn(a) {
		if i != "__source" && !js.Has(b, i) {
			return true
		}
	}
	for _, i := range js.ForIn(b) {
		if i != "__source" && !js.Same(js.Get(a, i), js.Get(b, i)) {
			return true
		}
	}
	return false
}

// is is Object.is (x and y are the same value); a function is the same as itself only (js.Same).
func is(x, y any) bool { return js.Is(x, y) }

// --- index.js

// CreateFactory is createFactory(type): createElement bound to type.
func CreateFactory(typ any) func(args ...any) any {
	return func(args ...any) any {
		switch len(args) {
		case 0:
			return preact.CreateElement(typ, jsvalue.Undefined{})
		}
		return preact.CreateElement(typ, args[0], args[1:]...)
	}
}

// IsValidElement is isValidElement(element): whether element is a vnode made while compat was loaded (its
// $$typeof is REACT_ELEMENT_TYPE).
func IsValidElement(element any) bool {
	return js.Truthy(element) && js.Same(propOf(element, "$$typeof"), REACT_ELEMENT_TYPE)
}

// IsElement is isElement (react-is), the same as IsValidElement.
func IsElement(element any) bool { return IsValidElement(element) }

// IsFragment is isFragment(element).
func IsFragment(element any) bool {
	return IsValidElement(element) && js.Same(propOf(element, "type"), preact.Fragment)
}

// IsMemo is isMemo(element): whether element's displayName starts with "Memo(".
func IsMemo(element any) bool {
	if !js.Truthy(element) {
		return false
	}
	d, ok := propOf(element, "displayName").(string)
	return ok && strings.HasPrefix(d, "Memo(")
}

// CloneElement is compat's cloneElement: element itself when it is not a valid element, otherwise
// preact.CloneElement.
func CloneElement(element any, args ...any) any {
	if !IsValidElement(element) {
		return element
	}
	if len(args) == 0 {
		return preact.CloneElement(element, jsvalue.Undefined{})
	}
	return preact.CloneElement(element, args[0], args[1:]...)
}

// UnmountComponentAtNode removes the component tree rendered into container; it reports whether there was one.
func UnmountComponentAtNode(container preact.Node) bool {
	if js.Truthy(js.Get(container, "__k")) {
		preact.Render(nil, container)
		return true
	}
	return false
}

// FindDOMNode is findDOMNode(component): the component's first DOM node (component.base), the value itself when
// it is an element, or null.
func FindDOMNode(component any) any {
	if js.Truthy(component) {
		if base := propOf(component, "base"); js.Truthy(base) {
			return base
		}
		if js.Same(propOf(component, "nodeType"), 1) {
			return component
		}
	}
	return nil
}

// UnstableBatchedUpdates is unstable_batchedUpdates(callback, arg): callback(arg).
func UnstableBatchedUpdates(callback, arg any) any { return js.Call(callback, "n", arg) }

// FlushSync is flushSync(callback, arg): callback(arg) (React's flush is a no-op in Preact).
func FlushSync(callback, arg any) any { return js.Call(callback, "n", arg) }

// StrictMode is Fragment (Strict Mode is not implemented in Preact).
var StrictMode = preact.Fragment

// --- Children.js

// childrenMap is Children.map and Children.forEach: null for null or undefined children, otherwise the
// children flattened, mapped (fn receives each child, its index and the array) and flattened again.
func childrenMap(children, fn any) any {
	if jsvalue.IsNullish(children) {
		return nil
	}
	list := preact.ToChildArray(children)
	if !js.IsFunction(fn) {
		// Array.prototype.map checks its callback before it visits anything
		panic(js.NotCallable(fn))
	}
	mapped := make([]any, len(list))
	arr := jsvalue.NewArray(list...)
	for i, c := range list {
		mapped[i] = js.Call(fn, "e", c, float64(i), arr)
	}
	return preact.ToChildArray(mapped)
}

// Children is React's Children API, which is basically a passthrough in Preact.
var Children = struct {
	Map     func(children, fn any) any
	ForEach func(children, fn any) any
	Count   func(children any) int
	Only    func(children any) any
	ToArray func(children any) []any
}{
	Map:     childrenMap,
	ForEach: childrenMap,
	Count: func(children any) int {
		if !js.Truthy(children) {
			return 0
		}
		return len(preact.ToChildArray(children))
	},
	Only: func(children any) any {
		normalized := preact.ToChildArray(children)
		if len(normalized) != 1 {
			preact.Throw("Children.only")
		}
		return normalized[0]
	},
	ToArray: preact.ToChildArray,
}

// --- hooks.js

// UseSyncExternalStore is useSyncExternalStore(subscribe, getSnapshot), from React's use-sync-external-store
// shim (see the notice at the top of this file): on a high level it cuts out the warnings and attempts a smaller
// implementation.
func UseSyncExternalStore(subscribe, getSnapshot any) any {
	value := js.Call(getSnapshot, "e")

	initial := &jsvalue.Object{}
	initial.Put("t", jsvalue.NewObject("__", value, "u", getSnapshot))
	state := hooks.UseState(initial)
	instance := js.Get(state[0], "t")
	forceUpdate := state[1]

	hooks.UseLayoutEffect(func() any {
		js.Set(instance, "__", value)
		js.Set(instance, "u", getSnapshot)

		if didSnapshotChange(instance) {
			js.Call(forceUpdate, "l", jsvalue.NewObject("t", instance))
		}
		return jsvalue.Undefined{}
	}, []any{subscribe, value, getSnapshot})

	hooks.UseEffect(func() any {
		if didSnapshotChange(instance) {
			js.Call(forceUpdate, "l", jsvalue.NewObject("t", instance))
		}

		return js.Call(subscribe, "n", func() any {
			if didSnapshotChange(instance) {
				js.Call(forceUpdate, "l", jsvalue.NewObject("t", instance))
			}
			return jsvalue.Undefined{}
		})
	}, []any{subscribe})

	return value
}

// didSnapshotChange reports whether the store's snapshot changed (true when getSnapshot throws).
func didSnapshotChange(inst any) (changed bool) {
	defer func() {
		if r := recover(); r != nil {
			changed = true
		}
	}()
	return !is(js.Get(inst, "__"), preact.CallMethod(js.Get(inst, "u"), inst, "n.u"))
}

// StartTransition is startTransition(cb): it calls cb.
func StartTransition(cb any) { js.Call(cb, "n") }

// UseDeferredValue is useDeferredValue(val): val.
func UseDeferredValue(val any) any { return val }

// UseTransition is useTransition(): [false, startTransition].
func UseTransition() []any { return []any{false, startTransitionFunc} }

var startTransitionFunc = &method{name: "i", call: func(this any, args []any) any {
	StartTransition(arg(args, 0))
	return jsvalue.Undefined{}
}}

// UseInsertionEffect is useLayoutEffect.
func UseInsertionEffect(callback any, args ...any) { hooks.UseLayoutEffect(callback, args...) }

// --- render.js

var (
	camelProps = regexp.MustCompile(`^(?:accent|alignment|arabic|baseline|cap|clip|color|dominant|fill|flood|font|glyph|horiz|image!S|letter|lighting|marker|overline|paint|pointer|shape|stop|strikethrough|stroke|text|transform|underline|unicode|units|v|vector|vert|word|writing|x)[A-Z]`)
	onAni      = regexp.MustCompile(`^on(Ani|Tra|Tou|BeforeInp|Compo)`)
	camelRepl  = regexp.MustCompile(`[A-Z0-9]`)
	onChangeRe = regexp.MustCompile(`fil|che|rad`)
)

// isCamelProp is CAMEL_PROPS.test(name), with the regular expression's lookaheads (which Go's RE2 lacks):
// clip(?!PathU), glyph(?!R), marker(?!H|W|U), text(?!L), x(?!C). Its image(!S) is not a lookahead but a
// literal "!S", as written: it matches "image!SRendering" and not "imageRendering".
func isCamelProp(name string) bool {
	loc := camelProps.FindStringIndex(name)
	if loc == nil {
		return false
	}
	// The match is the prefix and one capital letter; check the prefix that matched against its exclusion.
	prefix := name[:loc[1]-1]
	rest := name[len(prefix):]
	switch prefix {
	case "clip":
		return !strings.HasPrefix(rest, "PathU")
	case "glyph":
		return !strings.HasPrefix(rest, "R")
	case "marker":
		return !strings.HasPrefix(rest, "H") && !strings.HasPrefix(rest, "W") && !strings.HasPrefix(rest, "U")
	case "text":
		return !strings.HasPrefix(rest, "L")
	case "x":
		return !strings.HasPrefix(rest, "C")
	}
	return true
}

// onChangeInputType reports whether a type="..." is one for which onchange is not converted to oninput (file,
// checkbox, radio).
func onChangeInputType(t any) bool { return onChangeRe.MatchString(jsvalue.String(t)) }

// Render is compat's render(vnode, parent, callback): it clears parent's contents on the first render (as React
// does), renders, calls callback, and returns vnode's component (null for none).
func Render(vnode any, parent preact.Node, callback ...any) any {
	// React destroys any existing DOM nodes, see #1727
	// ...but only on the first render, see #1828
	if jsvalue.IsNullish(js.Get(parent, "__k")) {
		js.Set(parent, "textContent", "")
	}

	preact.Render(vnode, parent)
	if cb := arg(callback, 0); js.IsFunction(cb) {
		js.Call(cb, "r")
	}

	return componentOf(vnode)
}

// Hydrate is compat's hydrate(vnode, parent, callback).
func Hydrate(vnode any, parent preact.Node, callback ...any) any {
	preact.Hydrate(vnode, parent)
	if cb := arg(callback, 0); js.IsFunction(cb) {
		js.Call(cb, "r")
	}

	return componentOf(vnode)
}

// componentOf is `vnode ? vnode._component : null`.
func componentOf(vnode any) any {
	if !js.Truthy(vnode) {
		return nil
	}
	return propOf(vnode, "__c")
}

// The methods compat adds to events (named as in the dist build).
var (
	persist              = &method{name: "F", call: func(this any, args []any) any { return jsvalue.Undefined{} }}
	isPropagationStopped = &method{name: "V", call: func(this any, args []any) any { return js.Get(this, "cancelBubble") }}
	isDefaultPrevented   = &method{name: "W", call: func(this any, args []any) any { return js.Get(this, "defaultPrevented") }}
)

func eventHook(e any) any {
	if oldEventHook != nil {
		e = oldEventHook(e)
	}

	js.Set(e, "persist", persist)
	js.Set(e, "isPropagationStopped", isPropagationStopped)
	js.Set(e, "isDefaultPrevented", isDefaultPrevented)
	js.Set(e, "nativeEvent", e)
	return e
}

// classNameProps are props whose className is a non-enumerable getter for their class (handleDomVNode defines it
// when a vnode has class but no className).
type classNameProps struct{ *jsvalue.Object }

func (p *classNameProps) Get(name string) any {
	if name == "className" && !p.Object.Has("className") {
		return js.Get(p.Object, "class")
	}
	return js.Get(p.Object, name)
}

func (p *classNameProps) Has(name string) bool {
	return name == "className" || js.Has(p.Object, name)
}

// Set is props[name] = value; assigning to the getter-only className does nothing (preact's builds are
// sloppy-mode scripts).
func (p *classNameProps) Set(name string, value any) {
	if name == "className" {
		return
	}
	p.Object.Put(name, value)
}

func (p *classNameProps) Keys() []string { return p.Object.Keys() }

// handleDomVNode normalises the props of an element vnode as React does.
func handleDomVNode(vnode *preact.VNode) {
	props := vnode.Props
	typ := jsvalue.ToString(vnode.Type)
	normalizedProps := &jsvalue.Object{}

	isNonDashedType := !strings.Contains(typ, "-")
	for _, i := range js.ForIn(props) {
		value := js.Get(props, i)

		if (i == "value" && js.Has(props, "defaultValue") && jsvalue.IsNullish(value)) ||
			// Emulate React's behavior of not rendering the contents of noscript tags on the client.
			(isDOM() && i == "children" && typ == "noscript") ||
			i == "class" ||
			i == "className" {
			// Skip applying value if it is null/undefined and we already set
			// a default value
			continue
		}

		lowerCased := jsvalue.ToLowerCase(i)
		switch {
		case i == "defaultValue" && js.Has(props, "value") && jsvalue.IsNullish(js.Get(props, "value")):
			// `defaultValue` is treated as a fallback `value` when a value prop is present but null/undefined.
			// `defaultValue` for Elements with no value prop is the same as the DOM defaultValue property.
			i = "value"
		case i == "download" && js.Same(value, true):
			// Calling `setAttribute` with a truthy value will lead to it being
			// passed as a stringified value, e.g. `download="true"`. React
			// converts it to an empty string instead, otherwise the attribute
			// value will be used as the file name and the file will be called
			// "true" upon downloading it.
			value = ""
		case lowerCased == "translate" && js.Same(value, "no"):
			value = false
		case strings.HasPrefix(lowerCased, "on"):
			switch {
			case lowerCased == "ondoubleclick":
				i = "ondblclick"
			case lowerCased == "onchange" && (typ == "input" || typ == "textarea") && !onChangeInputType(js.Get(props, "type")):
				lowerCased = "oninput"
				i = "oninput"
			case lowerCased == "onfocus":
				i = "onfocusin"
			case lowerCased == "onblur":
				i = "onfocusout"
			case onAni.MatchString(i):
				i = lowerCased
			}
		case isNonDashedType && isCamelProp(i):
			i = jsvalue.ToLowerCase(camelRepl.ReplaceAllString(i, "-$0"))
		case jsvalue.IsNull(value):
			value = jsvalue.Undefined{}
		}

		// Add support for onInput and onChange, see #3561
		// if we have an oninput prop already change it to oninputCapture
		if lowerCased == "oninput" {
			i = lowerCased
			if js.Truthy(normalizedProps.Get(i)) {
				i = "oninputCapture"
			}
		}

		normalizedProps.Put(i, value)
	}

	// Add support for array select values: <select multiple value={[]} />
	if typ == "select" && js.Truthy(normalizedProps.Get("multiple")) && jsvalue.IsArray(normalizedProps.Get("value")) {
		// forEach() always returns undefined, which we abuse here to unset the value prop.
		selected := normalizedProps.Get("value")
		for _, child := range preact.ToChildArray(js.Get(props, "children")) {
			js.Set(propOf(child, "props"), "selected", indexOf(selected, propOf(propOf(child, "props"), "value"), "u.value.indexOf") != -1)
		}
		normalizedProps.Put("value", jsvalue.Undefined{})
	}

	// Adding support for defaultValue in select tag
	if typ == "select" && !jsvalue.IsNullish(normalizedProps.Get("defaultValue")) {
		dv := normalizedProps.Get("defaultValue")
		for _, child := range preact.ToChildArray(js.Get(props, "children")) {
			childProps := propOf(child, "props")
			if js.Truthy(normalizedProps.Get("multiple")) {
				js.Set(childProps, "selected", indexOf(dv, propOf(childProps, "value"), "u.defaultValue.indexOf") != -1)
			} else {
				js.Set(childProps, "selected", js.Loose(dv, propOf(childProps, "value")))
			}
		}
		normalizedProps.Put("value", jsvalue.Undefined{})
	}

	var result any = normalizedProps
	if js.Truthy(js.Get(props, "class")) && !js.Truthy(js.Get(props, "className")) {
		normalizedProps.Put("class", js.Get(props, "class"))
		result = &classNameProps{normalizedProps}
	} else if cn := js.Get(props, "className"); js.Truthy(cn) {
		// u.class = u.className = props.className: className is created first
		normalizedProps.Put("className", cn)
		normalizedProps.Put("class", cn)
	}

	vnode.Props = result
}

// indexOf is list.indexOf(x) for an array (with ===) or a string (the UTF-16 index of String(x) in it); expr
// names the callee in V8's TypeError for a value that has no indexOf.
func indexOf(list, x any, expr string) int {
	if s, ok := list.(string); ok {
		i := strings.Index(s, jsvalue.ToString(x))
		if i < 0 {
			return -1
		}
		return jsvalue.Len16(s[:i])
	}
	if !jsvalue.IsArray(list) {
		panic(js.NotAFunction(expr))
	}
	for i, it := range jsvalue.Items(list) {
		if js.Same(it, x) {
			return i
		}
	}
	return -1
}

// isDOM is IS_DOM (typeof document !== 'undefined'). JavaScript evaluates it when the module loads; Go's init
// runs before any document is set, so it is evaluated when a vnode is normalised.
func isDOM() bool { return preact.CurrentDocument != nil }

func vnodeHook(vnode *preact.VNode) {
	// only normalize props on Element nodes
	if js.TypeOf(vnode.Type) == "string" {
		handleDomVNode(vnode)
	}

	vnode.Typeof = REACT_ELEMENT_TYPE

	if oldVNodeHook != nil {
		oldVNodeHook(vnode)
	}
}

func diffedHook(vnode *preact.VNode) {
	if oldDiffed != nil {
		oldDiffed(vnode)
	}

	props := vnode.Props
	dom := vnode.Dom

	if dom != nil && js.Same(vnode.Type, "textarea") && js.Has(props, "value") &&
		!js.Same(js.Get(props, "value"), js.Get(dom, "value")) {
		v := js.Get(props, "value")
		if jsvalue.IsNullish(v) {
			v = ""
		}
		js.Set(dom, "value", v)
	}

	currentComponent, currentUndefined = nil, false
}

// ReadContext is __SECRET_INTERNALS_DO_NOT_USE_OR_YOU_WILL_BE_FIRED.ReactCurrentDispatcher.current.readContext:
// the value of context's provider for the component being rendered.
func ReadContext(context *preact.Context) any {
	if currentComponent == nil {
		if currentUndefined {
			panic(js.ReadError(jsvalue.Undefined{}, "__n"))
		}
		panic(js.ReadError(nil, "__n"))
	}
	provider := js.Get(currentComponent.GlobalContext, context.ID)
	return preact.ProviderValue(provider, "P.__n[n.__c]")
}

// --- client.js

// Root is what CreateRoot returns.
type Root struct{ container preact.Node }

// CreateRoot is createRoot(container) (preact/compat/client).
func CreateRoot(container preact.Node) *Root { return &Root{container} }

// Render is root.render(children): compat's render into the root's container.
func (r *Root) Render(children any) { Render(children, r.container) }

// Unmount is root.unmount().
func (r *Root) Unmount() { UnmountComponentAtNode(r.container) }

// HydrateRoot is hydrateRoot(container, children): it hydrates and returns a root.
func HydrateRoot(container preact.Node, children any) *Root {
	Hydrate(children, container)
	return CreateRoot(container)
}

// --- helpers

// method is a function compat defines that is called with this (a method of an event or a component), named as
// in the dist build.
type method struct {
	name string
	call func(this any, args []any) any
}

func (*method) JSTypeOf() string { return "function" }

// JSName is the function's name.
func (m *method) JSName() string { return m.name }

func (m *method) CallJS(args ...any) any { return m.call(jsvalue.Undefined{}, args) }

func (m *method) CallThis(this any, args ...any) any { return m.call(this, args) }

// propOf reads a property of a value (preact's vnodes and components by their dist names).
func propOf(v any, name string) any { return preact.GetProp(v, name) }

func arg(args []any, i int) any {
	if i < len(args) {
		return args[i]
	}
	return jsvalue.Undefined{}
}
