// Copyright (c) 2021-present Floating UI contributors. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from @floating-ui/utils 0.2.11 (dist/floating-ui.utils.dom.umd.js, the
// same code as dist/floating-ui.utils.dom.mjs and dom/floating-ui.utils.dom.esm.js).

// Package dom is a Go translation of the "./dom" entry point of the npm package @floating-ui/utils@0.2.11: Floating
// UI's helpers for the DOM: windows, documents, node names, computed styles, scrolling, containing blocks and overflow
// ancestors. The original copyright notice and MIT license are preserved in LICENSE.
//
// The entry point has a require build (the UMD bundle) and an import build (dist/floating-ui.utils.dom.mjs), the same
// code, which the parity tests run on the same programs.
//
// The module runs as it runs in Node, the platform npmgo ports: there is no window (typeof window is "undefined"), no
// Node, Element, HTMLElement or ShadowRoot, and no CSS. So no value is a node, an element, an HTML element or a shadow
// root (isNode and the other checks give false, and getNodeName "#document"), isWebKit is false, and a function that
// falls back to the global window throws V8's ReferenceError "window is not defined". The functions otherwise read the
// values they are given as JavaScript reads them, and call their methods (a window's getComputedStyle, an element's
// matches) with them as this: a page's objects in a Node process (a test's mocks, say) are any values with those
// properties. A process with a window (a browser, or jsdom's globals), where these checks look at the DOM's classes, is
// not modelled.
package dom

import (
	"strings"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// TypeError is JavaScript's TypeError, which the functions panic with where V8 throws one.
	TypeError = jsvalue.TypeError
	// Error is a JavaScript Error.
	Error = jsvalue.Error
)

// ReferenceError is JavaScript's ReferenceError: "window is not defined".
type ReferenceError struct{ Message string }

func (e *ReferenceError) Error() string { return e.Message }

func hasWindow() bool { return false }

// window is the global window, which a Node process does not define.
func window() any { panic(&ReferenceError{Message: "window is not defined"}) }

// GetNodeName is getNodeName(node): "#document" for a value that is no node (every value, with no window).
func GetNodeName(node any) string {
	if IsNode(node) {
		return strings.ToLower(jsvalue.ToString(or(jsop.Get(node, "nodeName"), "")))
	}
	// Mocked nodes in testing environments may not be instances of Node. By
	// returning `#document` an infinite loop won't occur.
	// https://github.com/floating-ui/floating-ui/issues/2317
	return "#document"
}

// or is a || b (b computed only where a is falsy).
func or(a any, b any) any {
	if jsvalue.Truthy(a) {
		return a
	}
	return b
}

// GetWindow is getWindow(node): node.ownerDocument.defaultView where it is truthy, the global window otherwise.
func GetWindow(node any) any {
	var view any = jsvalue.Undefined{}
	if !jsvalue.IsNullish(node) {
		if ownerDocument := jsop.Get(node, "ownerDocument"); !jsvalue.IsNullish(ownerDocument) {
			view = jsop.Get(ownerDocument, "defaultView")
		}
	}
	if jsvalue.Truthy(view) {
		return view
	}
	return window()
}

// GetDocumentElement is getDocumentElement(node): the documentElement of node.document (of node.ownerDocument for a
// node), or of the global window's document where that is falsy.
func GetDocumentElement(node any) any {
	var ref any
	if IsNode(node) {
		ref = jsop.Get(node, "ownerDocument")
	} else {
		ref = jsop.Get(node, "document")
	}
	if !jsvalue.Truthy(ref) {
		ref = jsop.Get(window(), "document")
	}
	if jsvalue.IsNullish(ref) {
		return jsvalue.Undefined{}
	}
	return jsop.Get(ref, "documentElement")
}

// IsNode is isNode(value): false, with no window.
func IsNode(value any) bool {
	if !hasWindow() {
		return false
	}
	panic(&Error{Message: "@floating-ui/utils/dom: a window is not modelled"})
}

// IsElement is isElement(value): false, with no window.
func IsElement(value any) bool {
	if !hasWindow() {
		return false
	}
	panic(&Error{Message: "@floating-ui/utils/dom: a window is not modelled"})
}

// IsHTMLElement is isHTMLElement(value): false, with no window.
func IsHTMLElement(value any) bool {
	if !hasWindow() {
		return false
	}
	panic(&Error{Message: "@floating-ui/utils/dom: a window is not modelled"})
}

// IsShadowRoot is isShadowRoot(value): false, with no window (and no ShadowRoot).
func IsShadowRoot(value any) bool {
	if !hasWindow() {
		return false
	}
	panic(&Error{Message: "@floating-ui/utils/dom: a window is not modelled"})
}

// overflowRe is /auto|scroll|overlay|hidden|clip/.
var overflowRe = []string{"auto", "scroll", "overlay", "hidden", "clip"}

// test is re.test(s) of an expression of alternative words: whether ToString(s) contains one.
func test(words []string, s any) bool {
	str := jsvalue.ToString(s)
	for _, w := range words {
		if strings.Contains(str, w) {
			return true
		}
	}
	return false
}

// destructure reads the properties of the result of getComputedStyle(element), as const {a, b} = ... does: V8's
// TypeError for null and undefined.
func destructure(v any, keys ...string) []any {
	if jsvalue.IsNullish(v) {
		panic(js.TypeError("Cannot destructure property '" + keys[0] + "' of 'getComputedStyle(...)' as it is " +
			jsvalue.ToString(v) + "."))
	}
	out := make([]any, len(keys))
	for i, k := range keys {
		out[i] = jsop.Get(v, k)
	}
	return out
}

// IsOverflowElement is isOverflowElement(element): whether its computed overflow, overflowY or overflowX is auto,
// scroll, overlay, hidden or clip, and its display is neither inline nor contents.
func IsOverflowElement(element any) bool {
	style := destructure(GetComputedStyle(element), "overflow", "overflowX", "overflowY", "display")
	overflow, overflowX, overflowY, display := style[0], style[1], style[2], style[3]
	return test(overflowRe, jsop.Add(jsop.Add(overflow, overflowY), overflowX)) && !js.Same(display, "inline") &&
		!js.Same(display, "contents")
}

// IsTableElement is isTableElement(element): whether its node name is table, td or th (never, with no window).
func IsTableElement(element any) bool {
	switch GetNodeName(element) {
	case "table", "td", "th":
		return true
	}
	return false
}

// catch runs f, and reports whether it threw a JavaScript error (which a catch clause catches).
func catch(f func()) (threw bool) {
	defer func() {
		if r := recover(); r != nil {
			switch r.(type) {
			case *jsvalue.Error, *jsvalue.TypeError, *jsvalue.RangeError, *ReferenceError:
				threw = true
			default:
				panic(r)
			}
		}
	}()
	f()
	return false
}

// matches is element.matches(selector).
func matches(element any, selector string) any {
	return jsop.Call(jsop.Get(element, "matches"), element, "element.matches", selector)
}

// IsTopLayer is isTopLayer(element): element.matches(':popover-open') where it is truthy, and otherwise what
// element.matches(':modal') gives (any value), false where it throws.
func IsTopLayer(element any) any {
	popover := false
	catch(func() { popover = jsvalue.Truthy(matches(element, ":popover-open")) })
	if popover {
		return true
	}
	var modal any = false
	if catch(func() { modal = matches(element, ":modal") }) {
		return false
	}
	return modal
}

var (
	willChangeRe = []string{"transform", "translate", "scale", "rotate", "perspective", "filter"}
	containRe    = []string{"paint", "layout", "strict", "content"}
)

func isNotNone(value any) bool { return jsvalue.Truthy(value) && !js.Same(value, "none") }

// isWebKitValue is the module's cache of isWebKit.
var isWebKitValue any

// IsContainingBlock is isContainingBlock(elementOrCss): whether the CSS (the value itself, as no value is an element)
// makes a containing block.
func IsContainingBlock(elementOrCss any) bool {
	var css any
	if IsElement(elementOrCss) {
		css = GetComputedStyle(elementOrCss)
	} else {
		css = elementOrCss
	}

	// https://developer.mozilla.org/en-US/docs/Web/CSS/Containing_block#identifying_the_containing_block
	// https://drafts.csswg.org/css-transforms-2/#individual-transforms
	return isNotNone(jsop.Get(css, "transform")) || isNotNone(jsop.Get(css, "translate")) ||
		isNotNone(jsop.Get(css, "scale")) || isNotNone(jsop.Get(css, "rotate")) ||
		isNotNone(jsop.Get(css, "perspective")) ||
		!IsWebKit() && (isNotNone(jsop.Get(css, "backdropFilter")) || isNotNone(jsop.Get(css, "filter"))) ||
		test(willChangeRe, or(jsop.Get(css, "willChange"), "")) || test(containRe, or(jsop.Get(css, "contain"), ""))
}

// GetContainingBlock is getContainingBlock(element): null, as no parent is an HTML element (the parent is still read).
func GetContainingBlock(element any) any {
	currentNode := GetParentNode(element)
	for IsHTMLElement(currentNode) && !IsLastTraversableNode(currentNode) {
		if IsContainingBlock(currentNode) {
			return currentNode
		} else if jsvalue.Truthy(IsTopLayer(currentNode)) {
			return nil
		}
		currentNode = GetParentNode(currentNode)
	}
	return nil
}

// IsWebKit is isWebKit(): false, as there is no CSS (cached, as the original caches it).
func IsWebKit() bool {
	if jsvalue.IsNullish(isWebKitValue) {
		isWebKitValue = false // typeof CSS !== 'undefined' && ...
	}
	return jsvalue.Truthy(isWebKitValue)
}

// IsLastTraversableNode is isLastTraversableNode(node): whether its node name is html, body or #document (always).
func IsLastTraversableNode(node any) bool {
	switch GetNodeName(node) {
	case "html", "body", "#document":
		return true
	}
	return false
}

// GetComputedStyle is getComputedStyle(element): getWindow(element).getComputedStyle(element).
func GetComputedStyle(element any) any {
	win := GetWindow(element)
	return jsop.Call(jsop.Get(win, "getComputedStyle"), win, "getWindow(...).getComputedStyle", element)
}

// GetNodeScroll is getNodeScroll(element): {scrollLeft: element.scrollX, scrollTop: element.scrollY} (no value is an
// element).
func GetNodeScroll(element any) *jsvalue.Object {
	if IsElement(element) {
		return jsvalue.NewObject("scrollLeft", jsop.Get(element, "scrollLeft"), "scrollTop", jsop.Get(element, "scrollTop"))
	}
	return jsvalue.NewObject("scrollLeft", jsop.Get(element, "scrollX"), "scrollTop", jsop.Get(element, "scrollY"))
}

// GetParentNode is getParentNode(node): node.assignedSlot || node.parentNode || getDocumentElement(node).
func GetParentNode(node any) any {
	if GetNodeName(node) == "html" {
		return node
	}
	var result any
	if v := jsop.Get(node, "assignedSlot"); jsvalue.Truthy(v) {
		// Step into the shadow DOM of the parent of a slotted node.
		result = v
	} else if v := jsop.Get(node, "parentNode"); jsvalue.Truthy(v) {
		// DOM Element detected.
		result = v
	} else if IsShadowRoot(node) && jsvalue.Truthy(jsop.Get(node, "host")) {
		// ShadowRoot detected.
		result = jsop.Get(node, "host")
	} else {
		// Fallback.
		result = GetDocumentElement(node)
	}
	if IsShadowRoot(result) {
		return jsop.Get(result, "host")
	}
	return result
}

// GetNearestOverflowAncestor is getNearestOverflowAncestor(node): node.ownerDocument.body (or node.body), as every
// parent is the last that can be traversed.
func GetNearestOverflowAncestor(node any) any {
	parentNode := GetParentNode(node)
	if IsLastTraversableNode(parentNode) {
		if ownerDocument := jsop.Get(node, "ownerDocument"); jsvalue.Truthy(ownerDocument) {
			return jsop.Get(jsop.Get(node, "ownerDocument"), "body")
		}
		return jsop.Get(node, "body")
	}
	if IsHTMLElement(parentNode) && IsOverflowElement(parentNode) {
		return parentNode
	}
	return GetNearestOverflowAncestor(parentNode)
}

// MaxDepth bounds the recursion of GetOverflowAncestors: past it, it panics with V8's RangeError "Maximum call stack
// size exceeded", as the original runs out of stack on a chain of frames that never ends.
const MaxDepth = 10000

// GetOverflowAncestors is getOverflowAncestors(node, list = [], traverseIframes = true).
func GetOverflowAncestors(node any, args ...any) any { return getOverflowAncestors(node, args, 0) }

func getOverflowAncestors(node any, args []any, depth int) any {
	if depth > MaxDepth {
		panic(&jsvalue.RangeError{Message: "Maximum call stack size exceeded"})
	}
	var list any = jsvalue.NewArray()
	if len(args) > 0 && !jsvalue.IsUndefined(args[0]) {
		list = args[0]
	}
	var traverseIframes any = true
	if len(args) > 1 && !jsvalue.IsUndefined(args[1]) {
		traverseIframes = args[1]
	}
	scrollableAncestor := GetNearestOverflowAncestor(node)
	var body any = jsvalue.Undefined{}
	if ownerDocument := jsop.Get(node, "ownerDocument"); !jsvalue.IsNullish(ownerDocument) {
		body = jsop.Get(ownerDocument, "body")
	}
	isBody := js.Same(scrollableAncestor, body)
	win := GetWindow(scrollableAncestor)
	if isBody {
		frameElement := GetFrameElement(win)
		visual := or(jsop.Get(win, "visualViewport"), jsvalue.NewArray())
		var overflow any = jsvalue.NewArray()
		if IsOverflowElement(scrollableAncestor) {
			overflow = scrollableAncestor
		}
		var frames any = jsvalue.NewArray()
		if jsvalue.Truthy(frameElement) && jsvalue.Truthy(traverseIframes) {
			frames = getOverflowAncestors(frameElement, nil, depth+1)
		}
		return concat(list, win, visual, overflow, frames)
	}
	return concat(list, scrollableAncestor, getOverflowAncestors(scrollableAncestor, []any{jsvalue.NewArray(), traverseIframes}, depth+1))
}

// concat is list.concat(...items): an array of list's elements and of each item, an array's elements in its place.
func concat(list any, items ...any) any {
	if !jsvalue.IsArray(list) {
		if jsvalue.IsNullish(list) {
			panic(js.ReadError(list, "concat"))
		}
		if js.IsFunction(jsop.Get(list, "concat")) {
			panic(&Error{Message: "@floating-ui/utils/dom: a concat method of the list's own is not modelled"})
		}
		panic(js.NotAFunction("list.concat"))
	}
	out := jsvalue.NewArray(jsvalue.Items(list)...)
	for _, item := range items {
		if jsvalue.IsArray(item) {
			out.Push(jsvalue.Items(item)...)
		} else {
			out.Push(item)
		}
	}
	return out
}

// GetFrameElement is getFrameElement(win): win.frameElement where win.parent is truthy and has a prototype, null
// otherwise (a host object, a Proxy of an object with no prototype, has none).
func GetFrameElement(win any) any {
	parent := jsop.Get(win, "parent")
	if jsvalue.Truthy(parent) && hasPrototype(jsop.Get(win, "parent")) {
		return jsop.Get(win, "frameElement")
	}
	return nil
}

// hasPrototype is Object.getPrototypeOf(v) !== null (truthy) for a truthy v: every value but a host object (a value
// of another type than a function object that answers HasOwnProperty), which stands for a Proxy of an object made
// with no prototype.
func hasPrototype(v any) bool {
	if _, ok := v.(*jsfunc.Func); ok {
		return true
	}
	_, host := v.(interface{ HasOwnProperty(key string) bool })
	return !host
}
