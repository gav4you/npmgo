// Copyright (c) 2015-present Jason Miller. MIT License; see LICENSE.
// Translated to Go by the npmgo contributors from preact 10.28.4, src/component.js (the behaviour of
// dist/preact.js).

package preact

import (
	"sort"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// setState is BaseComponent.prototype.setState: it merges update into the next state and schedules a
// re-render (when the component is mounted).
func setState(c *Component, update, callback any) {
	// only clone state when copying to nextState the first time.
	var s any
	if !jsvalue.IsNullish(c.NextState) && !js.Loose(c.NextState, c.State) {
		s = c.NextState
	} else {
		s = js.Assign(&jsvalue.Object{}, c.State)
		c.NextState = s
	}

	if js.IsFunction(update) {
		// Some libraries like `immer` mark the current state as readonly,
		// preventing us from mutating it, so we need to clone it. See #2716
		update = js.Call(update, "n", js.Assign(&jsvalue.Object{}, s), c.Props)
	}

	if js.Truthy(update) {
		assignInto(s, update)
	}

	// Skip update if updater function returned null
	if jsvalue.IsNullish(update) {
		return
	}

	if c.VNode != nil {
		if js.Truthy(callback) {
			c.StateCallbacks = append(c.StateCallbacks, callback)
		}
		enqueueRender(c)
	}
}

// assignInto is assign(obj, props) for a target that is any object.
func assignInto(obj, props any) {
	if o, ok := obj.(*jsvalue.Object); ok {
		js.Assign(o, props)
		return
	}
	for _, k := range js.ForIn(props) {
		js.Set(obj, k, js.Get(props, k))
	}
}

// forceUpdate is BaseComponent.prototype.forceUpdate.
func forceUpdate(c *Component, callback any) {
	if c.VNode != nil {
		// Set render mode so that we can differentiate where the render request
		// is coming from. We need this because forceUpdate should never call
		// shouldComponentUpdate
		c.Force = true
		if js.Truthy(callback) {
			c.RenderCallbacks = append(c.RenderCallbacks, callback)
		}
		enqueueRender(c)
	}
}

// getDomSibling is getDomSibling(vnode) (childIndex == null): resume the search from the vnode's sibling.
func getDomSibling(vnode *VNode) Node {
	if p := vnode.parent(); p != nil {
		idx := vnode.index()
		if idx == -2 {
			// _index is undefined (a value that is not a vnode): undefined + 1 is NaN, which no index is below.
			return getDomSiblingFrom(p, -1, true)
		}
		return getDomSiblingFrom(p, idx+1, false)
	}
	return nil
}

// getDomSiblingFrom is getDomSibling(vnode, childIndex); nan marks a childIndex of NaN.
func getDomSiblingFrom(vnode *VNode, childIndex int, nan bool) Node {
	if !HasChildren(vnode) {
		panic(childrenReadError(vnode, "length"))
	}
	children := *vnode.Children
	for ; !nan && childIndex < len(children); childIndex++ {
		if childIndex < 0 {
			continue // vnode._children[-1] is undefined
		}
		sibling := children[childIndex]
		if sibling != nil && sibling.Dom != nil {
			// Since updateParentDomPointers keeps _dom pointer correct,
			// we can rely on _dom to tell us if this subtree contains a
			// rendered DOM node, and what the first rendered DOM node is
			return sibling.Dom
		}
	}

	// If we get here, we have not found a DOM node in this vnode's children.
	// We must resume from this vnode's sibling (in it's parent _children array)
	// Only climb up and search the parent if we aren't searching through a DOM
	// VNode (meaning we reached the DOM parent of the original vnode that began
	// the search)
	if js.IsFunction(vnode.typeOf()) {
		return getDomSibling(vnode)
	}
	return nil
}

// renderComponent triggers in-place re-rendering of a component.
func renderComponent(component *Component) {
	if component.ParentDom != nil && component.Dirty {
		oldVNode := component.VNode
		oldDom := oldVNode.Dom
		var commitQueue []*Component
		var refQueue []any
		newVNode := new(VNode)
		*newVNode = *oldVNode
		newVNode.Original = jsvalue.ToNumber(oldVNode.Original) + 1
		if Options.Vnode != nil {
			Options.Vnode(newVNode)
		}

		var excess []Node
		if oldVNode.Flags&MODE_HYDRATE != 0 {
			excess = []Node{oldDom}
		}
		// oldDom == null ? getDomSibling(oldVNode) : oldDom
		sibling := domValue{n: oldDom}
		if oldDom == nil {
			sibling = domValue{n: getDomSibling(oldVNode)}
		}
		diff(
			component.ParentDom,
			newVNode,
			oldVNode,
			component.GlobalContext,
			js.Get(component.ParentDom, "namespaceURI"),
			excess,
			&commitQueue,
			sibling,
			oldVNode.Flags&MODE_HYDRATE != 0,
			&refQueue,
		)

		newVNode.Original = oldVNode.Original
		if newVNode.Parent == nil {
			panic(js.ReadError(newVNode.Get("__"), "__k"))
		}
		if newVNode.Parent.Children == nil {
			panic(js.SetError(nil, js.Number(float64(newVNode.Index))))
		}
		setChild(newVNode.Parent, newVNode.Index, newVNode)
		commitRoot(commitQueue, newVNode, refQueue)
		oldVNode.Dom, oldVNode.DomUndefined = nil, false
		oldVNode.Parent, oldVNode.ParentUndefined = nil, false

		if !sameNode(newVNode.Dom, oldDom) {
			updateParentDomPointers(newVNode)
		}
	}
}

// setChild is parent._children[i] = child (an index past the end extends the array, as in JavaScript).
func setChild(parent *VNode, i int, child *VNode) {
	list := *parent.Children
	if i < 0 {
		return // a non-index property of the array
	}
	for len(list) <= i {
		list = append(list, nil)
	}
	list[i] = child
	*parent.Children = list
}

// nodeOrNull is a DOM node as a value of an excessDomChildren array (null for a nil node).
func nodeOrNull(n Node) any {
	if n == nil {
		return nil
	}
	return n
}

func updateParentDomPointers(vnode *VNode) {
	if vnode = vnode.Parent; vnode != nil && vnode.Component != nil {
		vnode.Dom, vnode.DomUndefined = nil, false
		vnode.Component.Base, vnode.Component.BaseUndefined = nil, false
		for _, child := range vnode.children() {
			if child != nil && child.Dom != nil {
				vnode.Dom = child.Dom
				vnode.Component.Base = child.Dom
				break
			}
		}

		updateParentDomPointers(vnode)
	}
}

// The render queue.
var rerenderQueue []*Component

// rerenderCount is process._rerenderCount (__r).
var rerenderCount int

// prevDebounce is the debounceRendering in effect when the last process was scheduled.
var prevDebounce func(cb func())

// EnqueueRender enqueues a rerender of a component (preact's enqueueRender, which preact/compat's Suspense and
// the context machinery call).
func EnqueueRender(c *Component) { enqueueRender(c) }

func enqueueRender(c *Component) {
	scheduled := false
	if !c.Dirty {
		c.Dirty = true
		rerenderQueue = append(rerenderQueue, c)
		scheduled = rerenderCount == 0
		rerenderCount++
	}
	if scheduled || !sameDebounce(prevDebounce, Options.DebounceRendering) {
		prevDebounce = Options.DebounceRendering
		if prevDebounce != nil {
			prevDebounce(process)
		} else {
			deferRender(process)
		}
	}
}

// sameDebounce compares two debounceRendering functions by identity (nil is undefined).
func sameDebounce(a, b func(cb func())) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return js.Same(a, b)
}

// process flushes the render queue by rerendering all queued components.
func process() {
	l := 1

	// Don't update `renderCount` yet. Keep its value non-zero to prevent unnecessary
	// process() calls from getting scheduled while `queue` is still being consumed.
	for len(rerenderQueue) > 0 {
		// Keep the rerender queue sorted by (depth, insertion order). The queue
		// will initially be sorted on the first iteration only if it has more than 1 item.
		//
		// New items can be added to the queue e.g. when rerendering a provider, so we want to
		// keep the order from top to bottom with those new items so we can handle them in a
		// single pass
		if len(rerenderQueue) > l {
			sort.SliceStable(rerenderQueue, func(i, j int) bool {
				return depthOf(rerenderQueue[i]) < depthOf(rerenderQueue[j])
			})
		}

		c := rerenderQueue[0]
		rerenderQueue = rerenderQueue[1:]
		l = len(rerenderQueue)

		renderComponent(c)
	}
	rerenderCount = 0
}

// depthOf is c._vnode._depth, read by the queue's sort.
func depthOf(c *Component) int {
	if c.VNode == nil {
		panic(js.ReadError(nil, "__b"))
	}
	return c.VNode.Depth
}
