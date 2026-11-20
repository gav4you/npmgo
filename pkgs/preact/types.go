// Copyright (c) 2015-present Jason Miller. MIT License; see LICENSE.
// Written for the Go port by the npmgo contributors: the Go forms of the JavaScript values preact works on
// (vnodes, components, component types, refs), described in src/internal.d.ts.

package preact

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// Object is an ordered JavaScript plain object (props, state, a legacy context).
type Object = jsvalue.Object

// Undefined is JavaScript's undefined.
type Undefined = jsvalue.Undefined

// Obj builds an *Object from alternating key, value arguments: Obj("id", "main", "class", "box").
func Obj(kv ...any) *Object { return jsvalue.NewObject(kv...) }

// VNode is a virtual node, the object createElement returns. Type, Props, Key and Ref are the public
// properties; the others are preact's internal state, which the dist build stores under mangled names (given
// in brackets) and which preact's other entry points and plugins read and write.
type VNode struct {
	// Type is a tag name (string), nil for a text node, or a component: a *Func, *Class, *Context or Go func.
	Type any
	// Props is the props object (*Object), or the text of a text vnode.
	Props any
	// Key and Ref are the key and ref given to createElement (undefined when absent).
	Key any
	Ref any

	// Children is _children (__k): the rendered children, nil for null.
	Children *[]*VNode
	// Parent is _parent (__).
	Parent *VNode
	// Depth is _depth (__b).
	Depth int
	// Dom is _dom (__e): the first DOM node of this vnode.
	Dom Node
	// Component is _component (__c).
	Component *Component
	// DomUndefined, ParentUndefined and ComponentUndefined tell an undefined _dom, _parent or _component from a
	// null one (each counts only while its field is nil). preact leaves _dom undefined on a component or fragment
	// that rendered no DOM node and sets all three to undefined when it unmounts a vnode, and it tells undefined
	// from null in places: a ref of a component whose constructor threw receives undefined, this.base reads
	// undefined, a diff that returns undefined leaves the place of the next sibling alone.
	DomUndefined, ParentUndefined, ComponentUndefined bool
	// Original is _original (__v): a number identifying the vnode across copies; null after it threw, and
	// undefined for an absent old vnode.
	Original any
	// Index is _index (__i).
	Index int
	// Flags is _flags (__u): MODE_HYDRATE, MODE_SUSPENDED, INSERT_VNODE, MATCHED.
	Flags int

	// Mask is _mask (__m), the useId counter of a root, set by preact/hooks.
	Mask *[2]float64
	// Typeof is $$typeof, which preact/compat sets on every vnode (nil when absent).
	Typeof any
	// ContainerInfo is set by preact/compat's createPortal (nil when absent).
	ContainerInfo any
	// Source and Self are __source and __self, set by preact/jsx-runtime (always) and preact/debug (from
	// props); HasSource reports whether they are own properties.
	Source, Self any
	HasSource    bool
	// Owner is _owner (__o), set by preact/debug.
	Owner    *VNode
	HasOwner bool

	// Proto is the prototype preact/debug gives vnodes (its deprecated properties); nil is Object.prototype.
	Proto VNodeProto

	// foreign is the value a child that is not a vnode stands for (see constructNewChildrenArray).
	foreign any
	// empty marks EMPTY_OBJ used as a vnode.
	empty bool
}

// VNodeProto is a vnode prototype with properties of its own (preact/debug's deprecated nodeName, attributes
// and children accessors): it answers the reads, writes and in checks of names the vnode does not have.
type VNodeProto interface {
	ProtoGet(name string) (any, bool)
	ProtoSet(name string, value any) bool
	ProtoHas(name string) bool
}

// Foreign returns the value a non-vnode child stands for, or nil for an ordinary vnode.
func (v *VNode) Foreign() any { return v.foreign }

// children returns the _children list (nil for null / undefined).
func (v *VNode) children() []*VNode {
	if v.Children == nil {
		return nil
	}
	return *v.Children
}

// Component is a component instance: `this` of a class component, or the instance preact makes for a function
// component (new BaseComponent(props, context)). The lifecycle methods are fields: a class sets them in its
// constructor, and preact, preact/hooks and preact/compat assign some at run time, as JavaScript assigns own
// properties; nil is undefined.
type Component struct {
	Props   any
	State   any
	Context any
	// Base is this.base, the first DOM node the component rendered. A nil Base is null, or undefined when
	// BaseUndefined is set (a component that rendered no DOM node).
	Base          Node
	BaseUndefined bool
	// Constructor is this.constructor: the component's type.
	Constructor any

	Render                    func(props, state, context any) any
	GetChildContext           func() any
	ComponentWillMount        func()
	ComponentDidMount         func()
	ComponentWillUnmount      func()
	ComponentWillReceiveProps func(nextProps, nextContext any)
	// ShouldComponentUpdate returns a JavaScript value: only false bails out.
	ShouldComponentUpdate   func(nextProps, nextState, nextContext any) any
	ComponentWillUpdate     func(nextProps, nextState, nextContext any)
	GetSnapshotBeforeUpdate func(prevProps, prevState any) any
	ComponentDidUpdate      func(prevProps, prevState, snapshot any)
	ComponentDidCatch       func(err, errorInfo any)

	// The UNSAFE_ aliases preact/compat reads when the unprefixed method is absent.
	UNSAFE_ComponentWillMount        func()
	UNSAFE_ComponentWillReceiveProps func(nextProps, nextContext any)
	UNSAFE_ComponentWillUpdate       func(nextProps, nextState, nextContext any)

	// Sub is the sub method of a context provider's instance (subscribes a consumer).
	Sub func(c *Component)

	// Internal state (dist names in brackets).
	VNode               *VNode          // _vnode (__v)
	Dirty               bool            // _dirty (__d)
	Force               bool            // _force (__e)
	NextState           any             // _nextState (__s)
	RenderCallbacks     []any           // _renderCallbacks (__h): functions, and preact/hooks' layout effects
	StateCallbacks      []any           // _stateCallbacks (_sb)
	ParentDom           Node            // _parentDom (__P)
	GlobalContext       *jsvalue.Object // _globalContext (__n)
	PendingError        *Component      // _pendingError (__E)
	ProcessingException *Component      // _processingException (__)

	// Hooks is __hooks (__H), preact/hooks' state of this component; HasScuFromHooks is _hasScuFromHooks (__f).
	Hooks           *HooksState
	HasScuFromHooks bool

	// preact/compat's Suspense machinery: _childDidSuspend (__c, on Suspense.prototype), _suspended (__a, on
	// SuspenseList.prototype), _onResolve (__R), _unmounted (__z), _originalParentDom (__O).
	ChildDidSuspend   func(promise any, suspendingVNode *VNode)
	Suspended         func(vnode *VNode) func(unsuspend func())
	OnResolve         func()
	Unmounted         bool
	OriginalParentDom Node

	// Own holds other own properties an entry point gives an instance (such as preact/compat's Suspense and
	// SuspenseList state), by their dist names.
	Own map[string]any
}

// SetState is this.setState(update, callback): update is an *Object of state to merge, a function of
// (state, props) returning one, or null.
func (c *Component) SetState(update any, callback ...any) {
	var cb any = jsvalue.Undefined{}
	if len(callback) > 0 {
		cb = callback[0]
	}
	ComponentPrototype.SetState(c, update, cb)
}

// ForceUpdate is this.forceUpdate(callback).
func (c *Component) ForceUpdate(callback ...any) {
	var cb any = jsvalue.Undefined{}
	if len(callback) > 0 {
		cb = callback[0]
	}
	ComponentPrototype.ForceUpdate(c, cb)
}

// ComponentPrototype holds the methods of Component.prototype that entry points replace or add: preact/debug
// wraps setState and forceUpdate; preact/compat defines componentWillMount, componentWillReceiveProps and
// componentWillUpdate as accessors that read the UNSAFE_ aliases (CompatAliases) and sets isReactComponent.
var ComponentPrototype = struct {
	SetState         func(c *Component, update, callback any)
	ForceUpdate      func(c *Component, callback any)
	CompatAliases    bool
	IsReactComponent any
}{}

func init() {
	ComponentPrototype.SetState = setState
	ComponentPrototype.ForceUpdate = forceUpdate
}

// componentWillMount reads this.componentWillMount (with preact/compat's accessor).
func (c *Component) componentWillMount() func() {
	if c.ComponentWillMount == nil && ComponentPrototype.CompatAliases {
		return c.UNSAFE_ComponentWillMount
	}
	return c.ComponentWillMount
}

func (c *Component) componentWillReceiveProps() func(nextProps, nextContext any) {
	if c.ComponentWillReceiveProps == nil && ComponentPrototype.CompatAliases {
		return c.UNSAFE_ComponentWillReceiveProps
	}
	return c.ComponentWillReceiveProps
}

// GetComponentWillUpdate reads this.componentWillUpdate (with preact/compat's accessor).
func (c *Component) GetComponentWillUpdate() func(nextProps, nextState, nextContext any) {
	if c.ComponentWillUpdate == nil && ComponentPrototype.CompatAliases {
		return c.UNSAFE_ComponentWillUpdate
	}
	return c.ComponentWillUpdate
}

// HooksState is a component's __hooks: the hook list (_list, __) and the effects waiting for a paint
// (_pendingEffects, __h).
type HooksState struct {
	List           []*HookState
	PendingEffects []*HookState
}

// HookState is one hook's slot, the object {} preact/hooks creates for it and fills with the fields its kind of
// hook uses (dist names in brackets). A nil field is undefined.
type HookState struct {
	Value       any        // _value (__): a reducer's [state, dispatch], a memo's value, an effect's callback
	NextValue   any        // _nextValue (__N): a reducer's pending [state, dispatch]
	PendingArgs any        // _pendingArgs (u)
	Args        any        // _args (__H)
	Cleanup     any        // _cleanup (__c on an effect's slot)
	Component   *Component // _component (__c on a reducer's slot)
	Reducer     any        // _reducer (t)
	Factory     any        // _factory (__h)
	Context     *Context   // _context (c)
}

// Func is a JavaScript function used as a component type, with the properties preact and its entry points read
// from functions. Fn is the function itself, in one of these shapes:
//
//	func(props *Object) any
//	func(props *Object, context any) any
//	func(this *Component, props *Object, context any) any
//	func(props any) any
//	func(props, context any) any
//	func(this *Component, props, context any) any
//	func() any
//
// or a value implementing ThisCaller. A bare Go func of one of these shapes is also a component (one with no
// properties). Function identity matters to preact (a vnode's type is compared with ==), so define components
// once and reuse them.
type Func struct {
	// Name is fn.name.
	Name string
	// DisplayName is fn.displayName ("" reads as undefined).
	DisplayName string
	// DefaultProps is fn.defaultProps (nil is undefined).
	DefaultProps any
	// ContextType is fn.contextType.
	ContextType *Context
	Fn          any

	// Forwarded is _forwarded (__f), set by preact/compat's memo, forwardRef and lazy.
	Forwarded bool
	// Type is memo's Memoed.type (the wrapped component); RenderFn is forwardRef's Forwarded.render.
	Type, RenderFn any
	// Typeof is $$typeof (forwardRef's Symbol.for('react.forward_ref')); nil when absent.
	Typeof any
	// IsReactComponent is prototype.isReactComponent (memo, forwardRef).
	IsReactComponent bool
	// PropTypes is fn.propTypes (read by preact/debug).
	PropTypes *jsvalue.Object
	// Statics holds any other own properties, by name.
	Statics map[string]any
}

// JSTypeOf reports "function".
func (*Func) JSTypeOf() string { return "function" }

// CallJS calls the function with no `this`.
func (f *Func) CallJS(args ...any) any { return callFunction(f.Fn, nil, args...) }

// ThisCaller is a function that receives `this` (a function component's instance).
type ThisCaller interface {
	CallThis(this any, args ...any) any
}

// Class is a JavaScript class used as a component type: a subclass of Component (or of Extends). Construct is
// the constructor body; preact has run the superclass constructors (Component's sets this.Props and
// this.Context) before it. Methods are set on `this` there: the Render field and the lifecycle methods.
type Class struct {
	Name        string
	DisplayName string
	// Extends is the superclass; nil is Component.
	Extends   *Class
	Construct func(this *Component, props, context any)
	// The static properties (inherited from Extends, as JavaScript classes inherit statics).
	ContextType              *Context
	DefaultProps             any
	GetDerivedStateFromProps func(props, state any) any
	GetDerivedStateFromError func(err any) any
	PropTypes                *jsvalue.Object
	// BaseConstructor makes this.constructor of an instance read Component, as for classes whose prototype is
	// `new Component()` without a constructor property (preact/compat's Suspense, SuspenseList, PureComponent).
	BaseConstructor bool
	// NoBaseInit marks a constructor that does not run BaseComponent's (this.props and this.context stay unset until
	// preact sets them): preact/compat's Suspense and SuspenseList.
	NoBaseInit bool
}

// JSTypeOf reports "function".
func (*Class) JSTypeOf() string { return "function" }

func (c *Class) contextType() *Context {
	for k := c; k != nil; k = k.Extends {
		if k.ContextType != nil {
			return k.ContextType
		}
	}
	return nil
}

func (c *Class) defaultProps() any {
	for k := c; k != nil; k = k.Extends {
		if k.DefaultProps != nil {
			return k.DefaultProps
		}
	}
	return nil
}

func (c *Class) gdsfp() func(props, state any) any {
	for k := c; k != nil; k = k.Extends {
		if k.GetDerivedStateFromProps != nil {
			return k.GetDerivedStateFromProps
		}
	}
	return nil
}

// GetDerivedStateFromErrorOf returns the class's (or an ancestor's) static getDerivedStateFromError.
func (c *Class) GetDerivedStateFromErrorOf() func(err any) any {
	for k := c; k != nil; k = k.Extends {
		if k.GetDerivedStateFromError != nil {
			return k.GetDerivedStateFromError
		}
	}
	return nil
}

// DisplayNameOf is the class's displayName (inherited, as a static).
func (c *Class) DisplayNameOf() string {
	for k := c; k != nil; k = k.Extends {
		if k.DisplayName != "" {
			return k.DisplayName
		}
	}
	return ""
}

// construct runs `new C(props, context)` on a fresh instance.
func (c *Class) construct(this *Component, props, context any) {
	if c.Extends != nil {
		c.Extends.construct(this, props, context)
	} else if !c.NoBaseInit {
		// BaseComponent(props, context)
		this.Props = props
		this.Context = context
	}
	if c.Construct != nil {
		c.Construct(this, props, context)
	}
}

// ComponentClass is preact's Component (BaseComponent) as a component type.
var ComponentClass = &Class{Name: "b"} // BaseComponent, named b in the dist build

// New is `new C(props, context)`: a new instance of class c.
func (c *Class) New(props, context any) *Component {
	// an instance has no state and no _nextState until its constructor or preact sets them
	this := &Component{State: jsvalue.Undefined{}, NextState: jsvalue.Undefined{}}
	this.Render = defaultRender(this)
	if c.BaseConstructor {
		this.Constructor = ComponentClass
	} else {
		this.Constructor = c
	}
	c.construct(this, props, context)
	return this
}

// defaultRender is BaseComponent.prototype.render = Fragment: it returns props.children.
func defaultRender(this *Component) func(props, state, context any) any {
	return func(props, state, context any) any { return js.Get(props, "children") }
}

// Ref is a ref object ({current}), as createRef and useRef return.
type Ref struct{ Current any }

// CreateRef is createRef().
func CreateRef() *Ref { return &Ref{Current: nil} }

// typeDefaultProps is type.defaultProps for a component type (nil when absent).
func typeDefaultProps(t any) any {
	switch x := t.(type) {
	case *Func:
		if x != nil {
			return x.DefaultProps
		}
	case *Class:
		if x != nil {
			return x.defaultProps()
		}
	}
	return nil
}

// contextTypeOf is newType.contextType.
func contextTypeOf(t any) *Context {
	switch x := t.(type) {
	case *Func:
		return x.ContextType
	case *Class:
		return x.contextType()
	}
	return nil
}

// isClassComponent is 'prototype' in newType && newType.prototype.render.
func isClassComponent(t any) bool {
	_, ok := t.(*Class)
	return ok
}

// callFunction calls a function component (or any function) with `this` and args.
func callFunction(fn any, this *Component, args ...any) any {
	arg := func(i int) any {
		if i < len(args) {
			return args[i]
		}
		return jsvalue.Undefined{}
	}
	switch f := fn.(type) {
	case func(props *Object) any:
		p, _ := arg(0).(*Object)
		return f(p)
	case func(props *Object, context any) any:
		p, _ := arg(0).(*Object)
		return f(p, arg(1))
	case func(this *Component, props *Object, context any) any:
		p, _ := arg(0).(*Object)
		return f(this, p, arg(1))
	case func(props any) any:
		return f(arg(0))
	case func(props, context any) any:
		return f(arg(0), arg(1))
	case func(this *Component, props, context any) any:
		return f(this, arg(0), arg(1))
	case func() any:
		return f()
	case ThisCaller:
		var t any = jsvalue.Undefined{}
		if this != nil {
			t = this
		}
		return f.CallThis(t, args...)
	case *Func:
		return callFunction(f.Fn, this, args...)
	case *Context:
		return f.render(this, arg(0))
	}
	return js.Call(fn, "this.constructor", args...)
}
