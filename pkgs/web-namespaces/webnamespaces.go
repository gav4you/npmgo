// Copyright (c) 2016 Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from web-namespaces 2.0.1 (index.js).

// Package webnamespaces is a Go translation of the npm package web-namespaces@2.0.1
// (https://github.com/wooorm/web-namespaces): the map of the web's namespaces. The original copyright notice and MIT
// license are preserved in LICENSE.
//
// The package is an ES module with one build (index.js). Its export webNamespaces is a plain object, mutable as the
// original's is: WebNamespaces, a *jsvalue.Object with the keys in the original's order.
package webnamespaces

import "github.com/gav4you/npmgo/internal/jsvalue"

// WebNamespaces is webNamespaces: the map of web namespaces.
var WebNamespaces = jsvalue.NewObject(
	"html", "http://www.w3.org/1999/xhtml",
	"mathml", "http://www.w3.org/1998/Math/MathML",
	"svg", "http://www.w3.org/2000/svg",
	"xlink", "http://www.w3.org/1999/xlink",
	"xml", "http://www.w3.org/XML/1998/namespace",
	"xmlns", "http://www.w3.org/2000/xmlns/",
)
