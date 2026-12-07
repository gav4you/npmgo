// Copyright (c) 2005-2015, The Dojo Foundation. Licensed under AFL-2.1 OR BSD-3-Clause (see LICENSE); this
// translation is distributed under the BSD-3-Clause option.
// Translated to Go by the npmgo contributors from json-schema 0.4.0 (lib/links.js).

// Package links is a Go translation of json-schema@0.4.0's lib/links.js, the JSON Schema link handler, which a program
// loads by path ("json-schema/lib/links": the package has no "exports"). The original copyright notice and its dual
// licence are preserved in LICENSE.
//
// Its module has cacheLinks (CacheLinks, a variable of the process, true by default), getLink (GetLink) and
// substitute (Substitute). GetLink writes the link templates it finds onto the schema (__linkTemplates) where
// CacheLinks is truthy, and reads them back from there, as the original does. The original is sloppy code: an
// assignment to a primitive schema does nothing. The template's {property} parts are found as the original's
// /\{([^\}]*)\}/g finds them, over UTF-16 code units; a property name is decoded with decodeURIComponent (V8's
// URIError for a malformed one).
package links

import (
	"strings"
	"unicode/utf16"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// TypeError is JavaScript's TypeError, which the functions panic with where V8 throws one.
	TypeError = jsvalue.TypeError
	// Error is the *jsvalue.Error that the functions panic with for what they do not model.
	Error = jsvalue.Error
)

// URIError is JavaScript's URIError: "URI malformed".
type URIError struct{ Message string }

func (e *URIError) Error() string { return e.Message }

// CacheLinks is exports.cacheLinks.
var CacheLinks any = true

func get(v any, key string) any { return jsop.Get(v, key) }

// assign is v[key] = value of sloppy code.
func assign(v any, key string, value any) {
	switch x := v.(type) {
	case *jsvalue.Object:
		if x != nil {
			x.Put(key, value)
			return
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
		panic(&Error{Message: "json-schema/lib/links: an assignment to a value of this kind is not modelled"})
	}
}

// GetLink is getLink(relation, instance, schema): the URI of the link of that relation, its template's {property}
// parts substituted from instance, or the falsy template.
func GetLink(relation, instance, schema any) any {
	links := get(schema, "__linkTemplates")
	if !jsvalue.Truthy(links) {
		l := jsvalue.NewObject()
		links = l
		schemaLinks := get(schema, "links")
		if jsvalue.Truthy(schemaLinks) && jsvalue.IsArray(schemaLinks) {
			for _, link := range jsvalue.Items(schemaLinks) {
				l.Put(jsop.Key(get(link, "rel")), get(link, "href"))
			}
		}
		if jsvalue.Truthy(CacheLinks) {
			assign(schema, "__linkTemplates", links)
		}
	}
	linkTemplate := get(links, jsop.Key(relation))
	if !jsvalue.Truthy(linkTemplate) {
		return linkTemplate
	}
	return Substitute(linkTemplate, instance)
}

// Substitute is substitute(linkTemplate, instance): each {property} of the template replaced with
// instance[decodeURIComponent(property)], an array as "(a,b)".
func Substitute(linkTemplate, instance any) string {
	s, ok := linkTemplate.(string)
	if !ok {
		if jsvalue.IsNullish(linkTemplate) {
			panic(js.ReadError(linkTemplate, "replace"))
		}
		if js.IsFunction(get(linkTemplate, "replace")) {
			panic(&Error{Message: "json-schema/lib/links: a replace method of the template's own is not modelled"})
		}
		panic(js.NotAFunction("linkTemplate.replace"))
	}
	units := utf16.Encode([]rune(s))
	var out strings.Builder
	last := 0
	for i := 0; i < len(units); i++ {
		if units[i] != '{' {
			continue
		}
		j := i + 1
		for j < len(units) && units[j] != '}' {
			j++
		}
		if j == len(units) {
			continue // no closing brace: no match here
		}
		out.WriteString(string(utf16.Decode(units[last:i])))
		property := string(utf16.Decode(units[i+1 : j]))
		out.WriteString(jsvalue.ToString(replacement(property, instance)))
		last = j + 1
		i = j
	}
	out.WriteString(string(utf16.Decode(units[last:])))
	return out.String()
}

func replacement(property string, instance any) any {
	key, err := jsvalue.DecodeURIComponent(property)
	if err != nil {
		panic(&URIError{Message: "URI malformed"})
	}
	value := get(instance, key)
	if jsvalue.IsArray(value) {
		// the value is an array, it should produce a URI like /Table/(4,5,8) and store.get() should handle that as an array of values
		return "(" + jsvalue.JoinArray(value, ",") + ")"
	}
	return value
}
