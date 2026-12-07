// Copyright (c) Felix Böhm. BSD-2-Clause License (see LICENSE).
// Translated to Go by the npmgo contributors from domelementtype 2.3.0 (lib/index.js and lib/esm/index.js).

// Package domelementtype is a Go translation of the npm package domelementtype@2.3.0
// (https://github.com/fb55/domelementtype): the types of the nodes of htmlparser2's DOM. The original copyright notice
// and BSD-2-Clause license are preserved in LICENSE.
//
// The package has a require build (lib/index.js) and an import build (lib/esm/index.js), the same code, which the
// parity tests run on the same calls. Its ElementType is a TypeScript enum, a plain object that a program can change:
// ElementType here, a *jsvalue.Object of the nine types, which IsTag reads at each call as the original does. The
// constants Root, Text, ... are the module's copies of the enum's values, made when it is loaded.
package domelementtype

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// TypeError is JavaScript's TypeError, which IsTag panics with where V8 throws one.
type TypeError = jsvalue.TypeError

// Types of elements found in htmlparser2's DOM (exports for backwards compatibility: the enum's values).
const (
	// Root is the type for the root element of a document.
	Root = "root"
	// Text is the type for Text.
	Text = "text"
	// Directive is the type for <? ... ?>.
	Directive = "directive"
	// Comment is the type for <!-- ... -->.
	Comment = "comment"
	// Script is the type for <script> tags.
	Script = "script"
	// Style is the type for <style> tags.
	Style = "style"
	// Tag is the type for any tag.
	Tag = "tag"
	// CDATA is the type for <![CDATA[ ... ]]>.
	CDATA = "cdata"
	// Doctype is the type for <!doctype ...>.
	Doctype = "doctype"
)

// ElementType is the enum ElementType: {Root: "root", Text: "text", ...}.
var ElementType = jsvalue.NewObject(
	"Root", Root,
	"Text", Text,
	"Directive", Directive,
	"Comment", Comment,
	"Script", Script,
	"Style", Style,
	"Tag", Tag,
	"CDATA", CDATA,
	"Doctype", Doctype,
)

// IsTag is isTag(elem): whether elem.type is ElementType's Tag, Script or Style (elem.type is read for each
// comparison, as the original reads it).
func IsTag(elem any) bool {
	return js.Same(jsop.Get(elem, "type"), ElementType.Get("Tag")) ||
		js.Same(jsop.Get(elem, "type"), ElementType.Get("Script")) ||
		js.Same(jsop.Get(elem, "type"), ElementType.Get("Style"))
}
