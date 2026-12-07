// Copyright 2018-2020 Amazon.com, Inc. or its affiliates. All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0
//
// Translated to Go by the npmgo contributors from @smithy/util-utf8 4.2.2 (dist-cjs/index.js, which bundles
// dist-es/fromUtf8.js, toUint8Array.js and toUtf8.js, the same code).

// Package utilutf8 is a Go translation of the npm package @smithy/util-utf8@4.2.2
// (https://github.com/smithy-lang/smithy-typescript): strings to UTF-8 bytes and back. The original copyright notice
// and Apache License 2.0 are preserved in LICENSE.
//
// Values are JavaScript values in npmgo's model (internal/jsvalue). Bytes are a *jsvalue.TypedArray (a []byte is also
// taken as a Uint8Array over its own bytes, see internal/jsx); where the original throws, Go panics with the
// JavaScript error. Strings are Go strings; a lone surrogate is given as its generalized UTF-8 (see nodebuf.Units).
//
// # Builds
//
// The package has two builds. This package is the one Node loads: its "main", dist-cjs, which encodes and decodes with
// Node's Buffer (through @smithy/util-buffer-from). The same code is dist-es, its "module", which a bundler loads for
// Node. Its "browser" field maps dist-es' fromUtf8 and toUtf8 to fromUtf8.browser.js and toUtf8.browser.js, which use
// TextEncoder and TextDecoder: that build is the subpackage browser. ("react-native" is {}, so React Native loads this
// build.) The builds differ: TextEncoder makes any value a string where FromUtf8 panics for a non-string, and
// TextDecoder drops a leading byte order mark that Buffer keeps, and takes only an ArrayBuffer or a view.
package utilutf8

import (
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/jsx"
	"github.com/gav4you/npmgo/internal/nodebuf"
	utilbufferfrom "github.com/gav4you/npmgo/pkgs/smithy/util-buffer-from"
)

// FromUtf8 is fromUtf8(input): the UTF-8 of a string (each lone surrogate as U+FFFD), as a Uint8Array over the bytes of
// the Buffer that fromString(input, "utf8") gives; anything but a string panics with util-buffer-from's TypeError.
func FromUtf8(input any) *jsvalue.TypedArray {
	buf := utilbufferfrom.FromString(input, "utf8")
	return jsx.Uint8ArrayOf(buf.Buffer(), float64(buf.ByteOffset()), float64(buf.ByteLength())/1)
}

// ToUint8Array is toUint8Array(data): FromUtf8 of a string; a new Uint8Array over the bytes of a typed array or a
// DataView (ArrayBuffer.isView); new Uint8Array(data) of anything else (see jsx.NewUint8Array: a view of an
// ArrayBuffer, the values of an array or array-like converted, ToIndex of a primitive).
func ToUint8Array(data any) *jsvalue.TypedArray {
	if _, ok := data.(string); ok {
		return FromUtf8(data)
	}
	if jsx.IsView(data) {
		return viewOf(data)
	}
	return jsx.NewUint8Array(data)
}

// viewOf is new Uint8Array(data.buffer, data.byteOffset, data.byteLength / Uint8Array.BYTES_PER_ELEMENT) for a view.
func viewOf(data any) *jsvalue.TypedArray {
	buffer := jsx.Get(data, "buffer").(*jsvalue.ArrayBuffer)
	byteOffset := jsx.Get(data, "byteOffset")
	byteLength := jsx.Get(data, "byteLength").(float64)
	return jsx.Uint8ArrayOf(buffer, byteOffset, byteLength/1)
}

// ToUtf8 is toUtf8(input): a string is returned as it is. Anything else must be an object whose byteOffset and
// byteLength are numbers (null panics with V8's TypeError where byteOffset is read), or it panics with the original's
// Error, "@smithy/util-utf8: toUtf8 encoder function only accepts string | Uint8Array."; then its buffer, byteOffset
// and byteLength are read, in that order, and given to util-buffer-from's FromArrayBuffer (which panics with its
// TypeError unless the buffer is an ArrayBuffer), and the Buffer's bytes are decoded as UTF-8, each maximal ill-formed
// subsequence a U+FFFD and a byte order mark kept.
func ToUtf8(input any) string {
	if s, ok := input.(string); ok {
		return s
	}
	if jsvalue.TypeOf(input) != "object" || jsvalue.TypeOf(jsx.Get(input, "byteOffset")) != "number" ||
		jsvalue.TypeOf(jsx.Get(input, "byteLength")) != "number" {
		panic(&jsvalue.Error{Message: "@smithy/util-utf8: toUtf8 encoder function only accepts string | Uint8Array."})
	}
	buffer := jsx.Get(input, "buffer")
	byteOffset := jsx.Get(input, "byteOffset")
	byteLength := jsx.Get(input, "byteLength")
	return nodebuf.ToStringUTF8(utilbufferfrom.FromArrayBuffer(buffer, byteOffset, byteLength))
}
