package preactspec

// The fake DOM the preact parity cases render into: the Go twin of parity/preact_dom.cjs, which documents it.
// Both implement the property schema of parity/preact/dom.json and record the same trace lines.

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsnum"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/pkgs/preact"
)

const xhtml = "http://www.w3.org/1999/xhtml"

var recordedGets = map[string]bool{"value": true, "checked": true, "innerHTML": true, "data": true}

// Schema is parity/preact/dom.json.
type Schema struct {
	Node          []string                     `json:"node"`
	CharacterData []string                     `json:"characterData"`
	Element       []string                     `json:"element"`
	Events        []string                     `json:"events"`
	HTML          map[string]string            `json:"html"`
	Other         map[string]string            `json:"other"`
	Tags          map[string]map[string]string `json:"tags"`

	nodeSet, charSet, elemSet, eventSet map[string]bool
}

var (
	schemaOnce sync.Once
	schemaVal  *Schema
	schemaErr  error
)

// LoadSchema reads the DOM schema from path (once).
func LoadSchema(path string) (*Schema, error) {
	schemaOnce.Do(func() {
		data, err := os.ReadFile(path)
		if err != nil {
			schemaErr = err
			return
		}
		s := &Schema{}
		if err := json.Unmarshal(data, s); err != nil {
			schemaErr = err
			return
		}
		set := func(list []string) map[string]bool {
			m := map[string]bool{}
			for _, x := range list {
				m[x] = true
			}
			return m
		}
		s.nodeSet, s.charSet, s.elemSet, s.eventSet = set(s.Node), set(s.CharacterData), set(s.Element), set(s.Events)
		schemaVal = s
	})
	return schemaVal, schemaErr
}

// DOMException is a DOMException thrown by the fake DOM.
type DOMException struct{ Name, Message string }

func (e *DOMException) Error() string { return e.Name + ": " + e.Message }

func domError(name, message string) *DOMException { return &DOMException{name, message} }

// DOM is one document.
type DOM struct {
	schema       *Schema
	rec          func(string)
	enc          func(any) string
	encErr       func(any) string
	nextID       int
	listenerIDs  map[*preact.Listener]string
	nextListener int
	doc          *Document
	html, body   *Node
}

type attr struct{ name, value string }

// Node is a node of the fake DOM; it implements preact.Node.
type Node struct {
	dom       *DOM
	id        int
	kind      string // element, text, comment, fragment
	parent    *Node
	children  []*Node
	expando   map[string]any
	listeners []*listenerEntry
	// element
	ns        any
	localName string
	attrs     []attr
	style     [][2]string
	html      *string
	state     map[string]any
	content   *Node
	styleObj  *Style
	// text and comment
	data string
}

type listenerEntry struct {
	typ     string
	fn      *preact.Listener
	capture bool
	removed bool
}

func newDOM(schema *Schema, rec func(string), enc func(any) string, encErr func(any) string) *DOM {
	d := &DOM{schema: schema, rec: rec, enc: enc, encErr: encErr, listenerIDs: map[*preact.Listener]string{}, nextListener: 1}
	d.doc = &Document{dom: d, expando: map[string]any{}}
	d.nextID = 1
	d.html = d.makeElement(xhtml, "html")
	d.body = d.makeElement(xhtml, "body")
	d.insertBefore(d.html, d.body, nil)
	return d
}

func (d *DOM) str(v any) string { return jsvalue.ToString(v) }

func ref(n *Node) string {
	if n == nil {
		return "null"
	}
	return "#" + strconv.Itoa(n.id)
}

func (d *DOM) lid(l *preact.Listener) string {
	if id, ok := d.listenerIDs[l]; ok {
		return id
	}
	id := "L" + strconv.Itoa(d.nextListener)
	d.nextListener++
	d.listenerIDs[l] = id
	return id
}

// The JavaScript twin's expression has no u flag: it sees an astral character as two surrogates, both in range.
var validNameRe = regexp.MustCompile(`^[A-Za-z_:\x{0080}-\x{10FFFF}][A-Za-z0-9_:.\-\x{0080}-\x{10FFFF}]*$`)

func validName(s string) bool { return validNameRe.MatchString(s) }

func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			b[i] = c + 32
		}
	}
	return string(b)
}

func (n *Node) isHTML() bool {
	s, ok := n.ns.(string)
	return ok && s == xhtml
}

func (d *DOM) make(kind string) *Node {
	n := &Node{dom: d, id: d.nextID, kind: kind, expando: map[string]any{}}
	d.nextID++
	return n
}

func (d *DOM) makeElement(ns any, name string) *Node {
	n := d.make("element")
	n.ns, n.localName, n.state = ns, name, map[string]any{}
	n.styleObj = &Style{n: n}
	if n.isHTML() && name == "template" {
		n.content = d.make("fragment")
	}
	return n
}

func nodeType(n *Node) float64 {
	switch n.kind {
	case "element":
		return 1
	case "text":
		return 3
	case "comment":
		return 8
	case "fragment":
		return 11
	}
	return 0
}

func px(n *Node) any {
	if n == nil {
		return nil
	}
	return n
}

// --- schema properties

func (n *Node) propKind(name string) (string, bool) {
	if n.kind != "element" {
		return "", false
	}
	s := n.dom.schema
	if n.isHTML() {
		if tag, ok := s.Tags[n.localName]; ok {
			if k, ok := tag[name]; ok {
				return k, true
			}
		}
		if k, ok := s.HTML[name]; ok {
			return k, true
		}
	} else if k, ok := s.Other[name]; ok {
		return k, true
	}
	if s.eventSet[name] {
		return "handler", true
	}
	return "", false
}

func (n *Node) attrIndex(name string) int {
	for i, a := range n.attrs {
		if a.name == name {
			return i
		}
	}
	return -1
}

func (n *Node) getAttr(name string) (string, bool) {
	if i := n.attrIndex(name); i >= 0 {
		return n.attrs[i].value, true
	}
	return "", false
}

func (n *Node) putAttr(name, value string) {
	if i := n.attrIndex(name); i >= 0 {
		n.attrs[i].value = value
	} else {
		n.attrs = append(n.attrs, attr{name, value})
	}
	if name == "style" {
		n.style = parseCSS(value)
	}
}

func (n *Node) dropAttr(name string) {
	if i := n.attrIndex(name); i >= 0 {
		n.attrs = append(n.attrs[:i:i], n.attrs[i+1:]...)
	}
	if name == "style" {
		n.style = nil
	}
}

var intAttrRe = regexp.MustCompile(`^[\t\n\v\f\r \x{00A0}\x{1680}\x{2000}-\x{200A}\x{2028}\x{2029}\x{202F}\x{205F}\x{3000}\x{FEFF}]*([+-]?[0-9]+)`)

func intAttr(s string, has bool, def float64) float64 {
	if !has {
		return def
	}
	m := intAttrRe.FindStringSubmatch(s)
	if m == nil {
		return def
	}
	return jsnum.Number(m[1])
}

func toLong(v any) float64 {
	x := jsvalue.ToNumber(v)
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return 0
	}
	return float64(jsnum.ToInt32(math.Trunc(x)))
}

var floatRe = regexp.MustCompile(`^[\t\n\v\f\r \x{00A0}\x{1680}\x{2000}-\x{200A}\x{2028}\x{2029}\x{202F}\x{205F}\x{3000}\x{FEFF}]*([+-]?(Infinity|[0-9]+\.?[0-9]*([eE][+-]?[0-9]+)?|\.[0-9]+([eE][+-]?[0-9]+)?))`)

// parseFloat is the global parseFloat.
func parseFloat(s string) float64 {
	m := floatRe.FindStringSubmatch(s)
	if m == nil {
		return math.NaN()
	}
	t := m[1]
	switch t {
	case "Infinity", "+Infinity":
		return math.Inf(1)
	case "-Infinity":
		return math.Inf(-1)
	}
	f, err := strconv.ParseFloat(t, 64)
	if err != nil {
		return jsnum.Number(t)
	}
	return f
}

func splitKind(kind string) (k, a, b string) {
	parts := strings.SplitN(kind, ":", 3)
	k = parts[0]
	if len(parts) > 1 {
		a = parts[1]
	}
	if len(parts) > 2 {
		b = parts[2]
	}
	return
}

func (n *Node) readKind(kind string) any {
	k, a, b := splitKind(kind)
	switch k {
	case "str":
		v, ok := n.getAttr(a)
		if !ok {
			return ""
		}
		return v
	case "bool":
		_, ok := n.getAttr(a)
		return ok
	case "num":
		v, ok := n.getAttr(a)
		return intAttr(v, ok, jsnum.Number(b))
	case "value":
		if v, ok := n.state["value"]; ok {
			return v
		}
		if n.localName == "input" {
			if v, ok := n.getAttr("value"); ok {
				return v
			}
		}
		return ""
	case "checked":
		if v, ok := n.state["checked"]; ok {
			return v
		}
		_, ok := n.getAttr("checked")
		return ok
	case "selected":
		if v, ok := n.state["selected"]; ok {
			return v
		}
		_, ok := n.getAttr("selected")
		return ok
	case "fvalue":
		if v, ok := n.state["value"]; ok {
			return v
		}
		v, ok := n.getAttr("value")
		x := math.NaN()
		if ok {
			x = parseFloat(v)
		}
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return 0.0
		}
		return x
	case "size":
		if v, ok := n.state["size"]; ok {
			return v
		}
		v, ok := n.getAttr("size")
		return intAttr(v, ok, 20)
	case "ro":
		return nil
	case "content":
		return px(n.content)
	case "bprop":
		if v, ok := n.state[kind]; ok {
			return v
		}
		return a == "true"
	case "sprop":
		if v, ok := n.state[kind]; ok {
			return v
		}
		return a
	case "handler":
		return nil
	}
	panic("bad kind " + kind)
}

func (n *Node) writeKind(name, kind string, v any) string {
	k, a, _ := splitKind(kind)
	str := n.dom.str
	switch k {
	case "str":
		n.putAttr(a, str(v))
		return ""
	case "bool":
		if jsvalue.Truthy(v) {
			n.putAttr(a, "")
		} else {
			n.dropAttr(a)
		}
		return ""
	case "num":
		n.putAttr(a, jsnum.String(toLong(v)))
		return ""
	case "value":
		if jsvalue.IsNullish(v) {
			n.state["value"] = ""
		} else {
			n.state["value"] = str(v)
		}
		return ""
	case "checked", "selected":
		n.state[k] = jsvalue.Truthy(v)
		return ""
	case "fvalue":
		x := jsvalue.ToNumber(v)
		if math.IsNaN(x) || math.IsInf(x, 0) {
			panic(&jsvalue.TypeError{Message: "Failed to set the 'value' property on '" + a + "': The provided double value is non-finite."})
		}
		n.state["value"] = x
		return ""
	case "size":
		x := jsvalue.ToNumber(v)
		var u uint32
		if !math.IsNaN(x) && !math.IsInf(x, 0) {
			u = jsnum.ToUint32(math.Trunc(x))
		}
		if u == 0 {
			panic(domError("IndexSizeError", "Failed to set the 'size' property on '"+a+"': The value provided is 0, which is an invalid size."))
		}
		n.state["size"] = float64(u)
		return ""
	case "ro", "content":
		return " (ignored)"
	case "bprop":
		n.state[kind] = jsvalue.Truthy(v)
		return ""
	case "sprop":
		n.state[kind] = str(v)
		return ""
	case "handler":
		n.state[kind+name] = v
		return ""
	}
	panic("bad kind " + kind)
}

// --- style declarations

var upperRe = regexp.MustCompile(`[A-Z]`)
var vendorRe = regexp.MustCompile(`^(webkit|moz|ms|o)-`)

func kebab(name string) string {
	s := upperRe.ReplaceAllStringFunc(name, func(c string) string { return "-" + strings.ToLower(c) })
	if vendorRe.MatchString(s) {
		s = "-" + s
	}
	return s
}

// jsTrim is String.prototype.trim.
func jsTrim(s string) string { return jsvalue.Trim(s) }

func parseCSS(text string) [][2]string {
	var out [][2]string
	for _, part := range strings.Split(text, ";") {
		i := strings.Index(part, ":")
		if i < 0 {
			continue
		}
		name := jsTrim(part[:i])
		value := jsTrim(part[i+1:])
		if name == "" || value == "" {
			continue
		}
		found := false
		for j := range out {
			if out[j][0] == name {
				out[j][1] = value
				found = true
				break
			}
		}
		if !found {
			out = append(out, [2]string{name, value})
		}
	}
	return out
}

func (n *Node) cssText() string {
	parts := make([]string, len(n.style))
	for i, d := range n.style {
		parts[i] = d[0] + ": " + d[1] + ";"
	}
	return strings.Join(parts, " ")
}

func (n *Node) syncStyleAttr() {
	text := n.cssText()
	if i := n.attrIndex("style"); i >= 0 {
		n.attrs[i].value = text
	} else if len(n.style) > 0 {
		n.attrs = append(n.attrs, attr{"style", text})
	}
}

func (n *Node) setDecl(name, value string) {
	j := -1
	for i, d := range n.style {
		if d[0] == name {
			j = i
			break
		}
	}
	switch {
	case value == "":
		if j >= 0 {
			n.style = append(n.style[:j:j], n.style[j+1:]...)
		}
	case j >= 0:
		n.style[j][1] = value
	default:
		n.style = append(n.style, [2]string{name, value})
	}
	n.syncStyleAttr()
}

// Style is an element's style object; it implements preact.StyleDeclaration.
type Style struct{ n *Node }

func (s *Style) nullish(v any) string {
	if jsvalue.IsNullish(v) {
		return ""
	}
	return s.n.dom.str(v)
}

// Get reads a style property.
func (s *Style) Get(name string) any {
	n := s.n
	switch name {
	case "cssText":
		return n.cssText()
	case "setProperty":
		return func(prop, value any) { s.SetProperty(jsvalue.ToString(prop), value) }
	}
	k := kebab(name)
	for _, d := range n.style {
		if d[0] == k {
			return d[1]
		}
	}
	return ""
}

// Set writes a style property (or cssText).
func (s *Style) Set(name string, value any) {
	n := s.n
	n.dom.rec(ref(n) + ".style." + name + " = " + n.dom.enc(value))
	if name == "cssText" {
		n.style = parseCSS(s.nullish(value))
		n.syncStyleAttr()
		return
	}
	n.setDecl(kebab(name), jsTrim(s.nullish(value)))
}

// Has is `name in style`.
func (s *Style) Has(name string) bool {
	return name == "cssText" || name == "setProperty" || name == "getPropertyValue"
}

// SetProperty is style.setProperty(name, value).
func (s *Style) SetProperty(name string, value any) {
	n := s.n
	n.dom.rec(ref(n) + ".style.setProperty(" + n.dom.enc(name) + ", " + n.dom.enc(value) + ")")
	p := n.dom.str(name)
	n.setDecl(p, jsTrim(s.nullish(value)))
}

// --- tree operations

func contains(a, b *Node) bool {
	for x := b; x != nil; x = x.parent {
		if x == a {
			return true
		}
	}
	return false
}

func (d *DOM) detach(n *Node) {
	if p := n.parent; p != nil {
		for i, c := range p.children {
			if c == n {
				p.children = append(p.children[:i:i], p.children[i+1:]...)
				break
			}
		}
		n.parent = nil
	}
}

func sibling(n *Node, delta int) *Node {
	if n.parent == nil {
		return nil
	}
	list := n.parent.children
	for i, c := range list {
		if c == n {
			if j := i + delta; j >= 0 && j < len(list) {
				return list[j]
			}
			return nil
		}
	}
	return nil
}

func (d *DOM) insertBefore(p, node, refNode *Node) {
	if contains(node, p) {
		panic(domError("HierarchyRequestError", "Failed to execute 'insertBefore' on 'Node': The new child element contains the parent."))
	}
	if refNode != nil && refNode.parent != p {
		panic(domError("NotFoundError", "Failed to execute 'insertBefore' on 'Node': The node before which the new node is to be inserted is not a child of this node."))
	}
	if refNode == node {
		refNode = sibling(node, 1)
	}
	d.detach(node)
	i := len(p.children)
	if refNode != nil {
		for j, c := range p.children {
			if c == refNode {
				i = j
				break
			}
		}
	}
	p.children = append(p.children, nil)
	copy(p.children[i+1:], p.children[i:])
	p.children[i] = node
	node.parent = p
	p.html = nil
}

func (n *Node) removeAllChildren() {
	for _, c := range n.children {
		c.parent = nil
	}
	n.children = nil
	n.html = nil
}

func textContent(n *Node) string {
	if n.kind == "text" || n.kind == "comment" {
		return n.data
	}
	var b strings.Builder
	for _, c := range n.children {
		if c.kind != "comment" {
			b.WriteString(textContent(c))
		}
	}
	return b.String()
}

// needNode converts an argument to one of this DOM's nodes, or throws the TypeError a DOM method throws.
func needNode(v any, method string) *Node {
	n, ok := v.(*Node)
	if !ok || n == nil {
		panic(&jsvalue.TypeError{Message: "Failed to execute '" + method + "' on 'Node': parameter 1 is not of type 'Node'."})
	}
	return n
}

// InsertBefore is node.insertBefore(child, ref).
func (n *Node) InsertBefore(node, child preact.Node) {
	c := needNode(nodeArg(node), "insertBefore")
	var r *Node
	if a := nodeArg(child); a != nil {
		r = needNode(a, "insertBefore")
	}
	n.dom.rec(ref(n) + ".insertBefore(" + ref(c) + ", " + ref(r) + ")")
	n.dom.insertBefore(n, c, r)
}

// nodeArg turns a preact.Node argument into a value (nil for a nil interface or pointer).
func nodeArg(v preact.Node) any {
	if v == nil || jsvalue.IsNull(v) {
		return nil
	}
	return v
}

// AppendChild is node.appendChild(child).
func (n *Node) AppendChild(node preact.Node) {
	c := needNode(nodeArg(node), "appendChild")
	n.dom.rec(ref(n) + ".appendChild(" + ref(c) + ")")
	n.dom.insertBefore(n, c, nil)
}

// RemoveChild is node.removeChild(child).
func (n *Node) RemoveChild(node preact.Node) {
	c := needNode(nodeArg(node), "removeChild")
	n.dom.rec(ref(n) + ".removeChild(" + ref(c) + ")")
	if c.parent != n {
		panic(domError("NotFoundError", "Failed to execute 'removeChild' on 'Node': The node to be removed is not a child of this node."))
	}
	n.dom.detach(c)
}

func (n *Node) notAFunction(name string) {
	panic(&jsvalue.TypeError{Message: "n." + name + " is not a function"})
}

// SetAttribute is element.setAttribute(name, value).
func (n *Node) SetAttribute(name string, value any) {
	if n.kind != "element" {
		n.notAFunction("setAttribute")
	}
	n.dom.rec(ref(n) + ".setAttribute(" + n.dom.enc(name) + ", " + n.dom.enc(value) + ")")
	nm := name
	if !validName(nm) {
		panic(domError("InvalidCharacterError", "Failed to execute 'setAttribute' on 'Element': '"+nm+"' is not a valid attribute name."))
	}
	if n.isHTML() {
		nm = asciiLower(nm)
	}
	n.putAttr(nm, n.dom.str(value))
}

// RemoveAttribute is element.removeAttribute(name).
func (n *Node) RemoveAttribute(name string) {
	if n.kind != "element" {
		n.notAFunction("removeAttribute")
	}
	n.dom.rec(ref(n) + ".removeAttribute(" + n.dom.enc(name) + ")")
	nm := name
	if n.isHTML() {
		nm = asciiLower(nm)
	}
	n.dropAttr(nm)
}

// AddEventListener is element.addEventListener(type, listener, capture).
func (n *Node) AddEventListener(typ string, l *preact.Listener, capture bool) {
	if n.kind != "element" {
		n.notAFunction("addEventListener")
	}
	n.dom.rec(ref(n) + ".addEventListener(" + n.dom.enc(typ) + ", " + n.dom.lid(l) + ", " + strconv.FormatBool(capture) + ")")
	for _, e := range n.listeners {
		if e.typ == typ && e.fn == l && e.capture == capture {
			return
		}
	}
	n.listeners = append(n.listeners, &listenerEntry{typ: typ, fn: l, capture: capture})
}

// RemoveEventListener is element.removeEventListener(type, listener, capture).
func (n *Node) RemoveEventListener(typ string, l *preact.Listener, capture bool) {
	if n.kind != "element" {
		n.notAFunction("removeEventListener")
	}
	n.dom.rec(ref(n) + ".removeEventListener(" + n.dom.enc(typ) + ", " + n.dom.lid(l) + ", " + strconv.FormatBool(capture) + ")")
	for i, e := range n.listeners {
		if e.typ == typ && e.fn == l && e.capture == capture {
			e.removed = true
			n.listeners = append(n.listeners[:i:i], n.listeners[i+1:]...)
			return
		}
	}
}

var nodeMethods = map[string]bool{"insertBefore": true, "appendChild": true, "removeChild": true, "contains": true, "hasChildNodes": true}
var elementMethods = map[string]bool{"setAttribute": true, "removeAttribute": true, "getAttribute": true, "hasAttribute": true, "addEventListener": true, "removeEventListener": true, "dispatchEvent": true}

// method is a node's method as a value (only `in` and reads of them by name reach it).
func (n *Node) method(name string) any {
	switch name {
	case "contains":
		return func(other any) any { c, ok := other.(*Node); return ok && contains(n, c) }
	case "hasChildNodes":
		return func() any { return len(n.children) > 0 }
	case "getAttribute":
		return func(name any) any {
			nm := n.dom.str(name)
			if n.isHTML() {
				nm = asciiLower(nm)
			}
			if v, ok := n.getAttr(nm); ok {
				return v
			}
			return nil
		}
	}
	return &methodValue{n, name}
}

// methodValue is a DOM method read as a value.
type methodValue struct {
	n    *Node
	name string
}

// JSTypeOf reports "function".
func (*methodValue) JSTypeOf() string { return "function" }

// CallJS calls the method on its node, as a program calls node.method(...args).
func (m *methodValue) CallJS(args ...any) any {
	arg := func(i int) any {
		if i < len(args) {
			return args[i]
		}
		return jsvalue.Undefined{}
	}
	n := m.n
	switch m.name {
	case "insertBefore":
		r, _ := arg(1).(preact.Node)
		n.InsertBefore(needNode(arg(0), "insertBefore"), r)
		return arg(0)
	case "appendChild":
		n.AppendChild(needNode(arg(0), "appendChild"))
		return arg(0)
	case "removeChild":
		n.RemoveChild(needNode(arg(0), "removeChild"))
		return arg(0)
	case "setAttribute":
		n.SetAttribute(n.dom.str(arg(0)), arg(1))
		return jsvalue.Undefined{}
	case "removeAttribute":
		n.RemoveAttribute(n.dom.str(arg(0)))
		return jsvalue.Undefined{}
	case "hasAttribute":
		nm := n.dom.str(arg(0))
		if n.isHTML() {
			nm = asciiLower(nm)
		}
		_, ok := n.getAttr(nm)
		return ok
	}
	panic(&jsvalue.TypeError{Message: "the fake DOM's " + m.name + " is not callable from a case"})
}

func (n *Node) hasProp(name string) bool {
	s := n.dom.schema
	if s.nodeSet[name] {
		return true
	}
	if _, ok := n.expando[name]; ok {
		return true
	}
	if n.kind == "text" || n.kind == "comment" {
		return s.charSet[name]
	}
	if n.kind == "element" {
		if s.elemSet[name] {
			return true
		}
		_, ok := n.propKind(name)
		return ok
	}
	return false
}

func (n *Node) getProp(name string) any {
	if nodeMethods[name] || (n.kind == "element" && elementMethods[name]) {
		return n.method(name)
	}
	switch name {
	case "nodeType":
		return nodeType(n)
	case "nodeName":
		switch n.kind {
		case "element":
			if n.isHTML() {
				return strings.ToUpper(n.localName)
			}
			return n.localName
		case "text":
			return "#text"
		case "comment":
			return "#comment"
		case "fragment":
			return "#document-fragment"
		}
	case "parentNode":
		if n.parent == nil && n == n.dom.html {
			return n.dom.doc
		}
		return px(n.parent)
	case "childNodes":
		out := make([]preact.Node, len(n.children))
		for i, c := range n.children {
			out[i] = c
		}
		return out
	case "firstChild":
		if len(n.children) == 0 {
			return nil
		}
		return n.children[0]
	case "lastChild":
		if len(n.children) == 0 {
			return nil
		}
		return n.children[len(n.children)-1]
	case "nextSibling":
		return px(sibling(n, 1))
	case "previousSibling":
		return px(sibling(n, -1))
	case "ownerDocument":
		return n.dom.doc
	case "textContent":
		return textContent(n)
	case "isConnected":
		return contains(n.dom.html, n)
	}
	if n.kind == "text" || n.kind == "comment" {
		switch name {
		case "data", "nodeValue":
			return n.data
		case "length":
			return float64(jsvalue.Len16(n.data))
		}
	}
	if n.kind == "element" {
		switch name {
		case "localName":
			return n.localName
		case "tagName":
			if n.isHTML() {
				return strings.ToUpper(n.localName)
			}
			return n.localName
		case "namespaceURI":
			return n.ns
		case "attributes":
			out := make([]any, len(n.attrs))
			for i, a := range n.attrs {
				out[i] = jsvalue.NewObject("name", a.name, "value", a.value)
			}
			return out
		case "style":
			return n.styleObj
		case "innerHTML":
			if n.html != nil && len(n.children) == 0 {
				return *n.html
			}
			var b strings.Builder
			for _, c := range n.children {
				b.WriteString(serialize(c))
			}
			return b.String()
		case "children":
			var out []any
			for _, c := range n.children {
				if c.kind == "element" {
					out = append(out, c)
				}
			}
			return out
		}
		if kind, ok := n.propKind(name); ok {
			return n.readKind(kind)
		}
	}
	if v, ok := n.expando[name]; ok {
		return v
	}
	return jsvalue.Undefined{}
}

// Get is node[name].
func (n *Node) Get(name string) any {
	v := n.getProp(name)
	if recordedGets[name] {
		if _, isExpando := n.expando[name]; !isExpando {
			n.dom.rec(ref(n) + "." + name + " -> " + n.dom.enc(v))
		}
	}
	return v
}

// Has is `name in node`.
func (n *Node) Has(name string) bool {
	r := n.hasProp(name)
	n.dom.rec(ref(n) + " has " + name + ": " + strconv.FormatBool(r))
	return r
}

// Set is node[name] = value.
func (n *Node) Set(name string, value any) {
	d := n.dom
	if n.kind == "text" || n.kind == "comment" {
		if name == "data" || name == "nodeValue" || name == "textContent" {
			d.rec(ref(n) + "." + name + " = " + d.enc(value))
			if value == nil {
				n.data = ""
			} else {
				n.data = d.str(value)
			}
			return
		}
	}
	if n.kind == "element" {
		switch name {
		case "innerHTML":
			d.rec(ref(n) + ".innerHTML = " + d.enc(value))
			n.removeAllChildren()
			s := ""
			if value != nil {
				s = d.str(value)
			}
			n.html = &s
			return
		case "textContent":
			d.rec(ref(n) + ".textContent = " + d.enc(value))
			text := ""
			if !jsvalue.IsNullish(value) {
				text = d.str(value)
			}
			n.removeAllChildren()
			if text != "" {
				t := d.make("text")
				t.data = text
				d.insertBefore(n, t, nil)
			}
			return
		case "style":
			d.rec(ref(n) + ".style = " + d.enc(value))
			s := ""
			if value != nil {
				s = d.str(value)
			}
			n.style = parseCSS(s)
			n.syncStyleAttr()
			return
		}
		if kind, ok := n.propKind(name); ok {
			var note string
			func() {
				defer func() {
					if r := recover(); r != nil {
						d.rec(ref(n) + "." + name + " = " + d.enc(value) + " (throws)")
						panic(r)
					}
				}()
				note = n.writeKind(name, kind, value)
			}()
			d.rec(ref(n) + "." + name + " = " + d.enc(value) + note)
			return
		}
		if d.schema.elemSet[name] || d.schema.nodeSet[name] {
			d.rec(ref(n) + "." + name + " = " + d.enc(value) + " (ignored)")
			return
		}
	}
	n.expando[name] = value
}

// String is String(node).
func (n *Node) String() string { return "[object " + n.class() + "]" }

func (n *Node) class() string {
	switch n.kind {
	case "text":
		return "Text"
	case "comment":
		return "Comment"
	case "fragment":
		return "DocumentFragment"
	}
	if n.isHTML() {
		return "HTMLElement"
	}
	return "Element"
}

// ID is the node's number in the trace.
func (n *Node) ID() int { return n.id }

// --- events

var eventFields = map[string]bool{"type": true, "bubbles": true, "cancelable": true, "target": true, "currentTarget": true,
	"eventPhase": true, "defaultPrevented": true, "cancelBubble": true, "timeStamp": true, "isTrusted": true}

// Event is a dispatched event.
type Event struct {
	dom              *DOM
	typ              string
	bubbles          bool
	cancelable       bool
	target, current  *Node
	phase            float64
	defaultPrevented bool
	stop, immediate  bool
	expando          map[string]any
}

// Get reads an event property.
func (e *Event) Get(name string) any {
	switch name {
	case "stopPropagation":
		return func() { e.stop = true }
	case "stopImmediatePropagation":
		return func() { e.stop = true; e.immediate = true }
	case "preventDefault":
		return func() {
			if e.cancelable {
				e.defaultPrevented = true
			}
		}
	case "type":
		return e.typ
	case "bubbles":
		return e.bubbles
	case "cancelable":
		return e.cancelable
	case "eventPhase":
		return e.phase
	case "defaultPrevented":
		return e.defaultPrevented
	case "target":
		return px(e.target)
	case "currentTarget":
		return px(e.current)
	case "cancelBubble":
		return e.stop
	case "timeStamp":
		return 0.0
	case "isTrusted":
		return false
	}
	if v, ok := e.expando[name]; ok {
		return v
	}
	return jsvalue.Undefined{}
}

// Set writes an event property.
func (e *Event) Set(name string, value any) {
	e.dom.rec("event." + name + " = " + e.dom.enc(value))
	if name == "cancelBubble" {
		if jsvalue.Truthy(value) {
			e.stop = true
		}
		return
	}
	if eventFields[name] {
		return
	}
	e.expando[name] = value
}

// Has is `name in event`.
func (e *Event) Has(name string) bool {
	switch name {
	case "stopPropagation", "stopImmediatePropagation", "preventDefault":
		return true
	}
	if eventFields[name] {
		return true
	}
	_, ok := e.expando[name]
	return ok
}

func (d *DOM) invoke(n *Node, e *Event, capture bool, phase float64) {
	e.current = n
	e.phase = phase
	var list []*listenerEntry
	for _, l := range n.listeners {
		if l.typ == e.typ && l.capture == capture {
			list = append(list, l)
		}
	}
	for _, l := range list {
		if l.removed {
			continue
		}
		if e.immediate {
			break
		}
		suffix := ""
		if capture {
			suffix = " (capture)"
		}
		d.rec(ref(n) + " handles " + e.typ + suffix + " with " + d.lid(l.fn))
		func() {
			defer func() {
				if r := recover(); r != nil {
					d.rec("listener throws " + d.encErr(preact.Caught(r)))
				}
			}()
			l.fn.HandleEvent(n, e)
		}()
	}
}

// Dispatch dispatches an event of type typ at target (capture, target and bubble phases, through the
// ancestors the target has when it starts).
func (d *DOM) Dispatch(target *Node, typ string, bubbles, cancelable bool, props [][2]any) bool {
	e := &Event{dom: d, typ: typ, bubbles: bubbles, cancelable: cancelable, expando: map[string]any{}}
	for _, p := range props {
		e.expando[p[0].(string)] = p[1]
	}
	d.rec("dispatch " + typ + " on " + ref(target))
	var path []*Node
	for x := target; x != nil; x = x.parent {
		path = append(path, x)
	}
	e.target = target
	for i := len(path) - 1; i >= 1 && !e.stop; i-- {
		d.invoke(path[i], e, true, 1)
	}
	if !e.stop {
		d.invoke(target, e, true, 2)
	}
	if !e.stop {
		d.invoke(target, e, false, 2)
	}
	if e.bubbles {
		for i := 1; i < len(path) && !e.stop; i++ {
			d.invoke(path[i], e, false, 3)
		}
	}
	e.current = nil
	e.phase = 0
	return !e.defaultPrevented
}

// --- serialisation

var (
	escTextR = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	escAttrR = strings.NewReplacer("&", "&amp;", `"`, "&quot;")
)

func serialize(n *Node) string {
	switch n.kind {
	case "text":
		return escTextR.Replace(n.data)
	case "comment":
		return "<!--" + n.data + "-->"
	case "fragment":
		var b strings.Builder
		for _, c := range n.children {
			b.WriteString(serialize(c))
		}
		return b.String()
	}
	var b strings.Builder
	b.WriteString("<" + n.localName)
	for _, a := range n.attrs {
		b.WriteString(" " + a.name + `="` + escAttrR.Replace(a.value) + `"`)
	}
	b.WriteString(">")
	if n.html != nil && len(n.children) == 0 {
		b.WriteString("{{" + *n.html + "}}")
	} else {
		for _, c := range n.children {
			b.WriteString(serialize(c))
		}
	}
	if n.content != nil && len(n.content.children) > 0 {
		b.WriteString("{content:" + serialize(n.content) + "}")
	}
	b.WriteString("</" + n.localName + ">")
	return b.String()
}

// --- the document

// Document is the fake document; it implements preact.Document.
type Document struct {
	dom     *DOM
	expando map[string]any
}

// Get reads a document property.
func (doc *Document) Get(name string) any {
	switch name {
	case "nodeType":
		return 9.0
	case "documentElement":
		return doc.dom.html
	case "body":
		return doc.dom.body
	}
	if v, ok := doc.expando[name]; ok {
		return v
	}
	return jsvalue.Undefined{}
}

// Set writes a document property.
func (doc *Document) Set(name string, value any) { doc.expando[name] = value }

// The Node methods: the document is a node, but preact never calls these on it (the fake document has none of
// them, so calling one throws as in the oracle).
func (doc *Document) notAFunction(name string) {
	panic(&jsvalue.TypeError{Message: "n." + name + " is not a function"})
}

// InsertBefore throws.
func (doc *Document) InsertBefore(node, child preact.Node) { doc.notAFunction("insertBefore") }

// RemoveChild throws.
func (doc *Document) RemoveChild(child preact.Node) { doc.notAFunction("removeChild") }

// AppendChild throws.
func (doc *Document) AppendChild(child preact.Node) { doc.notAFunction("appendChild") }

// SetAttribute throws.
func (doc *Document) SetAttribute(name string, value any) { doc.notAFunction("setAttribute") }

// RemoveAttribute throws.
func (doc *Document) RemoveAttribute(name string) { doc.notAFunction("removeAttribute") }

// AddEventListener throws.
func (doc *Document) AddEventListener(typ string, l *preact.Listener, capture bool) {
	doc.notAFunction("addEventListener")
}

// RemoveEventListener throws.
func (doc *Document) RemoveEventListener(typ string, l *preact.Listener, capture bool) {
	doc.notAFunction("removeEventListener")
}

// Has is `name in document`.
func (doc *Document) Has(name string) bool {
	switch name {
	case "documentElement", "body", "createElementNS", "createElement", "createTextNode", "createComment", "nodeType":
		return true
	}
	_, ok := doc.expando[name]
	return ok
}

// CreateElementNS is document.createElementNS(ns, name, options).
func (doc *Document) CreateElementNS(ns, name, options any) preact.Node {
	d := doc.dom
	nm := d.str(name)
	line := "create #" + strconv.Itoa(d.nextID) + " " + nm + " in " + d.enc(ns)
	if js.IsObject(options) && !js.IsFunction(options) && js.Has(options, "is") {
		line += " is " + d.enc(js.Get(options, "is"))
	}
	if !validName(nm) {
		d.rec(line + " (throws)")
		panic(domError("InvalidCharacterError", "Failed to execute 'createElementNS' on 'Document': The qualified name provided ('"+nm+"') is not a valid name."))
	}
	d.rec(line)
	var space any
	if !jsvalue.IsNullish(ns) {
		space = d.str(ns)
	}
	return d.makeElement(space, nm)
}

// CreateElement is document.createElement(name).
func (doc *Document) CreateElement(name any) preact.Node {
	d := doc.dom
	nm := d.str(name)
	d.rec("create #" + strconv.Itoa(d.nextID) + " " + nm)
	if !validName(nm) {
		panic(domError("InvalidCharacterError", "Failed to execute 'createElement' on 'Document': The tag name provided ('"+nm+"') is not a valid name."))
	}
	return d.makeElement(xhtml, asciiLower(nm))
}

// CreateTextNode is document.createTextNode(data).
func (doc *Document) CreateTextNode(data any) preact.Node {
	d := doc.dom
	s := d.str(data)
	d.rec("text #" + strconv.Itoa(d.nextID) + " " + d.enc(s))
	n := d.make("text")
	n.data = s
	return n
}

// Build makes a tree from a spec (decoded JSON) without recording; see parity/preact_dom.cjs. ns is the parent's
// namespace (nil for XHTML).
func (d *DOM) Build(spec any, ns any) *Node {
	switch s := spec.(type) {
	case string:
		n := d.make("text")
		n.data = s
		return n
	case map[string]any:
		n := d.make("comment")
		n.data, _ = s["#comment"].(string)
		return n
	case []any:
		tag := s[0].(string)
		var pairs []any
		if len(s) > 1 && s[1] != nil {
			pairs = s[1].([]any)
		}
		var space any
		for _, p := range pairs {
			kv := p.([]any)
			if kv[0].(string) == "ns" {
				space = kv[1].(string)
			}
		}
		if space == nil {
			switch {
			case tag == "svg":
				space = "http://www.w3.org/2000/svg"
			case ns != nil:
				space = ns
			default:
				space = xhtml
			}
		}
		el := d.makeElement(space, tag)
		for _, p := range pairs {
			kv := p.([]any)
			k := kv[0].(string)
			if k == "ns" {
				continue
			}
			if el.isHTML() {
				k = asciiLower(k)
			}
			el.putAttr(k, kv[1].(string))
		}
		var childNS any = space
		if space == xhtml {
			childNS = nil
		}
		if len(s) > 2 {
			for _, c := range s[2:] {
				d.insertBefore(el, d.Build(c, childNS), nil)
			}
		}
		return el
	}
	panic(fmt.Sprintf("bad dom spec %v", spec))
}

// Find returns the element with the given id under root (depth first), or nil.
func Find(root *Node, id string) *Node {
	if root.kind == "element" {
		if v, ok := root.getAttr("id"); ok && v == id {
			return root
		}
	}
	for _, c := range root.children {
		if r := Find(c, id); r != nil {
			return r
		}
	}
	return nil
}
