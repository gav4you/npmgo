// Copyright (c) 2015-present Jason Miller. MIT License; see LICENSE.
// Translated to Go by the npmgo contributors from preact 10.28.4, debug/src/index.js, debug/src/debug.js,
// debug/src/component-stack.js, debug/src/check-props.js, debug/src/util.js and debug/src/constants.js (the
// behaviour of debug/dist/debug.js).
//
// checkPropTypes is translated from debug/src/check-props.js, which the original describes as "Adapted from
// https://github.com/facebook/prop-types/blob/master/checkPropTypes.js". prop-types (15.8.1) carries this notice:
//
//	MIT License
//
//	Copyright (c) 2013-present, Facebook, Inc.
//
//	Permission is hereby granted, free of charge, to any person obtaining a copy
//	of this software and associated documentation files (the "Software"), to deal
//	in the Software without restriction, including without limitation the rights
//	to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
//	copies of the Software, and to permit persons to whom the Software is
//	furnished to do so, subject to the following conditions:
//
//	The above copyright notice and this permission notice shall be included in all
//	copies or substantial portions of the Software.
//
//	THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
//	IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
//	FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
//	AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
//	LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
//	OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
//	SOFTWARE.

// Package debug is preact/debug: development-time checks and warnings (invalid element types and props, hooks
// called outside rendering, render loops, improper DOM nesting, duplicate keys, prop types, missing Suspense) with
// component stacks. Importing it installs its option hooks and wraps Component.prototype.setState and
// forceUpdate, as loading the module does; it imports preact/devtools.
package debug

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/modstate"
	"github.com/gav4you/npmgo/pkgs/preact"
	_ "github.com/gav4you/npmgo/pkgs/preact/devtools" // import 'preact/devtools'
)

// ConsoleError and ConsoleWarn are console.error and console.warn, which preact/debug reports through. They
// print the arguments to standard error by default.
var (
	ConsoleError = func(args ...any) { fmt.Fprintln(os.Stderr, args...) }
	ConsoleWarn  = func(args ...any) { fmt.Fprintln(os.Stderr, args...) }
)

var options = preact.Options

// The node types _root accepts (constants.js).
const (
	ELEMENT_NODE           = 1
	DOCUMENT_NODE          = 9
	DOCUMENT_FRAGMENT_NODE = 11
)

// Module state (reset by modstate when the parity tests start a case).
var (
	// renderStack keeps track of the currently rendered vnode, to print it in debug messages.
	renderStack []*preact.VNode
	// ownerStack keeps track of the current owners. An owner describes a component which was responsible to render
	// a specific vnode. This excludes children that are passed via props.children, because they belong to the
	// parent owner. A vnode may be hoisted to the root scope due to compiler optimizations; in these cases the
	// _owner will be different.
	ownerStack []*preact.VNode
	// showJsxSourcePluginWarning: if the user doesn't have @babel/plugin-transform-react-jsx-source somewhere in
	// their tool chain we can't print the filename and source location of a component. In that case we just omit
	// that, but we print a helpful message to the console, once.
	showJsxSourcePluginWarning = true
	// loggedTypeFailures holds the prop type messages already logged.
	loggedTypeFailures = &jsvalue.Object{}
	// hooksAllowed, renderCount and currentComponent are initDebug's state.
	hooksAllowed     bool
	renderCount      int
	currentComponent *preact.Component
	currentSet       bool
	// lazyPropTypes is warnedComponents.lazyPropTypes: the lazy components whose propTypes warning was logged.
	lazyPropTypes map[any]bool
	// deprecations are the deprecation warnings already logged.
	deprecations []string
)

func resetState() {
	renderStack = nil
	ownerStack = nil
	showJsxSourcePluginWarning = true
	loggedTypeFailures = &jsvalue.Object{}
	hooksAllowed = false
	renderCount = 0
	currentComponent, currentSet = nil, false
	lazyPropTypes = map[any]bool{}
	deprecations = nil
}

var (
	baseSetState    func(c *preact.Component, update, callback any)
	baseForceUpdate func(c *preact.Component, callback any)
)

func init() {
	resetState()
	// debug.js's module body: the Component.prototype wrappers and _hydrationMismatch; then index.js's
	// initDebug().
	baseSetState = preact.ComponentPrototype.SetState
	preact.ComponentPrototype.SetState = setState
	baseForceUpdate = preact.ComponentPrototype.ForceUpdate
	preact.ComponentPrototype.ForceUpdate = forceUpdate
	options.HydrationMismatch = hydrationMismatch
	initDebug()
	modstate.Register(resetState)
}

// --- component-stack.js

// GetDisplayName is getDisplayName(vnode): a human readable name of the component or DOM node.
func GetDisplayName(vnode any) string {
	t := preact.GetProp(vnode, "type")
	if js.Same(t, preact.Fragment) {
		return "Fragment"
	} else if js.IsFunction(t) {
		d := preact.PropOfType(t, "displayName")
		if !js.Truthy(d) {
			d = preact.PropOfType(t, "name")
		}
		return jsvalue.ToString(d)
	} else if s, ok := t.(string); ok {
		return s
	}

	return "#text"
}

// GetCurrentVNode is getCurrentVNode(): the vnode being rendered, or nil.
func GetCurrentVNode() *preact.VNode {
	if len(renderStack) > 0 {
		return renderStack[len(renderStack)-1]
	}
	return nil
}

// isPossibleOwner reports whether a vnode is a possible owner (a component other than Fragment).
func isPossibleOwner(vnode *preact.VNode) bool {
	return js.IsFunction(vnode.Type) && !js.Loose(vnode.Type, preact.Fragment)
}

// GetOwnerStack is getOwnerStack(vnode): the component stack captured up to this point.
func GetOwnerStack(vnode *preact.VNode) string {
	if vnode == nil {
		panic(js.ReadError(nil, "__o"))
	}
	stack := []*preact.VNode{vnode}
	next := vnode
	for next.HasOwner && next.Owner != nil {
		stack = append(stack, next.Owner)
		next = next.Owner
	}

	var acc strings.Builder
	for _, owner := range stack {
		acc.WriteString("  in " + GetDisplayName(owner))

		source := owner.Get("__source")
		if js.Truthy(source) {
			acc.WriteString(" (at " + jsvalue.ToString(js.Get(source, "fileName")) + ":" +
				jsvalue.ToString(js.Get(source, "lineNumber")) + ")")
		} else if showJsxSourcePluginWarning {
			ConsoleWarn("Add @babel/plugin-transform-react-jsx-source to get a more detailed component stack. Note that you should not add it to production builds of your App for bundle size reasons.")
		}
		showJsxSourcePluginWarning = false

		acc.WriteString("\n")
	}
	return acc.String()
}

// setupComponentStack sets up the hooks that capture the component trace while rendering. Note that we cannot
// simply traverse vnode._parent upwards, because we have some debug messages for this.setState where the vnode is
// undefined.
func setupComponentStack() {
	oldDiff := options.Diff
	oldDiffed := options.Diffed
	oldRoot := options.Root
	oldVNode := options.Vnode
	oldRender := options.Render

	options.Diffed = func(vnode *preact.VNode) {
		if isPossibleOwner(vnode) && len(ownerStack) > 0 {
			ownerStack = ownerStack[:len(ownerStack)-1]
		}
		if len(renderStack) > 0 {
			renderStack = renderStack[:len(renderStack)-1]
		}
		if oldDiffed != nil {
			oldDiffed(vnode)
		}
	}

	options.Diff = func(vnode *preact.VNode) {
		if isPossibleOwner(vnode) {
			renderStack = append(renderStack, vnode)
		}
		if oldDiff != nil {
			oldDiff(vnode)
		}
	}

	options.Root = func(vnode any, parent preact.Node) {
		ownerStack = []*preact.VNode{}
		if oldRoot != nil {
			oldRoot(vnode, parent)
		}
	}

	options.Vnode = func(vnode *preact.VNode) {
		vnode.HasOwner = true
		vnode.Owner = nil
		if len(ownerStack) > 0 {
			vnode.Owner = ownerStack[len(ownerStack)-1]
		}
		if oldVNode != nil {
			oldVNode(vnode)
		}
	}

	options.Render = func(vnode *preact.VNode) {
		if isPossibleOwner(vnode) {
			ownerStack = append(ownerStack, vnode)
		}

		if oldRender != nil {
			oldRender(vnode)
		}
	}
}

// --- check-props.js

// reactPropTypesSecret is ReactPropTypesSecret, the last argument of a prop type checker.
const reactPropTypesSecret = "SECRET_DO_NOT_PASS_THIS_OR_YOU_WILL_BE_FIRED"

// ResetPropWarnings resets the history of which prop type warnings have been logged.
func ResetPropWarnings() { loggedTypeFailures = &jsvalue.Object{} }

// checkPropTypes asserts that the values match the type specs (prop-types' checkers); each message is logged
// once. Adapted from https://github.com/facebook/prop-types/blob/master/checkPropTypes.js (see the notice at the
// top of this file).
func checkPropTypes(typeSpecs, values any, location, componentName string, getStack func() string) {
	for _, typeSpecName := range jsvalue.ObjectKeys(typeSpecs) {
		var err any
		func() {
			defer func() {
				if r := recover(); r != nil {
					err = preact.Caught(r)
				}
			}()
			err = preact.CallMethod(js.Get(typeSpecs, typeSpecName), typeSpecs, "n[o]", values, typeSpecName, componentName, location, nil,
				reactPropTypesSecret)
		}()
		if js.Truthy(err) {
			message := jsvalue.String(js.Get(err, "message"))
			if !js.Has(loggedTypeFailures, message) {
				loggedTypeFailures.Put(message, true)
				stack := ""
				if getStack != nil {
					stack = "\n" + getStack()
				}
				ConsoleError("Failed " + location + " type: " + jsvalue.ToString(js.Get(err, "message")) + stack)
			}
		}
	}
}

// --- debug.js

// getDomChildren lists the element types of a vnode's rendered DOM children (through components).
func getDomChildren(vnode *preact.VNode) []string {
	domChildren := []string{}

	if !preact.HasChildren(vnode) {
		return domChildren
	}

	for _, child := range *vnode.Children {
		if child == nil {
			continue
		}
		if js.IsFunction(child.Type) {
			domChildren = append(domChildren, getDomChildren(child)...)
		} else if s, ok := child.Type.(string); ok {
			domChildren = append(domChildren, s)
		}
	}

	return domChildren
}

// getClosestDomNodeParentName is the local name of the nearest DOM element above parent.
func getClosestDomNodeParentName(parent *preact.VNode) string {
	if parent == nil {
		return ""
	}
	if js.IsFunction(parent.Type) {
		if parent.Parent == nil {
			if parent.Dom != nil {
				if p := js.Get(parent.Dom, "parentNode"); !jsvalue.IsNullish(p) {
					return jsvalue.ToString(js.Get(p, "localName"))
				}
			}
			return ""
		}
		return getClosestDomNodeParentName(parent.Parent)
	}
	return jsvalue.ToString(parent.Type)
}

var (
	oldBeforeDiff func(*preact.VNode)
	oldDiffed     func(*preact.VNode)
	oldVnode      func(*preact.VNode)
	oldRender     func(*preact.VNode)
	oldCatchError func(err any, vnode, oldVNode *preact.VNode, errorInfo any)
	oldRoot       func(any, preact.Node)
	oldHook       func(c *preact.Component, index, kind int)
)

func initDebug() {
	setupComponentStack()

	oldBeforeDiff = options.Diff
	oldDiffed = options.Diffed
	oldVnode = options.Vnode
	oldRender = options.Render
	oldCatchError = options.CatchError
	oldRoot = options.Root
	oldHook = options.Hook

	options.CatchError = catchError
	options.Root = root
	options.Diff = beforeDiff
	options.Render = beforeRender
	options.Hook = hook
	options.Vnode = vnodeHook
	options.Diffed = afterDiff
}

func catchError(err any, vnode, oldVNode *preact.VNode, errorInfo any) {
	if vnode != nil && vnode.Component != nil {
		if jsvalue.IsNullish(err) {
			panic(js.ReadError(err, "then"))
		}
		if js.IsFunction(preact.ThenOf(err)) {
			promise := err
			err = &jsvalue.Error{Message: "Missing Suspense. The throwing component was: " + GetDisplayName(vnode)}

			for parent := vnode; parent != nil; parent = parent.Parent {
				if parent.Component != nil && parent.Component.ChildDidSuspend != nil {
					err = promise
					break
				}
			}

			// We haven't recovered and we know at this point that there is no
			// Suspense component higher up in the tree
			if e, ok := err.(*jsvalue.Error); ok {
				preact.Throw(e)
			}
		}
	}

	if !js.Truthy(errorInfo) {
		errorInfo = &jsvalue.Object{}
	}
	if vnode == nil {
		panic(js.ReadError(nil, "__o"))
	}
	js.Set(errorInfo, "componentStack", GetOwnerStack(vnode))
	oldCatchError(err, vnode, oldVNode, errorInfo)

	// when an error was handled by an ErrorBoundary we will nonetheless emit an error
	// event on the window object. This is to make up for react compatibility in dev mode
	// and thus make the Next.js dev overlay work.
	if jsvalue.IsNullish(err) {
		panic(js.ReadError(err, "then"))
	}
	if !js.IsFunction(preact.ThenOf(err)) {
		e := err
		host := preact.CurrentHost
		if host == nil {
			panic("preact: no CurrentHost set (the microtask queue and timers preact schedules on)")
		}
		host.SetTimeout(func() { preact.Throw(e) }, 0)
	}
}

func root(vnode any, parentNode preact.Node) {
	if parentNode == nil || jsvalue.IsNull(parentNode) {
		preact.Throw(&jsvalue.Error{Message: "Undefined parent passed to render(), this is the second argument.\n" +
			"Check if the element is available in the DOM/has the correct id."})
	}

	isValid := false
	switch nt := js.Get(parentNode, "nodeType"); {
	case js.Same(nt, ELEMENT_NODE), js.Same(nt, DOCUMENT_FRAGMENT_NODE), js.Same(nt, DOCUMENT_NODE):
		isValid = true
	}

	if !isValid {
		componentName := GetDisplayName(vnode)
		p := jsvalue.ToString(parentNode)
		preact.Throw(&jsvalue.Error{Message: "Expected a valid HTML node as a second argument to render.\tReceived " + p +
			" instead: render(<" + componentName + " />, " + p + ");"})
	}

	if oldRoot != nil {
		oldRoot(vnode, parentNode)
	}
}

func beforeDiff(vnode *preact.VNode) {
	typ := vnode.Type

	hooksAllowed = true

	if jsvalue.IsUndefined(typ) {
		preact.Throw(&jsvalue.Error{Message: "Undefined component passed to createElement()\n\n" +
			"You likely forgot to export your component or might have mixed up default and named imports" +
			SerializeVNode(vnode) + "\n\n" + GetOwnerStack(vnode)})
	} else if !jsvalue.IsNull(typ) && js.TypeOf(typ) == "object" {
		if !jsvalue.IsUndefined(preact.GetProp(typ, "__k")) && !jsvalue.IsUndefined(preact.GetProp(typ, "__e")) {
			preact.Throw(&jsvalue.Error{Message: "Invalid type passed to createElement(): " + jsvalue.ToString(typ) + "\n\n" +
				"Did you accidentally pass a JSX literal as JSX twice?\n\n" +
				"  let My" + GetDisplayName(vnode) + " = " + SerializeVNode(typ) + ";\n" +
				"  let vnode = <My" + GetDisplayName(vnode) + " />;\n\n" +
				"This usually happens when you export a JSX literal and not the component." +
				"\n\n" + GetOwnerStack(vnode)})
		}

		what := "array"
		if !jsvalue.IsArray(typ) {
			what = jsvalue.ToString(typ)
		}
		preact.Throw(&jsvalue.Error{Message: "Invalid type passed to createElement(): " + what})
	}

	if ref := vnode.Ref; !jsvalue.IsUndefined(ref) && js.TypeOf(ref) != "function" && js.TypeOf(ref) != "object" &&
		!vnode.Has("$$typeof") { // allow string refs when preact-compat is installed
		preact.Throw(&jsvalue.Error{Message: "Component's \"ref\" property should be a function, or an object created " +
			"by createRef(), but got [" + js.TypeOf(ref) + "] instead\n" +
			SerializeVNode(vnode) + "\n\n" + GetOwnerStack(vnode)})
	}

	if js.TypeOf(vnode.Type) == "string" {
		for _, key := range js.ForIn(vnode.Props) {
			v := js.Get(vnode.Props, key)
			if strings.HasPrefix(key, "on") && js.TypeOf(v) != "function" && !jsvalue.IsNullish(v) {
				preact.Throw(&jsvalue.Error{Message: "Component's \"" + key + "\" property should be a function, " +
					"but got [" + js.TypeOf(v) + "] instead\n" +
					SerializeVNode(vnode) + "\n\n" + GetOwnerStack(vnode)})
			}
		}
	}

	// Check prop-types if available
	if js.IsFunction(vnode.Type) {
		if propTypes := preact.PropOfType(vnode.Type, "propTypes"); js.Truthy(propTypes) {
			if js.Same(preact.PropOfType(vnode.Type, "displayName"), "Lazy") && !lazyPropTypes[js.Identity(vnode.Type)] {
				m := "PropTypes are not supported on lazy(). Use propTypes on the wrapped component itself. "
				// the whole try block: a lazy component that loaded nothing returns null, whose display name
				// cannot be read, and that too is caught
				if _, threw := tryCatch(func() {
					lazyVNode := preact.CallMethod(vnode.Type, vnode, "n.type")
					lazyPropTypes[js.Identity(vnode.Type)] = true
					ConsoleWarn(m + "Component wrapped in lazy() is " + GetDisplayName(lazyVNode))
				}); threw {
					ConsoleWarn(m + "We will log the wrapped component's name once it is loaded.")
				}
			}

			values := vnode.Props
			if js.Truthy(preact.PropOfType(vnode.Type, "__f")) {
				clone := js.Assign(&jsvalue.Object{}, values)
				clone.Delete("ref")
				values = clone
			}

			checkPropTypes(propTypes, values, "prop", GetDisplayName(vnode), func() string { return GetOwnerStack(vnode) })
		}
	}

	if oldBeforeDiff != nil {
		oldBeforeDiff(vnode)
	}
}

func beforeRender(vnode *preact.VNode) {
	if oldRender != nil {
		oldRender(vnode)
	}
	hooksAllowed = true

	nextComponent := vnode.Component
	if currentSet && nextComponent == currentComponent {
		renderCount++
	} else {
		renderCount = 1
	}

	if renderCount >= 25 {
		preact.Throw(&jsvalue.Error{Message: "Too many re-renders. This is limited to prevent an infinite loop " +
			"which may lock up your browser. The component causing this is: " + GetDisplayName(vnode)})
	}

	currentComponent, currentSet = nextComponent, true
}

func hook(comp *preact.Component, index, kind int) {
	if comp == nil || !hooksAllowed {
		preact.Throw(&jsvalue.Error{Message: "Hook can only be invoked from render methods."})
	}

	if oldHook != nil {
		oldHook(comp, index, kind)
	}
}

// deprecatedProto is the prototype debug gives every vnode: reading or writing vnode.nodeName, vnode.attributes
// or vnode.children warns (once each) that it is deprecated.
type deprecatedProto struct{}

var deprecatedMessages = map[string]string{
	"nodeName":   "use vnode.type",
	"attributes": "use vnode.props",
	"children":   "use vnode.props.children",
}

// ProtoGet is a read of a property the vnode does not have.
func (deprecatedProto) ProtoGet(name string) (any, bool) {
	message, ok := deprecatedMessages[name]
	if !ok {
		return nil, false
	}
	key := "get" + name + message
	if !contains(deprecations, key) {
		deprecations = append(deprecations, key)
		ConsoleWarn("getting vnode." + name + " is deprecated, " + message)
	}
	return jsvalue.Undefined{}, true
}

// ProtoSet is an assignment to a property the vnode does not have; it reports whether the prototype took it.
func (deprecatedProto) ProtoSet(name string, value any) bool {
	message, ok := deprecatedMessages[name]
	if !ok {
		return false
	}
	key := "set" + name + message
	if !contains(deprecations, key) {
		deprecations = append(deprecations, key)
		ConsoleWarn("setting vnode." + name + " is not allowed, " + message)
	}
	return true
}

// ProtoHas is `name in` for the prototype's properties.
func (deprecatedProto) ProtoHas(name string) bool { _, ok := deprecatedMessages[name]; return ok }

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func vnodeHook(vnode *preact.VNode) {
	props := vnode.Props
	if !jsvalue.IsNull(vnode.Type) && !jsvalue.IsNullish(props) &&
		(js.Has(props, "__source") || js.Has(props, "__self")) {
		newProps := &jsvalue.Object{}
		vnode.Props = newProps
		for _, i := range js.ForIn(props) {
			v := js.Get(props, i)
			switch i {
			case "__source":
				vnode.Source, vnode.HasSource = v, true
			case "__self":
				vnode.Self, vnode.HasSource = v, true
			default:
				newProps.Put(i, v)
			}
		}
	}

	vnode.Proto = deprecatedProto{}
	if oldVnode != nil {
		oldVnode(vnode)
	}
}

func afterDiff(vnode *preact.VNode) {
	typ, parent := vnode.Type, vnode.Parent
	// Check if the user passed plain objects as children. Note that we cannot
	// move this check into `options.vnode` because components can receive
	// children in any shape they want (e.g.
	// `<MyJSONFormatter>{{ foo: 123, bar: "abc" }}</MyJSONFormatter>`).
	// Putting this check in `options.diffed` ensures that
	// `vnode._children` is set and that we only validate the children
	// that were actually rendered.
	if preact.HasChildren(vnode) {
		for _, child := range *vnode.Children {
			if child == nil {
				continue
			}
			if f := child.Foreign(); f != nil {
				if js.TypeOf(f) == "object" && js.Truthy(f) && jsvalue.IsUndefined(js.Get(f, "type")) {
					keys := strings.Join(jsvalue.ObjectKeys(f), ",")
					preact.Throw(&jsvalue.Error{Message: "Objects are not valid as a child. Encountered an object with the keys {" + keys + "}." +
						"\n\n" + GetOwnerStack(vnode)})
				}
			} else if jsvalue.IsUndefined(child.Type) {
				keys := strings.Join(child.Keys(), ",")
				preact.Throw(&jsvalue.Error{Message: "Objects are not valid as a child. Encountered an object with the keys {" + keys + "}." +
					"\n\n" + GetOwnerStack(vnode)})
			}
		}
	}

	if currentSet && vnode.Component == currentComponent {
		renderCount = 0
	}

	if t, ok := typ.(string); ok && (isTableElement(t) || t == "p" || t == "a" || t == "button") {
		// Avoid false positives when Preact only partially rendered the
		// HTML tree. Whilst we attempt to include the outer DOM in our
		// validation, this wouldn't work on the server for
		// `preact-render-to-string`. There we'd otherwise flood the terminal
		// with false positives, which we'd like to avoid.
		domParentName := getClosestDomNodeParentName(parent)
		if domParentName != "" && isTableElement(t) {
			switch {
			case t == "table" &&
				// Tables can be nested inside each other if it's inside a cell.
				// See https://developer.mozilla.org/en-US/docs/Learn/HTML/Tables/Advanced#nesting_tables
				domParentName != "td" && isTableElement(domParentName):
				ConsoleError("Improper nesting of table. Your <table> should not have a table-node parent." +
					SerializeVNode(vnode) + "\n\n" + GetOwnerStack(vnode))
			case (t == "thead" || t == "tfoot" || t == "tbody") && domParentName != "table":
				ConsoleError("Improper nesting of table. Your <thead/tbody/tfoot> should have a <table> parent." +
					SerializeVNode(vnode) + "\n\n" + GetOwnerStack(vnode))
			case t == "tr" && domParentName != "thead" && domParentName != "tfoot" && domParentName != "tbody":
				ConsoleError("Improper nesting of table. Your <tr> should have a <thead/tbody/tfoot> parent." +
					SerializeVNode(vnode) + "\n\n" + GetOwnerStack(vnode))
			case t == "td" && domParentName != "tr":
				ConsoleError("Improper nesting of table. Your <td> should have a <tr> parent." +
					SerializeVNode(vnode) + "\n\n" + GetOwnerStack(vnode))
			case t == "th" && domParentName != "tr":
				ConsoleError("Improper nesting of table. Your <th> should have a <tr>." +
					SerializeVNode(vnode) + "\n\n" + GetOwnerStack(vnode))
			}
		} else if t == "p" {
			var illegal []string
			for _, childType := range getDomChildren(vnode) {
				if illegalParagraphChildElements.MatchString(childType) {
					illegal = append(illegal, childType)
				}
			}
			if len(illegal) > 0 {
				ConsoleError("Improper nesting of paragraph. Your <p> should not have " +
					strings.Join(illegal, ", ") + " as child-elements." +
					SerializeVNode(vnode) + "\n\n" + GetOwnerStack(vnode))
			}
		} else if t == "a" || t == "button" {
			if contains(getDomChildren(vnode), t) {
				what := "button"
				if t == "a" {
					what = "anchor"
				}
				ConsoleError("Improper nesting of interactive content. Your <" + t + ">" +
					" should not have other " + what + " tags as child-elements." +
					SerializeVNode(vnode) + "\n\n" + GetOwnerStack(vnode))
			}
		}
	}

	hooksAllowed = false

	if oldDiffed != nil {
		oldDiffed(vnode)
	}

	if vnode.Children != nil && preact.HasChildren(vnode) {
		var keys []any
		for _, child := range *vnode.Children {
			if child == nil {
				continue
			}
			key := child.Get("key")
			if jsvalue.IsNullish(key) {
				continue
			}

			seen := false
			for _, k := range keys {
				if js.Same(k, key) {
					seen = true
					break
				}
			}
			if seen {
				ConsoleError("Following component has two or more children with the " +
					"same key attribute: \"" + jsvalue.ToString(key) + "\". This may cause glitches and misbehavior " +
					"in rendering process. Component: \n\n" +
					SerializeVNode(vnode) + "\n\n" + GetOwnerStack(vnode))

				// Break early to not spam the console
				break
			}

			keys = append(keys, key)
		}
	}

	if vnode.Component != nil && vnode.Component.Hooks != nil {
		// Validate that none of the hooks in this component contain arguments that are NaN.
		// This is a common mistake that can be hard to debug, so we want to catch it early.
		for i, h := range vnode.Component.Hooks.List {
			if js.Truthy(h.Args) {
				for _, arg := range jsvalue.Items(h.Args) {
					if isNaN(arg) {
						componentName := GetDisplayName(vnode)
						ConsoleWarn(fmt.Sprintf("Invalid argument passed to hook. Hooks should not be called with NaN in the dependency array. Hook index %d in component %s was called with NaN.", i, componentName))
					}
				}
			}
		}
	}
}

// isNaN is value !== value.
func isNaN(value any) bool { return !js.Same(value, value) }

func setState(c *preact.Component, update, callback any) {
	if c.VNode == nil {
		// `this._vnode` will be `null` during componentWillMount. But it
		// is perfectly valid to call `setState` during cWM. So we
		// need an additional check to verify that we are dealing with a
		// call inside constructor.
		if jsvalue.IsNullish(c.State) {
			ConsoleWarn("Calling \"this.setState\" inside the constructor of a component is a " +
				"no-op and might be a bug in your application. Instead, set " +
				"\"this.state = {}\" directly.\n\n" + GetOwnerStack(GetCurrentVNode()))
		}
	}

	baseSetState(c, update, callback)
}

func forceUpdate(c *preact.Component, callback any) {
	if c.VNode == nil {
		ConsoleWarn("Calling \"this.forceUpdate\" inside the constructor of a component is a " +
			"no-op and might be a bug in your application.\n\n" + GetOwnerStack(GetCurrentVNode()))
	} else if c.ParentDom == nil {
		ConsoleWarn("Can't call \"this.forceUpdate\" on an unmounted component. This is a no-op, " +
			"but it indicates a memory leak in your application. To fix, cancel all " +
			"subscriptions and asynchronous tasks in the componentWillUnmount method." +
			"\n\n" + GetOwnerStack(c.VNode))
	}
	baseForceUpdate(c, callback)
}

func isTableElement(t string) bool {
	switch t {
	case "table", "tfoot", "tbody", "thead", "td", "tr", "th":
		return true
	}
	return false
}

var illegalParagraphChildElements = regexp.MustCompile(`^(address|article|aside|blockquote|details|div|dl|fieldset|figcaption|figure|footer|form|h1|h2|h3|h4|h5|h6|header|hgroup|hr|main|menu|nav|ol|p|pre|search|section|table|ul)$`)

// SerializeVNode is serializeVNode(vnode): a vnode as JSX-like text for messages.
func SerializeVNode(vnode any) string {
	props := preact.GetProp(vnode, "props")
	name := GetDisplayName(vnode)

	var attrs strings.Builder
	for _, prop := range js.ForIn(props) {
		if hasOwn(props, prop) && prop != "children" {
			value := js.Get(props, prop)

			// If it is an object but doesn't have toString(), use Object.toString
			if js.IsFunction(value) {
				n := preact.PropOfType(value, "displayName")
				if !js.Truthy(n) {
					n = preact.PropOfType(value, "name")
				}
				value = "function " + jsvalue.ToString(n) + "() {}"
			}

			var s string
			if js.IsObject(value) && !hasToString(value) {
				s = "[object Object]"
			} else {
				s = jsvalue.ToString(value)
			}

			attrs.WriteString(" " + prop + "=" + jsvalue.JSONQuote(s))
		}
	}

	children := js.Get(props, "children")
	end := " />"
	if js.Truthy(children) && js.Truthy(js.Get(children, "length")) {
		end = ">..</" + name + ">"
	}
	return "<" + name + attrs.String() + end
}

// hasToString is value.toString (truthy) for an object: every object inherits one (an array Array.prototype's),
// unless it has an own toString property that is falsy.
func hasToString(value any) bool {
	if o, ok := value.(*jsvalue.Object); ok {
		if v, ok := o.Lookup("toString"); ok {
			return js.Truthy(v)
		}
	}
	return true
}

// hasOwn is props.hasOwnProperty(prop).
func hasOwn(props any, prop string) bool {
	switch p := props.(type) {
	case *jsvalue.Object:
		return p.Has(prop)
	}
	for _, k := range js.ForIn(props) {
		if k == prop {
			return true
		}
	}
	return false
}

func hydrationMismatch(newVNode *preact.VNode, excessDomChildren []preact.Node) {
	typ := newVNode.Type
	if excessDomChildren == nil {
		panic(js.ReadError(nil, "map"))
	}
	var availableTypes []string
	for _, child := range excessDomChildren {
		if child == nil || jsvalue.IsNull(child) {
			continue
		}
		if t := js.Get(child, "localName"); js.Truthy(t) {
			availableTypes = append(availableTypes, jsvalue.ToString(t))
		}
	}
	ConsoleError("Expected a DOM node of type \"" + jsvalue.ToString(typ) + "\" but found \"" +
		strings.Join(availableTypes, ", ") + "\" as available DOM-node(s), this is caused by the SSR'd HTML containing different DOM-nodes compared to the hydrated one.\n\n" +
		GetOwnerStack(newVNode))
}

// tryCatch runs f as a JavaScript try block: it returns the thrown value when f throws.
func tryCatch(f func()) (thrown any, threw bool) {
	defer func() {
		if r := recover(); r != nil {
			thrown, threw = preact.Caught(r), true
		}
	}()
	f()
	return nil, false
}
