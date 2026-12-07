// Copyright (c) 2015 Douglas Christopher Wilson. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from content-type 1.0.5 (index.js).

// Package contenttype is a Go translation of the npm package content-type@1.0.5
// (https://github.com/jshttp/content-type): it parses and formats the HTTP Content-Type header (RFC 7231). The
// original copyright notice and MIT license are preserved in LICENSE.
//
// The package has one build (index.js), which every export condition loads.
//
// Values are JavaScript values in npmgo's model (see internal/js): Format reads obj.type and obj.parameters, and the
// keys of the parameters (Object.keys), through internal/jsop; Parse takes a string, or a request- or response-like
// object whose getHeader method (called with the object as this) or headers['content-type'] gives one. A *ContentType
// is the original's ContentType object: its Parameters object has no prototype in JavaScript (Object.create(null)), so
// that any name, "__proto__" too, is an own property of it.
//
// Strings: positions are UTF-16 code units where the original counts them. The expressions are Go expressions with
// the JavaScript ones' meaning: their classes hold only characters below U+0100, so the two halves of an astral
// character, which JavaScript matches one at a time, match none of them, as the whole character matches none here.
package contenttype

import (
	"regexp"
	"sort"
	"strings"
	"unicode/utf16"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// TypeError is JavaScript's TypeError, which Format and Parse panic with.
type TypeError = jsvalue.TypeError

const tchar = "[!#$%&'*+.^_`|~0-9A-Za-z-]"

var (
	// paramSearch is PARAM_REGEXP, which the original searches with from a position (its lastIndex).
	paramSearch = regexp.MustCompile(`; *(` + tchar + `+) *= *("(?:[\x{000b}\x{0020}\x{0021}\x{0023}-\x{005b}\x{005d}-\x{007e}\x{0080}-\x{00ff}]|\\[\x{000b}\x{0020}-\x{00ff}])*"|` + tchar + `+) *`)
	textRegExp  = regexp.MustCompile(`^[\x{000b}\x{0020}-\x{007e}\x{0080}-\x{00ff}]+$`)
	tokenRegExp = regexp.MustCompile(`^` + tchar + `+$`)
	qescRegExp  = regexp.MustCompile(`\\([\x{000b}\x{0020}-\x{00ff}])`)
	quoteRegExp = regexp.MustCompile(`([\\"])`)
	typeRegExp  = regexp.MustCompile(`^` + tchar + `+/` + tchar + `+$`)
)

// test is RE.test(v) for an expression with no g flag: v's string (a symbol throws V8's TypeError).
func test(re *regexp.Regexp, v any) bool {
	return re.MatchString(jsvalue.ToString(v))
}

// ContentType is the original's ContentType: the media type, in lower case, and its parameters.
type ContentType struct {
	Parameters *jsvalue.Object
	Type       string
}

// Get reads a property of the object (parameters, type), so that a *ContentType can be given to Format.
func (c *ContentType) Get(key string) any {
	switch key {
	case "parameters":
		return c.Parameters
	case "type":
		return c.Type
	}
	return js.Get(jsvalue.NewObject(), key)
}

// Keys lists its own keys, in the order the constructor makes them.
func (c *ContentType) Keys() []string { return []string{"parameters", "type"} }

// Format is the original's format(obj): obj.type, followed by "; name=value" for each of obj.parameters' own keys in
// sorted order, each value quoted where it is no token. It panics with a TypeError for an obj that is no object, a
// type that is no media type, a parameter name that is no token, or a value that is no text. A type that is no string
// but whose string is a media type is given back as it is when there are no parameters (as the original returns it).
func Format(obj any) any {
	if !jsvalue.Truthy(obj) || js.TypeOf(obj) != "object" {
		panic(&TypeError{Message: "argument obj is required"})
	}

	parameters := jsop.Get(obj, "parameters")
	typ := jsop.Get(obj, "type")

	if !jsvalue.Truthy(typ) || !test(typeRegExp, typ) {
		panic(&TypeError{Message: "invalid type"})
	}

	var str any = typ

	// append parameters
	if jsvalue.Truthy(parameters) && js.TypeOf(parameters) == "object" {
		params := objectKeys(parameters)
		sort.SliceStable(params, func(i, j int) bool { return lessUTF16(params[i], params[j]) })

		for _, param := range params {
			if !tokenRegExp.MatchString(param) {
				panic(&TypeError{Message: "invalid parameter name"})
			}

			str = jsop.Add(str, "; "+param+"="+qstring(jsop.Get(parameters, param)))
		}
	}

	return str
}

// objectKeys is Object.keys(v) for an object: its own enumerable string keys (a host object's through OwnPropertyKeys and HasOwnProperty, as a Proxy's ownKeys and getOwnPropertyDescriptor).
func objectKeys(v any) []string {
	switch x := v.(type) {
	case interface {
		OwnPropertyKeys() []string
		HasOwnProperty(key string) bool
	}:
		var out []string
		for _, k := range x.OwnPropertyKeys() {
			if x.HasOwnProperty(k) {
				out = append(out, k)
			}
		}
		return out
	case *ContentType:
		return x.Keys()
	case []byte:
		out := make([]string, len(x))
		for i := range out {
			out[i] = jsvalue.ToString(i)
		}
		return out
	}
	return jsop.ForIn(v)
}

// lessUTF16 is a < b for strings, by UTF-16 code units (the default order of Array.prototype.sort).
func lessUTF16(a, b string) bool {
	x, y := utf16.Encode([]rune(a)), utf16.Encode([]rune(b))
	for i := 0; i < len(x) && i < len(y); i++ {
		if x[i] != y[i] {
			return x[i] < y[i]
		}
	}
	return len(x) < len(y)
}

// Parse is the original's parse(string): the media type of a Content-Type header (in lower case) and its parameters
// (names in lower case, quoted values unquoted). A request- or response-like object gives its header (getContentType).
// It panics with a TypeError for a falsy argument, a header that is no string, a media type that is invalid, or
// parameters that are not of the header's syntax.
func Parse(str any) *ContentType {
	if !jsvalue.Truthy(str) {
		panic(&TypeError{Message: "argument string is required"})
	}

	// support req/res-like objects as argument
	var header any = str
	if js.TypeOf(str) == "object" {
		header = getContentType(str)
	}

	h, ok := header.(string)
	if !ok {
		panic(&TypeError{Message: "argument string is required to be a string"})
	}

	index := strings.IndexByte(h, ';') // a byte offset; the original's index is in code units
	var typ string
	if index != -1 {
		typ = jsvalue.Trim(h[:index])
	} else {
		typ = jsvalue.Trim(h)
	}

	if !typeRegExp.MatchString(typ) {
		panic(&TypeError{Message: "invalid media type"})
	}

	obj := &ContentType{Parameters: jsvalue.NewObject(), Type: jsvalue.ToLowerCase(typ)}

	// parse parameters
	if index != -1 {
		// PARAM_REGEXP.lastIndex = index; while ((match = PARAM_REGEXP.exec(header))) ...: each search starts where
		// the last match ended, which is index while the matches follow each other; a match found further on throws
		for {
			loc := paramSearch.FindStringSubmatchIndex(h[index:])
			if loc == nil {
				break
			}
			if loc[0] != 0 {
				panic(&TypeError{Message: "invalid parameter format"})
			}

			key := jsvalue.ToLowerCase(h[index+loc[2] : index+loc[3]])
			value := h[index+loc[4] : index+loc[5]]
			index += loc[1]

			if value[0] == '"' {
				// remove quotes
				value = value[1 : len(value)-1]

				// remove escapes
				if strings.IndexByte(value, '\\') != -1 {
					value = qescRegExp.ReplaceAllString(value, "$1")
				}
			}

			obj.Parameters.Set(key, value)
		}

		if index != len(h) {
			panic(&TypeError{Message: "invalid parameter format"})
		}
	}

	return obj
}

// getContentType is the original's getcontenttype(obj): obj.getHeader('content-type') (called with obj as this) when
// getHeader is a function, otherwise obj.headers['content-type'] when obj.headers is an object (null too).
func getContentType(obj any) string {
	var header any = jsvalue.Undefined{}

	if getHeader := jsop.Get(obj, "getHeader"); js.IsFunction(getHeader) {
		// res-like
		header = jsop.Call(jsop.Get(obj, "getHeader"), obj, "obj.getHeader", "content-type")
	} else if js.TypeOf(jsop.Get(obj, "headers")) == "object" {
		// req-like
		header = jsop.Get(obj, "headers")
		if jsvalue.Truthy(header) {
			header = jsop.Get(jsop.Get(obj, "headers"), "content-type")
		}
	}

	h, ok := header.(string)
	if !ok {
		panic(&TypeError{Message: "content-type header is missing from object"})
	}

	return h
}

// qstring is the original's qstring(val): String(val), quoted (with \ before each \ and ") unless it is a token. It
// panics with a TypeError for a non-empty value that is no text.
func qstring(val any) string {
	str := jsvalue.String(val)

	// no need to quote tokens
	if tokenRegExp.MatchString(str) {
		return str
	}

	if str != "" && !textRegExp.MatchString(str) {
		panic(&TypeError{Message: "invalid parameter value"})
	}

	return `"` + quoteRegExp.ReplaceAllString(str, `\$1`) + `"`
}
