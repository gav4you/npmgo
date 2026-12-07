// Copyright 2018-2020 Amazon.com, Inc. or its affiliates. All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0
//
// Translated to Go by the npmgo contributors from @smithy/util-utf8 4.2.2 (dist-es/fromUtf8.browser.js,
// dist-es/toUint8Array.js and dist-es/toUtf8.browser.js).

// Package browser is the browser build of @smithy/util-utf8@4.2.2: the build a bundler loads under the package's
// "browser" field, which maps dist-es' fromUtf8 and toUtf8 to fromUtf8.browser.js and toUtf8.browser.js (toUint8Array
// then calls the browser fromUtf8). They encode with TextEncoder and decode with TextDecoder, as Node v25.9.0 runs them.
// Package utilutf8 is the build Node loads; see there for how the two differ. The original copyright notice and Apache
// License 2.0 are preserved in LICENSE.
package browser

import (
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/jsx"
	"github.com/gav4you/npmgo/internal/nodebuf"
)

// FromUtf8 is fromUtf8(input) of the browser build, new TextEncoder().encode(input): the UTF-8 of input's string (""
// for undefined; `${input}` of any other value, which panics with V8's TypeError for a symbol), each lone surrogate as
// U+FFFD, in a new Uint8Array.
func FromUtf8(input any) *jsvalue.TypedArray { return nodebuf.TextEncoderEncode(input) }

// ToUint8Array is toUint8Array(data) of the browser build: as utilutf8.ToUint8Array, with this build's FromUtf8 for a
// string.
func ToUint8Array(data any) *jsvalue.TypedArray {
	if _, ok := data.(string); ok {
		return FromUtf8(data)
	}
	if jsx.IsView(data) {
		buffer := jsx.Get(data, "buffer").(*jsvalue.ArrayBuffer)
		byteOffset := jsx.Get(data, "byteOffset")
		byteLength := jsx.Get(data, "byteLength").(float64)
		return jsx.Uint8ArrayOf(buffer, byteOffset, byteLength/1)
	}
	return jsx.NewUint8Array(data)
}

// ToUtf8 is toUtf8(input) of the browser build: a string is returned as it is; anything else is checked as
// utilutf8.ToUtf8 checks it (the original's Error unless an object whose byteOffset and byteLength are numbers), then
// decoded by new TextDecoder("utf-8").decode(input) (see nodebuf.TextDecoderDecode): a leading byte order mark is
// dropped, and anything but an ArrayBuffer, a typed array or a DataView panics with Node's TypeError
// ERR_INVALID_ARG_TYPE.
func ToUtf8(input any) string {
	if s, ok := input.(string); ok {
		return s
	}
	if jsvalue.TypeOf(input) != "object" || jsvalue.TypeOf(jsx.Get(input, "byteOffset")) != "number" ||
		jsvalue.TypeOf(jsx.Get(input, "byteLength")) != "number" {
		panic(&jsvalue.Error{Message: "@smithy/util-utf8: toUtf8 encoder function only accepts string | Uint8Array."})
	}
	return nodebuf.TextDecoderDecode(input)
}
