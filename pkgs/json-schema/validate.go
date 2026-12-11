// Copyright (c) 2005-2015, The Dojo Foundation. Licensed under AFL-2.1 OR BSD-3-Clause (see LICENSE); this
// translation is distributed under the BSD-3-Clause option.
// Translated to Go by the npmgo contributors from json-schema 0.4.0 (lib/validate.js).

// Package jsonschema is a Go translation of the npm package json-schema@0.4.0 (https://github.com/kriszyp/json-schema):
// a validator of JavaScript values by JSON Schemas of the early drafts. The original copyright notice and its dual
// licence (AFL-2.1 or BSD-3-Clause) are preserved in LICENSE. Its lib/links.js, which a program loads by path (the
// package has no "exports"), is pkgs/json-schema/links.
//
// The package's "main" is lib/validate.js, whose module is the function Validate, with the properties Integer,
// validate (Validate itself), checkPropertyChange, _validate and mustBeValid.
//
// The original is sloppy code, and the port reads and writes the values it is given as that code does: an
// assignment to a primitive does nothing, the errors are an array that the validation pushes onto and concatenates
// (keeping the original's errors.concat(...) calls, whose results it drops, and its errors.concat(checkProp(...)),
// which adds null to the errors where a value has a $schema), and paths, messages and comparisons are made with
// JavaScript's operators (a path that starts with no name becomes "undefined" where a union type is checked, as in the
// original). A schema that is a constructor is checked with instanceof: internal/jsglobal's constructors (String,
// Number, Boolean, Object, Array, Date, ...) as JavaScript's globals check, and any other function by a prototype
// chain that no value of the model has. A pattern is matched by internal/jsre (no flags i, m, u, v, nor
// backreferences, lookbehinds, named groups or groups of modifiers: each panics with an Error that says it is not
// modelled). A pattern
// that is a RegExp value with the y flag keeps, in JavaScript, its lastIndex from one match to the next; the model's
// RegExp has no lastIndex, and each match here starts at 0. A host object, which stands for a Proxy of an object with
// no prototype, has no hasOwnProperty and is no instance of Object; a for-in over one (an instance or a schema's
// properties of a host) is not modelled.
package jsonschema

import (
	"math"
	"math/big"
	"strconv"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsglobal"
	"github.com/gav4you/npmgo/internal/jsnum"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jspromise"
	"github.com/gav4you/npmgo/internal/jsre"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// TypeError is JavaScript's TypeError, which the functions panic with where V8 throws one (and mustBeValid's).
	TypeError = jsvalue.TypeError
	// Error is the *jsvalue.Error that the functions panic with for what they do not model.
	Error = jsvalue.Error
	// SyntaxError is the RegExp constructor's SyntaxError for a pattern V8 cannot parse.
	SyntaxError = jsre.SyntaxError
)

// Integer is exports.Integer: {type: "integer"}.
var Integer = jsvalue.NewObject("type", "integer")

// primitiveConstructors are the constructors getType knows by name.
var primitiveConstructors = jsvalue.NewObject(
	"String", jsglobal.Get("String"),
	"Boolean", jsglobal.Get("Boolean"),
	"Number", jsglobal.Get("Number"),
	"Object", jsglobal.Get("Object"),
	"Array", jsglobal.Get("Array"),
	"Date", jsglobal.Get("Date"),
)

// Validate is the module and exports.validate, validate(instance, schema): _validate(instance, schema, {changing:
// false}).
func Validate(instance, schema any) *jsvalue.Object {
	return ValidateOptions(instance, schema, jsvalue.NewObject("changing", false))
}

// CheckPropertyChange is exports.checkPropertyChange(value, schema, property): _validate with changing set to property
// (or "property"): a readonly property is an error, and a value's $schema is not checked.
func CheckPropertyChange(value, schema, property any) *jsvalue.Object {
	var changing any = "property"
	if jsvalue.Truthy(property) {
		changing = property
	}
	return ValidateOptions(value, schema, jsvalue.NewObject("changing", changing))
}

// MustBeValid is exports.mustBeValid(result): a TypeError of every error's property and message where result is not
// valid.
func MustBeValid(result any) {
	if !jsvalue.Truthy(get(result, "valid")) {
		errs := get(result, "errors")
		if !jsvalue.IsArray(errs) {
			arrayMethod(errs, "map", "result.errors.map")
		}
		parts := []any{}
		for _, e := range jsvalue.Items(errs) {
			parts = append(parts, jsop.Add(jsop.Add(jsop.Add("for property ", get(e, "property")), ": "), get(e, "message")))
		}
		panic(&TypeError{Message: jsvalue.Join(parts, ", \n")})
	}
}

// get is v[key].
func get(v any, key string) any { return jsop.Get(v, key) }

// assign is the assignment v[key] = value of sloppy code: on a primitive it does nothing.
func assign(v any, key string, value any) {
	switch x := v.(type) {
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
			panic(&Error{Message: "json-schema: an assignment past an array's end or to a name of an array is not modelled"})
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
		panic(&Error{Message: "json-schema: an assignment to a value of this kind is not modelled"})
	}
}

// remove is delete v[key] of sloppy code.
func remove(v any, key string) {
	switch x := v.(type) {
	case *jsvalue.Object:
		if x != nil {
			x.Delete(key)
			return
		}
	case interface{ Delete(string) bool }:
		if !jsvalue.IsNull(v) {
			x.Delete(key)
			return
		}
	}
	panic(&Error{Message: "json-schema: a deletion from a value of this kind is not modelled"})
}

// arrayMethod panics as v.name(...) does for a value that is no array.
func arrayMethod(v any, name, expr string) {
	if jsvalue.IsNullish(v) {
		panic(js.ReadError(v, name))
	}
	if js.IsFunction(get(v, name)) {
		panic(&Error{Message: "json-schema: a " + name + " method of the value's own is not modelled"})
	}
	panic(js.NotAFunction(expr))
}

// isArray is v instanceof Array.
func isArray(v any) bool { return jsvalue.IsArray(v) }

// instanceOf is value instanceof schema for a function schema: by the kind of the value, as the prototype chain of a
// value of the model has it (instanceof reads no property of the value, so an own constructor property does not
// count, and a host object is asked nothing).
func instanceOf(value, schema any) bool {
	if !js.IsObject(value) {
		return false
	}
	switch jsglobal.NameOf(schema) {
	case "Object":
		_, host := value.(interface{ HasOwnProperty(string) bool })
		_, fn := value.(*jsfunc.Func)
		_, obj := value.(*jsvalue.Object)
		return obj || fn || !host
	case "Function":
		return js.IsFunction(value)
	case "Array":
		return isArray(value)
	case "Date":
		_, ok := value.(*jsvalue.Date)
		return ok
	case "RegExp":
		_, ok := value.(*jsvalue.RegExp)
		return ok
	case "Map":
		_, ok := value.(*jsvalue.Map)
		return ok
	case "Set":
		_, ok := value.(*jsvalue.Set)
		return ok
	case "Error":
		switch value.(type) {
		case *jsvalue.Error, *jsvalue.TypeError, *jsvalue.RangeError:
			return true
		}
		return false
	case "TypeError":
		_, ok := value.(*jsvalue.TypeError)
		return ok
	case "RangeError":
		_, ok := value.(*jsvalue.RangeError)
		return ok
	case "ArrayBuffer":
		_, ok := value.(*jsvalue.ArrayBuffer)
		return ok
	case "DataView":
		_, ok := value.(*jsvalue.DataView)
		return ok
	case "Promise":
		_, ok := value.(*jspromise.Promise)
		return ok
	case "Uint8Array":
		if _, ok := value.([]byte); ok {
			return true
		}
	}
	// a typed array is an instance of its own constructor; String, Number, Boolean, Symbol and BigInt have only their
	// wrapper objects for instances, which the model has not
	if t, ok := value.(*jsvalue.TypedArray); ok {
		return t.Kind().String() == jsglobal.NameOf(schema)
	}
	return false
}

// numeric is ToNumeric(v).
func numeric(v any) any {
	if b, ok := v.(*big.Int); ok && b != nil {
		return b
	}
	return jsvalue.ToNumber(v)
}

// isInteger is value % 1 === 0.
func isInteger(value any) bool {
	switch n := numeric(value).(type) {
	case *big.Int:
		panic(js.TypeError("Cannot mix BigInt and other types, use explicit conversions")) // value % 1
	default:
		f := n.(float64)
		return math.Mod(f, 1) == 0 && !math.IsInf(f, 0)
	}
}

// forIn is the keys a for-in loop visits over a value of the model (a host object's is not modelled).
func forIn(v any) []string {
	if _, ok := v.(interface{ OwnPropertyKeys() []string }); ok {
		panic(&Error{Message: "json-schema: a for-in over a host object is not modelled"})
	}
	if _, ok := v.(interface{ HasOwnProperty(string) bool }); ok {
		if _, fn := v.(*jsfunc.Func); !fn {
			panic(&Error{Message: "json-schema: a for-in over a host object is not modelled"})
		}
	}
	if f, ok := v.(*jsfunc.Func); ok && f != nil {
		return f.Keys()
	}
	return jsop.ForIn(v)
}

// hasOwnProperty is v.hasOwnProperty(key), the method every object but a host (which has no prototype) inherits.
func hasOwnProperty(v any, key, expr string) bool {
	switch x := v.(type) {
	case jsvalue.Undefined, nil:
		panic(js.ReadError(v, "hasOwnProperty"))
	case *jsvalue.Object:
		if x != nil {
			if own, ok := x.Lookup("hasOwnProperty"); ok {
				_ = own
				panic(&Error{Message: "json-schema: a hasOwnProperty of the value's own is not modelled"})
			}
			return x.Has(key)
		}
	case *jsfunc.Func:
		if x != nil {
			return x.HasOwnProperty(key)
		}
	case string:
		if n, ok := jsvalue.ArrayIndex(key); ok {
			return n < uint64(jsvalue.Len16(x))
		}
		return key == "length"
	case interface{ HasOwnProperty(string) bool }:
		if !jsvalue.IsNull(v) {
			// a Proxy of an object with no prototype has no hasOwnProperty
			get(v, "hasOwnProperty")
			panic(js.NotAFunction(expr + ".hasOwnProperty"))
		}
	}
	if jsvalue.IsNull(v) {
		panic(js.ReadError(nil, "hasOwnProperty"))
	}
	if jsvalue.IsArray(v) {
		if n, ok := jsvalue.ArrayIndex(key); ok {
			return n < uint64(len(jsvalue.Items(v)))
		}
		return key == "length"
	}
	if _, ok := v.(*jsvalue.Map); ok {
		return false
	}
	if jsvalue.IsNumber(v) || js.TypeOf(v) == "boolean" || js.TypeOf(v) == "symbol" || js.TypeOf(v) == "bigint" {
		return false
	}
	panic(&Error{Message: "json-schema: hasOwnProperty of a value of this kind is not modelled"})
}

// match is value.match(pattern) of a string value: whether it matches (a RegExp's own source and flags, any other
// pattern by new RegExp(String(pattern))).
func match(value string, pattern any) bool {
	if re, ok := pattern.(*jsvalue.RegExp); ok && re != nil {
		return jsre.Compile(re.Source, re.Flags).Test(value)
	}
	if jsvalue.IsUndefined(pattern) {
		return true
	}
	return jsre.Compile(jsvalue.ToString(pattern), "").Test(value)
}

// ValidateOptions is exports._validate(instance, schema, options): {valid, errors}, with the options changing (a
// property's name, or false), coerce (a function of a value and its schema, called with options as this, whose
// result replaces the value), filter (properties the schema does not allow are deleted) and existingOnly (missing
// properties are not checked).
func ValidateOptions(instance, schema, options any) *jsvalue.Object {
	if !jsvalue.Truthy(options) {
		options = jsvalue.NewObject()
	}
	v := &validation{options: options, changing: get(options, "changing"), errors: jsvalue.NewArray()}

	if jsvalue.Truthy(schema) {
		var i any = ""
		if jsvalue.Truthy(v.changing) {
			i = v.changing
		}
		v.checkProp(instance, schema, "", i)
	}
	if !jsvalue.Truthy(v.changing) && jsvalue.Truthy(instance) && jsvalue.Truthy(get(instance, "$schema")) {
		v.checkProp(instance, get(instance, "$schema"), "", "")
	}
	return jsvalue.NewObject("valid", v.errors.Len() == 0, "errors", v.errors)
}

type validation struct {
	options  any
	changing any
	errors   *jsvalue.Array
}

func (v *validation) getType(schema any) any {
	if t := get(schema, "type"); jsvalue.Truthy(t) {
		return t
	}
	name := get(schema, "name")
	ctor := get(primitiveConstructors, jsop.Key(name))
	if !js.Loose(ctor, schema) {
		return false
	}
	name = get(schema, "name")
	s, ok := name.(string)
	if !ok {
		arrayMethod(name, "toLowerCase", "schema.name.toLowerCase")
	}
	return jsvalue.ToLowerCase(s)
}

// errorObject is {property: path, message}.
func errorObject(path, message any) *jsvalue.Object {
	return jsvalue.NewObject("property", path, "message", message)
}

// concat is a.concat(b): a new array of a's elements and b's (its elements where it is an array, itself otherwise).
func concat(a *jsvalue.Array, b any) *jsvalue.Array {
	out := jsvalue.NewArray(a.Items()...)
	if jsvalue.IsArray(b) {
		out.Push(jsvalue.Items(b)...)
	} else {
		out.Push(b)
	}
	return out
}

// checkProp validates a value against a property definition; it gives null, as the original's does.
func (v *validation) checkProp(value, schema any, path any, i any) any {
	var l any
	if jsvalue.Truthy(path) {
		switch {
		case jsvalue.IsNumber(i):
			path = jsop.Add(path, jsop.Add(jsop.Add("[", i), "]"))
		case jsvalue.IsUndefined(i):
			path = jsop.Add(path, "")
		default:
			path = jsop.Add(path, jsop.Add(".", i))
		}
	} else {
		path = jsop.Add(path, i)
	}
	addError := func(message any) {
		v.errors.Push(errorObject(path, message))
	}

	if (js.TypeOf(schema) != "object" || isArray(schema)) && (jsvalue.Truthy(path) || js.TypeOf(schema) != "function") &&
		!(jsvalue.Truthy(schema) && jsvalue.Truthy(v.getType(schema))) {
		if js.TypeOf(schema) == "function" {
			if !instanceOf(value, schema) {
				addError(jsop.Add("is not an instance of the class/constructor ", get(schema, "name")))
			}
		} else if jsvalue.Truthy(schema) {
			addError(jsop.Add("Invalid schema/property definition ", schema))
		}
		return nil
	}
	if jsvalue.Truthy(v.changing) && jsvalue.Truthy(get(schema, "readonly")) {
		addError("is a readonly field, it can not be changed")
	}
	if jsvalue.Truthy(get(schema, "extends")) { // if it extends another schema, it must pass that schema as well
		v.checkProp(value, get(schema, "extends"), path, i)
	}
	// validate a value against a type definition
	var checkType func(typ, value any) *jsvalue.Array
	checkType = func(typ, value any) *jsvalue.Array {
		if jsvalue.Truthy(typ) {
			if t, ok := typ.(string); ok && t != "any" {
				mismatch := false
				if t == "null" {
					mismatch = !js.Same(value, nil)
				} else {
					mismatch = js.TypeOf(value) != t
				}
				if mismatch && !(isArray(value) && t == "array") && !(isDate(value) && t == "date") &&
					!(t == "integer" && isInteger(value)) {
					message := jsop.Add(jsop.Add(jsop.Add(jsop.Add(jsop.Add(value, " - "), js.TypeOf(value)),
						" value found, but a "), t), " is required")
					return jsvalue.NewArray(errorObject(path, message))
				}
			}
			if isArray(typ) {
				unionErrors := jsvalue.NewArray()
				items := jsvalue.Items(typ)
				for j := 0; j < len(items); j++ { // a union type
					if unionErrors = checkType(items[j], value); unionErrors.Len() == 0 {
						break
					}
				}
				if unionErrors.Len() != 0 {
					return unionErrors
				}
			} else if js.TypeOf(typ) == "object" {
				priorErrors := v.errors
				v.errors = jsvalue.NewArray()
				v.checkProp(value, typ, path, jsvalue.Undefined{})
				theseErrors := v.errors
				v.errors = priorErrors
				return theseErrors
			}
		}
		return jsvalue.NewArray()
	}
	if jsvalue.IsUndefined(value) {
		if jsvalue.Truthy(get(schema, "required")) {
			addError("is missing and it is required")
		}
	} else {
		prior := v.errors // read before the call, as errors.concat(...) reads it
		v.errors = concat(prior, checkType(v.getType(schema), value))
		if disallow := get(schema, "disallow"); jsvalue.Truthy(disallow) && checkType(get(schema, "disallow"), value).Len() == 0 {
			addError(" disallowed value was matched")
		}
		if !js.Same(value, nil) {
			if isArray(value) {
				if jsvalue.Truthy(get(schema, "items")) {
					itemsIsArray := isArray(get(schema, "items"))
					propDef := get(schema, "items")
					i = 0.0
					l = get(value, "length")
					for ; jsop.Less(i, l); i = jsop.Add(i, 1.0) {
						key := jsvalue.ToString(i)
						if itemsIsArray {
							propDef = get(get(schema, "items"), key)
						}
						if jsvalue.Truthy(get(v.options, "coerce")) {
							assign(value, key, jsop.Call(get(v.options, "coerce"), v.options, "options.coerce", get(value, key), propDef))
						}
						prior := v.errors
						concat(prior, v.checkProp(get(value, key), propDef, path, i))
					}
				}
				if minItems := get(schema, "minItems"); jsvalue.Truthy(minItems) && jsop.Less(get(value, "length"), get(schema, "minItems")) {
					addError(jsop.Add(jsop.Add("There must be a minimum of ", get(schema, "minItems")), " in the array"))
				}
				if maxItems := get(schema, "maxItems"); jsvalue.Truthy(maxItems) && jsop.Greater(get(value, "length"), get(schema, "maxItems")) {
					addError(jsop.Add(jsop.Add("There must be a maximum of ", get(schema, "maxItems")), " in the array"))
				}
			} else if jsvalue.Truthy(get(schema, "properties")) || jsvalue.Truthy(get(schema, "additionalProperties")) {
				prior := v.errors
				concat(prior, v.checkObj(value, get(schema, "properties"), path, get(schema, "additionalProperties")))
			}
			if jsvalue.Truthy(get(schema, "pattern")) {
				if s, ok := value.(string); ok && !match(s, get(schema, "pattern")) {
					addError(jsop.Add("does not match the regex pattern ", get(schema, "pattern")))
				}
			}
			if jsvalue.Truthy(get(schema, "maxLength")) {
				if s, ok := value.(string); ok && jsop.Greater(float64(jsvalue.Len16(s)), get(schema, "maxLength")) {
					addError(jsop.Add(jsop.Add("may only be ", get(schema, "maxLength")), " characters long"))
				}
			}
			if jsvalue.Truthy(get(schema, "minLength")) {
				if s, ok := value.(string); ok && jsop.Less(float64(jsvalue.Len16(s)), get(schema, "minLength")) {
					addError(jsop.Add(jsop.Add("must be at least ", get(schema, "minLength")), " characters long"))
				}
			}
			if !jsvalue.IsUndefined(get(schema, "minimum")) && js.TypeOf(value) == js.TypeOf(get(schema, "minimum")) &&
				jsop.Greater(get(schema, "minimum"), value) {
				addError(jsop.Add("must have a minimum value of ", get(schema, "minimum")))
			}
			if !jsvalue.IsUndefined(get(schema, "maximum")) && js.TypeOf(value) == js.TypeOf(get(schema, "maximum")) &&
				jsop.Less(get(schema, "maximum"), value) {
				addError(jsop.Add("must have a maximum value of ", get(schema, "maximum")))
			}
			if jsvalue.Truthy(get(schema, "enum")) {
				enumer := get(schema, "enum")
				l = get(enumer, "length")
				found := false
				for j := 0.0; jsop.Less(j, l); j++ {
					if js.Same(get(enumer, jsvalue.ToString(j)), value) {
						found = true
						break
					}
				}
				if !found {
					if !jsvalue.IsArray(enumer) {
						arrayMethod(enumer, "join", "enumer.join")
					}
					addError(jsop.Add("does not have a value in the enumeration ", jsvalue.JoinArray(enumer, ", ")))
				}
			}
			if js.TypeOf(get(schema, "maxDecimal")) == "number" {
				text := toString(value)
				source := `\.[0-9]{` + jsvalue.ToString(jsop.Add(get(schema, "maxDecimal"), 1.0)) + ",}"
				if jsre.Compile(source, "").Test(text) {
					addError(jsop.Add(jsop.Add("may only have ", get(schema, "maxDecimal")), " digits of decimal places"))
				}
			}
		}
	}
	return nil
}

func isDate(v any) bool {
	_, ok := v.(*jsvalue.Date)
	return ok
}

// toString is value.toString() of a value that is not null or undefined: a number's own string (Number.prototype's
// toString), a string itself, a boolean's, an array joined, an object's "[object Object]" (an own toString method is
// not modelled).
func toString(value any) string {
	if jsvalue.IsNumber(value) {
		return jsnum.String(jsvalue.Float(value))
	}
	switch x := value.(type) {
	case jsvalue.Symbol:
		return x.String()
	case *jsvalue.Object:
		if x != nil {
			if f, ok := x.Lookup("toString"); ok {
				_ = f
				panic(&Error{Message: "json-schema: a toString of the value's own is not modelled"})
			}
		}
	}
	if _, ok := value.(interface{ HasOwnProperty(string) bool }); ok {
		if _, fn := value.(*jsfunc.Func); !fn {
			if _, obj := value.(*jsvalue.Object); !obj {
				get(value, "toString")
				panic(js.NotAFunction("value.toString"))
			}
		}
	}
	return jsvalue.ToString(value)
}

// checkObj validates an object against a schema's properties; it gives the errors.
func (v *validation) checkObj(instance, objTypeDef, path, additionalProp any) *jsvalue.Array {
	var i string
	var value any
	if js.TypeOf(objTypeDef) == "object" {
		if js.TypeOf(instance) != "object" || isArray(instance) {
			v.errors.Push(errorObject(path, "an object is required"))
		}

		for _, key := range forIn(objTypeDef) {
			i = key
			if hasOwnProperty(objTypeDef, i, "objTypeDef") && i != "__proto__" && i != "constructor" {
				if hasOwnProperty(instance, i, "instance") {
					value = get(instance, i)
				} else {
					value = jsvalue.Undefined{}
				}
				// skip _not_ specified properties
				if jsvalue.IsUndefined(value) && jsvalue.Truthy(get(v.options, "existingOnly")) {
					continue
				}
				propDef := get(objTypeDef, i)
				// set default
				if jsvalue.IsUndefined(value) && jsvalue.Truthy(get(propDef, "default")) {
					value = get(propDef, "default")
					assign(instance, i, value)
				}
				if jsvalue.Truthy(get(v.options, "coerce")) && js.Has(instance, i) {
					value = jsop.Call(get(v.options, "coerce"), v.options, "options.coerce", value, propDef)
					assign(instance, i, value)
				}
				v.checkProp(value, propDef, path, i)
			}
		}
	}
	for _, key := range forIn(instance) {
		i = key
		if hasOwnProperty(instance, i, "instance") && !(charAt(i, 0) == "_" && charAt(i, 1) == "_") &&
			jsvalue.Truthy(objTypeDef) && !jsvalue.Truthy(get(objTypeDef, i)) && js.Same(additionalProp, false) {
			if jsvalue.Truthy(get(v.options, "filter")) {
				remove(instance, i)
				continue
			}
			v.errors.Push(errorObject(path, "The property "+i+
				" is not defined in the schema and the schema does not allow additional properties"))
		}
		var requires any = objTypeDef
		if jsvalue.Truthy(requires) {
			requires = get(objTypeDef, i)
			if jsvalue.Truthy(requires) {
				requires = get(get(objTypeDef, i), "requires")
			}
		}
		if jsvalue.Truthy(requires) && !js.Has(instance, jsop.Key(requires)) {
			v.errors.Push(errorObject(path, jsop.Add(jsop.Add("the presence of the property "+i+" requires that ", requires),
				" also be present")))
		}
		value = get(instance, i)
		if jsvalue.Truthy(additionalProp) && (!(jsvalue.Truthy(objTypeDef) && js.TypeOf(objTypeDef) == "object") ||
			!js.Has(objTypeDef, i)) {
			if jsvalue.Truthy(get(v.options, "coerce")) {
				value = jsop.Call(get(v.options, "coerce"), v.options, "options.coerce", value, additionalProp)
				assign(instance, i, value)
			}
			v.checkProp(value, additionalProp, path, i)
		}
		if !jsvalue.Truthy(v.changing) && jsvalue.Truthy(value) && jsvalue.Truthy(get(value, "$schema")) {
			// errors = errors.concat(...): the array is read before the call, which may give errors another one
			prior := v.errors
			v.errors = concat(prior, v.checkProp(value, get(value, "$schema"), path, i))
		}
	}
	return v.errors
}

// charAt is s.charAt(n): the code unit at n, or "".
func charAt(s string, n int) string {
	if u, ok := jsop.Get(s, strconv.Itoa(n)).(string); ok {
		return u
	}
	return ""
}
