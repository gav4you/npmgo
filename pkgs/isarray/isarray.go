// Copyright (c) 2013 Julian Gruber <julian@juliangruber.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from isarray 2.0.5 (index.js).

// Package isarray is a Go translation of the npm package isarray@2.0.5 (https://github.com/juliangruber/isarray):
// Array.isArray, or a fallback for engines without it. The original copyright notice and MIT license are preserved in
// LICENSE.
//
// The package has one build (index.js), which every export condition loads. Its export is
// `Array.isArray || function (arr) { return toString.call(arr) == '[object Array]' }`: every engine Node runs on has
// Array.isArray, so the module is Array.isArray itself (the parity tests check that the export is that very function),
// and the fallback is never reached.
//
// Values are JavaScript values in npmgo's model (see internal/js): an array is a *jsvalue.Array or a Go slice other
// than []byte (a Uint8Array).
package isarray

import "github.com/gav4you/npmgo/internal/jsvalue"

// IsArray is the module, Array.isArray(arr): whether arr is an array.
func IsArray(arr any) bool { return jsvalue.IsArray(arr) }
