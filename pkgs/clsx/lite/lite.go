// Copyright (c) Luke Edwards <luke.edwards05@gmail.com> (lukeed.com). MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from clsx 2.1.1 (dist/lite.js, dist/lite.mjs).

// Package lite is a Go translation of the "./lite" entry point of the npm package clsx@2.1.1
// (https://github.com/lukeed/clsx): clsx for strings only. The original copyright notice and MIT license are preserved
// in LICENSE.
//
// The entry point has two builds, dist/lite.mjs (the "import" condition) and dist/lite.js (the default), the same
// function minified twice; this package is both.
package lite

import "github.com/gav4you/npmgo/internal/jsvalue"

// Clsx is the original's clsx(...inputs) of clsx/lite (its default export and its named export clsx): the inputs that
// are non-empty strings, joined with spaces; any other value is skipped.
func Clsx(inputs ...any) string {
	str := ""
	for i := 0; i < len(inputs); i++ {
		if tmp := inputs[i]; jsvalue.Truthy(tmp) {
			if s, ok := tmp.(string); ok {
				if str != "" {
					str += " "
				}
				str += s
			}
		}
	}
	return str
}
