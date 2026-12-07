// Copyright (c) Felix Böhm. BSD-2-Clause License (see LICENSE).
// Translated to Go by the npmgo contributors from domhandler 5.0.3 (lib/node.js and lib/esm/node.js).

package domhandler

import (
	"strconv"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/pkgs/domelementtype"
)

// Node is an instance of one of the node classes (Node, DataNode, Text, Comment, ProcessingInstruction,
// NodeWithChildren, CDATA, Document, Element): its own properties in order, read and assigned as JavaScript does
// (Get, Set, Keys), with the classes' accessors (parentNode, previousSibling, nextSibling, nodeValue, firstChild,
// lastChild, childNodes, nodeType, tagName, attributes) and the method cloneNode.
type Node struct {
	class string
	props *jsvalue.Object
}

// Class is the node's class: "Text", "Element", ...
func (n *Node) Class() string { return n.class }

// JSConstructorName is the class's name.
func (n *Node) JSConstructorName() string { return n.class }

// Keys lists the own enumerable keys (Object.keys).
func (n *Node) Keys() []string { return n.props.Keys() }

// HasOwnProperty is Object.prototype.hasOwnProperty.call(node, key).
func (n *Node) HasOwnProperty(key string) bool { return n.props.Has(key) }

// Has is the `in` operator: an own property, an accessor or method of the node's class, or Object.prototype's.
func (n *Node) Has(key string) bool {
	if n.props.Has(key) {
		return true
	}
	if _, ok := n.accessor(key); ok {
		return true
	}
	return key == "cloneNode" || js.ObjectPrototypeNames[key]
}

// is reports whether the node's class is class or extends it.
func (n *Node) is(class string) bool {
	switch class {
	case "Node":
		return true
	case "DataNode":
		return n.class == "DataNode" || n.class == "Text" || n.class == "Comment" || n.class == "ProcessingInstruction"
	case "NodeWithChildren":
		return n.class == "NodeWithChildren" || n.class == "CDATA" || n.class == "Document" || n.class == "Element"
	}
	return n.class == class
}

// accessor is the getter of an accessor property of the node's class (and whether it has one): its value.
func (n *Node) accessor(key string) (func() any, bool) {
	switch key {
	case "parentNode":
		return func() any { return n.props.Get("parent") }, true
	case "previousSibling":
		return func() any { return n.props.Get("prev") }, true
	case "nextSibling":
		return func() any { return n.props.Get("next") }, true
	}
	if n.is("DataNode") && key == "nodeValue" {
		return func() any { return n.props.Get("data") }, true
	}
	if n.is("NodeWithChildren") {
		switch key {
		case "firstChild":
			return func() any {
				if v := get(n.props.Get("children"), "0"); !jsvalue.IsNullish(v) {
					return v
				}
				return nil
			}, true
		case "lastChild":
			return func() any {
				children := n.props.Get("children")
				if jsop.Greater(get(children, "length"), 0.0) {
					return get(children, jsvalue.ToString(sub(get(children, "length"), 1)))
				}
				return nil
			}, true
		case "childNodes":
			return func() any { return n.props.Get("children") }, true
		}
	}
	if key == "nodeType" {
		switch n.class {
		case "Text":
			return func() any { return 3.0 }, true
		case "Comment":
			return func() any { return 8.0 }, true
		case "ProcessingInstruction", "Element":
			return func() any { return 1.0 }, true
		case "CDATA":
			return func() any { return 4.0 }, true
		case "Document":
			return func() any { return 9.0 }, true
		}
	}
	if n.class == "Element" {
		switch key {
		case "tagName":
			return func() any { return n.props.Get("name") }, true
		case "attributes":
			return n.attributes, true
		}
	}
	return nil, false
}

// setter is the property an accessor with a setter assigns ("" for none: an accessor with a getter only, or none).
func (n *Node) setter(key string) (string, bool) {
	switch key {
	case "parentNode":
		return "parent", true
	case "previousSibling":
		return "prev", true
	case "nextSibling":
		return "next", true
	}
	if n.is("DataNode") && key == "nodeValue" {
		return "data", true
	}
	if n.is("NodeWithChildren") && key == "childNodes" {
		return "children", true
	}
	if n.class == "Element" && key == "tagName" {
		return "name", true
	}
	_, getterOnly := n.accessor(key)
	return "", getterOnly
}

// cloneNodeMethod is Node.prototype.cloneNode as a function value.
var cloneNodeMethod *jsfunc.Func

func init() {
	cloneNodeMethod = jsfunc.New("cloneNode", 0, func(this any, args ...any) any {
		n, ok := this.(*Node)
		if !ok {
			panic(&Error{Message: "domhandler: Node.prototype.cloneNode called on another value is not modelled"})
		}
		return n.CloneNode(args...)
	})
}

// Get reads property key: an own property, an accessor of the node's class, the method cloneNode, or what every
// object inherits.
func (n *Node) Get(key string) any {
	if v, ok := n.props.Lookup(key); ok {
		return v
	}
	if g, ok := n.accessor(key); ok {
		return g()
	}
	if key == "cloneNode" {
		return cloneNodeMethod
	}
	if js.ObjectPrototypeNames[key] {
		return js.Get(jsvalue.NewObject(), key)
	}
	return jsvalue.Undefined{}
}

// Set is the assignment node[key] = value of strict code: an accessor's setter assigns its property, an accessor
// without a setter throws V8's TypeError, any other key is an own property.
func (n *Node) Set(key string, value any) {
	if !n.props.Has(key) {
		if prop, ok := n.setter(key); ok {
			if prop == "" {
				panic(js.TypeError("Cannot set property " + key + " of #<" + n.class + "> which has only a getter"))
			}
			n.props.Set(prop, value)
			return
		}
	}
	n.props.Put(key, value)
}

// attributes is the Element's attributes getter: {name, value, namespace, prefix} of each key of attribs.
func (n *Node) attributes() any {
	out := jsvalue.NewArray()
	for _, name := range objectKeys(n.Get("attribs")) {
		value := get(n.Get("attribs"), name)
		var namespace, prefix any = jsvalue.Undefined{}, jsvalue.Undefined{}
		if a := n.Get("x-attribsNamespace"); !jsvalue.IsNullish(a) {
			namespace = get(a, name)
		}
		if a := n.Get("x-attribsPrefix"); !jsvalue.IsNullish(a) {
			prefix = get(a, name)
		}
		out.Push(jsvalue.NewObject(
			"name", name,
			"value", value,
			"namespace", namespace,
			"prefix", prefix,
		))
	}
	return out
}

func newNode(class string) *Node {
	n := &Node{class: class, props: jsvalue.NewObject()}
	n.props.Set("parent", nil)
	n.props.Set("prev", nil)
	n.props.Set("next", nil)
	n.props.Set("startIndex", nil)
	n.props.Set("endIndex", nil)
	return n
}

// NewNode is new Node(): a node with parent, prev, next, startIndex and endIndex null.
func NewNode() *Node { return newNode("Node") }

func newDataNode(class string, data any) *Node {
	n := newNode(class)
	n.props.Set("data", data)
	return n
}

// NewDataNode is new DataNode(data).
func NewDataNode(data any) *Node { return newDataNode("DataNode", data) }

// NewText is new Text(data).
func NewText(data any) *Node {
	n := newDataNode("Text", data)
	n.props.Set("type", domelementtype.ElementType.Get("Text"))
	return n
}

// NewComment is new Comment(data).
func NewComment(data any) *Node {
	n := newDataNode("Comment", data)
	n.props.Set("type", domelementtype.ElementType.Get("Comment"))
	return n
}

// NewProcessingInstruction is new ProcessingInstruction(name, data).
func NewProcessingInstruction(name, data any) *Node {
	n := newDataNode("ProcessingInstruction", data)
	n.props.Set("name", name)
	n.props.Set("type", domelementtype.ElementType.Get("Directive"))
	return n
}

func newNodeWithChildren(class string, children any) *Node {
	n := newNode(class)
	n.props.Set("children", children)
	return n
}

// NewNodeWithChildren is new NodeWithChildren(children).
func NewNodeWithChildren(children any) *Node {
	return newNodeWithChildren("NodeWithChildren", children)
}

// NewCDATA is new CDATA(children).
func NewCDATA(children any) *Node {
	n := newNodeWithChildren("CDATA", children)
	n.props.Set("type", domelementtype.ElementType.Get("CDATA"))
	return n
}

// NewDocument is new Document(children).
func NewDocument(children any) *Node {
	n := newNodeWithChildren("Document", children)
	n.props.Set("type", domelementtype.ElementType.Get("Root"))
	return n
}

// NewElement is new Element(name, attribs, children = [], type = script, style or tag by name).
func NewElement(name, attribs any, rest ...any) *Node {
	var children any = jsvalue.NewArray()
	if len(rest) > 0 && !jsvalue.IsUndefined(rest[0]) {
		children = rest[0]
	}
	var typ any
	if len(rest) > 1 && !jsvalue.IsUndefined(rest[1]) {
		typ = rest[1]
	} else if js.Same(name, "script") {
		typ = domelementtype.ElementType.Get("Script")
	} else if js.Same(name, "style") {
		typ = domelementtype.ElementType.Get("Style")
	} else {
		typ = domelementtype.ElementType.Get("Tag")
	}
	n := newNodeWithChildren("Element", children)
	n.props.Set("name", name)
	n.props.Set("attribs", attribs)
	n.props.Set("type", typ)
	return n
}

// IsTag is isTag(node): domelementtype's isTag.
func IsTag(node any) bool { return domelementtype.IsTag(node) }

func typeIs(node any, name string) bool {
	return js.Same(get(node, "type"), domelementtype.ElementType.Get(name))
}

// IsCDATA is isCDATA(node): whether node.type is CDATA.
func IsCDATA(node any) bool { return typeIs(node, "CDATA") }

// IsText is isText(node).
func IsText(node any) bool { return typeIs(node, "Text") }

// IsComment is isComment(node).
func IsComment(node any) bool { return typeIs(node, "Comment") }

// IsDirective is isDirective(node).
func IsDirective(node any) bool { return typeIs(node, "Directive") }

// IsDocument is isDocument(node).
func IsDocument(node any) bool { return typeIs(node, "Root") }

// HasChildren is hasChildren(node): Object.prototype.hasOwnProperty.call(node, "children").
func HasChildren(node any) bool { return hasOwnProperty(node, "children") }

// CloneNode is the method node.cloneNode(recursive = false).
func (n *Node) CloneNode(recursive ...any) any { return CloneNode(n, recursive...) }

// CloneNode is cloneNode(node, recursive = false) of the require build, which copies attribs with Object.assign
// (an own __proto__ key of attribs is assigned, which sets the copy's prototype and makes no property).
func CloneNode(node any, recursive ...any) any { return cloneNode(node, arg(recursive, 0), false) }

// CloneNodeImport is cloneNode of the import build, which copies attribs with an object spread (an own __proto__ key
// of attribs becomes an own property of the copy).
func CloneNodeImport(node any, recursive ...any) any { return cloneNode(node, arg(recursive, 0), true) }

// copyObject is __assign({}, v) of the require build (Object.assign) or {...v} of the import build.
func copyObject(v any, spread bool) *jsvalue.Object {
	out := jsvalue.NewObject()
	switch x := v.(type) {
	case jsvalue.Undefined, nil, bool, jsvalue.Symbol:
		return out
	case string:
		for i := 0; i < jsvalue.Len16(x); i++ {
			out.Set(strconv.Itoa(i), get(x, strconv.Itoa(i)))
		}
		return out
	case *jsvalue.Object:
		if x == nil {
			return out
		}
		for _, k := range x.Keys() {
			if spread {
				out.Set(k, x.Get(k))
			} else {
				out.Put(k, x.Get(k))
			}
		}
		for _, s := range x.SymbolKeys() {
			out.SetSymbol(s, x.GetSymbol(s))
		}
		return out
	}
	if jsvalue.IsNumber(v) || jsvalue.IsNull(v) {
		return out
	}
	if jsvalue.IsArray(v) {
		for i, item := range jsvalue.Items(v) {
			out.Set(strconv.Itoa(i), item)
		}
		return out
	}
	if h, ok := v.(interface {
		OwnPropertyKeys() []string
		HasOwnProperty(key string) bool
	}); ok {
		for _, k := range h.OwnPropertyKeys() {
			if h.HasOwnProperty(k) {
				if spread {
					out.Set(k, get(v, k))
				} else {
					out.Put(k, get(v, k))
				}
			}
		}
		return out
	}
	panic(&Error{Message: "domhandler: the copy of a value of this kind is not modelled"})
}

func cloneNode(node, recursive any, spread bool) any {
	if jsvalue.IsUndefined(recursive) {
		recursive = false
	}
	var result any
	if IsText(node) {
		result = NewText(get(node, "data"))
	} else if IsComment(node) {
		result = NewComment(get(node, "data"))
	} else if IsTag(node) {
		var children any = jsvalue.NewArray()
		if jsvalue.Truthy(recursive) {
			children = cloneChildren(get(node, "children"), spread)
		}
		clone := NewElement(get(node, "name"), copyObject(get(node, "attribs"), spread), children)
		forEach(children, func(child any) { set(child, "parent", clone) })
		if !jsvalue.IsNullish(get(node, "namespace")) {
			set(clone, "namespace", get(node, "namespace"))
		}
		if jsvalue.Truthy(get(node, "x-attribsNamespace")) {
			set(clone, "x-attribsNamespace", copyObject(get(node, "x-attribsNamespace"), spread))
		}
		if jsvalue.Truthy(get(node, "x-attribsPrefix")) {
			set(clone, "x-attribsPrefix", copyObject(get(node, "x-attribsPrefix"), spread))
		}
		result = clone
	} else if IsCDATA(node) {
		var children any = jsvalue.NewArray()
		if jsvalue.Truthy(recursive) {
			children = cloneChildren(get(node, "children"), spread)
		}
		clone := NewCDATA(children)
		forEach(children, func(child any) { set(child, "parent", clone) })
		result = clone
	} else if IsDocument(node) {
		var children any = jsvalue.NewArray()
		if jsvalue.Truthy(recursive) {
			children = cloneChildren(get(node, "children"), spread)
		}
		clone := NewDocument(children)
		forEach(children, func(child any) { set(child, "parent", clone) })
		if jsvalue.Truthy(get(node, "x-mode")) {
			set(clone, "x-mode", get(node, "x-mode"))
		}
		result = clone
	} else if IsDirective(node) {
		instruction := NewProcessingInstruction(get(node, "name"), get(node, "data"))
		if !jsvalue.IsNullish(get(node, "x-name")) {
			set(instruction, "x-name", get(node, "x-name"))
			set(instruction, "x-publicId", get(node, "x-publicId"))
			set(instruction, "x-systemId", get(node, "x-systemId"))
		}
		result = instruction
	} else {
		panic(&Error{Message: "Not implemented yet: " + jsvalue.ToString(get(node, "type"))})
	}
	set(result, "startIndex", get(node, "startIndex"))
	set(result, "endIndex", get(node, "endIndex"))
	if !jsvalue.IsNullish(get(node, "sourceCodeLocation")) {
		set(result, "sourceCodeLocation", get(node, "sourceCodeLocation"))
	}
	return result
}

// cloneChildren is cloneChildren(childs): childs.map(child => cloneNode(child, true)), linked by prev and next.
func cloneChildren(childs any, spread bool) any {
	if !jsvalue.IsArray(childs) {
		if jsvalue.IsNullish(childs) {
			panic(js.ReadError(childs, "map"))
		}
		if js.IsFunction(get(childs, "map")) {
			panic(&Error{Message: "domhandler: a map method of the children's own is not modelled"})
		}
		panic(js.NotAFunction("childs.map"))
	}
	items := []any{}
	for _, child := range jsvalue.Items(childs) {
		items = append(items, cloneNode(child, true, spread))
	}
	for i := 1; i < len(items); i++ {
		set(items[i], "prev", items[i-1])
		set(items[i-1], "next", items[i])
	}
	return jsvalue.NewArray(items...)
}

// forEach is children.forEach(f) of an array.
func forEach(children any, f func(child any)) {
	for _, c := range jsvalue.Items(children) {
		f(c)
	}
}
