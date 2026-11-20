// Copyright (c) 2015-present Jason Miller. MIT License; see LICENSE.
// Translated to Go by the npmgo contributors from preact 10.28.4, jsx-runtime/src/index.js and
// jsx-runtime/src/utils.js (the behaviour of jsx-runtime/dist/jsxRuntime.js).

// Package jsxruntime is preact/jsx-runtime (also preact/jsx-dev-runtime): the functions Babel's and
// TypeScript's "automatic" JSX transforms call (jsx, jsxs, jsxDEV) and the precompiled-JSX helpers (jsxTemplate,
// jsxAttr, jsxEscape).
package jsxruntime

import (
	"regexp"
	"strings"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/modstate"
	"github.com/gav4you/npmgo/pkgs/preact"
)

// vnodeId counts the vnodes this module creates; their _original ids are negative (--vnodeId).
var vnodeId float64

// jsToCSS caches the CSS names of style properties (JS_TO_CSS).
var jsToCSS = map[string]string{}

func init() {
	modstate.Register(func() {
		vnodeId = 0
		jsToCSS = map[string]string{}
	})
}

// Fragment is preact's Fragment.
var Fragment = preact.Fragment

// Jsx is jsx(type, props, key, isStaticChildren, __source, __self) (exported as jsx, jsxs and jsxDEV): a vnode
// whose props are the props object itself (a copy without ref when it has a ref property), with the type's
// defaultProps filled in. rest holds key, isStaticChildren, __source and __self, any of which may be omitted.
func Jsx(typ, props any, rest ...any) *preact.VNode {
	key, source, self := at(rest, 0), at(rest, 2), at(rest, 3)
	if !js.Truthy(props) {
		props = &jsvalue.Object{}
	}
	// We'll want to preserve `ref` in props to get rid of the need for
	// forwardRef components in the future, but that should happen via
	// a separate PR.
	normalizedProps := props
	var ref any = jsvalue.Undefined{}

	if js.Has(normalizedProps, "ref") {
		np := &jsvalue.Object{}
		for _, i := range js.ForIn(props) {
			if i == "ref" {
				ref = js.Get(props, i)
			} else {
				np.Put(i, js.Get(props, i))
			}
		}
		normalizedProps = np
	}

	vnodeId--
	vnode := preact.NewVNode(typ, normalizedProps, key, ref, vnodeId)
	vnode.Source, vnode.Self, vnode.HasSource = source, self, true

	// If a Component VNode, check for and apply defaultProps.
	// Note: `type` is often a String, and can be `undefined` in development.
	if js.IsFunction(typ) {
		if dp := preact.PropOfType(typ, "defaultProps"); js.Truthy(dp) {
			for _, i := range js.ForIn(dp) {
				if jsvalue.IsUndefined(js.Get(normalizedProps, i)) {
					js.Set(normalizedProps, i, js.Get(dp, i))
				}
			}
		}
	}

	if preact.Options.Vnode != nil {
		preact.Options.Vnode(vnode)
	}
	return vnode
}

// Jsxs and JsxDEV are Jsx under its other export names.
var (
	Jsxs   = Jsx
	JsxDEV = Jsx
)

// JsxTemplate is jsxTemplate(templates, ...exprs): a template vnode for the precompile JSX transform (a Fragment
// with props {tpl, exprs} whose key is its _original, which bypasses render-to-string's top-level Fragment
// optimization).
func JsxTemplate(templates any, exprs ...any) *preact.VNode {
	vnode := Jsx(preact.Fragment, jsvalue.NewObject("tpl", templates, "exprs", append([]any{}, exprs...)))
	// Bypass render to string top level Fragment optimization
	vnode.Key = vnode.Original
	return vnode
}

var cssRegex = regexp.MustCompile(`[A-Z]`)

// normalizeAttrValue unwraps potential signals: value.valueOf() for an object with a valueOf method.
func normalizeAttrValue(value any) any {
	if !jsvalue.IsNull(value) && js.TypeOf(value) == "object" {
		valueOf := js.Get(value, "valueOf")
		if b, ok := valueOf.(*js.Builtin); ok && b.Name == "valueOf" {
			return value // Object.prototype.valueOf returns the object
		}
		if js.IsFunction(valueOf) {
			if t, ok := valueOf.(preact.ThisCaller); ok {
				return t.CallThis(value)
			}
			return js.Call(valueOf, "r.valueOf")
		}
	}
	return value
}

// JsxAttr is jsxAttr(name, value): an HTML attribute serialized for the precompile JSX transform ("" for none).
func JsxAttr(name string, value any) string {
	if preact.Options.Attr != nil {
		result := preact.Options.Attr(name, value)
		if s, ok := result.(string); ok {
			return s
		}
	}

	value = normalizeAttrValue(value)

	if name == "ref" || name == "key" {
		return ""
	}
	if name == "style" && js.TypeOf(value) == "object" {
		var str strings.Builder
		for _, prop := range js.ForIn(value) {
			val := js.Get(value, prop)
			if !jsvalue.IsNullish(val) && !js.Same(val, "") {
				cssName, ok := "", false
				if strings.HasPrefix(prop, "-") {
					cssName = prop
				} else if js.ObjectPrototypeNames[prop] {
					// JS_TO_CSS is a plain object, so for these names JS_TO_CSS[prop] is what it inherits from
					// Object.prototype: a built-in function (or Object.prototype itself), which has no startsWith
					// and joins the string as its source text.
					if js.TypeOf(val) == "number" {
						panic(js.NotAFunction("l.startsWith"))
					}
					str.WriteString(prototypeMember(prop) + ":" + jsvalue.ToString(val) + ";")
					continue
				} else if cssName, ok = jsToCSS[prop]; !ok || cssName == "" {
					cssName = jsvalue.ToLowerCase(cssRegex.ReplaceAllString(prop, "-$0"))
					jsToCSS[prop] = cssName
				}

				suffix := ";"
				if js.TypeOf(val) == "number" &&
					// Exclude custom-attributes
					!strings.HasPrefix(cssName, "--") &&
					!preact.IS_NON_DIMENSIONAL.MatchString(cssName) {
					suffix = "px;"
				}
				str.WriteString(cssName + ":" + jsvalue.ToString(val) + suffix)
			}
		}
		return name + `="` + encodeEntities(str.String()) + `"`
	}

	if jsvalue.IsNullish(value) || js.Same(value, false) || js.IsFunction(value) || js.TypeOf(value) == "object" {
		return ""
	} else if js.Same(value, true) {
		return name
	}

	return name + `="` + encodeEntities(jsvalue.ToString(value)) + `"`
}

// JsxEscape is jsxEscape(value): a dynamic child of a template escaped (null for null, undefined, booleans and
// functions; vnodes as they are; the items of an array escaped in place).
func JsxEscape(value any) any {
	if jsvalue.IsNullish(value) || js.TypeOf(value) == "boolean" || js.IsFunction(value) {
		return nil
	}

	if js.TypeOf(value) == "object" {
		// Check for VNode
		if preact.IsValidElement(value) {
			return value
		}

		if jsvalue.IsArray(value) {
			items := jsvalue.Items(value)
			for i := range items {
				items[i] = JsxEscape(items[i])
			}
			return value
		}
	}

	return encodeEntities(jsvalue.ToString(value))
}

// prototypeMember is String(Object.prototype[name]): a built-in function as V8 prints one, or Object.prototype.
func prototypeMember(name string) string {
	switch name {
	case "constructor":
		return "function Object() { [native code] }"
	case "__proto__":
		return "[object Object]"
	}
	return "function " + name + "() { [native code] }"
}

// encodeEntities escapes ", & and < (skipping all work for strings with none).
func encodeEntities(str string) string {
	if !strings.ContainsAny(str, `"&<`) {
		return str
	}
	return entityReplacer.Replace(str)
}

var entityReplacer = strings.NewReplacer(`"`, "&quot;", "&", "&amp;", "<", "&lt;")

func at(a []any, i int) any {
	if i < len(a) {
		return a[i]
	}
	return jsvalue.Undefined{}
}
