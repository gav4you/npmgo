// Copyright (c) 2014 Arnout Kazemier. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from eventemitter3 5.0.4 (index.js, index.mjs).

// Package eventemitter3 is a Go translation of the npm package eventemitter3@5.0.4
// (https://github.com/primus/eventemitter3): an EventEmitter molded against Node's. The original copyright notice and
// MIT license are preserved in LICENSE.
//
// The package's "." entry point has two builds: index.js (the "require" condition) and index.mjs (the "import"
// condition), which re-exports index.js's EventEmitter as its default and named export. Both are this package. (The
// dist/ files are browser bundles that no entry point names.)
//
// The module is the EventEmitter constructor: New is `new EventEmitter()` (a call without new throws in the original,
// which Go has no form for). Its prefixed property is false: every engine Node runs on has Object.create(null), whose
// objects have no __proto__ (Prefixed). The events are kept as the properties of such an object, _events, under the key
// of their name (ToPropertyKey: a symbol, or the string of any other value; an object's string is the model's, see
// internal/js), in JavaScript's order of keys: names that are array indices first, in numeric order, then the other
// strings in the order they were added, then the symbols. A listener is any function value (a Go func, a *jsfunc.Func,
// or any value internal/js calls a function); it is called with its context as this when it takes one (internal/jsop's
// ThisCaller), and with exactly the arguments emit was given after the name.
//
// The methods are the prototype's, called on an emitter; a call with another this (by .call) has no Go form.
package eventemitter3

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// TypeError is JavaScript's TypeError, which On, Once and AddListener panic with for a listener that is no function.
type TypeError = jsvalue.TypeError

// Prefixed is EventEmitter.prefixed: false, as no prefix is put before the names of the events.
const Prefixed = false

// EE is the representation of a single event listener: its function, the context it is called with, and whether it is
// a one-time listener.
type EE struct {
	Fn      any
	Context any
	Once    bool
}

// list is an array of listeners, which emit keeps while it calls them (a listener added during the calls goes into it
// but is not called, and a listener removed is still called: removal makes a new array).
type list struct{ items []*EE }

// EventEmitter is an emitter: its _events and _eventsCount.
type EventEmitter struct {
	events      *jsvalue.Object
	eventsCount int
}

// New is `new EventEmitter()`.
func New() *EventEmitter {
	return &EventEmitter{events: jsvalue.NewObject(), eventsCount: 0}
}

// key is ToPropertyKey(event): a symbol, or the string of any other value.
func key(event any) any {
	if s, ok := event.(jsvalue.Symbol); ok {
		return s
	}
	return jsvalue.ToString(event)
}

// get is this._events[evt]: nil where there is none.
func (e *EventEmitter) get(evt any) any {
	var v any
	var ok bool
	if s, isSymbol := evt.(jsvalue.Symbol); isSymbol {
		v, ok = e.events.LookupSymbol(s)
	} else {
		v, ok = e.events.Lookup(evt.(string))
	}
	if !ok {
		return nil
	}
	return v
}

// put is this._events[evt] = v.
func (e *EventEmitter) put(evt any, v any) {
	if s, isSymbol := evt.(jsvalue.Symbol); isSymbol {
		e.events.SetSymbol(s, v)
		return
	}
	e.events.Set(evt.(string), v)
}

// Events lists the emitter's _events: each name's key (a string or a jsvalue.Symbol) in order, with its listener (an
// *EE) or listeners (a []*EE, a copy of the array).
func (e *EventEmitter) Events() (keys []any, values []any) {
	for _, k := range e.events.Keys() {
		keys = append(keys, k)
		values = append(values, export(e.events.Get(k)))
	}
	for _, s := range e.events.SymbolKeys() {
		keys = append(keys, s)
		values = append(values, export(e.events.GetSymbol(s)))
	}
	return keys, values
}

func export(v any) any {
	if l, ok := v.(*list); ok {
		return append([]*EE(nil), l.items...)
	}
	return v
}

// EventsCount is the emitter's _eventsCount: the number of names it has listeners for.
func (e *EventEmitter) EventsCount() int { return e.eventsCount }

// addListener adds a listener for a given event.
func addListener(emitter *EventEmitter, event any, fn any, context any, once bool) *EventEmitter {
	if !js.IsFunction(fn) {
		panic(&TypeError{Message: "The listener must be a function"})
	}

	ctx := context
	if !jsvalue.Truthy(ctx) {
		ctx = emitter
	}
	listener := &EE{Fn: fn, Context: ctx, Once: once}
	evt := key(event)

	switch current := emitter.get(evt).(type) {
	case nil:
		emitter.put(evt, listener)
		emitter.eventsCount++
	case *list:
		current.items = append(current.items, listener)
	case *EE:
		emitter.put(evt, &list{items: []*EE{current, listener}})
	}

	return emitter
}

// clearEvent clears an event by name.
func clearEvent(emitter *EventEmitter, evt any) {
	emitter.eventsCount--
	if emitter.eventsCount == 0 {
		emitter.events = jsvalue.NewObject()
	} else if s, ok := evt.(jsvalue.Symbol); ok {
		emitter.events.DeleteSymbol(s)
	} else {
		emitter.events.Delete(evt.(string))
	}
}

// EventNames is eventNames(): the names of the events that have listeners (as property keys: strings and symbols).
func (e *EventEmitter) EventNames() []any {
	names := []any{}

	if e.eventsCount == 0 {
		return names
	}

	for _, name := range e.events.Keys() {
		names = append(names, name)
	}

	for _, s := range e.events.SymbolKeys() {
		names = append(names, s)
	}
	return names
}

// Listeners is listeners(event): the functions of the listeners of an event.
func (e *EventEmitter) Listeners(event any) []any {
	switch handlers := e.get(key(event)).(type) {
	case *EE:
		return []any{handlers.Fn}
	case *list:
		ee := make([]any, len(handlers.items))
		for i, h := range handlers.items {
			ee[i] = h.Fn
		}
		return ee
	}
	return []any{}
}

// ListenerCount is listenerCount(event): the number of listeners of an event.
func (e *EventEmitter) ListenerCount(event any) float64 {
	switch listeners := e.get(key(event)).(type) {
	case *EE:
		return 1
	case *list:
		return float64(len(listeners.items))
	}
	return 0
}

// Emit is emit(event, ...args): it calls each listener of the event (a one-time listener is removed first) with its
// context as this and args as its arguments, and reports whether the event had listeners.
func (e *EventEmitter) Emit(event any, args ...any) bool {
	evt := key(event)

	if e.get(evt) == nil {
		return false
	}

	switch listeners := e.get(evt).(type) {
	case *EE:
		if listeners.Once {
			e.RemoveListener(event, listeners.Fn, jsvalue.Undefined{}, true)
		}
		jsop.Call(listeners.Fn, listeners.Context, "listeners.fn.call", args...)
	case *list:
		length := len(listeners.items)
		for i := 0; i < length; i++ {
			if listeners.items[i].Once {
				e.RemoveListener(event, listeners.items[i].Fn, jsvalue.Undefined{}, true)
			}
			jsop.Call(listeners.items[i].Fn, listeners.items[i].Context, "listeners[i].fn.call", args...)
		}
	}

	return true
}

// On is on(event, fn, context): it adds a listener of the event, called with context as this (the emitter when context
// is falsy), and returns the emitter.
func (e *EventEmitter) On(event any, fn any, context ...any) *EventEmitter {
	return addListener(e, event, fn, arg(context, 0), false)
}

// AddListener is addListener, the same function as On.
func (e *EventEmitter) AddListener(event any, fn any, context ...any) *EventEmitter {
	return e.On(event, fn, context...)
}

// Once is once(event, fn, context): On for a one-time listener.
func (e *EventEmitter) Once(event any, fn any, context ...any) *EventEmitter {
	return addListener(e, event, fn, arg(context, 0), true)
}

func arg(args []any, i int) any {
	if i < len(args) {
		return args[i]
	}
	return jsvalue.Undefined{}
}

// RemoveListener is removeListener(event, fn, context, once) (args are fn, context and once): it removes the listeners
// of the event, all of them when fn is falsy, otherwise those of fn, and of these only those whose context is context
// when context is truthy, and only one-time listeners when once is truthy. It returns the emitter.
func (e *EventEmitter) RemoveListener(event any, args ...any) *EventEmitter {
	fn, context, once := arg(args, 0), arg(args, 1), arg(args, 2)
	evt := key(event)

	if e.get(evt) == nil {
		return e
	}
	if !jsvalue.Truthy(fn) {
		clearEvent(e, evt)
		return e
	}

	switch listeners := e.get(evt).(type) {
	case *EE:
		if js.Same(listeners.Fn, fn) &&
			(!jsvalue.Truthy(once) || listeners.Once) &&
			(!jsvalue.Truthy(context) || js.Same(listeners.Context, context)) {
			clearEvent(e, evt)
		}
	case *list:
		events := []*EE{}
		for i := 0; i < len(listeners.items); i++ {
			if !js.Same(listeners.items[i].Fn, fn) ||
				(jsvalue.Truthy(once) && !listeners.items[i].Once) ||
				(jsvalue.Truthy(context) && !js.Same(listeners.items[i].Context, context)) {
				events = append(events, listeners.items[i])
			}
		}

		// Reset the array, or remove it completely if we have no more listeners.
		if len(events) > 0 {
			if len(events) == 1 {
				e.put(evt, events[0])
			} else {
				e.put(evt, &list{items: events})
			}
		} else {
			clearEvent(e, evt)
		}
	}

	return e
}

// Off is off, the same function as RemoveListener.
func (e *EventEmitter) Off(event any, args ...any) *EventEmitter {
	return e.RemoveListener(event, args...)
}

// RemoveAllListeners is removeAllListeners(event): it removes the listeners of the event when event is truthy, of
// every event otherwise, and returns the emitter.
func (e *EventEmitter) RemoveAllListeners(event ...any) *EventEmitter {
	if ev := arg(event, 0); jsvalue.Truthy(ev) {
		evt := key(ev)
		if e.get(evt) != nil {
			clearEvent(e, evt)
		}
	} else {
		e.events = jsvalue.NewObject()
		e.eventsCount = 0
	}

	return e
}
