// Copyright (c) 2015-present Jason Miller. MIT License; see LICENSE.
// Written for the Go port by the npmgo contributors: vnodes as JavaScript objects (their properties by the
// dist build's names), and the children that are not vnodes.

package preact

import (
	"math"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// foreignVNode stands for a child that is not a vnode (a plain object, a symbol, any other Go value):
// constructNewChildrenArray uses such a value as the child vnode, setting and reading its properties (_parent,
// _depth, _index, _flags...) like a vnode's, and diff skips it because its constructor is not undefined. The
// properties live on the value itself when it is a *jsvalue.Object or a host object; a primitive (a symbol)
// keeps none, as assignments to a primitive are ignored in sloppy-mode JavaScript.
func foreignVNode(v any) *VNode { return &VNode{foreign: v} }

func (v *VNode) fget(name string) any { return getProp(v.foreign, name) }

func (v *VNode) fset(name string, value any) {
	switch v.foreign.(type) {
	case *jsvalue.Object, HostObject:
		js.Set(v.foreign, name, value)
	}
}

// intProp converts a property read as a number to an int; nonInt for undefined or a non-integer.
func intProp(x any, nonInt int) int {
	if jsvalue.IsNumber(x) {
		f := jsvalue.Float(x)
		if f == math.Trunc(f) && !math.IsInf(f, 0) {
			return int(f)
		}
	}
	return nonInt
}

// index is _index; a foreign value whose _index is not a number reads -2 (not -1, and no array index).
func (v *VNode) index() int {
	if v.foreign != nil {
		return intProp(v.fget("__i"), -2)
	}
	return v.Index
}

func (v *VNode) setIndex(i int) {
	if v.foreign != nil {
		v.fset("__i", float64(i))
		return
	}
	v.Index = i
}

// flags is _flags (undefined reads 0 in the bitwise operations preact applies).
func (v *VNode) flags() int {
	if v.foreign != nil {
		return int(jsnumInt32(v.fget("__u")))
	}
	return v.Flags
}

func (v *VNode) setFlags(f int) {
	if v.foreign != nil {
		v.fset("__u", float64(f))
		return
	}
	v.Flags = f
}

// jsnumInt32 is ToInt32 of a property value (undefined and NaN are 0).
func jsnumInt32(x any) int32 {
	f := jsvalue.ToNumber(x)
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0
	}
	return int32(int64(f))
}

func (v *VNode) dom() Node {
	if v.foreign != nil {
		return nodeOf(v.fget("__e"))
	}
	return v.Dom
}

// domValue is a DOM node as the JavaScript value preact passes around (vnode._dom, the oldDom of a diff): a
// node, null (a nil n) or undefined (undef, with a nil n).
type domValue struct {
	n     Node
	undef bool
}

// value is the node as a JavaScript value.
func (d domValue) value() any {
	if d.n != nil {
		return d.n
	}
	if d.undef {
		return jsvalue.Undefined{}
	}
	return nil
}

// domValueOf is vnode._dom.
func (v *VNode) domValueOf() domValue {
	if v.foreign != nil {
		x := v.fget("__e")
		return domValue{n: nodeOf(x), undef: jsvalue.IsUndefined(x)}
	}
	return domValue{n: v.Dom, undef: v.Dom == nil && v.DomUndefined}
}

// setDomValue is vnode._dom = d.
func (v *VNode) setDomValue(d domValue) {
	v.Dom, v.DomUndefined = d.n, d.n == nil && d.undef
}

// SetDom is vnode._dom = from._dom: it copies the node, or the null or undefined that stands for none.
func (v *VNode) SetDom(from *VNode) { v.setDomValue(from.domValueOf()) }

func (v *VNode) ref() any {
	if v.foreign != nil {
		return v.fget("ref")
	}
	return v.Ref
}

func (v *VNode) key() any {
	if v.foreign != nil {
		return v.fget("key")
	}
	return v.Key
}

func (v *VNode) typeOf() any {
	if v.foreign != nil {
		return v.fget("type")
	}
	return v.Type
}

func (v *VNode) original() any {
	if v.foreign != nil {
		return v.fget("__v")
	}
	return v.Original
}

// component is _component (nil for a foreign value).
func (v *VNode) component() *Component {
	if v.foreign != nil {
		c, _ := v.fget("__c").(*Component)
		return c
	}
	return v.Component
}

// refValue is `childVNode._component || newDom`, where newDom is childVNode._dom: the component, or the DOM
// node, null or undefined (the _dom of a vnode whose component was never made, its constructor having thrown).
func (v *VNode) refValue() any {
	if v.foreign != nil {
		if c := v.fget("__c"); js.Truthy(c) {
			return c
		}
		return v.fget("__e")
	}
	if v.Component != nil {
		return v.Component
	}
	return v.domValueOf().value()
}

func (v *VNode) parent() *VNode {
	if v.foreign != nil {
		p, _ := v.fget("__").(*VNode)
		return p
	}
	return v.Parent
}

func (v *VNode) setParent(p *VNode) {
	if v.foreign != nil {
		v.fset("__", p)
		return
	}
	v.Parent, v.ParentUndefined = p, false
}

func (v *VNode) setDepth(d int) {
	if v.foreign != nil {
		v.fset("__b", float64(d))
		return
	}
	v.Depth = d
}

// childrenValue is vnode._children as a value for ===: nil (null), jsvalue.Undefined{} or the list.
func (v *VNode) childrenValue() any {
	if v.foreign != nil {
		x := v.fget("__k")
		if p, ok := x.(*[]*VNode); ok {
			return p
		}
		return x
	}
	if v.empty || v.Children == UndefinedChildren {
		return jsvalue.Undefined{}
	}
	if v.Children == nil {
		return nil
	}
	return v.Children
}

// markUnmounted is `vnode._component = vnode._parent = vnode._dom = undefined`.
func (v *VNode) markUnmounted() {
	if v.foreign != nil {
		v.fset("__c", jsvalue.Undefined{})
		v.fset("__", jsvalue.Undefined{})
		v.fset("__e", jsvalue.Undefined{})
		return
	}
	v.Component, v.ComponentUndefined = nil, true
	v.Parent, v.ParentUndefined = nil, true
	v.Dom, v.DomUndefined = nil, true
}

// Get reads a property of the vnode by its name in preact's dist build (type, props, key, ref, __k, __, __b,
// __e, __c, constructor, __v, __i, __u, and the properties other entry points add).
func (v *VNode) Get(name string) any {
	if v.foreign != nil {
		return v.fget(name)
	}
	switch name {
	case "type":
		return v.Type
	case "props":
		return v.Props
	case "key":
		return v.Key
	case "ref":
		return v.Ref
	case "__k":
		if v.empty || v.Children == UndefinedChildren {
			return jsvalue.Undefined{}
		}
		if v.Children == nil {
			return nil
		}
		out := make([]any, len(*v.Children))
		for i, c := range *v.Children {
			if c != nil {
				out[i] = c
			}
		}
		return out
	case "__":
		if v.Parent == nil {
			if v.empty || v.ParentUndefined {
				return jsvalue.Undefined{}
			}
			return nil
		}
		return v.Parent
	case "__b":
		if v.empty {
			return jsvalue.Undefined{}
		}
		return float64(v.Depth)
	case "__e":
		if v.empty {
			return jsvalue.Undefined{}
		}
		return v.domValueOf().value()
	case "__c":
		if v.Component == nil {
			if v.empty || v.ComponentUndefined {
				return jsvalue.Undefined{}
			}
			return nil
		}
		return v.Component
	case "constructor":
		return jsvalue.Undefined{}
	case "__v":
		return v.Original
	case "__i":
		if v.empty {
			return jsvalue.Undefined{}
		}
		return float64(v.Index)
	case "__u":
		if v.empty {
			return jsvalue.Undefined{}
		}
		return float64(v.Flags)
	case "__m":
		if v.Mask == nil {
			return jsvalue.Undefined{}
		}
		return v.Mask
	case "$$typeof":
		if v.Typeof == nil {
			return jsvalue.Undefined{}
		}
		return v.Typeof
	case "containerInfo":
		if v.ContainerInfo == nil {
			return jsvalue.Undefined{}
		}
		return v.ContainerInfo
	case "__source":
		if !v.HasSource {
			return jsvalue.Undefined{}
		}
		return v.Source
	case "__self":
		if !v.HasSource {
			return jsvalue.Undefined{}
		}
		return v.Self
	case "__o":
		if !v.HasOwner {
			return jsvalue.Undefined{}
		}
		if v.Owner == nil {
			return nil
		}
		return v.Owner
	}
	if v.Proto != nil {
		if x, ok := v.Proto.ProtoGet(name); ok {
			return x
		}
	}
	if js.ObjectPrototypeNames[name] {
		return js.Get(&jsvalue.Object{}, name)
	}
	return jsvalue.Undefined{}
}

// Has is `name in vnode`.
func (v *VNode) Has(name string) bool {
	if v.foreign != nil {
		return js.Has(v.foreign, name)
	}
	switch name {
	case "type", "props", "key", "ref", "__k", "__", "__b", "__e", "__c", "constructor", "__v", "__i", "__u":
		return !v.empty
	case "__m":
		return v.Mask != nil
	case "$$typeof":
		return v.Typeof != nil
	case "containerInfo":
		return v.ContainerInfo != nil
	case "__source", "__self":
		return v.HasSource
	case "__o":
		return v.HasOwner
	}
	if v.Proto != nil && v.Proto.ProtoHas(name) {
		return true
	}
	return js.ObjectPrototypeNames[name]
}

// Keys lists the vnode's own enumerable properties in for-in order (the properties other entry points add
// come in a fixed order: __source, __self, __o, $$typeof, containerInfo, __m).
func (v *VNode) Keys() []string {
	if v.foreign != nil {
		return js.ForIn(v.foreign)
	}
	if v.empty {
		return nil
	}
	keys := []string{"type", "props", "key", "ref", "__k", "__", "__b", "__e", "__c", "constructor", "__v", "__i", "__u"}
	if v.HasSource {
		keys = append(keys, "__source", "__self")
	}
	if v.HasOwner {
		keys = append(keys, "__o")
	}
	if v.Typeof != nil {
		keys = append(keys, "$$typeof")
	}
	if v.ContainerInfo != nil {
		keys = append(keys, "containerInfo")
	}
	if v.Mask != nil {
		keys = append(keys, "__m")
	}
	return keys
}

// Get reads a property of the instance by its JavaScript name (props, state, context, base, constructor,
// the lifecycle methods, and the internal properties by their dist names).
func (c *Component) Get(name string) any {
	fn := func(f any, isNil bool) any {
		if isNil {
			return jsvalue.Undefined{}
		}
		return f
	}
	switch name {
	case "props":
		return c.Props
	case "state":
		return c.State
	case "context":
		return c.Context
	case "base":
		return domValue{n: c.Base, undef: c.BaseUndefined}.value()
	case "constructor":
		return c.Constructor
	case "render":
		return fn(c.Render, c.Render == nil)
	case "componentDidMount":
		return fn(c.ComponentDidMount, c.ComponentDidMount == nil)
	case "componentWillUnmount":
		return fn(c.ComponentWillUnmount, c.ComponentWillUnmount == nil)
	case "getChildContext":
		return fn(c.GetChildContext, c.GetChildContext == nil)
	case "shouldComponentUpdate":
		return fn(c.ShouldComponentUpdate, c.ShouldComponentUpdate == nil)
	case "componentDidCatch":
		return fn(c.ComponentDidCatch, c.ComponentDidCatch == nil)
	case "sub":
		return fn(c.Sub, c.Sub == nil)
	case "componentWillMount":
		return fn(c.ComponentWillMount, c.ComponentWillMount == nil)
	case "componentWillReceiveProps":
		return fn(c.ComponentWillReceiveProps, c.ComponentWillReceiveProps == nil)
	case "componentWillUpdate":
		return fn(c.ComponentWillUpdate, c.ComponentWillUpdate == nil)
	case "getSnapshotBeforeUpdate":
		return fn(c.GetSnapshotBeforeUpdate, c.GetSnapshotBeforeUpdate == nil)
	case "componentDidUpdate":
		return fn(c.ComponentDidUpdate, c.ComponentDidUpdate == nil)
	case "UNSAFE_componentWillMount":
		return fn(c.UNSAFE_ComponentWillMount, c.UNSAFE_ComponentWillMount == nil)
	case "UNSAFE_componentWillReceiveProps":
		return fn(c.UNSAFE_ComponentWillReceiveProps, c.UNSAFE_ComponentWillReceiveProps == nil)
	case "UNSAFE_componentWillUpdate":
		return fn(c.UNSAFE_ComponentWillUpdate, c.UNSAFE_ComponentWillUpdate == nil)
	case "setState":
		// BaseComponent.prototype.setState (as entry points have replaced it), called on c.
		return func(args ...any) any {
			ComponentPrototype.SetState(c, argAt(args, 0), argAt(args, 1))
			return jsvalue.Undefined{}
		}
	case "forceUpdate":
		return func(args ...any) any {
			ComponentPrototype.ForceUpdate(c, argAt(args, 0))
			return jsvalue.Undefined{}
		}
	case "__v":
		if c.VNode == nil {
			return jsvalue.Undefined{}
		}
		return c.VNode
	case "__P":
		return nodeOrNull(c.ParentDom)
	case "__n":
		if c.GlobalContext == nil {
			return jsvalue.Undefined{}
		}
		return c.GlobalContext
	}
	if v, ok := c.Own[name]; ok {
		return v
	}
	if name == "isReactComponent" && ComponentPrototype.IsReactComponent != nil {
		// Component.prototype.isReactComponent, which preact/compat sets: every instance inherits it
		return ComponentPrototype.IsReactComponent
	}
	return jsvalue.Undefined{}
}

// argAt is args[i], undefined past the end.
func argAt(args []any, i int) any {
	if i < len(args) {
		return args[i]
	}
	return jsvalue.Undefined{}
}

// callOwn calls a value assigned as a method of an instance, with the instance as `this`; expr is the call as
// preact's dist build writes it, for V8's TypeError when the value is not a function.
func callOwn(value any, this *Component, expr string, args ...any) any {
	if !js.IsFunction(value) {
		panic(js.NotAFunction(expr))
	}
	return callFunction(value, this, args...)
}

// Set is the assignment c[name] = value: the instance's properties, its lifecycle methods (a function value is
// called with the instance as `this`; null or undefined removes the method, and so does a falsy
// componentWillUnmount, which preact tests for truth; any other value throws where preact calls it) and any other
// own property.
func (c *Component) Set(name string, value any) {
	none := jsvalue.IsNullish(value)
	switch name {
	case "props":
		c.Props = value
	case "state":
		c.State = value
	case "context":
		c.Context = value
	case "base":
		c.Base, c.BaseUndefined = nodeOf(value), jsvalue.IsUndefined(value)
	case "constructor":
		c.Constructor = value
	case "render":
		c.Render = nil
		if !none {
			c.Render = func(props, state, context any) any { return callOwn(value, c, "h.render", props, state, context) }
		}
	case "getChildContext":
		c.GetChildContext = nil
		if !none {
			c.GetChildContext = func() any { return callOwn(value, c, "h.getChildContext") }
		}
	case "componentWillMount", "componentDidMount", "componentWillUnmount", "UNSAFE_componentWillMount":
		// the calls: h.componentWillMount(), the commit's n.call(t) for componentDidMount, r.componentWillUnmount()
		expr := "h.componentWillMount"
		switch name {
		case "componentDidMount":
			expr = "n.call"
		case "componentWillUnmount":
			expr = "r.componentWillUnmount"
			none = !js.Truthy(value)
		}
		var f func()
		if !none {
			f = func() { callOwn(value, c, expr) }
		}
		switch name {
		case "componentWillMount":
			c.ComponentWillMount = f
		case "componentDidMount":
			c.ComponentDidMount = f
		case "componentWillUnmount":
			c.ComponentWillUnmount = f
		default:
			c.UNSAFE_ComponentWillMount = f
		}
	case "componentWillReceiveProps", "UNSAFE_componentWillReceiveProps":
		var f func(nextProps, nextContext any)
		if !none {
			f = func(nextProps, nextContext any) {
				callOwn(value, c, "h.componentWillReceiveProps", nextProps, nextContext)
			}
		}
		if name == "componentWillReceiveProps" {
			c.ComponentWillReceiveProps = f
		} else {
			c.UNSAFE_ComponentWillReceiveProps = f
		}
	case "shouldComponentUpdate":
		c.ShouldComponentUpdate = nil
		if !none {
			c.ShouldComponentUpdate = func(p, s, x any) any { return callOwn(value, c, "h.shouldComponentUpdate", p, s, x) }
		}
	case "componentWillUpdate", "UNSAFE_componentWillUpdate":
		var f func(p, s, x any)
		if !none {
			f = func(p, s, x any) { callOwn(value, c, "h.componentWillUpdate", p, s, x) }
		}
		if name == "componentWillUpdate" {
			c.ComponentWillUpdate = f
		} else {
			c.UNSAFE_ComponentWillUpdate = f
		}
	case "getSnapshotBeforeUpdate":
		c.GetSnapshotBeforeUpdate = nil
		if !none {
			c.GetSnapshotBeforeUpdate = func(p, s any) any { return callOwn(value, c, "h.getSnapshotBeforeUpdate", p, s) }
		}
	case "componentDidUpdate":
		c.ComponentDidUpdate = nil
		if !none {
			c.ComponentDidUpdate = func(p, s, snapshot any) { callOwn(value, c, "h.componentDidUpdate", p, s, snapshot) }
		}
	case "componentDidCatch":
		c.ComponentDidCatch = nil
		if !none {
			c.ComponentDidCatch = func(err, info any) { callOwn(value, c, "r.componentDidCatch", err, info) }
		}
	default:
		if c.Own == nil {
			c.Own = map[string]any{}
		}
		c.Own[name] = value
	}
}

// Has is `name in c`.
func (c *Component) Has(name string) bool {
	switch name {
	case "props", "state", "context", "constructor", "setState", "forceUpdate", "render":
		return true
	}
	if _, ok := c.Own[name]; ok {
		return true
	}
	if v := c.Get(name); !jsvalue.IsUndefined(v) {
		return true
	}
	return js.ObjectPrototypeNames[name]
}

// Get reads ref.current (a ref is a plain object with one property).
func (r *Ref) Get(name string) any {
	if name == "current" {
		return r.Current
	}
	return js.Get(&jsvalue.Object{}, name)
}

// Set is ref[name] = value.
func (r *Ref) Set(name string, value any) {
	if name == "current" {
		r.Current = value
	}
}

// Has is `name in ref`.
func (r *Ref) Has(name string) bool { return name == "current" || js.ObjectPrototypeNames[name] }

// Keys lists the ref's own keys.
func (r *Ref) Keys() []string { return []string{"current"} }

// Set is vnode[name] = value for the public properties (type, props, key, ref).
func (v *VNode) Set(name string, value any) {
	if v.foreign != nil {
		v.fset(name, value)
		return
	}
	switch name {
	case "type":
		v.Type = value
	case "props":
		v.Props = value
	case "key":
		v.Key = value
	case "ref":
		v.Ref = value
	default:
		if v.Proto != nil {
			v.Proto.ProtoSet(name, value)
		}
	}
}

// MaskRoot is the search preact/hooks' useId and preact/compat's Portal make for the vnode that holds the useId
// mask, starting at vnode (nil: undefined):
//
//	while (root !== null && !root._mask && root._parent !== null) root = root._parent;
//
// Only a null _parent ends the walk: past an undefined one (that of an unmounted vnode) the loop reads _mask of
// undefined, and MaskRoot throws V8's TypeError as it does.
func MaskRoot(vnode *VNode) *VNode {
	root, undef := vnode, vnode == nil
	for root != nil && root.Mask == nil && (root.Parent != nil || root.ParentUndefined) {
		undef = root.Parent == nil
		root = root.Parent
	}
	if root == nil {
		if undef {
			panic(js.ReadError(jsvalue.Undefined{}, "__m"))
		}
		panic(js.ReadError(nil, "__m"))
	}
	return root
}
