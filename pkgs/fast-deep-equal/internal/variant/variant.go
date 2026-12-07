// Copyright (c) 2017 Evgeny Poberezkin. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from fast-deep-equal 3.1.3 (es6/index.js, react.js and es6/react.js).

// Package variant is the equal of fast-deep-equal's other builds, which src/index.jst generates with two switches:
// es6 (es6/index.js and es6/react.js) adds Maps, Sets and ArrayBuffer views, and react (react.js and es6/react.js)
// skips the _owner of a React element. The package's "main" (index.js, both switches off) is pkgs/fast-deep-equal
// itself, which this package leaves as it is; the three builds are its subpackages es6, react and es6/react.
//
// The values are read as pkgs/fast-deep-equal reads them (see its package comment), with internal/jsglobal's
// constructors: an object's constructor is its own constructor property or the constructor of its kind.
package variant

import (
	"math"
	"strconv"
	"strings"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsglobal"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// MaxDepth bounds the nested calls of Equal: past it, it panics with V8's RangeError "Maximum call stack size
// exceeded", as the original runs out of stack on values that hold themselves.
const MaxDepth = 25000

var (
	objectValueOf  = js.Get(jsvalue.NewObject(), "valueOf")
	objectToString = js.Get(jsvalue.NewObject(), "toString")
	dateValueOf    = native("valueOf")
	ownToString    = map[string]*jsfunc.Func{}
)

func native(name string) *jsfunc.Func {
	f := jsfunc.New(name, 0, func(any, ...any) any {
		panic(&jsvalue.Error{Message: "fast-deep-equal: the built-in " + name + " is not modelled"})
	})
	f.Native = true
	return f
}

func init() {
	for _, name := range []string{"Error", "TypedArray", "RegExp", "Date"} {
		ownToString[name] = native("toString")
	}
}

// get is v[key], with the properties that the built-in objects inherit: constructor, valueOf and toString.
func get(v any, key string) any {
	if key == "constructor" {
		return jsglobal.ConstructorOf(v)
	}
	builtin := func(toString string, valueOf any) any {
		switch key {
		case "valueOf":
			return valueOf
		case "toString":
			if toString == "" {
				return objectToString
			}
			return ownToString[toString]
		}
		return jsop.Get(v, key)
	}
	switch x := v.(type) {
	case *jsvalue.RegExp:
		switch key {
		case "source":
			return x.Source
		case "flags":
			// the flags getter lists them in this order
			flags := ""
			for _, f := range "dgimsuvy" {
				if strings.ContainsRune(x.Flags, f) {
					flags += string(f)
				}
			}
			return flags
		}
		return builtin("RegExp", objectValueOf)
	case *jsvalue.Date:
		return builtin("Date", dateValueOf)
	case *jsvalue.Map, *jsvalue.Set, *jsvalue.ArrayBuffer, *jsvalue.DataView:
		return builtin("", objectValueOf)
	case *jsvalue.Error, *jsvalue.TypeError, *jsvalue.RangeError:
		return builtin("Error", objectValueOf)
	case []byte, *jsvalue.TypedArray:
		return builtin("TypedArray", objectValueOf)
	}
	if jsvalue.IsArray(v) {
		return jsop.Get(v, key)
	}
	switch v.(type) {
	case *jsvalue.Object, js.Getter:
		return jsop.Get(v, key)
	}
	// any other Go value is an object with no properties of its own (a Go map, a struct), which inherits Object's
	if js.ObjectPrototypeNames[key] {
		return js.Get(jsvalue.NewObject(), key)
	}
	return jsop.Get(v, key)
}

// call is the method call v[name]() (expr is the callee's source text): a built-in method answered here, an own one
// called with v as this, V8's TypeError for a value that is no function.
func call(v any, name, expr string) any {
	method := get(v, name)
	switch method {
	case objectValueOf:
		return v
	case objectToString:
		return jsvalue.ToString(v)
	case dateValueOf:
		return v.(*jsvalue.Date).GetTime()
	case ownToString["Error"], ownToString["TypedArray"], ownToString["RegExp"]:
		return jsvalue.ToString(v)
	}
	return jsop.Call(method, v, expr)
}

// objectKeys is Object.keys(v) for an object: its own enumerable string keys (a host object's through
// OwnPropertyKeys and HasOwnProperty, as a Proxy's ownKeys and getOwnPropertyDescriptor).
func objectKeys(v any) []string {
	switch x := v.(type) {
	case *jsvalue.Object:
		return x.Keys()
	case *jsfunc.Func:
		return x.Keys()
	case []byte:
		return indices(len(x))
	case *jsvalue.TypedArray:
		return indices(x.Length())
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
	}
	if jsvalue.IsArray(v) {
		return indices(len(jsvalue.Items(v)))
	}
	return []string{}
}

func indices(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = strconv.Itoa(i)
	}
	return out
}

// hasOwnProperty is Object.prototype.hasOwnProperty.call(v, key).
func hasOwnProperty(v any, key string) bool {
	switch x := v.(type) {
	case *jsvalue.Object:
		return x.Has(key)
	case interface{ HasOwnProperty(string) bool }:
		return x.HasOwnProperty(key)
	}
	for _, k := range objectKeys(v) {
		if k == key {
			return true
		}
	}
	return false
}

// isView is ArrayBuffer.isView(v): a typed array (a []byte too) or a DataView.
func isView(v any) bool {
	switch x := v.(type) {
	case []byte:
		return true
	case *jsvalue.TypedArray:
		return x != nil
	case *jsvalue.DataView:
		return x != nil
	}
	return false
}

// Equal is the equal of the build with es6 and react: deep equality.
type Equal struct{ ES6, React bool }

// Equal is equal(a, b).
func (e Equal) Equal(a, b any) bool { return e.equal(a, b, 1) }

func (e Equal) equal(a, b any, depth int) bool {
	if depth > MaxDepth {
		panic(&jsvalue.RangeError{Message: "Maximum call stack size exceeded"})
	}
	if js.Same(a, b) {
		return true
	}

	if jsvalue.Truthy(a) && jsvalue.Truthy(b) && js.TypeOf(a) == "object" && js.TypeOf(b) == "object" {
		if !js.Same(get(a, "constructor"), get(b, "constructor")) {
			return false
		}

		if jsvalue.IsArray(a) {
			length := jsop.Get(a, "length")
			if !js.Loose(length, jsop.Get(b, "length")) {
				return false
			}
			for i := int(jsvalue.ToNumber(length)) - 1; i >= 0; i-- {
				k := strconv.Itoa(i)
				if !e.equal(jsop.Get(a, k), jsop.Get(b, k), depth+1) {
					return false
				}
			}
			return true
		}

		if e.ES6 {
			am, aMap := a.(*jsvalue.Map)
			bm, bMap := b.(*jsvalue.Map)
			if aMap && bMap && am != nil && bm != nil {
				if am.Size() != bm.Size() {
					return false
				}
				for _, k := range am.Keys() {
					if !bm.Has(k) {
						return false
					}
				}
				keys, values := am.Keys(), am.Values()
				for i := range keys {
					if !e.equal(values[i], bm.Get(keys[i]), depth+1) {
						return false
					}
				}
				return true
			}

			as, aSet := a.(*jsvalue.Set)
			bs, bSet := b.(*jsvalue.Set)
			if aSet && bSet && as != nil && bs != nil {
				if as.Size() != bs.Size() {
					return false
				}
				for _, v := range as.Values() {
					if !bs.Has(v) {
						return false
					}
				}
				return true
			}

			if isView(a) && isView(b) {
				length := jsop.Get(a, "length")
				if !js.Loose(length, jsop.Get(b, "length")) {
					return false
				}
				// for (i = length; i-- !== 0;): a length that is no number (a DataView's undefined) counts down from
				// NaN for ever, as in the original
				for i := jsvalue.ToNumber(length); ; {
					old := i
					i--
					if old == 0 {
						break
					}
					k := jsvalue.ToString(i)
					if !js.Same(jsop.Get(a, k), jsop.Get(b, k)) {
						return false
					}
				}
				return true
			}
		}

		if js.Same(get(a, "constructor"), jsglobal.Get("RegExp")) {
			return js.Same(get(a, "source"), get(b, "source")) && js.Same(get(a, "flags"), get(b, "flags"))
		}
		if !js.Same(get(a, "valueOf"), objectValueOf) {
			return js.Same(call(a, "valueOf", "a.valueOf"), call(b, "valueOf", "b.valueOf"))
		}
		if !js.Same(get(a, "toString"), objectToString) {
			return js.Same(call(a, "toString", "a.toString"), call(b, "toString", "b.toString"))
		}

		keys := objectKeys(a)
		length := len(keys)
		if length != len(objectKeys(b)) {
			return false
		}

		for i := length - 1; i >= 0; i-- {
			if !hasOwnProperty(b, keys[i]) {
				return false
			}
		}

		for i := length - 1; i >= 0; i-- {
			key := keys[i]

			if e.React && key == "_owner" && jsvalue.Truthy(jsop.Get(a, "$$typeof")) {
				// React-specific: avoid traversing React elements' _owner.
				//  _owner contains circular references
				// and is not needed when comparing the actual elements (and not their owners)
				continue
			}

			if !e.equal(jsop.Get(a, key), jsop.Get(b, key), depth+1) {
				return false
			}
		}

		return true
	}

	// true if both NaN, false otherwise
	return isNaN(a) && isNaN(b)
}

// isNaN is v !== v.
func isNaN(v any) bool { return jsvalue.IsNumber(v) && math.IsNaN(jsvalue.Float(v)) }
