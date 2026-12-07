// Copyright 2018-2020 Amazon.com, Inc. or its affiliates. All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0
//
// Translated to Go by the npmgo contributors from @smithy/util-base64 4.3.2 (dist-cjs/index.js, fromBase64.js and
// toBase64.js; dist-es/fromBase64.js and toBase64.js are the same code).

// Package utilbase64 is a Go translation of the npm package @smithy/util-base64@4.3.2
// (https://github.com/smithy-lang/smithy-typescript): base64 to bytes and back. The original copyright notice and
// Apache License 2.0 are preserved in LICENSE.
//
// Values are JavaScript values in npmgo's model (internal/jsvalue); bytes are a *jsvalue.TypedArray (a []byte is also
// taken as a Uint8Array over its own bytes, see internal/jsx). Where the original throws, Go panics with the
// JavaScript error.
//
// # Builds
//
// The package has two builds. This package is the one Node loads: its "main", dist-cjs (whose index.js re-exports
// fromBase64.js and toBase64.js), which checks a base64 string with a regular expression and decodes and encodes with
// Node's Buffer (through @smithy/util-buffer-from and @smithy/util-utf8). dist-es, its "module", is the same code. The
// "browser" field maps dist-es' fromBase64 and toBase64 to fromBase64.browser.js and toBase64.browser.js, and the
// "react-native" field maps those of both dist-es and dist-cjs: that build, the subpackage browser, works the bits out
// with a table of its own (not with atob or btoa), checks no padding, and also encodes an array-like object.
package utilbase64

import (
	"math"
	"math/big"

	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/jsx"
	"github.com/gav4you/npmgo/internal/nodebuf"
	utilbufferfrom "github.com/gav4you/npmgo/pkgs/smithy/util-buffer-from"
	utilutf8 "github.com/gav4you/npmgo/pkgs/smithy/util-utf8"
)

// FromBase64 is fromBase64(input): input.length * 3 must be a multiple of 4 (a TypeError, "Incorrect padding on base64
// string.", for any other length, NaN included), and input's string must match /^[A-Za-z0-9+/]*={0,2}$/ (a TypeError,
// "Invalid base64 string."); then fromString(input, "base64") of util-buffer-from (which panics with its TypeError for a
// value that is not a string) and a Uint8Array over the Buffer's bytes. Reading input.length panics with V8's TypeError
// for null and undefined, and the multiplication for a BigInt.
func FromBase64(input any) *jsvalue.TypedArray {
	if !multipleOfFour(jsx.Get(input, "length")) {
		panic(&jsvalue.TypeError{Message: "Incorrect padding on base64 string."})
	}
	if !isBase64(jsvalue.ToString(input)) {
		panic(&jsvalue.TypeError{Message: "Invalid base64 string."})
	}
	buffer := utilbufferfrom.FromString(input, "base64")
	return jsx.Uint8ArrayOf(buffer.Buffer(), float64(buffer.ByteOffset()), float64(buffer.ByteLength()))
}

// multipleOfFour is (length * 3) % 4 === 0.
func multipleOfFour(length any) bool {
	n := jsvalue.ToNumber(numeric(length))
	return math.Mod(n*3, 4) == 0
}

// numeric is length for the product length * 3: a BigInt beside the number 3 throws V8's TypeError.
func numeric(length any) any {
	if b, ok := length.(*big.Int); ok && b != nil {
		panic(&jsvalue.TypeError{Message: "Cannot mix BigInt and other types, use explicit conversions"})
	}
	return length
}

// isBase64 is BASE64_REGEX.exec(s) !== null for /^[A-Za-z0-9+/]*={0,2}$/: characters of the alphabet, then at most
// two "=", and nothing else (JavaScript's $ matches only at the end of a string without the m flag).
func isBase64(s string) bool {
	i := 0
	for i < len(s) && isAlphabet(s[i]) {
		i++
	}
	n := 0
	for i < len(s) && s[i] == '=' && n < 2 {
		i++
		n++
	}
	return i == len(s)
}

func isAlphabet(c byte) bool {
	return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '+' || c == '/'
}

// ToBase64 is toBase64(input): a string is first made bytes by util-utf8's FromUtf8; anything else must be an object
// whose byteOffset and byteLength are numbers, or it panics with the original's Error ("@smithy/util-base64: toBase64
// encoder function only accepts string | Uint8Array."); then its buffer, byteOffset and byteLength go to
// util-buffer-from's FromArrayBuffer, and the Buffer's bytes are written in standard base64, with padding.
func ToBase64(input any) string {
	if _, ok := input.(string); ok {
		input = utilutf8.FromUtf8(input)
	}
	if jsvalue.TypeOf(input) != "object" || jsvalue.TypeOf(jsx.Get(input, "byteOffset")) != "number" ||
		jsvalue.TypeOf(jsx.Get(input, "byteLength")) != "number" {
		panic(&jsvalue.Error{Message: "@smithy/util-base64: toBase64 encoder function only accepts string | Uint8Array."})
	}
	buffer := jsx.Get(input, "buffer")
	byteOffset := jsx.Get(input, "byteOffset")
	byteLength := jsx.Get(input, "byteLength")
	return nodebuf.ToStringBase64(utilbufferfrom.FromArrayBuffer(buffer, byteOffset, byteLength))
}
