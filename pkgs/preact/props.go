// Copyright (c) 2015-present Jason Miller. MIT License; see LICENSE.
// Translated to Go by the npmgo contributors from preact 10.28.4, src/diff/props.js (the behaviour of
// dist/preact.js).

package preact

import (
	"regexp"
	"strings"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

func setStyle(style any, key string, value any) {
	if strings.HasPrefix(key, "-") {
		v := value
		if jsvalue.IsNullish(v) {
			v = ""
		}
		sd, ok := style.(StyleDeclaration)
		if !ok || jsvalue.IsNull(style) {
			CallMethod(js.Get(style, "setProperty"), style, "n.setProperty", key, v)
			return
		}
		sd.SetProperty(key, v)
	} else if jsvalue.IsNullish(value) {
		js.Set(style, key, "")
	} else if js.TypeOf(value) != "number" || IS_NON_DIMENSIONAL.MatchString(key) {
		js.Set(style, key, value)
	} else {
		js.Set(style, key, js.ToString(value)+"px")
	}
}

// eventClock is a logical clock to solve issues like https://github.com/preactjs/preact/issues/3927.
// When the DOM performs an event it leaves micro-ticks in between bubbling up which means that
// an event can trigger on a newly reated DOM-node while the event bubbles up.
//
// Originally inspired by Vue
// (https://github.com/vuejs/core/blob/caeb8a68811a1b0f79/packages/runtime-dom/src/modules/events.ts#L90-L101),
// but modified to use a logical clock instead of Date.now() in case event handlers get attached
// and events get dispatched during the same millisecond.
//
// The clock is incremented after each new event dispatch. This allows 1 000 000 new events
// per second for over 280 years before the value reaches Number.MAX_SAFE_INTEGER (2**53 - 1).
var eventClock float64

var (
	xlinkRe = regexp.MustCompile(`xlink(H|:h)`)
	sNameRe = regexp.MustCompile(`sName$`)
)

// captureName is name.replace(/(PointerCapture)$|Capture$/i, '$1'). The expression has no u flag, so it folds
// case within ASCII only.
func captureName(name string) string {
	if hasSuffixFoldASCII(name, "pointercapture") {
		return name
	}
	if hasSuffixFoldASCII(name, "capture") {
		return name[:len(name)-len("capture")]
	}
	return name
}

// hasSuffixFoldASCII reports whether s ends with suffix (ASCII lower-case letters) in any ASCII case.
func hasSuffixFoldASCII(s, suffix string) bool {
	if len(s) < len(suffix) {
		return false
	}
	tail := s[len(s)-len(suffix):]
	for i := 0; i < len(suffix); i++ {
		c := tail[i]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c != suffix[i] {
			return false
		}
	}
	return true
}

// unitAt is s[i] in JavaScript (a UTF-16 code unit as a string); ok is false past the end (undefined).
func unitAt(s string, i int) (string, bool) {
	n := 0
	for _, r := range s {
		if r > 0xFFFF {
			if n == i || n+1 == i {
				return "�", true
			}
			n += 2
			continue
		}
		if n == i {
			return string(r), true
		}
		n++
	}
	return "", false
}

// SetProperty sets a property value on a DOM node: name is the prop's name, value its new value and oldValue
// its old one, namespace the node's namespace.
func SetProperty(dom Node, name string, value, oldValue any, namespace any) {
	setProperty(dom, name, value, oldValue, namespace)
}

func setProperty(dom Node, name string, value, oldValue any, namespace any) {
	if name == "style" {
		if js.TypeOf(value) == "string" {
			js.Set(js.Get(dom, "style"), "cssText", value)
		} else {
			if js.TypeOf(oldValue) == "string" {
				oldValue = ""
				js.Set(js.Get(dom, "style"), "cssText", oldValue)
			}

			if js.Truthy(oldValue) {
				for _, n := range js.ForIn(oldValue) {
					if !(js.Truthy(value) && js.Has(value, n)) {
						setStyle(js.Get(dom, "style"), n, "")
					}
				}
			}

			if js.Truthy(value) {
				for _, n := range js.ForIn(value) {
					if !js.Truthy(oldValue) || !js.Loose(js.Get(value, n), js.Get(oldValue, n)) {
						setStyle(js.Get(dom, "style"), n, js.Get(value, n))
					}
				}
			}
		}
		return
	}

	// Benchmark for comparison: https://esbench.com/bench/574c954bdb965b9a00965ac6
	if c0, _ := unitAt(name, 0); c0 == "o" {
		if c1, _ := unitAt(name, 1); c1 == "n" {
			setEvent(dom, name, value, oldValue)
			return
		}
	}

	if js.Loose(namespace, SVG_NAMESPACE) {
		// Normalize incorrect prop usage for SVG:
		// - xlink:href / xlinkHref --> href (xlink:href was removed from SVG and isn't needed)
		// - className --> class
		if loc := xlinkRe.FindStringIndex(name); loc != nil {
			name = name[:loc[0]] + "h" + name[loc[1]:]
		}
		name = sNameRe.ReplaceAllString(name, "s")
	} else if name != "width" &&
		name != "height" &&
		name != "href" &&
		name != "list" &&
		name != "form" &&
		// Default value in browsers is `-1` and an empty string is
		// cast to `0` instead
		name != "tabIndex" &&
		name != "download" &&
		name != "rowSpan" &&
		name != "colSpan" &&
		name != "role" &&
		name != "popover" &&
		js.Has(dom, name) {
		_, threw := try(func() {
			v := value
			if jsvalue.IsNullish(v) {
				v = ""
			}
			dom.Set(name, v)
		})
		// labelled break is 1b smaller here than a return statement (sorry)
		if !threw {
			return
		}
	}

	// aria- and data- attributes have no boolean representation.
	// A `false` value is different from the attribute not being
	// present, so we can't remove it. For non-boolean aria
	// attributes we could treat false as a removal, but the
	// amount of exceptions would cost too many bytes. On top of
	// that other frameworks generally stringify `false`.

	c4, _ := unitAt(name, 4)
	if js.IsFunction(value) {
		// never serialize functions as attribute values
	} else if !jsvalue.IsNullish(value) && (!isFalse(value) || c4 == "-") {
		v := value
		if name == "popover" && js.Loose(1, value) {
			v = ""
		}
		dom.SetAttribute(name, v)
	} else {
		dom.RemoveAttribute(name)
	}
}

// setEvent is setProperty's branch for an on* prop: it keeps the handler in the node's listener table and adds
// or removes preact's proxy listener.
func setEvent(dom Node, name string, value, oldValue any) {
	renamed := captureName(name)
	useCapture := name != renamed
	name = renamed
	lowerCaseName := jsvalue.ToLowerCase(name)

	// Infer correct casing for DOM built-in events:
	if js.Has(dom, lowerCaseName) || name == "onFocusOut" || name == "onFocusIn" {
		name = lowerCaseName[2:]
	} else {
		name = name[2:]
	}

	if !js.Truthy(js.Get(dom, "l")) {
		js.Set(dom, "l", &Listeners{})
	}
	key := name + boolString(useCapture)
	listeners := js.Get(dom, "l")
	l, _ := listeners.(*Listeners)
	var prevAttached any = jsvalue.Undefined{}
	if js.Truthy(value) && js.Truthy(oldValue) {
		prevAttached = attachedOf(oldValue, l, key)
	}
	js.Set(listeners, key, value)

	proxy := eventProxy
	if useCapture {
		proxy = eventProxyCapture
	}
	if js.Truthy(value) {
		if js.Truthy(oldValue) {
			setAttached(value, l, key, prevAttached) // value._attached = oldValue._attached
		} else {
			setAttached(value, l, key, eventClock) // value._attached = eventClock
			dom.AddEventListener(name, proxy, useCapture)
		}
	} else {
		dom.RemoveEventListener(name, proxy, useCapture)
	}
}

func boolString(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// The event proxies preact registers as listeners.
var (
	eventProxy        = &Listener{capture: false}
	eventProxyCapture = &Listener{capture: true}
)

// EventProxy and EventProxyCapture are preact's two listeners.
var (
	EventProxy        = eventProxy
	EventProxyCapture = eventProxyCapture
)

// eventProxyCall proxies an event to hooked event handlers: `this` is the node the listener is on.
func eventProxyCall(useCapture bool, this any, e any) any {
	listeners := js.Get(this, "l")
	if !js.Truthy(listeners) {
		return jsvalue.Undefined{}
	}
	key := js.ToString(js.Get(e, "type")) + boolString(useCapture)
	eventHandler := js.Get(listeners, key)
	if dispatched := js.Get(e, "u"); jsvalue.IsNullish(dispatched) {
		js.Set(e, "u", eventClock)
		eventClock++

		// When `e._dispatched` is smaller than the time when the targeted event
		// handler was attached we know we have bubbled up to an element that was added
		// during patching the DOM.
	} else {
		if jsvalue.IsNullish(eventHandler) {
			panic(js.ReadError(eventHandler, "t"))
		}
		l, _ := listeners.(*Listeners)
		attached := attachedOf(eventHandler, l, key)
		if jsvalue.ToNumber(dispatched) < jsvalue.ToNumber(attached) {
			return jsvalue.Undefined{}
		}
	}
	ev := e
	if Options.Event != nil {
		ev = Options.Event(e)
	}
	return js.Call(eventHandler, "u", ev)
}

// Listeners is a node's _listeners object (l): the event handlers by event name and phase ("clickfalse",
// "clicktrue"). It reads as a plain object of the handlers. Each entry also keeps the event clock at which its
// handler was attached (handler._attached, a property of the handler function in JavaScript).
type Listeners struct {
	obj      jsvalue.Object
	attached map[string]any
}

// Get reads a handler.
func (l *Listeners) Get(name string) any { return js.Get(&l.obj, name) }

// Set stores a handler.
func (l *Listeners) Set(name string, value any) { l.obj.Put(name, value) }

// Has is `name in listeners`.
func (l *Listeners) Has(name string) bool { return js.Has(&l.obj, name) }

// Keys lists the event keys.
func (l *Listeners) Keys() []string { return l.obj.Keys() }

func (l *Listeners) attachedOf(key string) any {
	if v, ok := l.attached[key]; ok {
		return v
	}
	return jsvalue.Undefined{}
}

func (l *Listeners) setAttached(key string, v any) {
	if l.attached == nil {
		l.attached = map[string]any{}
	}
	l.attached[key] = v
}
