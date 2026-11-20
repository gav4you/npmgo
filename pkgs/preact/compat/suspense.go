// Copyright (c) 2015-present Jason Miller. MIT License; see LICENSE.
// Translated to Go by the npmgo contributors from preact 10.28.4, compat/src/suspense.js and
// compat/src/suspense-list.js (the behaviour of compat/dist/compat.js).

package compat

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/pkgs/preact"
)

// suspenseCatchError hands a thrown promise to the nearest Suspense above the vnode that threw it.
func suspenseCatchError(err any, newVNode, oldVNode *preact.VNode, errorInfo any) {
	if jsvalue.IsNullish(err) {
		panic(js.ReadError(err, "then"))
	}
	if js.Truthy(preact.ThenOf(err)) {
		for vnode := newVNode; ; {
			if vnode = vnode.Parent; vnode == nil {
				break
			}
			if component := vnode.Component; component != nil && component.ChildDidSuspend != nil {
				if newVNode.Dom == nil {
					if oldVNode == nil {
						panic(js.ReadError(jsvalue.Undefined{}, "__e"))
					}
					newVNode.SetDom(oldVNode)
					newVNode.Children = oldVNode.Children
				}
				// Don't call oldCatchError if we found a Suspense
				component.ChildDidSuspend(err, newVNode)
				return
			}
		}
	}
	oldCatchError(err, newVNode, oldVNode, errorInfo)
}

func suspenseUnmount(vnode *preact.VNode) {
	component := vnode.Component
	if component != nil {
		component.Unmounted = true
	}
	if component != nil && component.OnResolve != nil {
		component.OnResolve()
	}

	// if the component is still hydrating
	// most likely it is because the component is suspended
	// we set the vnode.type as `null` so that it is not a typeof function
	// so the unmount will remove the vnode._dom
	if component != nil && vnode.Flags&preact.MODE_HYDRATE != 0 {
		vnode.Type = nil
	}

	if oldUnmount != nil {
		oldUnmount(vnode)
	}
}

// detachedClone copies a suspended subtree (running its effect cleanups) and moves its components to
// detachedParent.
func detachedClone(vnode *preact.VNode, detachedParent, parentDom preact.Node) *preact.VNode {
	if vnode != nil {
		if c := vnode.Component; c != nil && c.Hooks != nil {
			for _, effect := range c.Hooks.List {
				// _cleanup and _component are the same property (__c) in the dist build: only functions run
				if js.IsFunction(effect.Cleanup) {
					js.Call(effect.Cleanup, "n.__c")
				}
			}

			c.Hooks = nil
		}

		cp := *vnode
		cp.Proto = nil // assign({}, vnode) makes a plain object
		vnode = &cp
		if vnode.Component != nil {
			if sameNode(vnode.Component.ParentDom, parentDom) {
				vnode.Component.ParentDom = detachedParent
			}

			vnode.Component.Force = true

			vnode.Component, vnode.ComponentUndefined = nil, false
		}

		vnode.Children = mapChildren(vnode.Children, func(child *preact.VNode) *preact.VNode {
			return detachedClone(child, detachedParent, parentDom)
		})
	}

	return vnode
}

// removeOriginal marks a suspended subtree for mounting again and moves its components back to originalParent.
func removeOriginal(vnode *preact.VNode, detachedParent, originalParent preact.Node) *preact.VNode {
	if vnode != nil && originalParent != nil {
		vnode.Original = nil
		vnode.Children = mapChildren(vnode.Children, func(child *preact.VNode) *preact.VNode {
			return removeOriginal(child, detachedParent, originalParent)
		})

		if c := vnode.Component; c != nil {
			if sameNode(c.ParentDom, detachedParent) {
				if vnode.Dom != nil {
					originalParent.AppendChild(vnode.Dom)
				}
				c.Force = true
				c.ParentDom = originalParent
			}
		}
	}

	return vnode
}

// mapChildren is `children && children.map(f)`: a new array (null and undefined stay as they are).
func mapChildren(children *[]*preact.VNode, f func(*preact.VNode) *preact.VNode) *[]*preact.VNode {
	if !preact.HasChildren(&preact.VNode{Children: children}) {
		return children
	}
	out := make([]*preact.VNode, len(*children))
	for i, c := range *children {
		if c == nil {
			out[i] = nil
			continue
		}
		out[i] = f(c)
	}
	return &out
}

func sameNode(a, b preact.Node) bool {
	if a == nil || jsvalue.IsNull(a) || b == nil || jsvalue.IsNull(b) {
		return (a == nil || jsvalue.IsNull(a)) && (b == nil || jsvalue.IsNull(b))
	}
	return js.Same(a, b)
}

// suspense is the state of a Suspense instance: _pendingSuspensionCount (__u), _suspenders (o) and
// _detachOnNextRender (__b).
type suspense struct {
	c          *preact.Component
	pending    int
	suspenders []*preact.Component
	hasList    bool
	detach     *preact.VNode
}

// Suspense is preact/compat's Suspense: it renders props.fallback while a descendant is suspended (has thrown a
// promise that has not settled). Its prototype is a Component instance (so its instances' constructor is
// Component), and its constructor does not run Component's.
var Suspense = &preact.Class{
	Name:            "g",
	BaseConstructor: true,
	NoBaseInit:      true,
	Construct: func(this *preact.Component, props, context any) {
		s := &suspense{c: this}
		this.ChildDidSuspend = s.childDidSuspend
		this.ComponentWillUnmount = func() {
			s.suspenders = []*preact.Component{}
			s.hasList = true
		}
		this.Render = s.render
		// we do not call super here to golf some bytes...
		s.pending = 0
		s.suspenders = nil
		s.detach = nil
	},
}

// childDidSuspend is Suspense.prototype._childDidSuspend: a descendant (suspendingVNode) threw promise.
func (s *suspense) childDidSuspend(promise any, suspendingVNode *preact.VNode) {
	suspendingComponent := suspendingVNode.Component
	c := s.c

	if !s.hasList {
		s.suspenders = []*preact.Component{}
		s.hasList = true
	}
	s.suspenders = append(s.suspenders, suspendingComponent)

	resolve := suspended(c.VNode)

	resolved := false
	var onSuspensionComplete func()
	onResolved := func() {
		if resolved || c.Unmounted {
			return
		}

		resolved = true
		suspendingComponent.OnResolve = nil

		if resolve != nil {
			resolve(onSuspensionComplete)
		} else {
			onSuspensionComplete()
		}
	}

	if suspendingComponent == nil {
		panic(js.SetError(nil, "__R"))
	}
	suspendingComponent.OnResolve = onResolved

	// Store and null _parentDom to prevent setState/forceUpdate from
	// scheduling renders while suspended. Render would be a no-op anyway
	// since renderComponent checks _parentDom, but this avoids queue churn.
	originalParentDom := suspendingComponent.ParentDom
	suspendingComponent.ParentDom = nil

	onSuspensionComplete = func() {
		s.pending--
		if s.pending == 0 {
			// If the suspension was during hydration we don't need to restore the
			// suspended children into the _children array
			if sv, ok := js.Get(c.State, "__a").(*preact.VNode); ok && sv != nil {
				if sv.Component == nil {
					panic(js.ReadError(nil, "__P"))
				}
				setChild0(c.VNode, removeOriginal(sv, sv.Component.ParentDom, sv.Component.OriginalParentDom))
			}

			s.detach = nil
			c.SetState(jsvalue.NewObject("__a", nil))

			for len(s.suspenders) > 0 {
				sus := s.suspenders[len(s.suspenders)-1]
				s.suspenders = s.suspenders[:len(s.suspenders)-1]
				if sus == nil {
					break // a null entry ends the loop (while ((suspended = c._suspenders.pop())))
				}
				// Restore _parentDom before forceUpdate so render can proceed
				sus.ParentDom = originalParentDom
				sus.ForceUpdate()
			}
		}
	}

	/**
	 * We do not set `suspended: true` during hydration because we want the actual markup
	 * to remain on screen and hydrate it when the suspense actually gets resolved.
	 * While in non-hydration cases the usual fallback -> component flow would occour.
	 */
	wasPending := s.pending
	s.pending++
	if wasPending == 0 && suspendingVNode.Flags&preact.MODE_HYDRATE == 0 {
		s.detach = child0(c.VNode)
		c.SetState(jsvalue.NewObject("__a", vnodeValue(s.detach)))
	}
	preact.CallThen(promise, func(any) { onResolved() }, func(any) { onResolved() }, "n.then")
}

// render is Suspense.prototype.render.
func (s *suspense) render(props, state, context any) any {
	this := s.c
	if s.detach != nil {
		// When the Suspense's _vnode was created by a call to createVNode
		// (i.e. due to a setState further up in the tree)
		// it's _children prop is null, in this case we "forget" about the parked vnodes to detach
		if preact.HasChildren(this.VNode) {
			detachedParent := preact.CurrentDocument.CreateElement("div")
			var first *preact.VNode
			if len(*this.VNode.Children) == 0 {
				panic(js.ReadError(jsvalue.Undefined{}, "__c"))
			}
			if first = (*this.VNode.Children)[0]; first == nil {
				panic(js.ReadError(nil, "__c"))
			}
			if first.Component == nil {
				panic(js.SetError(nil, "__O"))
			}
			detachedComponent := first.Component
			detachedComponent.OriginalParentDom = detachedComponent.ParentDom
			setChild0(this.VNode, detachedClone(s.detach, detachedParent, detachedComponent.ParentDom))
		}

		s.detach = nil
	}

	// Wrap fallback tree in a VNode that prevents itself from being marked as aborting mid-hydration:
	suspendedState := js.Get(state, "__a")
	var fallback any = suspendedState
	if js.Truthy(suspendedState) {
		f := preact.CreateElement(preact.Fragment, nil, js.Get(props, "fallback"))
		f.Flags &^= preact.MODE_HYDRATE
		fallback = f
	}

	var children any = js.Get(props, "children")
	if js.Truthy(suspendedState) {
		children = nil
	}
	return []any{preact.CreateElement(preact.Fragment, nil, children), fallback}
}

// child0 is vnode._children[0].
func child0(vnode *preact.VNode) *preact.VNode {
	if vnode == nil {
		panic(js.ReadError(nil, "__k"))
	}
	if !preact.HasChildren(vnode) {
		panic(js.ReadError(nil, "0"))
	}
	if len(*vnode.Children) == 0 {
		return nil
	}
	return (*vnode.Children)[0]
}

// setChild0 is vnode._children[0] = child.
func setChild0(vnode *preact.VNode, child *preact.VNode) {
	if vnode == nil {
		panic(js.ReadError(nil, "__k"))
	}
	if !preact.HasChildren(vnode) {
		panic(js.SetError(nil, "0"))
	}
	if len(*vnode.Children) == 0 {
		*vnode.Children = append(*vnode.Children, child)
		return
	}
	(*vnode.Children)[0] = child
}

// vnodeValue is a vnode as a JavaScript value (null for nil).
func vnodeValue(v *preact.VNode) any {
	if v == nil {
		return nil
	}
	return v
}

// suspended calls the _suspended method of vnode's parent component (a SuspenseList), which may return a callback
// to call when the suspension resolves (the parent decides when to unsuspend).
func suspended(vnode *preact.VNode) func(unsuspend func()) {
	if vnode.Parent == nil {
		return nil
	}
	component := vnode.Parent.Component
	if component == nil || component.Suspended == nil {
		return nil
	}
	return component.Suspended(vnode)
}

// Lazy is lazy(loader): a component that suspends until loader()'s promise resolves, then renders its default
// export (or the resolved value itself).
func Lazy(loader any) *preact.Func {
	var prom any = jsvalue.Undefined{}
	var component any
	var err any
	resolved := false

	lazyFn := &preact.Func{
		Name:        "i",
		DisplayName: "Lazy",
		Forwarded:   true,
	}
	lazyFn.Fn = func(props any) any {
		if !js.Truthy(prom) {
			prom = js.Call(loader, "t")
			preact.CallThen(prom, func(exports any) {
				if js.Truthy(exports) {
					component = js.Get(exports, "default")
					if !js.Truthy(component) {
						component = exports
					}
				}
				resolved = true
			}, func(e any) {
				err = e
				resolved = true
			}, "(intermediate value).then")
		}

		if js.Truthy(err) {
			preact.Throw(err)
		}

		if !resolved {
			preact.Throw(prom)
		}

		if js.Truthy(component) {
			return preact.CreateElement(component, props)
		}
		return nil
	}
	return lazyFn
}

// --- suspense-list.js

// listNode is a node of a SuspenseList's linked list ([suspended_count, resolved_count, next_node,
// ...callbacks]).
type listNode struct {
	suspended, resolved int
	next                *listNode
	callbacks           []func()
}

// suspenseList is the state of a SuspenseList instance: _next (i) and _map (l).
type suspenseList struct {
	c    *preact.Component
	next *listNode
	keys []any
	vals []*listNode
	init bool
}

// sameKey is the key comparison of a Map (SameValueZero): ===, but for NaN, which is the same key as itself. A
// function is the same key only as itself (js.Same), also when it is a Go closure that shares its code with
// another.
func sameKey(a, b any) bool {
	if jsvalue.IsNumber(a) && jsvalue.IsNumber(b) {
		return jsvalue.SameValueZero(a, b)
	}
	return js.Same(a, b)
}

func (l *suspenseList) get(child any) *listNode {
	for i, k := range l.keys {
		if sameKey(k, child) {
			return l.vals[i]
		}
	}
	return nil
}

func (l *suspenseList) set(child any, n *listNode) {
	for i, k := range l.keys {
		if sameKey(k, child) {
			l.vals[i] = n
			return
		}
	}
	l.keys = append(l.keys, child)
	l.vals = append(l.vals, n)
}

func (l *suspenseList) delete(child any) {
	for i, k := range l.keys {
		if sameKey(k, child) {
			l.keys = append(l.keys[:i:i], l.keys[i+1:]...)
			l.vals = append(l.vals[:i:i], l.vals[i+1:]...)
			return
		}
	}
}

// revealOrderAt is props.revealOrder[0].
func revealOrderAt(order any) any {
	if s, ok := order.(string); ok {
		if s == "" {
			return jsvalue.Undefined{}
		}
		return s[:1]
	}
	return js.Get(order, "0")
}

// resolveNode marks one of child's earlier suspensions as resolved and runs the pending callbacks that become
// callable.
func resolveNode(list *suspenseList, child any, node *listNode) {
	node.resolved++
	if node.resolved == node.suspended {
		// The number a child (or any of its descendants) has been suspended
		// matches the number of times it's been resolved. Therefore we
		// mark the child as completely resolved by deleting it from ._map.
		// This is used to figure out when *all* children have been completely
		// resolved when revealOrder is 'together'.
		list.delete(child)
	}

	// If revealOrder is falsy then we can do an early exit, as the
	// callbacks won't get queued in the node anyway.
	// If revealOrder is 'together' then also do an early exit
	// if all suspended descendants have not yet been resolved.
	order := js.Get(list.c.Props, "revealOrder")
	if !js.Truthy(order) || (js.Same(revealOrderAt(order), "t") && len(list.keys) > 0) {
		return
	}

	// Walk the currently suspended children in order, calling their
	// stored callbacks on the way. Stop if we encounter a child that
	// has not been completely resolved yet.
	node = list.next
	for node != nil {
		for len(node.callbacks) > 0 {
			cb := node.callbacks[len(node.callbacks)-1]
			node.callbacks = node.callbacks[:len(node.callbacks)-1]
			cb()
		}
		if node.resolved < node.suspended {
			break
		}
		node = node.next
		list.next = node
	}
}

// SuspenseList is preact/compat's SuspenseList: it coordinates the order in which its Suspense children reveal
// their content (props.revealOrder "forwards", "backwards" or "together").
var SuspenseList = &preact.Class{
	Name:            "C",
	BaseConstructor: true,
	NoBaseInit:      true,
	Construct: func(this *preact.Component, props, context any) {
		list := &suspenseList{c: this}
		this.Suspended = list.suspended
		this.Render = list.render
		didMount := func() {
			// Iterate through all children after mounting for two reasons:
			// 1. As each node[SUSPENDED_COUNT] starts from 1, this iteration increases
			//    each node[RELEASED_COUNT] by 1, therefore balancing the counters.
			//    The nodes can now be completely consumed from the linked list.
			// 2. Handle nodes that might have gotten resolved between render and
			//    componentDidMount.
			if !list.init {
				panic(js.ReadError(nil, "forEach"))
			}
			keys := append([]any(nil), list.keys...)
			vals := append([]*listNode(nil), list.vals...)
			for i, k := range keys {
				resolveNode(list, k, vals[i])
			}
		}
		this.ComponentDidMount = didMount
		this.ComponentDidUpdate = func(prevProps, prevState, snapshot any) { didMount() }
		list.next = nil
	},
}

// suspended is SuspenseList.prototype._suspended: child suspended; it returns the callback that unsuspends it in
// the list's order.
func (l *suspenseList) suspended(child *preact.VNode) func(unsuspend func()) {
	delegated := suspended(l.c.VNode)

	if !l.init {
		panic(js.ReadError(nil, "get"))
	}
	node := l.get(child)
	if node == nil {
		panic(js.ReadError(jsvalue.Undefined{}, "0"))
	}
	node.suspended++

	return func(unsuspend func()) {
		wrappedUnsuspend := func() {
			if !js.Truthy(js.Get(l.c.Props, "revealOrder")) {
				// Special case the undefined (falsy) revealOrder, as there
				// is no need to coordinate a specific order or unsuspends.
				unsuspend()
			} else {
				node.callbacks = append(node.callbacks, unsuspend)
				resolveNode(l, child, node)
			}
		}
		if delegated != nil {
			delegated(wrappedUnsuspend)
		} else {
			wrappedUnsuspend()
		}
	}
}

// render is SuspenseList.prototype.render.
func (l *suspenseList) render(props, state, context any) any {
	l.next = nil
	l.keys, l.vals, l.init = nil, nil, true

	children := preact.ToChildArray(js.Get(props, "children"))
	if order := js.Get(props, "revealOrder"); js.Truthy(order) && js.Same(revealOrderAt(order), "b") {
		// If order === 'backwards' (or, well, anything starting with a 'b')
		// then flip the child list around so that the last child will be
		// the first in the linked list.
		for i, j := 0, len(children)-1; i < j; i, j = i+1, j-1 {
			children[i], children[j] = children[j], children[i]
		}
	}
	// Build the linked list. Iterate through the children in reverse order
	// so that `_next` points to the first linked list node to be resolved.
	for i := len(children) - 1; i >= 0; i-- {
		// Create a new linked list node as an array of form:
		// 	[suspended_count, resolved_count, next_node]
		// where suspended_count and resolved_count are numeric counters for
		// keeping track how many times a node has been suspended and resolved.
		//
		// Note that suspended_count starts from 1 instead of 0, so we can block
		// processing callbacks until componentDidMount has been called. In a sense
		// node is suspended at least until componentDidMount gets called!
		//
		// Pending callbacks are added to the end of the node:
		// 	[suspended_count, resolved_count, next_node, callback_0, callback_1, ...]
		l.next = &listNode{suspended: 1, resolved: 0, next: l.next}
		l.set(children[i], l.next)
	}
	return js.Get(props, "children")
}
