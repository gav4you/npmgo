// Copyright 2019 Amazon.com, Inc. or its affiliates. All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0
//
// Translated to Go by the npmgo contributors from @smithy/protocol-http 5.3.11 (dist-cjs/index.js; dist-es/Field.js
// and Fields.js are the same code).

package protocolhttp

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/jsx"
	"github.com/gav4you/npmgo/pkgs/smithy/types"
)

// Field is an instance of the original's Field: a name/value pair of an HTTP header or trailer. Its properties are
// any values, as JavaScript's are (the original's types say a string name, a FieldPosition kind and an array of
// strings). It is a host object (internal/js's Getter, Haser and Keyser), so JavaScript readings of it see its own
// properties name, kind and values, in that order, and the methods of Field.prototype.
type Field struct {
	Name, Kind, Values any
	methods            map[string]any
}

// NewField is new Field({ name, kind = FieldPosition.HEADER, values = [] }): the three properties are read from
// options in that order (a default when undefined; values a new *jsvalue.Array). Destructuring null or undefined panics
// with V8's TypeError ("Cannot destructure property 'name' of 'undefined' as it is undefined."). An array, a typed
// array, a Set and a Map inherit a values method, which is then the field's values (a *Method).
func NewField(options any) *Field {
	if jsvalue.IsUndefined(options) {
		panic(js.TypeError("Cannot destructure property 'name' of 'undefined' as it is undefined."))
	}
	if jsvalue.IsNull(options) {
		panic(js.TypeError("Cannot destructure property 'name' of 'object null' as it is null."))
	}
	f := &Field{Name: jsx.Get(options, "name"), Kind: jsx.Get(options, "kind"), Values: jsx.Get(options, "values")}
	if m := valuesMethod(options); m != nil && jsvalue.IsUndefined(f.Values) {
		f.Values = m
	}
	if jsvalue.IsUndefined(f.Kind) {
		f.Kind = float64(types.FieldPosition_HEADER)
	}
	if jsvalue.IsUndefined(f.Values) {
		f.Values = jsvalue.NewArray()
	}
	f.methods = map[string]any{
		"add": func(value any) { f.Add(value) }, "set": func(values any) { f.Set(values) },
		"remove": func(value any) { f.Remove(value) }, "toString": func() any { return f.ToString() },
		"get": func() any { return f.GetValues() },
	}
	return f
}

// Method is a function that a value inherits in JavaScript and that the model's property reads do not have: the
// values method of an array (Of is "Array.prototype"), a typed array ("%TypedArray%.prototype"), a Set
// ("Set.prototype") or a Map ("Map.prototype"), which new Field(collection) takes as the field's values. It is a
// function to typeof, the same value at every read, and nothing calls it.
type Method struct{ Of, Name string }

// JSTypeOf reports "function".
func (*Method) JSTypeOf() string { return "function" }

var (
	arrayValues      = &Method{"Array.prototype", "values"}
	typedArrayValues = &Method{"%TypedArray%.prototype", "values"}
	setValues        = &Method{"Set.prototype", "values"}
	mapValues        = &Method{"Map.prototype", "values"}
)

// valuesMethod is the values method that options inherits, or nil.
func valuesMethod(options any) *Method {
	switch x := options.(type) {
	case []byte:
		return typedArrayValues
	case *jsvalue.TypedArray:
		if x != nil {
			return typedArrayValues
		}
	case *jsvalue.Set:
		if x != nil {
			return setValues
		}
	case *jsvalue.Map:
		if x != nil {
			return mapValues
		}
	}
	if jsvalue.IsArray(options) {
		return arrayValues
	}
	return nil
}

// Add is field.add(value): this.values.push(value). A *jsvalue.Array is pushed onto; a Go slice, an array nothing else
// holds, becomes a *jsvalue.Array of its elements and value; any other value is used through its push method (V8's
// TypeError, "this.values.push is not a function", without one).
func (f *Field) Add(value any) {
	switch v := f.Values.(type) {
	case *jsvalue.Array:
		if v != nil {
			v.Push(value)
			return
		}
	}
	if jsvalue.IsArray(f.Values) {
		f.Values = jsvalue.NewArray(append(append([]any(nil), jsvalue.Items(f.Values)...), value)...)
		return
	}
	jsx.CallMethod(f.Values, "push", "this.values.push", value)
}

// Set is field.set(values): this.values = values.
func (f *Field) Set(values any) { f.Values = values }

// Remove is field.remove(value): this.values = this.values.filter((v) => v !== value), a new *jsvalue.Array of the
// elements that are not value (strict equality), or, of a typed array (a []byte is a Uint8Array), a new typed array of
// its kind over a buffer of its own; any other value is used through its filter method (V8's TypeError,
// "this.values.filter is not a function", without one).
func (f *Field) Remove(value any) {
	notValue := func(v any) bool { return !js.Same(v, value) }
	if items, ok := arrayItems(f.Values); ok {
		out := jsvalue.NewArray()
		for _, v := range items {
			if notValue(v) {
				out.Push(v)
			}
		}
		f.Values = out
		return
	}
	if a := typedArray(f.Values); a != nil {
		size := a.Kind().BytesPerElement()
		from := a.Buffer().Bytes()[a.ByteOffset() : a.ByteOffset()+a.ByteLength()]
		kept := []byte{}
		for i := 0; i < a.Length(); i++ {
			if notValue(a.At(i)) {
				kept = append(kept, from[i*size:(i+1)*size]...)
			}
		}
		f.Values = jsvalue.NewTypedArray(a.Kind(), jsvalue.NewArrayBuffer(kept), 0)
		return
	}
	f.Values = jsx.CallMethod(f.Values, "filter", "this.values.filter", func(v any) any { return notValue(v) })
}

// typedArray is v as a typed array (a []byte is a Uint8Array over its bytes), or nil.
func typedArray(v any) *jsvalue.TypedArray {
	switch x := v.(type) {
	case []byte:
		return jsvalue.NewTypedArray(jsvalue.Uint8Array, jsvalue.NewArrayBuffer(x), 0)
	case *jsvalue.TypedArray:
		return x
	}
	return nil
}

// arrayItems is the elements of an array value (an *jsvalue.Array or a Go slice).
func arrayItems(v any) ([]any, bool) {
	if !jsvalue.IsArray(v) {
		return nil, false
	}
	return jsvalue.Items(v), true
}

// String is the string of field.toString() (see ToString, which returns the original's value: a string, unless the
// values are an object whose map and join give something else).
func (f *Field) String() string { return jsvalue.ToString(f.ToString()) }

// ToString is field.toString(): this.values.map((v) => (v.includes(",") || v.includes(" ") ? `"${v}"` : v)).join(", ").
// A value that contains a comma or a space (String.prototype.includes of a string, Array.prototype.includes of an
// array, the value's own includes otherwise; a typed array's includes finds neither) is quoted; a value with no
// includes method panics with V8's TypeError ("v.includes is not a function"); null and undefined join as "". Values
// that are no array are used through their map method, and what it returns through its join (Array.prototype.join of
// an array, %TypedArray%.prototype.join of a typed array, the value's own otherwise), whose result is returned as it
// is.
func (f *Field) ToString() any {
	quote := func(v any) any {
		if jsvalue.Truthy(includes(v, ",")) || jsvalue.Truthy(includes(v, " ")) {
			return `"` + jsvalue.ToString(v) + `"`
		}
		return v
	}
	if items, ok := arrayItems(f.Values); ok {
		mapped := make([]any, len(items))
		for i, v := range items {
			mapped[i] = quote(v)
		}
		return jsvalue.Join(mapped, ", ")
	}
	switch v := f.Values.(type) {
	case []byte, *jsvalue.TypedArray:
		if !jsvalue.IsNull(v) {
			// %TypedArray%.prototype.map calls the callback on each element, a number, whose includes throws.
			if n := jsx.ToNumber(jsx.Get(v, "length")); n > 0 {
				quote(jsx.Get(v, "0"))
			}
			return ""
		}
	}
	mapped := jsx.CallMethod(f.Values, "map", "this.values.map", func(v any) any { return quote(v) })
	if items, ok := arrayItems(mapped); ok {
		return jsvalue.Join(items, ", ")
	}
	if a := typedArray(mapped); a != nil {
		parts := make([]any, a.Length())
		for i := range parts {
			parts[i] = a.At(i)
		}
		return jsvalue.Join(parts, ", ")
	}
	return jsx.CallMethod(mapped, "join", "this.values.map(...).join", ", ")
}

// includes is v.includes(s): a string's String.prototype.includes, an array's Array.prototype.includes (an element
// that is s), a typed array's %TypedArray%.prototype.includes (false: its elements are numbers), or the method v has.
func includes(v any, s string) any {
	if str, ok := v.(string); ok {
		return jsop.IndexOf(str, "v.indexOf", s) != -1.0
	}
	if items, ok := arrayItems(v); ok {
		for _, item := range items {
			if js.Same(item, s) {
				return true
			}
		}
		return false
	}
	if typedArray(v) != nil {
		return false
	}
	return jsx.CallMethod(v, "includes", "v.includes", s)
}

// GetValues is field.get(): this.values. (Get is the host object's property read.)
func (f *Field) GetValues() any { return f.Values }

// Get reads the field's property name: name, kind and values, then the methods of Field.prototype (add, set, remove,
// toString, get; constructor is not modelled and reads Object's), then what every object inherits. (The method get is
// GetValues, and toString is ToString.)
func (f *Field) Get(name string) any {
	switch name {
	case "name":
		return f.Name
	case "kind":
		return f.Kind
	case "values":
		return f.Values
	}
	if m, ok := f.methods[name]; ok {
		return m
	}
	return js.Get(jsvalue.NewObject(), name)
}

// Has is the `in` check of name.
func (f *Field) Has(name string) bool {
	_, isMethod := f.methods[name]
	return name == "name" || name == "kind" || name == "values" || isMethod || js.ObjectPrototypeNames[name]
}

// Keys lists the own keys: name, kind and values.
func (f *Field) Keys() []string { return []string{"name", "kind", "values"} }

// Fields is an instance of the original's Fields: a collection of Field values by lower-case name. Its entries are an
// ordinary object, which also reads what it inherits (GetField("toString") is Object.prototype.toString), and whose
// prototype setField("__proto__" ...) sets (see Entries).
type Fields struct {
	entries  *jsvalue.Object
	proto    any // nil: Object.prototype; otherwise the field set as the prototype
	Encoding any
}

// NewFields is new Fields({ fields = [], encoding = "utf-8" }): fields.forEach(this.setField.bind(this)) (an array's,
// a Set's, a Map's or the value's own forEach; V8's TypeError, "fields.forEach is not a function", without one), then
// the encoding. Reading a property of null or undefined panics with V8's TypeError.
func NewFields(options any) *Fields {
	fields := jsx.Get(options, "fields")
	if jsvalue.IsUndefined(fields) {
		fields = jsvalue.NewArray()
	}
	encoding := jsx.Get(options, "encoding")
	if jsvalue.IsUndefined(encoding) {
		encoding = "utf-8"
	}
	f := &Fields{entries: jsvalue.NewObject(), Encoding: jsvalue.Undefined{}}
	jsx.ForEach(fields, "fields.forEach", func(field, _, _ any) { f.SetField(field) })
	f.Encoding = encoding
	return f
}

// SetField is fields.setField(field): this.entries[field.name.toLowerCase()] = field. A string name is lower-cased as
// JavaScript does; any other name is used through its toLowerCase method (V8's TypeErrors: "field.name.toLowerCase is
// not a function", or the read of null or undefined). The key "__proto__" sets the entries' prototype to the field (an
// object; a primitive changes nothing), as the assignment does in JavaScript, and creates no property.
func (f *Fields) SetField(field any) {
	key := lowerCase(jsx.Get(field, "name"), "field.name.toLowerCase")
	if s, ok := key.(jsvalue.Symbol); ok {
		f.entries.SetSymbol(s, field)
		return
	}
	k := jsvalue.ToString(key)
	if k == "__proto__" && !f.entries.Has(k) {
		if js.IsObject(field) {
			f.proto = field
		}
		return
	}
	f.entries.Set(k, field)
}

// lowerCase is name.toLowerCase(): String.prototype.toLowerCase of a string, the method of anything else.
func lowerCase(name any, expr string) any {
	if s, ok := name.(string); ok {
		return jsvalue.ToLowerCase(s)
	}
	return jsx.CallMethod(name, "toLowerCase", expr)
}

// GetField is fields.getField(name): this.entries[name.toLowerCase()] (name as SetField takes it), read through the
// prototype: the field set as it, then Object.prototype ("__proto__" reads the prototype itself, ObjectPrototype until
// a field is set as it).
func (f *Fields) GetField(name any) any {
	key := lowerCase(name, "name.toLowerCase")
	if s, ok := key.(jsvalue.Symbol); ok {
		return f.entries.GetSymbol(s)
	}
	k := jsvalue.ToString(key)
	if v, found := f.entries.Lookup(k); found {
		return v
	}
	if k == "__proto__" {
		if f.proto == nil {
			return ObjectPrototype
		}
		return f.proto
	}
	if f.proto != nil {
		return js.Get(f.proto, k)
	}
	return js.Get(jsvalue.NewObject(), k)
}

// RemoveField is fields.removeField(name): delete this.entries[name.toLowerCase()] (an own property only; the
// prototype stays).
func (f *Fields) RemoveField(name any) {
	key := lowerCase(name, "name.toLowerCase")
	if s, ok := key.(jsvalue.Symbol); ok {
		f.entries.DeleteSymbol(s)
		return
	}
	f.entries.Delete(jsvalue.ToString(key))
}

// GetByType is fields.getByType(kind): Object.values(this.entries).filter((field) => field.kind === kind), a new
// *jsvalue.Array in the entries' order.
func (f *Fields) GetByType(kind any) *jsvalue.Array {
	out := jsvalue.NewArray()
	for _, k := range f.entries.Keys() {
		field := f.entries.Get(k)
		if js.Same(jsx.Get(field, "kind"), kind) {
			out.Push(field)
		}
	}
	return out
}

// Entries returns the entries' own properties (the object itself) and their prototype: nil for Object.prototype, or
// the field a "__proto__" name set as it.
func (f *Fields) Entries() (own *jsvalue.Object, proto any) { return f.entries, f.proto }

// Prototype is an object the model has no other value for.
type Prototype struct{ name string }

// String is the object's name.
func (p *Prototype) String() string { return p.name }

// ObjectPrototype is Object.prototype, which GetField("__proto__") reads until a field is set as the prototype.
var ObjectPrototype = &Prototype{"Object.prototype"}
