// Copyright 2018-2020 Amazon.com, Inc. or its affiliates. All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0
//
// Translated to Go by the npmgo contributors from @smithy/util-buffer-from 4.2.2 (dist-cjs/index.js; dist-es/index.js
// is the same code).

// Package utilbufferfrom is a Go translation of the npm package @smithy/util-buffer-from@4.2.2
// (https://github.com/smithy-lang/smithy-typescript): Node's Buffer.from for an ArrayBuffer and for a string, with
// the types checked first. The original copyright notice and Apache License 2.0 are preserved in LICENSE.
//
// Values are JavaScript values in npmgo's model (internal/jsvalue): undefined is jsvalue.Undefined{}, null is nil, a
// number is a float64 (any Go number type is accepted), an ArrayBuffer is a *jsvalue.ArrayBuffer. Where the original
// throws, Go panics with the JavaScript error: a *jsvalue.TypeError of the original's or V8's, or the *nodebuf.Error of
// Node's Buffer (a TypeError or RangeError with a code).
//
// A Buffer is returned as the Uint8Array it is (a *jsvalue.TypedArray of the kind Uint8Array; Buffer's methods are not
// modelled). Buffer.from(arrayBuffer, ...) views the ArrayBuffer's own bytes, as in Node. Buffer.from(string) gives a
// Uint8Array over a buffer of its own at offset 0, where Node cuts a short string's Buffer from its 8 KiB pool, at an
// offset that depends on what the process allocated before (see internal/nodebuf).
//
// The package has one build: Node loads dist-cjs (its "main"), bundlers dist-es (its "module"), which is the same code;
// it has no "exports", "browser" or "react-native" field. Both import Node's "buffer" module.
package utilbufferfrom

import (
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/jsx"
	"github.com/gav4you/npmgo/internal/nodebuf"
	isarraybuffer "github.com/gav4you/npmgo/pkgs/smithy/is-array-buffer"
)

// FromArrayBuffer is fromArrayBuffer(input, offset = 0, length = input.byteLength - offset), with the arguments after
// input in args (a missing one, or undefined, takes its default). The default length is computed before input is
// checked: reading input.byteLength panics with V8's TypeError for null and undefined, and the subtraction for a BigInt
// beside a number. Then anything but an ArrayBuffer panics with the original's TypeError, whose message has typeof input
// and input's string (`${input}`, which panics with V8's TypeError for a symbol). Then Node's Buffer.from(input, offset,
// length) (see nodebuf.FromArrayBuffer): a Uint8Array view of input's bytes.
func FromArrayBuffer(input any, args ...any) *jsvalue.TypedArray {
	offset := arg(args, 0)
	if jsvalue.IsUndefined(offset) {
		offset = 0.0
	}
	length := arg(args, 1)
	if jsvalue.IsUndefined(length) {
		length = jsx.Sub(jsx.Get(input, "byteLength"), offset)
	}
	if !isarraybuffer.IsArrayBuffer(input) {
		panic(&jsvalue.TypeError{Message: `The "input" argument must be ArrayBuffer. Received type ` +
			jsvalue.TypeOf(input) + " (" + jsvalue.ToString(input) + ")"})
	}
	return nodebuf.FromArrayBuffer(input.(*jsvalue.ArrayBuffer), offset, length)
}

// FromString is fromString(input, encoding), with encoding in args (missing is undefined): anything but a string
// panics with the original's TypeError, as FromArrayBuffer's; then Node's Buffer.from(input, encoding), or
// Buffer.from(input) when encoding is falsy (see nodebuf.FromString, which panics with Node's TypeError
// ERR_UNKNOWN_ENCODING for a string that names no encoding).
func FromString(input any, args ...any) *jsvalue.TypedArray {
	encoding := arg(args, 0)
	s, ok := input.(string)
	if !ok {
		panic(&jsvalue.TypeError{Message: `The "input" argument must be of type string. Received type ` +
			jsvalue.TypeOf(input) + " (" + jsvalue.ToString(input) + ")"})
	}
	if jsvalue.Truthy(encoding) {
		return nodebuf.FromString(s, encoding)
	}
	return nodebuf.FromString(s, jsvalue.Undefined{})
}

// arg is args[i], or undefined.
func arg(args []any, i int) any {
	if i < len(args) {
		return args[i]
	}
	return jsvalue.Undefined{}
}
