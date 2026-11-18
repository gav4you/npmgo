// Copyright (c) 2015-present Jason Miller. MIT License; see LICENSE.
// Written for the Go port by the npmgo contributors: the host environment preact runs in (the DOM, the global
// document, the scheduling functions), which JavaScript provides as globals.

package preact

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// HostObject is the property protocol preact uses on host objects (DOM nodes, style declarations, events):
// JavaScript's obj[name], obj[name] = value and `name in obj`. Set may panic, as a throwing setter throws.
// Reads of DOM properties return JavaScript values in the jsvalue model: nodes are Node values, strings
// strings, numbers float64, null nil and undefined jsvalue.Undefined{}.
type HostObject interface {
	Get(name string) any
	Set(name string, value any)
	Has(name string) bool
}

// Node is a DOM node as preact uses it: the properties it reads and writes by name (parentNode, nextSibling,
// firstChild, childNodes, nodeType, localName, namespaceURI, data, attributes, innerHTML, style, value,
// checked, content, and the properties preact keeps on nodes: __k for the rendered tree of a container, l for
// the event listeners) and the methods it calls. A method a host object does not have panics with the
// TypeError JavaScript would throw ("... is not a function").
type Node interface {
	HostObject
	// InsertBefore is parent.insertBefore(node, child); a nil child appends.
	InsertBefore(node, child Node)
	RemoveChild(child Node)
	AppendChild(child Node)
	SetAttribute(name string, value any)
	RemoveAttribute(name string)
	AddEventListener(typ string, listener *Listener, capture bool)
	RemoveEventListener(typ string, listener *Listener, capture bool)
}

// StyleDeclaration is a node's style object (a CSSStyleDeclaration): cssText and the style properties are set
// through Set; custom properties (--x) through SetProperty.
type StyleDeclaration interface {
	HostObject
	SetProperty(name string, value any)
}

// Document is the global document: preact creates the DOM nodes it renders through it.
type Document interface {
	HostObject
	CreateTextNode(data any) Node
	// CreateElementNS is createElementNS(namespaceURI, qualifiedName, options); preact passes the vnode's type
	// as the name and its props as the options when they have an `is` property.
	CreateElementNS(namespaceURI, qualifiedName, options any) Node
	CreateElement(localName any) Node
}

// CurrentDocument is the global `document` (nil: undefined, so rendering throws "document is not defined").
var CurrentDocument Document

// document returns the global document or throws JavaScript's ReferenceError.
func document() Document {
	if CurrentDocument == nil || jsvalue.IsNull(CurrentDocument) {
		panic(&ReferenceError{Message: "document is not defined"})
	}
	return CurrentDocument
}

// ReferenceError is a JavaScript ReferenceError.
type ReferenceError struct{ Message string }

func (e *ReferenceError) Error() string { return e.Message }

// Listener is an event listener function preact registers with addEventListener (its two event proxies, for
// the bubbling and the capture phase). A host calls HandleEvent with the node the listener was added to (the
// event's currentTarget, JavaScript's `this`).
type Listener struct {
	capture bool
}

// HandleEvent calls the listener: preact's proxy, which calls the component's handler for the event's type
// (after options.event) and returns its result.
func (l *Listener) HandleEvent(this any, event any) any {
	return eventProxyCall(l.capture, this, event)
}

// Capture reports whether this is the capture-phase proxy.
func (l *Listener) Capture() bool { return l.capture }

// Host is the JavaScript environment preact schedules work on: the microtask queue (preact queues its
// re-renders with Promise.prototype.then) and the timers (setTimeout / clearTimeout, which preact/hooks uses to
// run effects after a frame; a delay below 1 ms runs after 1 ms, as in Node and browsers).
type Host interface {
	QueueMicrotask(fn func())
	SetTimeout(fn func(), ms int64) any
	ClearTimeout(timer any)
}

// AnimationFrameHost is a Host with requestAnimationFrame / cancelAnimationFrame (browsers have them; Node
// does not).
type AnimationFrameHost interface {
	RequestAnimationFrame(fn func()) any
	CancelAnimationFrame(id any)
}

// RejectionTracker is a Host that reports promise rejections nothing handles (Node's 'unhandledRejection'):
// preact's default render debounce is a promise reaction, so an exception escaping a re-render rejects a promise
// nobody handles.
type RejectionTracker interface {
	UnhandledRejection(reason any)
}

// CurrentHost is the host preact schedules on. It must be set before anything is scheduled (a setState,
// forceUpdate or effect); with none set, scheduling panics.
var CurrentHost Host

func host() Host {
	if CurrentHost == nil {
		panic("preact: no CurrentHost set (the microtask queue and timers preact schedules on)")
	}
	return CurrentHost
}

// deferRender is preact's default debounce, Promise.prototype.then.bind(Promise.resolve()): cb runs in a
// microtask, and an exception it throws rejects the promise then() returned, which nothing handles.
func deferRender(cb func()) {
	h := host()
	h.QueueMicrotask(func() {
		defer func() {
			if r := recover(); r != nil {
				if t, ok := h.(RejectionTracker); ok {
					t.UnhandledRejection(Caught(r))
					return
				}
				panic(r)
			}
		}()
		cb()
	})
}

// nodeOf converts a property value read from a host object to a Node (nil when it is not one).
func nodeOf(v any) Node {
	n, _ := v.(Node)
	if n != nil && jsvalue.IsNull(n) {
		return nil
	}
	return n
}

// getNode reads a node-valued property (parentNode, nextSibling, firstChild) of a node.
func getNode(n any, name string) Node { return nodeOf(js.Get(n, name)) }

// childNodesOf is slice.call(dom.childNodes): a new array of the node's children.
func childNodesOf(n any) []Node {
	list := js.Get(n, "childNodes")
	out := []Node{}
	switch x := list.(type) {
	case []Node:
		out = append(out, x...)
		return out
	}
	for _, it := range itemsOf(list) {
		out = append(out, nodeOf(it))
	}
	return out
}

// itemsOf returns the elements of an array-like value (an array, or an object with length and indices).
func itemsOf(v any) []any {
	if jsvalue.IsArray(v) {
		return jsvalue.Items(v)
	}
	if jsvalue.IsNullish(v) || !js.IsObject(v) {
		return nil
	}
	n := int(jsvalue.ToNumber(js.Get(v, "length")))
	out := make([]any, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, js.Get(v, js.Number(float64(i))))
	}
	return out
}
