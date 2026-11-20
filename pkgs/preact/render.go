// Copyright (c) 2015-present Jason Miller. MIT License; see LICENSE.
// Translated to Go by the npmgo contributors from preact 10.28.4, src/render.js (the behaviour of
// dist/preact.js).

package preact

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// Render is render(vnode, parentDom, replaceNode): it renders a virtual node into a DOM element (and on later
// calls updates what it rendered there). replaceNode, when given and not a function, is an existing DOM node
// the render attempts to reuse.
func Render(vnode any, parentDom Node, replaceNode ...any) {
	var r any = jsvalue.Undefined{}
	if len(replaceNode) > 0 {
		r = replaceNode[0]
	}
	render(vnode, parentDom, r)
}

// Hydrate is hydrate(vnode, parentDom): it attaches to the DOM tree a server render produced, without diffing
// props.
func Hydrate(vnode any, parentDom Node) {
	render(vnode, parentDom, hydrateMarker)
}

// hydrateMarker is the hydrate function render receives as replaceNode to signal hydration.
var hydrateMarker any

func init() { hydrateMarker = func(vnode any, parentDom Node) { Hydrate(vnode, parentDom) } }

func render(vnode any, parentDom Node, replaceNode any) {
	// https://github.com/preactjs/preact/issues/3794
	doc := document()
	if parentDom != nil && !jsvalue.IsNull(parentDom) && js.Same(parentDom, doc) {
		parentDom = nodeOf(js.Get(doc, "documentElement"))
	}

	if Options.Root != nil {
		Options.Root(vnode, parentDom)
	}

	// We abuse the `replaceNode` parameter in `hydrate()` to signal if we are in
	// hydration mode or not by passing the `hydrate` function instead of a DOM
	// element..
	isHydrating := js.IsFunction(replaceNode)

	// To be able to support calling `render()` multiple times on the same
	// DOM node, we need to obtain a reference to the previous tree. We do
	// this by assigning a new `_children` property to DOM nodes which points
	// to the last rendered tree. By default this property is not present, which
	// means that we are mounting a new tree for the first time.
	var oldVNode *VNode
	if !isHydrating {
		var old any
		if js.Truthy(replaceNode) {
			old = js.Get(replaceNode, "__k")
		}
		if !js.Truthy(old) {
			old = js.Get(parentDom, "__k")
		}
		oldVNode = asOldVNode(old)
	}

	var target any = parentDom
	if !isHydrating && js.Truthy(replaceNode) {
		target = replaceNode
	}
	root := CreateElement(Fragment, nil, []any{vnode})
	js.Set(target, "__k", root)

	// List of effects that need to be called after diffing.
	var commitQueue []*Component
	var refQueue []any

	namespace := js.Get(parentDom, "namespaceURI")
	var excess []Node
	switch {
	case !isHydrating && js.Truthy(replaceNode):
		excess = []Node{nodeOf(replaceNode)}
	case oldVNode != nil:
		excess = nil
	case js.Truthy(js.Get(parentDom, "firstChild")):
		excess = childNodesOf(parentDom)
	}
	var oldDom domValue
	switch {
	case !isHydrating && js.Truthy(replaceNode):
		oldDom = domValue{n: nodeOf(replaceNode)}
	case oldVNode != nil:
		oldDom = oldVNode.domValueOf()
	default:
		oldDom = domValue{n: getNode(parentDom, "firstChild")}
	}
	old := oldVNode
	if old == nil {
		old = emptyVNode
	}
	diff(
		parentDom,
		// Determine the new vnode tree and store it on the DOM element on
		// our custom `_children` property.
		root,
		old,
		EMPTY_OBJ,
		namespace,
		excess,
		&commitQueue,
		oldDom,
		isHydrating,
		&refQueue,
	)

	// Flush all queued effects
	commitRoot(commitQueue, root, refQueue)
}

// asOldVNode converts the _children property of a container to the old root vnode (nil when there is none).
func asOldVNode(v any) *VNode {
	if !js.Truthy(v) {
		return nil
	}
	if vn, ok := v.(*VNode); ok {
		return vn
	}
	return foreignVNode(v)
}

// PlaceholderVNode is a container's _children before its first render when a stand-in object holds only a
// useId mask there (preact/compat's portal containers: {_mask: root._mask}): it reads as an absent vnode.
func PlaceholderVNode(mask *[2]float64) *VNode {
	return &VNode{Original: jsvalue.Undefined{}, Props: jsvalue.Undefined{}, Key: jsvalue.Undefined{},
		Ref: jsvalue.Undefined{}, Type: jsvalue.Undefined{}, Children: UndefinedChildren, Mask: mask,
		DomUndefined: true, ParentUndefined: true, ComponentUndefined: true, empty: true}
}
