// Copyright (c) 2015-present Jason Miller. MIT License; see LICENSE.
// Translated to Go by the npmgo contributors from preact 10.28.4, src/diff/index.js (the behaviour of
// dist/preact.js).

package preact

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// UndefinedChildren is the _children of a vnode whose _children is undefined (copied from the absent old
// vnode, EMPTY_OBJ, when a component threw before it rendered): a list with no children that is not null.
var UndefinedChildren = new([]*VNode)

// HasChildren reports whether vnode._children is truthy (an array).
func HasChildren(v *VNode) bool { return v.Children != nil && v.Children != UndefinedChildren }

// diff diffs two virtual nodes and applies the changes to the DOM. parentDom is the parent of the DOM element;
// globalContext the current context object (modified by getChildContext); namespace the current namespace of the
// DOM node (HTML, SVG, or MathML); excessDomChildren the existing DOM nodes a hydration or replaceNode render can
// reuse (nil is null); commitQueue the components with callbacks to invoke in commitRoot; oldDom the current
// attached DOM element any new dom elements should be placed around (a node, null or undefined); refQueue the
// refs to apply (ref, value, vnode triples). It returns the next oldDom, which is undefined when the vnode
// suspended.
func diff(
	parentDom Node,
	newVNode *VNode,
	oldVNode *VNode,
	globalContext *jsvalue.Object,
	namespace any,
	excessDomChildren []Node,
	commitQueue *[]*Component,
	oldDom domValue,
	isHydrating bool,
	refQueue *[]any,
) domValue {
	newType := newVNode.Type

	// When passing through createElement it assigns the object
	// constructor as undefined. This to prevent JSON-injection.
	if newVNode.foreign != nil {
		return domValue{} // null
	}

	// If the previous diff bailed out, resume creating/hydrating.
	if oldVNode.Flags&MODE_SUSPENDED != 0 {
		isHydrating = oldVNode.Flags&MODE_HYDRATE != 0
		oldDom = oldVNode.domValueOf()
		newVNode.setDomValue(oldDom)
		excessDomChildren = []Node{oldDom.n}
	}

	if tmp := Options.Diff; tmp != nil {
		tmp(newVNode)
	}

	if js.IsFunction(newType) {
		var (
			c                        *Component
			isNew                    bool
			oldProps, oldState       any
			snapshot                 any = jsvalue.Undefined{}
			clearProcessingException *Component
		)
		newProps := newVNode.Props
		isClassComponent := isClassComponent(newType)

		thrown, threw := try(func() {
			// Necessary for createContext api. Setting this property will pass
			// the context value as `this.context` just for this component.
			ctxType := contextTypeOf(newType)
			var provider any = jsvalue.Undefined{}
			var componentContext any = globalContext
			if ctxType != nil {
				provider = js.Get(globalContext, ctxType.ID)
				if js.Truthy(provider) {
					componentContext = providerValue(provider, "$")
				} else {
					componentContext = ctxType.DefaultValue
				}
			}

			// Get component and set it to `c`
			if oldVNode.Component != nil {
				c = oldVNode.Component
				newVNode.Component = c
				c.ProcessingException = c.PendingError
				clearProcessingException = c.PendingError
			} else {
				// Instantiate the new component
				if isClassComponent {
					c = newType.(*Class).New(newProps, componentContext)
					newVNode.Component = c
				} else {
					// new BaseComponent(props, context): state and _nextState are undefined
					c = &Component{Props: newProps, Context: componentContext, State: jsvalue.Undefined{}, NextState: jsvalue.Undefined{}}
					newVNode.Component = c
					c.Constructor = newType
					c.Render = doRender(c)
				}
				if js.Truthy(provider) {
					subscribe(provider, c, "$.sub")
				}

				if !js.Truthy(c.State) {
					c.State = &jsvalue.Object{}
				}
				c.GlobalContext = globalContext
				c.Dirty = true
				isNew = true
				c.RenderCallbacks = []any{}
				c.StateCallbacks = []any{}
			}

			// Invoke getDerivedStateFromProps
			if isClassComponent && jsvalue.IsNullish(c.NextState) {
				c.NextState = c.State
			}

			gdsfp := classGDSFP(newType)
			if isClassComponent && gdsfp != nil {
				if js.Loose(c.NextState, c.State) {
					c.NextState = js.Assign(&jsvalue.Object{}, c.NextState)
				}

				assignInto(c.NextState, gdsfp(newProps, c.NextState))
			}

			oldProps = c.Props
			oldState = c.State
			c.VNode = newVNode

			// Invoke pre-render lifecycle methods
			if isNew {
				if isClassComponent && gdsfp == nil {
					if cwm := c.componentWillMount(); cwm != nil {
						cwm()
					}
				}

				if isClassComponent && c.ComponentDidMount != nil {
					c.RenderCallbacks = append(c.RenderCallbacks, c.ComponentDidMount)
				}
			} else {
				if isClassComponent && gdsfp == nil && !js.Same(newProps, oldProps) {
					if cwrp := c.componentWillReceiveProps(); cwrp != nil {
						cwrp(newProps, componentContext)
					}
				}

				if js.Loose(newVNode.Original, oldVNode.Original) ||
					(!c.Force && c.ShouldComponentUpdate != nil && isFalse(c.ShouldComponentUpdate(newProps, c.NextState, componentContext))) {
					// More info about this here: https://gist.github.com/JoviDeCroock/bec5f2ce93544d2e6070ef8e0036e4e8
					if !js.Loose(newVNode.Original, oldVNode.Original) {
						// When we are dealing with a bail because of sCU we have to update
						// the props, state and dirty-state.
						// when we are dealing with strict-equality we don't as the child could still
						// be dirtied see #3883
						c.Props = newProps
						c.State = c.NextState
						c.Dirty = false
					}

					newVNode.setDomValue(oldVNode.domValueOf())
					newVNode.Children = oldVNode.Children
					if !HasChildren(newVNode) {
						panic(childrenReadError(newVNode, "some"))
					}
					for _, vnode := range *newVNode.Children {
						if vnode != nil {
							vnode.Parent = newVNode
						}
					}

					c.RenderCallbacks = append(c.RenderCallbacks, c.StateCallbacks...)
					c.StateCallbacks = []any{}

					if len(c.RenderCallbacks) > 0 {
						*commitQueue = append(*commitQueue, c)
					}

					return // break outer
				}

				if cwu := c.GetComponentWillUpdate(); cwu != nil {
					cwu(newProps, c.NextState, componentContext)
				}

				if isClassComponent && c.ComponentDidUpdate != nil {
					c.RenderCallbacks = append(c.RenderCallbacks, func() {
						if c.ComponentDidUpdate == nil {
							panic(js.NotAFunction("h.componentDidUpdate"))
						}
						c.ComponentDidUpdate(oldProps, oldState, snapshot)
					})
				}
			}

			c.Context = componentContext
			c.Props = newProps
			c.ParentDom = parentDom
			c.Force = false

			renderHook := Options.Render
			count := 0
			var tmp any
			if isClassComponent {
				c.State = c.NextState
				c.Dirty = false

				if renderHook != nil {
					renderHook(newVNode)
				}

				tmp = callRender(c)

				c.RenderCallbacks = append(c.RenderCallbacks, c.StateCallbacks...)
				c.StateCallbacks = []any{}
			} else {
				for {
					c.Dirty = false
					if renderHook != nil {
						renderHook(newVNode)
					}

					tmp = callRender(c)

					// Handle setState called in render, see #2553
					c.State = c.NextState
					if !c.Dirty {
						break
					}
					if count++; count >= 25 {
						break
					}
				}
			}

			// Handle setState called in render, see #2553
			c.State = c.NextState

			if c.GetChildContext != nil {
				globalContext = js.Assign(js.Assign(&jsvalue.Object{}, globalContext), c.GetChildContext())
			}

			if isClassComponent && !isNew && c.GetSnapshotBeforeUpdate != nil {
				snapshot = c.GetSnapshotBeforeUpdate(oldProps, oldState)
			}

			renderResult := tmp
			if !jsvalue.IsNullish(tmp) && js.Same(getProp(tmp, "type"), Fragment) && jsvalue.IsNullish(getProp(tmp, "key")) {
				renderResult = cloneNode(js.Get(getProp(tmp, "props"), "children"))
			}

			oldDom = diffChildren(
				parentDom,
				asChildArray(renderResult),
				newVNode,
				oldVNode,
				globalContext,
				namespace,
				excessDomChildren,
				commitQueue,
				oldDom,
				isHydrating,
				refQueue,
			)

			c.Base, c.BaseUndefined = newVNode.Dom, newVNode.Dom == nil && newVNode.DomUndefined

			// We successfully rendered this VNode, unset any stored hydration/bailout state:
			newVNode.Flags &= RESET_MODE

			if len(c.RenderCallbacks) > 0 {
				*commitQueue = append(*commitQueue, c)
			}

			if clearProcessingException != nil {
				c.PendingError = nil
				c.ProcessingException = nil
			}
		})
		if threw {
			e := thrown
			newVNode.Original = nil
			// if hydrating or creating initial tree, bailout preserves DOM:
			if isHydrating || excessDomChildren != nil {
				if isThenable(e) {
					if isHydrating {
						newVNode.Flags |= MODE_HYDRATE | MODE_SUSPENDED
					} else {
						newVNode.Flags |= MODE_SUSPENDED
					}

					for oldDom.n != nil && js.Loose(js.Get(oldDom.n, "nodeType"), 8) && js.Truthy(js.Get(oldDom.n, "nextSibling")) {
						oldDom = domValue{n: getNode(oldDom.n, "nextSibling")}
					}

					if excessDomChildren == nil {
						panic(js.ReadError(nil, "indexOf"))
					}
					for i, n := range excessDomChildren {
						if sameNode(n, oldDom.n) {
							excessDomChildren[i] = nil
							break
						}
					}
					newVNode.setDomValue(oldDom)
				} else {
					if excessDomChildren == nil {
						panic(js.ReadError(nil, "length"))
					}
					for i := len(excessDomChildren) - 1; i >= 0; i-- {
						removeNode(excessDomChildren[i])
					}
					markAsForce(newVNode)
				}
			} else {
				newVNode.setDomValue(oldVNode.domValueOf())
				newVNode.Children = oldVNode.Children
				if !isThenable(e) {
					markAsForce(newVNode)
				}
			}
			callCatchError(e, newVNode, oldVNode, jsvalue.Undefined{})
		}
	} else if excessDomChildren == nil && js.Loose(newVNode.Original, oldVNode.Original) {
		newVNode.Children = oldVNode.Children
		newVNode.setDomValue(oldVNode.domValueOf())
	} else {
		dom := diffElementNodes(
			oldVNode.Dom,
			newVNode,
			oldVNode,
			globalContext,
			namespace,
			excessDomChildren,
			commitQueue,
			isHydrating,
			refQueue,
		)
		oldDom = domValue{n: dom}
		newVNode.setDomValue(oldDom)
	}

	if tmp := Options.Diffed; tmp != nil {
		tmp(newVNode)
	}

	if newVNode.Flags&MODE_SUSPENDED != 0 {
		return domValue{undef: true}
	}
	return oldDom
}

// isFalse is `x === false`.
func isFalse(x any) bool {
	b, ok := x.(bool)
	return ok && !b
}

// childrenReadError is the TypeError for reading a property of a vnode's null or undefined _children.
func childrenReadError(v *VNode, key string) error {
	if v.Children == UndefinedChildren {
		return js.ReadError(jsvalue.Undefined{}, key)
	}
	return js.ReadError(nil, key)
}

// callRender is c.render(c.props, c.state, c.context).
func callRender(c *Component) any {
	if c.Render == nil {
		panic(js.NotAFunction("h.render"))
	}
	return c.Render(c.Props, c.State, c.Context)
}

// doRender is the .render() method of a function component's instance: this.constructor(props, context).
func doRender(c *Component) func(props, state, context any) any {
	return func(props, state, context any) any {
		return callFunction(c.Constructor, c, props, context)
	}
}

// classGDSFP is newType.getDerivedStateFromProps for a class (nil when absent).
func classGDSFP(t any) func(props, state any) any {
	if c, ok := t.(*Class); ok {
		return c.gdsfp()
	}
	return nil
}

// providerValue is provider.props.value; expr names the provider in V8's messages.
func providerValue(provider any, expr string) any {
	if c, ok := provider.(*Component); ok {
		return js.Get(c.Props, "value")
	}
	return js.Get(getProp(provider, "props"), "value")
}

// subscribe is provider.sub(c).
func subscribe(provider any, c *Component, expr string) {
	if p, ok := provider.(*Component); ok && p.Sub != nil {
		p.Sub(c)
		return
	}
	CallMethod(getProp(provider, "sub"), provider, expr, c)
}

// ProviderValue is provider.props.value for a context provider found in a global context.
func ProviderValue(provider any, expr string) any { return providerValue(provider, expr) }

// Subscribe is provider.sub(c).
func Subscribe(provider any, c *Component, expr string) { subscribe(provider, c, expr) }

// getProp reads a property of a JavaScript value, by the dist build's names for preact's own objects.
func getProp(v any, name string) any {
	switch x := v.(type) {
	case *VNode:
		if x != nil {
			return x.Get(name)
		}
	case *Component:
		if x != nil {
			return x.Get(name)
		}
	case *Func, *Class, *Context:
		return propOfType(v, name)
	}
	if js.IsFunction(v) && !jsvalue.IsNull(v) {
		return propOfType(v, name)
	}
	return js.Get(v, name)
}

// GetProp reads a property of a JavaScript value (preact's vnodes and components by their dist names).
func GetProp(v any, name string) any { return getProp(v, name) }

// isThenable is `e.then` (truthy) for a thrown value; it throws V8's TypeError for null and undefined.
func isThenable(e any) bool {
	if jsvalue.IsNullish(e) {
		panic(js.ReadError(e, "then"))
	}
	return js.Truthy(ThenOf(e))
}

// callCatchError is options._catchError(error, vnode, oldVNode, errorInfo).
func callCatchError(e any, vnode, oldVNode *VNode, errorInfo any) {
	if Options.CatchError == nil {
		panic(js.NotAFunction("l.__e"))
	}
	Options.CatchError(e, vnode, oldVNode, errorInfo)
}

// sameNode is a === b for DOM nodes.
func sameNode(a, b Node) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return js.Same(a, b)
}

// asChildArray is isArray(x) ? x : [x].
func asChildArray(x any) []any {
	if jsvalue.IsArray(x) {
		return jsvalue.Items(x)
	}
	return []any{x}
}

func markAsForce(vnode *VNode) {
	if vnode != nil {
		if vnode.Component != nil {
			vnode.Component.Force = true
		}
		if HasChildren(vnode) {
			for _, child := range *vnode.Children {
				markAsForce(child)
			}
		}
	}
}

// MarkAsForce is preact's markAsForce.
func MarkAsForce(vnode *VNode) { markAsForce(vnode) }

// commitRoot applies the queued refs and runs the components' render callbacks (componentDidMount,
// componentDidUpdate, setState callbacks...).
func commitRoot(commitQueue []*Component, root *VNode, refQueue []any) {
	for i := 0; i < len(refQueue); i += 3 {
		v, _ := refQueue[i+2].(*VNode)
		applyRef(refQueue[i], refQueue[i+1], v)
	}

	if Options.Commit != nil {
		Options.Commit(root, commitQueue)
	}

	for _, c := range commitQueue {
		thrown, threw := try(func() {
			callbacks := c.RenderCallbacks
			c.RenderCallbacks = []any{}
			for _, cb := range callbacks {
				callCallback(cb, c)
			}
		})
		if threw {
			callCatchError(thrown, c.VNode, nil, jsvalue.Undefined{})
		}
	}
}

// callCallback is cb.call(c).
func callCallback(cb any, c *Component) {
	switch f := cb.(type) {
	case func():
		if f != nil {
			f()
			return
		}
	case ThisCaller:
		f.CallThis(c)
		return
	}
	js.Call(cb, "n.call")
}

// cloneNode copies the vnodes of a keyless Fragment a component returned (arrays element by element, and
// vnodes not yet used, _depth 0, as shallow copies).
func cloneNode(node any) any {
	if js.TypeOf(node) != "object" || jsvalue.IsNull(node) {
		return node
	}
	if jsvalue.ToNumber(depthProp(node)) > 0 {
		return node
	}

	if jsvalue.IsArray(node) {
		items := jsvalue.Items(node)
		out := make([]any, len(items))
		for i, it := range items {
			out[i] = cloneNode(it)
		}
		return out
	}

	switch x := node.(type) {
	case *VNode:
		c := *x
		c.Proto = nil // assign({}, node) makes a plain object
		return &c
	}
	return js.Assign(&jsvalue.Object{}, node)
}

// depthProp is node._depth (__b) for any object.
func depthProp(node any) any {
	switch x := node.(type) {
	case *VNode:
		if x.foreign != nil {
			return getProp(x.foreign, "__b")
		}
		return float64(x.Depth)
	}
	v := getProp(node, "__b")
	if jsvalue.IsNumber(v) || jsvalue.IsUndefined(v) {
		return v
	}
	return v
}

// diffElementNodes diffs two virtual nodes representing DOM elements (or text) and returns the DOM node.
func diffElementNodes(
	dom Node,
	newVNode *VNode,
	oldVNode *VNode,
	globalContext *jsvalue.Object,
	namespace any,
	excessDomChildren []Node,
	commitQueue *[]*Component,
	isHydrating bool,
	refQueue *[]any,
) Node {
	oldProps := oldVNode.Props
	if !js.Truthy(oldProps) {
		oldProps = EMPTY_OBJ
	}
	newProps := newVNode.Props
	nodeType := newVNode.Type
	var newHtml, oldHtml, newChildren, inputValue, checked any = jsvalue.Undefined{}, jsvalue.Undefined{},
		jsvalue.Undefined{}, jsvalue.Undefined{}, jsvalue.Undefined{}

	// Tracks entering and exiting namespaces when descending through the tree.
	if js.Loose(nodeType, "svg") {
		namespace = SVG_NAMESPACE
	} else if js.Loose(nodeType, "math") {
		namespace = MATH_NAMESPACE
	} else if !js.Truthy(namespace) {
		namespace = XHTML_NAMESPACE
	}

	if excessDomChildren != nil {
		for i := 0; i < len(excessDomChildren); i++ {
			value := excessDomChildren[i]

			// if newVNode matches an element in excessDomChildren or the `dom`
			// argument matches an element in excessDomChildren, remove it from
			// excessDomChildren so it isn't later removed in diffChildren
			if value != nil && js.Has(value, "setAttribute") == js.Truthy(nodeType) {
				var match bool
				if js.Truthy(nodeType) {
					match = js.Loose(js.Get(value, "localName"), nodeType)
				} else {
					match = js.Loose(js.Get(value, "nodeType"), 3)
				}
				if match {
					dom = value
					excessDomChildren[i] = nil
					break
				}
			}
		}
	}

	if dom == nil {
		if jsvalue.IsNullish(nodeType) {
			return document().CreateTextNode(newProps)
		}

		var options any = js.Get(newProps, "is")
		if js.Truthy(options) {
			options = newProps
		}
		dom = document().CreateElementNS(namespace, nodeType, options)

		// we are creating a new node, so we can assume this is a new subtree (in
		// case we are hydrating), this deopts the hydrate
		if isHydrating {
			if Options.HydrationMismatch != nil {
				Options.HydrationMismatch(newVNode, excessDomChildren)
			}
			isHydrating = false
		}
		// we created a new parent, so none of the previously attached children can be reused:
		excessDomChildren = nil
	}

	if jsvalue.IsNullish(nodeType) {
		// During hydration, we still have to split merged text from SSR'd HTML.
		if !js.Same(oldProps, newProps) && (!isHydrating || !js.Loose(js.Get(dom, "data"), newProps)) {
			js.Set(dom, "data", newProps)
		}
	} else {
		// If excessDomChildren was not null, repopulate it with the current element's children:
		if excessDomChildren != nil {
			excessDomChildren = childNodesOf(dom)
		}

		// If we are in a situation where we are not hydrating but are using
		// existing DOM (e.g. replaceNode) we should read the existing DOM
		// attributes to diff them
		if !isHydrating && excessDomChildren != nil {
			attrs := &jsvalue.Object{}
			for _, a := range itemsOf(js.Get(dom, "attributes")) {
				attrs.Put(js.ToString(js.Get(a, "name")), js.Get(a, "value"))
			}
			oldProps = attrs
		}

		for _, i := range js.ForIn(oldProps) {
			value := js.Get(oldProps, i)
			if i == "dangerouslySetInnerHTML" {
				oldHtml = value
			} else if i != "children" &&
				!js.Has(newProps, i) &&
				!(i == "value" && js.Has(newProps, "defaultValue")) &&
				!(i == "checked" && js.Has(newProps, "defaultChecked")) {
				setProperty(dom, i, nil, value, namespace)
			}
		}

		// During hydration, props are not diffed at all (including dangerouslySetInnerHTML)
		// @TODO we should warn in debug mode when props don't match here.
		for _, i := range js.ForIn(newProps) {
			value := js.Get(newProps, i)
			switch i {
			case "children":
				newChildren = value
			case "dangerouslySetInnerHTML":
				newHtml = value
			case "value":
				inputValue = value
			case "checked":
				checked = value
			default:
				if (!isHydrating || js.IsFunction(value)) && !js.Same(js.Get(oldProps, i), value) {
					setProperty(dom, i, value, js.Get(oldProps, i), namespace)
				}
			}
		}

		// If the new vnode didn't have dangerouslySetInnerHTML, diff its children
		if js.Truthy(newHtml) {
			// Avoid re-applying the same '__html' if it did not changed between re-render
			if !isHydrating &&
				(!js.Truthy(oldHtml) ||
					(!js.Loose(js.Get(newHtml, "__html"), js.Get(oldHtml, "__html")) &&
						!js.Loose(js.Get(newHtml, "__html"), js.Get(dom, "innerHTML")))) {
				js.Set(dom, "innerHTML", js.Get(newHtml, "__html"))
			}

			newVNode.Children = &[]*VNode{}
		} else {
			if js.Truthy(oldHtml) {
				js.Set(dom, "innerHTML", "")
			}

			childParent := dom
			if js.Loose(newVNode.Type, "template") {
				childParent = getNode(dom, "content")
			}
			childNamespace := namespace
			if js.Loose(nodeType, "foreignObject") {
				childNamespace = XHTML_NAMESPACE
			}
			// excessDomChildren ? excessDomChildren[0] : oldVNode._children && getDomSibling(oldVNode, 0)
			var childOldDom domValue
			if excessDomChildren != nil {
				if len(excessDomChildren) > 0 {
					childOldDom = domValue{n: excessDomChildren[0]}
				} else {
					childOldDom = domValue{undef: true}
				}
			} else if HasChildren(oldVNode) {
				childOldDom = domValue{n: getDomSiblingFrom(oldVNode, 0, false)}
			} else {
				childOldDom = domValue{undef: jsvalue.IsUndefined(oldVNode.childrenValue())}
			}
			diffChildren(
				childParent,
				asChildArray(newChildren),
				newVNode,
				oldVNode,
				globalContext,
				childNamespace,
				excessDomChildren,
				commitQueue,
				childOldDom,
				isHydrating,
				refQueue,
			)

			// Remove children that are not part of any vnode.
			if excessDomChildren != nil {
				for i := len(excessDomChildren) - 1; i >= 0; i-- {
					removeNode(excessDomChildren[i])
				}
			}
		}

		// As above, don't diff props during hydration
		if !isHydrating {
			i := "value"
			if js.Loose(nodeType, "progress") && jsvalue.IsNullish(inputValue) {
				callRemoveAttribute(dom, "value")
			} else if !jsvalue.IsNullish(inputValue) &&
				// #2756 For the <progress>-element the initial value is 0,
				// despite the attribute not being present. When the attribute
				// is missing the progress bar is treated as indeterminate.
				// To fix that we'll always update it when it is 0 for progress elements
				(!js.Same(inputValue, js.Get(dom, i)) ||
					(js.Loose(nodeType, "progress") && !js.Truthy(inputValue)) ||
					// This is only for IE 11 to fix <select> value not being updated.
					// To avoid a stale select value we need to set the option.value
					// again, which triggers IE11 to re-evaluate the select value
					(js.Loose(nodeType, "option") && !js.Loose(inputValue, js.Get(oldProps, i)))) {
				setProperty(dom, i, inputValue, js.Get(oldProps, i), namespace)
			}

			i = "checked"
			if !jsvalue.IsNullish(checked) && !js.Loose(checked, js.Get(dom, i)) {
				setProperty(dom, i, checked, js.Get(oldProps, i), namespace)
			}
		}
	}

	return dom
}

// callRemoveAttribute is dom.removeAttribute(name).
func callRemoveAttribute(dom Node, name string) {
	if dom == nil {
		panic(js.ReadError(nil, "removeAttribute"))
	}
	dom.RemoveAttribute(name)
}

// refCleanups holds the cleanup a function ref returned (ref._unmount, __u, a property of the function in
// JavaScript), by the function's identity, for ref functions that cannot hold properties (plain Go funcs; see
// FuncProps).
var refCleanups = map[any]any{}

// ApplyRef invokes or updates a ref, depending on whether it is a function or an object ref.
func ApplyRef(ref, value any, vnode *VNode) { applyRef(ref, value, vnode) }

func applyRef(ref, value any, vnode *VNode) {
	thrown, threw := try(func() {
		if js.IsFunction(ref) {
			// ref._unmount lives on the function when it can hold properties, otherwise in refCleanups.
			cleanup, holds := GetFuncProp(ref, "__u")
			id := js.Identity(ref)
			if !holds {
				var ok bool
				if cleanup, ok = refCleanups[id]; !ok {
					cleanup = jsvalue.Undefined{}
				}
			}
			hasRefUnmount := js.IsFunction(cleanup)
			if hasRefUnmount {
				CallMethod(cleanup, ref, "n.__u")
			}

			if !hasRefUnmount || !jsvalue.IsNullish(value) {
				// Store the cleanup function on the function
				// instance object itself to avoid shape
				// transitioning vnode
				r := js.Call(ref, "n", value)
				if holds {
					SetFuncProp(ref, "__u", r)
				} else if js.IsFunction(r) {
					refCleanups[id] = r
				} else {
					delete(refCleanups, id)
				}
			} else if !holds {
				// JavaScript keeps the cleanup on the function after running it; the side table forgets it, so
				// that it does not keep the functions of detached refs alive.
				delete(refCleanups, id)
			}
		} else {
			setRefCurrent(ref, value)
		}
	})
	if threw {
		callCatchError(thrown, vnode, nil, jsvalue.Undefined{})
	}
}

// setRefCurrent is ref.current = value.
func setRefCurrent(ref, value any) {
	if r, ok := ref.(*Ref); ok && r != nil {
		r.Current = value
		return
	}
	js.Set(ref, "current", value)
}

// refCurrent is ref.current.
func refCurrent(ref any) any {
	if r, ok := ref.(*Ref); ok && r != nil {
		return r.Current
	}
	return getProp(ref, "current")
}

// Unmount unmounts a virtual node from the tree and applies the DOM changes: parentVNode is the parent of the
// vnode that initiated the unmount; skipRemove means a parent's DOM node is already detached.
func Unmount(vnode, parentVNode *VNode, skipRemove bool) { unmount(vnode, parentVNode, skipRemove) }

func unmount(vnode, parentVNode *VNode, skipRemove bool) {
	if Options.Unmount != nil {
		Options.Unmount(vnode)
	}

	if r := vnode.ref(); js.Truthy(r) {
		cur := refCurrent(r)
		if !js.Truthy(cur) || js.Loose(cur, nodeOrNull(vnode.dom())) {
			applyRef(r, nil, parentVNode)
		}
	}

	if r := vnode.component(); r != nil {
		if r.ComponentWillUnmount != nil {
			if thrown, threw := try(r.ComponentWillUnmount); threw {
				callCatchError(thrown, parentVNode, nil, jsvalue.Undefined{})
			}
		}

		r.Base, r.BaseUndefined = nil, false
		r.ParentDom = nil
	}

	if vnode.foreign == nil && HasChildren(vnode) {
		r := vnode.Children
		for i := 0; i < len(*r); i++ {
			if child := (*r)[i]; child != nil {
				unmount(child, parentVNode, skipRemove || !js.IsFunction(vnode.Type))
			}
		}
	}

	if !skipRemove {
		removeNode(vnode.dom())
	}

	vnode.markUnmounted()
}

// removeNode removes a child node from its parent if attached.
func removeNode(node Node) {
	if node != nil {
		if parent := getNode(node, "parentNode"); parent != nil {
			parent.RemoveChild(node)
		}
	}
}

// RemoveNode is preact's removeNode(node).
func RemoveNode(node Node) { removeNode(node) }
