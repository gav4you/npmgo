// Copyright (c) 2015-present Jason Miller. MIT License; see LICENSE.
// Translated to Go by the npmgo contributors from preact 10.28.4, src/clone-element.js (the behaviour of
// dist/preact.js).

package preact

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// CloneElement is cloneElement(vnode, props, ...children): a new vnode with vnode's type, its props merged with
// props (an undefined value takes the type's default prop, when the type has defaultProps), and the given
// children replacing props.children. The key and ref are props' when truthy, otherwise vnode's.
func CloneElement(vnode any, props any, children ...any) *VNode {
	normalizedProps := js.Assign(&jsvalue.Object{}, js.Get(vnode, "props"))
	vtype := js.Get(vnode, "type")
	var key, ref any = jsvalue.Undefined{}, jsvalue.Undefined{}

	var defaultProps any = jsvalue.Undefined{}
	if js.Truthy(vtype) {
		if dp := propOfType(vtype, "defaultProps"); js.Truthy(dp) {
			defaultProps = dp
		}
	}

	for _, i := range js.ForIn(props) {
		switch {
		case i == "key":
			key = js.Get(props, i)
		case i == "ref":
			ref = js.Get(props, i)
		case jsvalue.IsUndefined(js.Get(props, i)) && !jsvalue.IsNullish(defaultProps):
			normalizedProps.Put(i, js.Get(defaultProps, i))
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

	if !js.Truthy(key) {
		key = js.Get(vnode, "key")
	}
	if !js.Truthy(ref) {
		ref = js.Get(vnode, "ref")
	}
	return createVNode(vtype, normalizedProps, key, ref, nil)
}

// propOfType reads a property of a component type (type.defaultProps and so on); a string type reads a String
// property (undefined for these names).
func propOfType(t any, name string) any {
	switch x := t.(type) {
	case *Func:
		switch name {
		case "defaultProps":
			if x.DefaultProps == nil {
				return jsvalue.Undefined{}
			}
			return x.DefaultProps
		case "displayName":
			if x.DisplayName == "" {
				return jsvalue.Undefined{}
			}
			return x.DisplayName
		case "name":
			return x.Name
		case "contextType":
			if x.ContextType == nil {
				return jsvalue.Undefined{}
			}
			return x.ContextType
		case "$$typeof":
			if x.Typeof == nil {
				return jsvalue.Undefined{}
			}
			return x.Typeof
		case "render":
			if x.RenderFn == nil {
				return jsvalue.Undefined{}
			}
			return x.RenderFn
		case "type":
			if x.Type == nil {
				return jsvalue.Undefined{}
			}
			return x.Type
		case "__f":
			if !x.Forwarded {
				return jsvalue.Undefined{}
			}
			return true
		case "propTypes":
			if x.PropTypes == nil {
				return jsvalue.Undefined{}
			}
			return x.PropTypes
		}
		if v, ok := x.Statics[name]; ok {
			return v
		}
		return jsvalue.Undefined{}
	case *Class:
		switch name {
		case "defaultProps":
			if dp := x.defaultProps(); dp != nil {
				return dp
			}
			return jsvalue.Undefined{}
		case "displayName":
			if d := x.DisplayNameOf(); d != "" {
				return d
			}
			return jsvalue.Undefined{}
		case "name":
			return x.Name
		case "contextType":
			if ct := x.contextType(); ct != nil {
				return ct
			}
			return jsvalue.Undefined{}
		case "propTypes":
			for k := x; k != nil; k = k.Extends {
				if k.PropTypes != nil {
					return k.PropTypes
				}
			}
			return jsvalue.Undefined{}
		}
		return jsvalue.Undefined{}
	case *Context:
		switch name {
		case "displayName":
			if x.DisplayName == "" {
				return jsvalue.Undefined{}
			}
			return x.DisplayName
		case "name":
			return "l"
		}
		return jsvalue.Undefined{}
	}
	if js.IsFunction(t) && !jsvalue.IsNull(t) {
		// another function: its name (a value that knows it), and any properties it holds
		if name == "name" {
			if n, ok := t.(interface{ JSName() string }); ok {
				return n.JSName()
			}
			return ""
		}
		if v, ok := GetFuncProp(t, name); ok {
			return v
		}
		return jsvalue.Undefined{}
	}
	return js.Get(t, name)
}

// PropOfType reads a property of a component type (displayName, name, defaultProps, ...), as JavaScript reads
// a function's property; other values are read as objects.
func PropOfType(t any, name string) any { return propOfType(t, name) }

// Set is the assignment f[name] = value on a function component: its displayName, defaultProps, contextType and
// propTypes, and any other property.
func (f *Func) Set(name string, value any) {
	switch name {
	case "displayName":
		f.DisplayName = jsvalue.ToString(value)
		if jsvalue.IsNullish(value) {
			f.DisplayName = ""
		}
	case "defaultProps":
		f.DefaultProps = value
		if jsvalue.IsUndefined(value) {
			f.DefaultProps = nil
		}
	case "contextType":
		f.ContextType, _ = value.(*Context)
	case "propTypes":
		f.PropTypes, _ = value.(*jsvalue.Object)
	default:
		SetFuncProp(f, name, value)
	}
}

// Get is f[name].
func (f *Func) Get(name string) any { return propOfType(f, name) }

// Set is the assignment c[name] = value on a class: its static displayName, defaultProps, contextType and
// propTypes.
func (c *Class) Set(name string, value any) {
	switch name {
	case "displayName":
		c.DisplayName = jsvalue.ToString(value)
		if jsvalue.IsNullish(value) {
			c.DisplayName = ""
		}
	case "defaultProps":
		c.DefaultProps = value
		if jsvalue.IsUndefined(value) {
			c.DefaultProps = nil
		}
	case "contextType":
		c.ContextType, _ = value.(*Context)
	case "propTypes":
		c.PropTypes, _ = value.(*jsvalue.Object)
	}
}

// Get is c[name].
func (c *Class) Get(name string) any { return propOfType(c, name) }
