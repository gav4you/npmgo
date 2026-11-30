// Copyright (c) 2016 Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from unist-util-visit-parents 6.0.2 (lib/color.node.js).

// Package donotusecolor is a Go translation of the export "./do-not-use-color" of the npm package
// unist-util-visit-parents@6.0.2 (https://github.com/syntax-tree/unist-util-visit-parents), which the package uses to
// name its functions in stack traces. The original copyright notice and MIT license are preserved in LICENSE.
//
// The export has two builds: lib/color.node.js for the "node" export condition, which Node always sets, and
// lib/color.js for the others (browsers), which returns its argument unchanged. The port is the Node build.
package donotusecolor

// Color returns d in yellow: between the escape codes ESC[33m and ESC[39m.
func Color(d string) string {
	return "\u001B[33m" + d + "\u001B[39m"
}
