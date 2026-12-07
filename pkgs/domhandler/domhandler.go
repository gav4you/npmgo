// Copyright (c) Felix Böhm. BSD-2-Clause License (see LICENSE).
// Translated to Go by the npmgo contributors from domhandler 5.0.3 (lib/index.js and lib/esm/index.js).

// Package domhandler is a Go translation of the npm package domhandler@5.0.3 (https://github.com/fb55/domhandler):
// htmlparser2's handler that builds a DOM of nodes from a parser's events, and the node classes of that DOM. The
// original copyright notice and BSD-2-Clause license are preserved in LICENSE. Its one dependency, domelementtype
// 2.3.0, is pkgs/domelementtype.
//
// The package has a require build (lib/index.js, ES5 functions) and an import build (lib/esm/index.js, classes), the
// same code but for one thing, which the parity tests check by running both on the same programs: cloneNode copies an
// element's attribs (and x-attribsNamespace and x-attribsPrefix) with Object.assign in the require build and with an
// object spread in the import build, which differ for an own __proto__ key. CloneNode (and a node's method) is the
// require build's; CloneNodeImport the import build's. (Calling a class without new, which the builds answer with
// different TypeErrors, has no Go form.)
//
// A node (*Node) and a handler (*DomHandler) are JavaScript objects of their classes: their own properties are held in
// order and are read and assigned as JavaScript reads and assigns them, so that the handler works on whatever values
// a program puts there (a parser of its own, options of any kind, nodes it changed), with V8's errors. The handler's
// methods are Go methods; the options a handler is made without are the module's one defaultOpts object, as in the
// original. handleCallback throws an error that is no callback's to handle: a value that is no Go error is thrown as
// a *Thrown.
package domhandler

import (
	"math/big"
	"strconv"
	"unicode/utf16"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/pkgs/domelementtype"
)

type (
	// TypeError is JavaScript's TypeError, which the functions panic with where V8 throws one.
	TypeError = jsvalue.TypeError
	// Error is JavaScript's Error ("Not implemented yet"), and the *jsvalue.Error the functions panic with for what
	// they do not model.
	Error = jsvalue.Error
)

// Thrown is a value that handleCallback throws (the error given to onerror) that is no Go error.
type Thrown struct{ Value any }

func (t *Thrown) Error() string { return "thrown: " + jsvalue.String(t.Value) }

// get is v[key].
func get(v any, key string) any { return jsop.Get(v, key) }

// set is the assignment v[key] = value of strict code.
func set(v any, key string, value any) {
	switch x := v.(type) {
	case *Node:
		if x != nil {
			x.Set(key, value)
			return
		}
	case *DomHandler:
		if x != nil {
			x.Set(key, value)
			return
		}
	case *jsvalue.Object:
		if x != nil {
			x.Put(key, value)
			return
		}
	case *jsvalue.Array:
		if x != nil {
			if n, ok := jsvalue.ArrayIndex(key); ok && int(n) < x.Len() {
				x.SetAt(int(n), value)
				return
			}
		}
	case interface{ Set(string, any) }:
		if !jsvalue.IsNull(v) {
			x.Set(key, value)
			return
		}
	}
	if jsvalue.IsNullish(v) {
		panic(js.SetError(v, key))
	}
	if js.IsObject(v) {
		panic(&Error{Message: "domhandler: an assignment to a value of this kind is not modelled"})
	}
	panic(js.TypeError("Cannot create property '" + key + "' on " + js.TypeOf(v) + " '" + js.Describe(v) + "'"))
}

func arg(args []any, i int) any {
	if i < len(args) {
		return args[i]
	}
	return jsvalue.Undefined{}
}

// sub is a - b of a value and a number.
func sub(a any, b float64) float64 {
	if x, ok := a.(*big.Int); ok && x != nil {
		panic(js.TypeError("Cannot mix BigInt and other types, use explicit conversions"))
	}
	return jsvalue.ToNumber(a) - b
}

// objectKeys is Object.keys(v): V8's TypeError for null and undefined.
func objectKeys(v any) []string {
	switch x := v.(type) {
	case jsvalue.Undefined, nil:
		panic(js.TypeError("Cannot convert undefined or null to object"))
	case string:
		out := []string{}
		for i := range utf16.Encode([]rune(x)) {
			out = append(out, strconv.Itoa(i))
		}
		return out
	case *jsvalue.Object:
		if x != nil {
			return x.Keys()
		}
	case interface {
		OwnPropertyKeys() []string
		HasOwnProperty(key string) bool
	}:
		out := []string{}
		for _, k := range x.OwnPropertyKeys() {
			if x.HasOwnProperty(k) {
				out = append(out, k)
			}
		}
		return out
	case interface{ Keys() []string }:
		if !jsvalue.IsNull(v) {
			return x.Keys()
		}
	}
	if jsvalue.IsNull(v) {
		panic(js.TypeError("Cannot convert undefined or null to object"))
	}
	if jsvalue.IsArray(v) {
		out := []string{}
		for i := range jsvalue.Items(v) {
			out = append(out, strconv.Itoa(i))
		}
		return out
	}
	return []string{}
}

// hasOwnProperty is Object.prototype.hasOwnProperty.call(v, key).
func hasOwnProperty(v any, key string) bool {
	switch x := v.(type) {
	case jsvalue.Undefined, nil:
		panic(js.TypeError("Cannot convert undefined or null to object"))
	case *jsvalue.Object:
		if x != nil {
			return x.Has(key)
		}
	case interface{ HasOwnProperty(string) bool }:
		if !jsvalue.IsNull(v) {
			return x.HasOwnProperty(key)
		}
	}
	if jsvalue.IsNull(v) {
		panic(js.TypeError("Cannot convert undefined or null to object"))
	}
	for _, k := range objectKeys(v) {
		if k == key {
			return true
		}
	}
	return false
}

// defaultOpts is the module's default options, one object that every handler made without options shares.
var defaultOpts = jsvalue.NewObject(
	"withStartIndices", false,
	"withEndIndices", false,
	"xmlMode", false,
)

// DefaultOptions is the module's defaultOpts object.
func DefaultOptions() *jsvalue.Object { return defaultOpts }

// DomHandler is an instance of DomHandler.
type DomHandler struct{ props *jsvalue.Object }

// Get reads an own property, or undefined (the methods are Go methods).
func (h *DomHandler) Get(key string) any {
	if v, ok := h.props.Lookup(key); ok {
		return v
	}
	if js.ObjectPrototypeNames[key] {
		return js.Get(jsvalue.NewObject(), key)
	}
	return jsvalue.Undefined{}
}

// Set assigns an own property.
func (h *DomHandler) Set(key string, value any) { h.props.Put(key, value) }

// Keys lists the own enumerable keys.
func (h *DomHandler) Keys() []string { return h.props.Keys() }

// JSConstructorName is the class's name.
func (h *DomHandler) JSConstructorName() string { return "DomHandler" }

// NewDomHandler is new DomHandler(callback, options, elementCB): options may be given in callback's place, and
// elementCB in options' (a function).
func NewDomHandler(args ...any) *DomHandler {
	callback, options, elementCB := arg(args, 0), arg(args, 1), arg(args, 2)
	h := &DomHandler{props: jsvalue.NewObject()}
	/** The elements of the DOM */
	h.Set("dom", jsvalue.NewArray())
	/** The root element for the DOM */
	h.Set("root", NewDocument(h.Get("dom")))
	/** Indicated whether parsing has been completed. */
	h.Set("done", false)
	/** Stack of open tags. */
	h.Set("tagStack", jsvalue.NewArray(h.Get("root")))
	/** A data node that is still being written to. */
	h.Set("lastNode", nil)
	/** Reference to the parser instance. Used for location information. */
	h.Set("parser", nil)
	// Make it possible to skip arguments, for backwards-compatibility
	if js.TypeOf(options) == "function" {
		elementCB = options
		options = defaultOpts
	}
	if js.TypeOf(callback) == "object" {
		options = callback
		callback = jsvalue.Undefined{}
	}
	h.Set("callback", orNull(callback, nil))
	h.Set("options", orNull(options, defaultOpts))
	h.Set("elementCB", orNull(elementCB, nil))
	return h
}

// orNull is v ?? d.
func orNull(v, d any) any {
	if jsvalue.IsNullish(v) {
		return d
	}
	return v
}

// OnParserInit is onparserinit(parser).
func (h *DomHandler) OnParserInit(parser any) { h.Set("parser", parser) }

// OnReset is onreset(): the handler back to its starting state.
func (h *DomHandler) OnReset() {
	h.Set("dom", jsvalue.NewArray())
	h.Set("root", NewDocument(h.Get("dom")))
	h.Set("done", false)
	h.Set("tagStack", jsvalue.NewArray(h.Get("root")))
	h.Set("lastNode", nil)
	h.Set("parser", nil)
}

// OnEnd is onend(): parsing is done.
func (h *DomHandler) OnEnd() {
	if jsvalue.Truthy(h.Get("done")) {
		return
	}
	h.Set("done", true)
	h.Set("parser", nil)
	h.HandleCallback(nil)
}

// OnError is onerror(error).
func (h *DomHandler) OnError(err any) { h.HandleCallback(err) }

// pop is this.tagStack.pop().
func (h *DomHandler) pop() any {
	stack := h.Get("tagStack")
	if a, ok := stack.(*jsvalue.Array); ok && a != nil {
		if a.Len() == 0 {
			return jsvalue.Undefined{}
		}
		return a.Pop()
	}
	callMethod(stack, "pop", "this.tagStack.pop")
	return nil
}

// push is this.tagStack.push(v), or parent.children.push(v).
func push(list any, v any, expr string) {
	if a, ok := list.(*jsvalue.Array); ok && a != nil {
		a.Push(v)
		return
	}
	callMethod(list, "push", expr)
}

// callMethod panics as v.name() does for a value that is no array.
func callMethod(v any, name, expr string) {
	if jsvalue.IsNullish(v) {
		panic(js.ReadError(v, name))
	}
	if js.IsFunction(get(v, name)) {
		panic(&Error{Message: "domhandler: a " + name + " method of the value's own is not modelled"})
	}
	panic(js.NotAFunction(expr))
}

// OnCloseTag is onclosetag().
func (h *DomHandler) OnCloseTag() {
	h.Set("lastNode", nil)
	elem := h.pop()
	if jsvalue.Truthy(get(h.Get("options"), "withEndIndices")) {
		set(elem, "endIndex", get(h.Get("parser"), "endIndex"))
	}
	if jsvalue.Truthy(h.Get("elementCB")) {
		jsop.Call(h.Get("elementCB"), h, "this.elementCB", elem)
	}
}

// OnOpenTag is onopentag(name, attribs).
func (h *DomHandler) OnOpenTag(name, attribs any) {
	var typ any = jsvalue.Undefined{}
	if jsvalue.Truthy(get(h.Get("options"), "xmlMode")) {
		typ = domelementtype.ElementType.Get("Tag")
	}
	element := NewElement(name, attribs, jsvalue.Undefined{}, typ)
	h.addNode(element)
	push(h.Get("tagStack"), element, "this.tagStack.push")
}

// OnText is ontext(data).
func (h *DomHandler) OnText(data any) {
	lastNode := h.Get("lastNode")
	if jsvalue.Truthy(lastNode) && js.Same(get(lastNode, "type"), domelementtype.ElementType.Get("Text")) {
		set(lastNode, "data", jsop.Add(get(lastNode, "data"), data))
		if jsvalue.Truthy(get(h.Get("options"), "withEndIndices")) {
			set(lastNode, "endIndex", get(h.Get("parser"), "endIndex"))
		}
	} else {
		node := NewText(data)
		h.addNode(node)
		h.Set("lastNode", node)
	}
}

// OnComment is oncomment(data).
func (h *DomHandler) OnComment(data any) {
	if jsvalue.Truthy(h.Get("lastNode")) && js.Same(get(h.Get("lastNode"), "type"), domelementtype.ElementType.Get("Comment")) {
		set(h.Get("lastNode"), "data", jsop.Add(get(h.Get("lastNode"), "data"), data))
		return
	}
	node := NewComment(data)
	h.addNode(node)
	h.Set("lastNode", node)
}

// OnCommentEnd is oncommentend().
func (h *DomHandler) OnCommentEnd() { h.Set("lastNode", nil) }

// OnCDATAStart is oncdatastart().
func (h *DomHandler) OnCDATAStart() {
	text := NewText("")
	node := NewCDATA(jsvalue.NewArray(text))
	h.addNode(node)
	text.Set("parent", node)
	h.Set("lastNode", text)
}

// OnCDATAEnd is oncdataend().
func (h *DomHandler) OnCDATAEnd() { h.Set("lastNode", nil) }

// OnProcessingInstruction is onprocessinginstruction(name, data).
func (h *DomHandler) OnProcessingInstruction(name, data any) {
	node := NewProcessingInstruction(name, data)
	h.addNode(node)
}

// HandleCallback is handleCallback(error): the callback called with the error and the DOM, or, with no callback, the
// error thrown (a *Thrown for a value that is no Go error) where it is truthy.
func (h *DomHandler) HandleCallback(err any) {
	if js.IsFunction(h.Get("callback")) {
		jsop.Call(h.Get("callback"), h, "this.callback", err, h.Get("dom"))
	} else if jsvalue.Truthy(err) {
		if e, ok := err.(error); ok {
			panic(e)
		}
		panic(&Thrown{Value: err})
	}
}

// addNode is addNode(node): node added to the children of the open tag.
func (h *DomHandler) addNode(node any) {
	stack := h.Get("tagStack")
	parent := get(stack, jsvalue.ToString(sub(get(stack, "length"), 1)))
	previousSibling := get(get(parent, "children"), jsvalue.ToString(sub(get(get(parent, "children"), "length"), 1)))
	if jsvalue.Truthy(get(h.Get("options"), "withStartIndices")) {
		set(node, "startIndex", get(h.Get("parser"), "startIndex"))
	}
	if jsvalue.Truthy(get(h.Get("options"), "withEndIndices")) {
		set(node, "endIndex", get(h.Get("parser"), "endIndex"))
	}
	push(get(parent, "children"), node, "parent.children.push")
	if jsvalue.Truthy(previousSibling) {
		set(node, "prev", previousSibling)
		set(previousSibling, "next", node)
	}
	set(node, "parent", parent)
	h.Set("lastNode", nil)
}
