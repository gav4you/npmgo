// Copyright (c) 2017 Titus Wormer <tituswormer@gmail.com>, (c) 2017 Victor Felder <victor@draft.li>. MIT License
// (see LICENSE).
// Translated to Go by the npmgo contributors from mdast-util-phrasing 4.1.0 (lib/index.js, index.js).

// Package mdastutilphrasing is a Go translation of the npm package mdast-util-phrasing@4.1.0
// (https://github.com/syntax-tree/mdast-util-phrasing): it checks if a node is phrasing content. The original
// copyright notice and MIT license are preserved in LICENSE.
//
// The package has one build (lib/index.js), which every export condition loads.
package mdastutilphrasing

import (
	"github.com/gav4you/npmgo/internal/jsvalue"
	unistutilis "github.com/gav4you/npmgo/pkgs/unist-util-is"
)

// Phrasing checks if the given value is phrasing content (the original's phrasing(node)): a node (anything that is an
// object with a "type" property, in npmgo's model; see unist-util-is) whose type is one of break, delete, emphasis,
// footnote (to do: next major: removed since footnotes were added to GFM), footnoteReference, image, imageReference,
// inlineCode, inlineMath (enabled by mdast-util-math), link, linkReference, mdxJsxTextElement and mdxTextExpression
// (enabled by mdast-util-mdx), strong, text and textDirective (enabled by mdast-util-directive).
//
// > 👉 **Note**: Excludes `html`, which can be both phrasing or flow.
//
// It is the check unist-util-is's Convert makes of that list of types, made when the package starts, as the
// original's module makes it: call it as Phrasing.Call(node, index, parent), or as a function of the model (CallThis,
// CallJS). It reads the node's type once for each type it tries, in the order above, until one is the node's.
var Phrasing = unistutilis.Convert(jsvalue.NewArray(
	"break",
	"delete",
	"emphasis",
	// To do: next major: removed since footnotes were added to GFM.
	"footnote",
	"footnoteReference",
	"image",
	"imageReference",
	"inlineCode",
	// Enabled by `mdast-util-math`:
	"inlineMath",
	"link",
	"linkReference",
	// Enabled by `mdast-util-mdx`:
	"mdxJsxTextElement",
	// Enabled by `mdast-util-mdx`:
	"mdxTextExpression",
	"strong",
	"text",
	// Enabled by `mdast-util-directive`:
	"textDirective",
))
