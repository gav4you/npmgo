// Copyright (c) 2015-present Jason Miller. MIT License; see LICENSE.
// Translated to Go by the npmgo contributors from preact 10.28.4, src/create-element.js (the behaviour of
// dist/preact.js).

package preact

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// vnodeId is the counter that gives each new vnode its _original.
var vnodeId float64

// CreateElement is createElement(type, props, ...children) (also exported as h): a virtual node. key and ref
// are taken out of props; with one child argument props.children is that child, with more it is an array of
// them, and with none it is left unset. A component type's defaultProps fill props that are undefined.
func CreateElement(typ any, props any, children ...any) *VNode {
	normalizedProps := &jsvalue.Object{}
	var key, ref any = jsvalue.Undefined{}, jsvalue.Undefined{}
	for _, i := range js.ForIn(props) {
		switch i {
		case "key":
			key = js.Get(props, i)
		case "ref":
			ref = js.Get(props, i)
		default:
			normalizedProps.Put(i, js.Get(props, i))
		}
	}

	if len(children) > 0 {
		if len(children) > 1 {
			normalizedProps.Put("children", append([]any(nil), children...))
		} else {
			normalizedProps.Put("children", children[0])
		}
	}

	// If a Component VNode, check for and apply defaultProps
	// Note: type may be undefined in development, must never error here.
	if js.IsFunction(typ) {
		if dp := typeDefaultProps(typ); !jsvalue.IsNullish(dp) {
			for _, i := range js.ForIn(dp) {
				if jsvalue.IsUndefined(js.Get(normalizedProps, i)) {
					normalizedProps.Put(i, js.Get(dp, i))
				}
			}
		}
	}

	return createVNode(typ, normalizedProps, key, ref, nil)
}

// H is createElement under its other export name, h.
func H(typ any, props any, children ...any) *VNode { return CreateElement(typ, props, children...) }

// createVNode makes a vnode (preact's internal factory). original is nil (null) for a new vnode, which gets
// the next id and goes through options.vnode, or the _original of the vnode it copies.
func createVNode(typ, props, key, ref, original any) *VNode {
	// V8 seems to be better at detecting type shapes if the object is allocated from the same call site
	// Do not inline into createElement and coerceToVNode!
	vnode := &VNode{
		Type:      typ,
		Props:     props,
		Key:       key,
		Ref:       ref,
		Children:  nil,
		Parent:    nil,
		Depth:     0,
		Dom:       nil,
		Component: nil,
		Index:     -1,
		Flags:     0,
	}
	if jsvalue.IsNullish(original) {
		vnodeId++
		vnode.Original = vnodeId
	} else {
		vnode.Original = original
	}

	// Only invoke the vnode hook if this was *not* a direct copy:
	if jsvalue.IsNullish(original) && Options.Vnode != nil {
		Options.Vnode(vnode)
	}

	return vnode
}

// NewVNode is preact/jsx-runtime's vnode constructor: a vnode with all of createVNode's fields and the given
// _original, without calling options.vnode. It is exported for preact's other entry points.
func NewVNode(typ, props, key, ref, original any) *VNode {
	return &VNode{Type: typ, Props: props, Key: key, Ref: ref, Original: original, Index: -1}
}

// Fragment is Fragment: a component that renders its children. (The function is named m in preact's
// minified build.)
var Fragment = &Func{Name: "m", Fn: func(props any) any { return js.Get(props, "children") }}

// IsValidElement is isValidElement(vnode): vnode != null && vnode.constructor === undefined.
func IsValidElement(vnode any) bool {
	if jsvalue.IsNullish(vnode) {
		return false
	}
	return jsvalue.IsUndefined(constructorOf(vnode))
}

// constructorOf is v.constructor for a non-null value.
func constructorOf(v any) any {
	switch x := v.(type) {
	case *VNode:
		if x.foreign != nil {
			return constructorOf(x.foreign)
		}
		return jsvalue.Undefined{}
	case *jsvalue.Object:
		if c, ok := x.Lookup("constructor"); ok {
			return c
		}
		return objectConstructor
	case string:
		return stringConstructor
	}
	switch js.TypeOf(v) {
	case "number":
		return numberConstructor
	case "boolean":
		return booleanConstructor
	case "symbol":
		return symbolConstructor
	case "bigint":
		return bigintConstructor
	case "function":
		return functionConstructor
	}
	if jsvalue.IsArray(v) {
		return arrayConstructor
	}
	return objectConstructor
}

// The built-in constructors a value's constructor property can read.
var (
	objectConstructor   = &js.Builtin{Name: "Object"}
	stringConstructor   = &js.Builtin{Name: "String"}
	numberConstructor   = &js.Builtin{Name: "Number"}
	booleanConstructor  = &js.Builtin{Name: "Boolean"}
	symbolConstructor   = &js.Builtin{Name: "Symbol"}
	bigintConstructor   = &js.Builtin{Name: "BigInt"}
	functionConstructor = &js.Builtin{Name: "Function"}
	arrayConstructor    = &js.Builtin{Name: "Array"}
)
