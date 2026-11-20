// Copyright (c) 2015-present Jason Miller. MIT License; see LICENSE.
// Translated to Go by the npmgo contributors from preact 10.28.4, compat/src/PureComponent.js,
// compat/src/memo.js, compat/src/forwardRef.js and compat/src/portals.js (the behaviour of compat/dist/compat.js).

package compat

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/pkgs/preact"
)

// PureComponent is a Component class with a predefined shouldComponentUpdate that compares props and state
// shallowly. Its prototype is a Component instance, so an instance made directly from it has Component as its
// constructor.
var PureComponent = &preact.Class{
	Name:            "a",
	BaseConstructor: true,
	Construct: func(this *preact.Component, props, context any) {
		// PureComponent.prototype.isPureReactComponent and shouldComponentUpdate
		this.Set("isPureReactComponent", true)
		this.ShouldComponentUpdate = func(nextProps, nextState, nextContext any) any {
			return shallowDiffers(this.Props, nextProps) || shallowDiffers(this.State, nextState)
		}
	},
}

// Memo is memo(c, comparer): a component that renders c and updates only when its props change (shallowly,
// or as comparer decides: comparer(prev, next) true means equal).
func Memo(c any, comparer ...any) *preact.Func {
	compare := arg(comparer, 0)
	shouldUpdate := func(this *preact.Component, nextProps any) any {
		ref := js.Get(this.Props, "ref")
		updateRef := js.Loose(ref, js.Get(nextProps, "ref"))
		if !updateRef && js.Truthy(ref) {
			if js.IsFunction(ref) || js.Truthy(js.Get(ref, "call")) {
				js.Call(ref, "t", nil)
			} else {
				js.Set(ref, "current", nil)
			}
		}

		if !js.Truthy(compare) {
			return shallowDiffers(this.Props, nextProps)
		}

		return !js.Truthy(js.Call(compare, "e", this.Props, nextProps)) || !updateRef
	}

	memoed := &preact.Func{
		Name: "o",
		Fn: func(this *preact.Component, props, context any) any {
			this.ShouldComponentUpdate = func(nextProps, nextState, nextContext any) any {
				return shouldUpdate(this, nextProps)
			}
			return preact.CreateElement(c, props)
		},
		IsReactComponent: true,
		Forwarded:        true,
		Type:             c,
	}
	memoed.DisplayName = "Memo(" + nameOf(c) + ")"
	return memoed
}

// ForwardRef is forwardRef(fn): a component that passes its ref to fn as a second argument (fn(props, ref)).
func ForwardRef(fn any) *preact.Func {
	forwarded := &preact.Func{
		Name: "t",
		Fn: func(props any) any {
			clone := assign(&jsvalue.Object{}, props)
			clone.Delete("ref")
			ref := js.Get(props, "ref")
			if !js.Truthy(ref) {
				ref = nil
			}
			return js.Call(fn, "n", clone, ref)
		},
		// mobx-react checks for this being present
		Typeof: REACT_FORWARD_SYMBOL,
		// mobx-react heavily relies on implementation details.
		// It expects an object here with a `render` property,
		// and prototype.render will fail. Without this
		// mobx-react throws.
		RenderFn:         fn,
		IsReactComponent: true,
		Forwarded:        true,
	}
	forwarded.DisplayName = "ForwardRef(" + nameOf(fn) + ")"
	return forwarded
}

// nameOf is fn.displayName || fn.name, as a string.
func nameOf(fn any) string {
	d := preact.PropOfType(fn, "displayName")
	if !js.Truthy(d) {
		d = preact.PropOfType(fn, "name")
	}
	return jsvalue.ToString(d)
}

// forwardRefDiff moves the ref of a vnode whose type forwards refs into its props.
func forwardRefDiff(vnode *preact.VNode) {
	if f, ok := vnode.Type.(*preact.Func); ok && f.Forwarded && js.Truthy(vnode.Ref) {
		js.Set(vnode.Props, "ref", vnode.Ref)
		vnode.Ref = nil
	}
	if oldDiffHook != nil {
		oldDiffHook(vnode)
	}
}

// --- portals.js

// contextProvider renders its children with props.context as the legacy child context.
var contextProvider = &preact.Func{
	Name: "O",
	Fn: func(this *preact.Component, props, context any) any {
		this.GetChildContext = func() any { return js.Get(props, "context") }
		return js.Get(props, "children")
	},
}

// portal renders props.__v (the portal's vnode) into props.p (its container), through a fake parent node.
var portal = &preact.Func{
	Name: "w",
	Fn: func(this *preact.Component, props, context any) any {
		container := js.Get(props, "p")

		this.ComponentWillUnmount = func() {
			preact.Render(nil, portalTemp(this))
			this.Set("h", nil)
			this.Set("p", nil)
		}

		// When we change container we should clear our old container and
		// indicate a new mount.
		if old := this.Get("p"); js.Truthy(old) && !js.Same(old, container) {
			this.ComponentWillUnmount()
		}

		if !js.Truthy(this.Get("h")) {
			// Ensure the element has a mask for useId invocations
			root := this.VNode
			for root != nil && root.Mask == nil && root.Parent != nil {
				root = root.Parent
			}
			if root == nil {
				panic(js.ReadError(nil, "__m"))
			}

			this.Set("p", container)

			// Create a fake DOM parent node that manages a subset of `container`'s children:
			this.Set("h", &tempNode{
				owner:        this,
				parentNode:   container,
				childNodes:   jsvalue.NewArray(),
				children:     preact.PlaceholderVNode(root.Mask),
				namespaceURI: js.Get(container, "namespaceURI"),
				expando:      map[string]any{},
			})
		}

		// Render our wrapping element into temp.
		preact.Render(
			preact.CreateElement(contextProvider, jsvalue.NewObject("context", this.Context), js.Get(props, "__v")),
			portalTemp(this),
		)
		return jsvalue.Undefined{}
	},
}

// portalTemp is the portal instance's fake parent (this._temp, h) as a node.
func portalTemp(this *preact.Component) preact.Node {
	n, _ := this.Get("h").(preact.Node)
	return n
}

// CreatePortal is createPortal(vnode, container): a vnode that continues rendering vnode at a different DOM node.
func CreatePortal(vnode any, container any) *preact.VNode {
	el := preact.CreateElement(portal, jsvalue.NewObject("__v", vnode, "p", container))
	el.ContainerInfo = container
	return el
}

// tempNode is a portal's fake DOM parent node: an object with nodeType 1, parentNode (the container), childNodes,
// _children (the useId mask at first), contains, namespaceURI, insertBefore and removeChild, which forward to
// the portal's container.
type tempNode struct {
	owner        *preact.Component
	parentNode   any
	childNodes   *jsvalue.Array
	children     any
	namespaceURI any
	expando      map[string]any
}

func (t *tempNode) container() any { return t.owner.Get("p") }

// Get reads a property.
func (t *tempNode) Get(name string) any {
	switch name {
	case "nodeType":
		return 1.0
	case "parentNode":
		return t.parentNode
	case "childNodes":
		return t.childNodes
	case "__k":
		return t.children
	case "namespaceURI":
		return t.namespaceURI
	case "contains":
		return func() any { return true }
	case "insertBefore":
		return func(child, before any) any { t.insertBefore(child, before); return jsvalue.Undefined{} }
	case "removeChild":
		return func(child any) any { t.removeChild(child); return jsvalue.Undefined{} }
	}
	if v, ok := t.expando[name]; ok {
		return v
	}
	return jsvalue.Undefined{}
}

// Set writes a property.
func (t *tempNode) Set(name string, value any) {
	switch name {
	case "__k":
		t.children = value
	case "nodeType", "parentNode", "childNodes", "namespaceURI", "contains", "insertBefore", "removeChild":
		// writable data properties of a plain object; preact never writes them
		t.expando[name] = value
	default:
		t.expando[name] = value
	}
}

// Has is `name in temp`.
func (t *tempNode) Has(name string) bool {
	switch name {
	case "nodeType", "parentNode", "childNodes", "__k", "contains", "namespaceURI", "insertBefore", "removeChild":
		return true
	}
	_, ok := t.expando[name]
	return ok || js.ObjectPrototypeNames[name]
}

func (t *tempNode) insertBefore(child, before any) {
	t.childNodes.Push(child)
	b, _ := before.(preact.Node)
	containerNode(t.container(), "insertBefore").InsertBefore(asNode(child), b)
}

func (t *tempNode) removeChild(child any) {
	// this.childNodes.splice(this.childNodes.indexOf(child) >>> 1, 1)
	items := t.childNodes.Items()
	idx := -1
	for i, c := range items {
		if js.Same(c, child) {
			idx = i
			break
		}
	}
	at := uint32(int32(idx)) >> 1
	if int64(at) < int64(len(items)) {
		rest := append([]any{}, items[:at]...)
		rest = append(rest, items[at+1:]...)
		t.childNodes = jsvalue.NewArray(rest...)
	}
	containerNode(t.container(), "removeChild").RemoveChild(asNode(child))
}

// The DOM methods preact calls on a parent node.

// InsertBefore is temp.insertBefore(child, before).
func (t *tempNode) InsertBefore(node, child preact.Node) {
	var before any
	if child != nil && !jsvalue.IsNull(child) {
		before = child
	}
	t.insertBefore(node, before)
}

// RemoveChild is temp.removeChild(child).
func (t *tempNode) RemoveChild(child preact.Node) { t.removeChild(child) }

// The fake parent has none of these methods: calling one throws as in JavaScript.
func (t *tempNode) AppendChild(child preact.Node) { panic(js.NotAFunction("t.appendChild")) }

// SetAttribute throws (the fake parent has no setAttribute).
func (t *tempNode) SetAttribute(name string, value any) { panic(js.NotAFunction("n.setAttribute")) }

// RemoveAttribute throws.
func (t *tempNode) RemoveAttribute(name string) { panic(js.NotAFunction("t.removeAttribute")) }

// AddEventListener throws.
func (t *tempNode) AddEventListener(typ string, l *preact.Listener, capture bool) {
	panic(js.NotAFunction("n.addEventListener"))
}

// RemoveEventListener throws.
func (t *tempNode) RemoveEventListener(typ string, l *preact.Listener, capture bool) {
	panic(js.NotAFunction("n.removeEventListener"))
}

// containerNode is the portal's container as a node whose method is called.
func containerNode(c any, method string) preact.Node {
	n, ok := c.(preact.Node)
	if !ok || n == nil || jsvalue.IsNull(n) {
		if jsvalue.IsNullish(c) {
			panic(js.ReadError(c, method))
		}
		panic(js.NotAFunction("e.p." + method))
	}
	return n
}

// asNode converts a value to a node argument (nil when it is not one).
func asNode(v any) preact.Node {
	n, _ := v.(preact.Node)
	return n
}
