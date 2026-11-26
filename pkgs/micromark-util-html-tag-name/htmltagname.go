// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-util-html-tag-name 2.0.1 (index.js).

// Package micromarkutilhtmltagname is a Go translation of the npm package micromark-util-html-tag-name@2.0.1
// (https://github.com/micromark/micromark/tree/main/packages/micromark-util-html-tag-name): the lists of HTML tag
// names that CommonMark's HTML (flow) treats specially. The original copyright notice and MIT license are preserved
// in LICENSE.
//
// The package has one build (index.js), which every export condition loads. The lists are slices, which a program
// can change, as it can change the JavaScript arrays; micromark only reads them.
package micromarkutilhtmltagname

// HtmlBlockNames is the list of lowercase HTML “block” tag names.
//
// The list, when parsing HTML (flow), results in more relaxed rules (condition 6). Because they are known blocks,
// the HTML-like syntax doesn’t have to be strictly parsed. For tag names not in this list, a more strict algorithm
// (condition 7) is used to detect whether the HTML-like syntax is seen as HTML (flow) or not.
//
// This is copied from: <https://spec.commonmark.org/0.30/#html-blocks>.
//
// > 👉 **Note**: `search` was added in `CommonMark@0.31`.
var HtmlBlockNames = []string{
	"address",
	"article",
	"aside",
	"base",
	"basefont",
	"blockquote",
	"body",
	"caption",
	"center",
	"col",
	"colgroup",
	"dd",
	"details",
	"dialog",
	"dir",
	"div",
	"dl",
	"dt",
	"fieldset",
	"figcaption",
	"figure",
	"footer",
	"form",
	"frame",
	"frameset",
	"h1",
	"h2",
	"h3",
	"h4",
	"h5",
	"h6",
	"head",
	"header",
	"hr",
	"html",
	"iframe",
	"legend",
	"li",
	"link",
	"main",
	"menu",
	"menuitem",
	"nav",
	"noframes",
	"ol",
	"optgroup",
	"option",
	"p",
	"param",
	"search",
	"section",
	"summary",
	"table",
	"tbody",
	"td",
	"tfoot",
	"th",
	"thead",
	"title",
	"tr",
	"track",
	"ul",
}

// HtmlRawNames is the list of lowercase HTML “raw” tag names.
//
// The list, when parsing HTML (flow), results in HTML that can include lines without exiting, until a closing tag
// also in this list is found (condition 1).
//
// This module is copied from: <https://spec.commonmark.org/0.30/#html-blocks>.
//
// > 👉 **Note**: `textarea` was added in `CommonMark@0.30`.
var HtmlRawNames = []string{"pre", "script", "style", "textarea"}
