// Copyright (c) 2015-present Jason Miller. MIT License; see LICENSE.
// Translated to Go by the npmgo contributors from preact 10.28.4, src/create-context.js (the behaviour of
// dist/preact.js).

package preact

import (
	"strconv"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// contextId counts the contexts created (the i of create-context.js).
var contextId int

// Context is what createContext returns: the context's Provider component (Context.Provider is the context
// itself; its function is named l in preact's minified build), with its Consumer.
type Context struct {
	// ID is _id (__c): "__cC" and a counter.
	ID string
	// DefaultValue is _defaultValue (__).
	DefaultValue any
	// Provider is Context.Provider (also _contextRef, __l): the context itself.
	Provider *Context
	// Consumer is Context.Consumer: a function component rendering props.children(value), whose contextType
	// is the context.
	Consumer *Func
	// DisplayName is Context.displayName ("" reads as undefined).
	DisplayName string
	// DefaultProps is Context.defaultProps, if a program sets one.
	DefaultProps any
}

// JSTypeOf reports "function".
func (*Context) JSTypeOf() string { return "function" }

// CreateContext is createContext(defaultValue).
func CreateContext(defaultValue any) *Context {
	ctx := &Context{ID: "__cC" + strconv.Itoa(contextId), DefaultValue: defaultValue}
	contextId++

	ctx.Consumer = &Func{
		Fn: func(props, contextValue any) any {
			return js.Call(js.Get(props, "children"), "n.children", contextValue)
		},
		ContextType: ctx,
	}

	// we could also get rid of _contextRef entirely
	ctx.Provider = ctx

	return ctx
}

// render is the Provider function: on its first render it makes its instance a provider (getChildContext,
// componentWillUnmount, shouldComponentUpdate and sub), and it renders its children.
func (ctx *Context) render(this *Component, props any) any {
	if this.GetChildContext == nil {
		subs := &componentSet{}
		c := &jsvalue.Object{}
		c.Put(ctx.ID, this)

		this.GetChildContext = func() any { return c }

		this.ComponentWillUnmount = func() {
			subs = nil
		}

		this.ShouldComponentUpdate = func(nextProps, nextState, nextContext any) any {
			if !js.Loose(js.Get(this.Props, "value"), js.Get(nextProps, "value")) {
				if subs == nil {
					panic(js.ReadError(nil, "forEach"))
				}
				for _, sub := range subs.items() {
					sub.Force = true
					enqueueRender(sub)
				}
			}
			return jsvalue.Undefined{}
		}

		this.Sub = func(s *Component) {
			subs.add(s)
			old := s.ComponentWillUnmount
			s.ComponentWillUnmount = func() {
				if subs != nil {
					subs.remove(s)
				}
				if old != nil {
					old()
				}
			}
		}
	}

	return js.Get(props, "children")
}

// componentSet is a Set of components (insertion order).
type componentSet struct {
	list []*Component
}

func (s *componentSet) add(c *Component) {
	if s == nil {
		panic(js.ReadError(nil, "add"))
	}
	for _, x := range s.list {
		if x == c {
			return
		}
	}
	s.list = append(s.list, c)
}

func (s *componentSet) remove(c *Component) {
	for i, x := range s.list {
		if x == c {
			s.list = append(s.list[:i:i], s.list[i+1:]...)
			return
		}
	}
}

// items is a snapshot of the set for forEach (a Set visits members added during the iteration too; nothing
// is added to a provider's set while it notifies them).
func (s *componentSet) items() []*Component { return append([]*Component(nil), s.list...) }
