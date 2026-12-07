// Copyright (c) 2016-2025 Thomas Watson Steen. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from module-details-from-path 1.0.4 (index.js).

// Package moduledetailsfrompath is a Go translation of the npm package module-details-from-path@1.0.4
// (https://github.com/watson/module-details-from-path): the name, base directory and path within its package of a
// file in a node_modules directory. The original copyright notice and MIT license are preserved in LICENSE.
//
// The package has one build (index.js), which every export condition loads. It reads the path module's sep when it is
// loaded ("\\" on Windows, "/" elsewhere): Load gives the module for a sep, and ModuleDetailsFromPath is the module of
// this process (Sep).
//
// The file is split with String.prototype.split, so it must be a string: any other value throws V8's TypeError
// ("file.split is not a function"), or panics with an Error that says it is not modelled where the value has a split
// of its own (an object's own split method, which the original would call). The segments are read as JavaScript reads
// an array: a segment past the end is undefined, which the original writes as "undefined" in a scoped name and in the
// base directory ("@scope/undefined" for a path that ends in node_modules/@scope).
package moduledetailsfrompath

import (
	"runtime"
	"strings"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// TypeError is JavaScript's TypeError, which the module panics with where V8 throws one.
	TypeError = jsvalue.TypeError
	// Error is the *jsvalue.Error that the module panics with for what it does not model.
	Error = jsvalue.Error
)

// Sep is the path module's sep in this process: "\\" on Windows, "/" elsewhere.
var Sep = func() string {
	if runtime.GOOS == "windows" {
		return "\\"
	}
	return "/"
}()

// ModuleDetailsFromPath is the module of this process, Load(Sep).
var ModuleDetailsFromPath = Load(Sep)

// Load is the module as it is when the path module's sep is sep: a function of a file that gives {name, basedir,
// path} (a *jsvalue.Object with those keys, in that order), or undefined for a file in no package.
func Load(sep string) func(file any) any {
	return func(file any) any {
		segments := split(file, sep)
		index := lastIndexOf(segments, "node_modules")

		if index == -1 {
			return jsvalue.Undefined{}
		}
		if !jsvalue.Truthy(at(segments, index+1)) {
			return jsvalue.Undefined{}
		}

		first := at(segments, index+1).(string)
		scoped := first != "" && first[0] == '@'
		var name string
		offset := 2
		if scoped {
			name = first + "/" + jsvalue.ToString(at(segments, index+2))
			offset = 3
		} else {
			name = first
		}

		basedir := ""
		lastBaseDirSegmentIndex := index + offset - 1
		for i := 0; i <= lastBaseDirSegmentIndex; i++ {
			if i == lastBaseDirSegmentIndex {
				basedir += jsvalue.ToString(at(segments, i))
			} else {
				basedir += jsvalue.ToString(at(segments, i)) + sep
			}
		}

		path := ""
		lastSegmentIndex := len(segments) - 1
		for i2 := index + offset; i2 <= lastSegmentIndex; i2++ {
			if i2 == lastSegmentIndex {
				path += segments[i2]
			} else {
				path += segments[i2] + sep
			}
		}

		return jsvalue.NewObject(
			"name", name,
			"basedir", basedir,
			"path", path,
		)
	}
}

// split is file.split(sep) for a string file (sep is never empty); any other value has no split of the model's.
func split(file any, sep string) []string {
	if s, ok := file.(string); ok {
		return strings.Split(s, sep)
	}
	if jsvalue.IsNullish(file) {
		panic(js.ReadError(file, "split"))
	}
	if js.IsFunction(jsop.Get(file, "split")) {
		panic(&Error{Message: "module-details-from-path: a split method of the file's own is not modelled"})
	}
	panic(js.NotAFunction("file.split"))
}

// lastIndexOf is segments.lastIndexOf(value).
func lastIndexOf(segments []string, value string) int {
	for i := len(segments) - 1; i >= 0; i-- {
		if segments[i] == value {
			return i
		}
	}
	return -1
}

// at is segments[i]: the segment, or undefined past the end.
func at(segments []string, i int) any {
	if i >= 0 && i < len(segments) {
		return segments[i]
	}
	return jsvalue.Undefined{}
}
