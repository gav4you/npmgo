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
			return CallMethod(js.Get(props, "children"), props, "n.children", contextValue)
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
				subs.forEach(func(sub *Component) {
					sub.Force = true
					enqueueRender(sub)
				})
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

// componentSet is a Set of components: its members in insertion order, visited by forEach as a JavaScript Set
// visits them while it changes.
type componentSet struct {
	list    []*Component // a nil entry is a member deleted during a walk
	walking int          // the forEach calls in progress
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
			if s.walking > 0 {
				s.list[i] = nil
			} else {
				s.list = append(s.list[:i:i], s.list[i+1:]...)
			}
			return
		}
	}
}

// forEach is Set.prototype.forEach: it visits the members in insertion order, those added during the walk
// included (a consumer mounted by a re-render that a synchronous options.debounceRendering runs at once), and
// not those deleted before their turn.
func (s *componentSet) forEach(f func(*Component)) {
	s.walking++
	defer func() {
		if s.walking--; s.walking == 0 {
			live := s.list[:0:0]
			for _, c := range s.list {
				if c != nil {
					live = append(live, c)
				}
			}
			s.list = live
		}
	}()
	for i := 0; i < len(s.list); i++ {
		if c := s.list[i]; c != nil {
			f(c)
		}
	}
}
