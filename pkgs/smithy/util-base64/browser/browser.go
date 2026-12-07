// Copyright 2018-2020 Amazon.com, Inc. or its affiliates. All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0
//
// Translated to Go by the npmgo contributors from @smithy/util-base64 4.3.2 (dist-es/constants.browser.js,
// fromBase64.browser.js and toBase64.browser.js; the dist-cjs files of those names are the same code).

// Package browser is the browser build of @smithy/util-base64@4.3.2: the build a bundler loads under the package's
// "browser" field (dist-es' fromBase64 and toBase64 mapped to fromBase64.browser.js and toBase64.browser.js) and under
// its "react-native" field (which maps dist-cjs' files too). It works the bits out with a table of its own, as Node
// v25.9.0 runs it, and makes strings bytes with the browser build of @smithy/util-utf8 (TextEncoder), as the bundler's
// browser condition applies to every package. Package utilbase64 is the build Node loads. The original copyright notice
// and Apache License 2.0 are preserved in LICENSE.
//
// The functions read their input as JavaScript does: input.length, input.slice and input[i] of a string (in UTF-16
// units), an array, a typed array or any object, with JavaScript's conversions and V8's TypeErrors and RangeErrors.
package browser

import (
	"math"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsnum"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/jsx"
	"github.com/gav4you/npmgo/internal/nodebuf"
	utf8browser "github.com/gav4you/npmgo/pkgs/smithy/util-utf8/browser"
)

const chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

// alphabetByEncoding is Object.entries(chars).reduce((acc, [i, c]) => { acc[c] = Number(i); return acc; }, {}): each
// character's value, in an ordinary object (so `in` also finds what it inherits, such as "toString").
var alphabetByEncoding = func() *jsvalue.Object {
	o := jsvalue.NewObject()
	for i := 0; i < len(chars); i++ {
		o.Set(chars[i:i+1], float64(i))
	}
	return o
}()

// alphabetByValue is chars.split("").
var alphabetByValue = func() []string {
	out := make([]string, len(chars))
	for i := range out {
		out[i] = chars[i : i+1]
	}
	return out
}()

const (
	bitsPerLetter  = 6
	bitsPerByte    = 8
	maxLetterValue = 0b111111
)

// key is the property key of a number used as an index (input[j]).
func key(n float64) string { return jsnum.String(n) }

// FromBase64 is fromBase64(input) of the browser build. Its byte length is (input.length / 4) * 3, less 2 when
// input.slice(-2) is "==" and less 1 when input.slice(-1) is "=" (new ArrayBuffer of it: ToIndex, a RangeError for a
// negative length). Then each group of four elements input[j] (to i + 3, past the end too) adds its bits: an element
// that is not "=" must be a key of the table (`in`, which also finds the names every object inherits, whose values
// count as 0), or it panics with the original's TypeError, "Invalid character x in base64 string." (x is the element's
// string; undefined past the end); an "=" shifts the bits back. The group's whole bytes are written with
// DataView.setUint8 at (i / 4) * 3, which panics with V8's RangeError past the buffer's end. No padding is checked.
func FromBase64(input any) *jsvalue.TypedArray {
	totalByteLength := div4times3(jsx.Get(input, "length"))
	if jsvalue.StrictEquals(slice(input, -2), "==") {
		totalByteLength -= 2
	} else if jsvalue.StrictEquals(slice(input, -1), "=") {
		totalByteLength--
	}
	out := jsx.NewArrayBuffer(totalByteLength)
	dataView := jsvalue.NewDataView(out, 0)
	for i := 0.0; jsop.Less(i, jsx.Get(input, "length")); i += 4 {
		var bits int32
		bitLength := 0.0
		for j, limit := i, i+3; j <= limit; j++ {
			if !jsvalue.StrictEquals(jsx.Get(input, key(j)), "=") {
				if !jsx.Has(alphabetByEncoding, propertyKey(jsx.Get(input, key(j)))) {
					panic(&jsvalue.TypeError{Message: "Invalid character " + jsvalue.ToString(jsx.Get(input, key(j))) +
						" in base64 string."})
				}
				value := js.Get(alphabetByEncoding, propertyKey(jsx.Get(input, key(j))))
				bits |= jsx.ShiftLeft(value, (limit-j)*bitsPerLetter)
				bitLength += bitsPerLetter
			} else {
				bits >>= bitsPerLetter
			}
		}
		chunkOffset := (i / 4) * 3
		bits >>= jsnum.ToUint32(math.Mod(bitLength, bitsPerByte)) & 31
		byteLength := math.Floor(bitLength / bitsPerByte)
		for k := 0.0; k < byteLength; k++ {
			offset := (byteLength - k - 1) * bitsPerByte
			shift := jsnum.ToUint32(offset) & 31
			jsx.SetUint8(dataView, chunkOffset+k, float64((bits&(255<<shift))>>shift))
		}
	}
	return jsvalue.NewTypedArray(jsvalue.Uint8Array, out, 0)
}

// div4times3 is (length / 4) * 3: a BigInt beside the number 4 throws V8's TypeError.
func div4times3(length any) float64 {
	return jsx.ToNumber(numeric(length)) / 4 * 3
}

// numeric panics with V8's TypeError for a BigInt in arithmetic with a number.
func numeric(v any) any {
	if jsvalue.TypeOf(v) == "bigint" {
		panic(&jsvalue.TypeError{Message: "Cannot mix BigInt and other types, use explicit conversions"})
	}
	return v
}

// propertyKey is ToPropertyKey(v) for the `in` check and the read of the table: a symbol is a key no ordinary string
// is (the table has none), anything else its string.
func propertyKey(v any) string {
	if _, ok := v.(jsvalue.Symbol); ok {
		return "\x00symbol" // no key of the table; never a key of Object.prototype either
	}
	return jsvalue.ToString(v)
}

// slice is input.slice(n) for a negative n: String.prototype.slice of a string (its last -n units), and for anything
// else the method it has. An array's, a typed array's and an ArrayBuffer's slice return an object, never the strings
// compared with; any other object's own slice is called with input as this; a value without one panics with V8's
// TypeError, "input.slice is not a function".
func slice(input any, n int) any {
	switch x := input.(type) {
	case string:
		units := nodebuf.Units(x)
		start := max(len(units)+n, 0)
		return nodebuf.FromUnits(units[start:])
	case *jsvalue.TypedArray, *jsvalue.ArrayBuffer, []byte:
		if !jsvalue.IsNull(input) {
			return input // stands for the copy slice returns: an object
		}
	}
	if jsvalue.IsArray(input) {
		return input
	}
	return jsx.CallMethod(input, "slice", "input.slice", float64(n))
}

// ToBase64 is toBase64(_input) of the browser build. A string is first made bytes by util-utf8's browser FromUtf8.
// Then input must be an object with a number length (array-like) or with number byteOffset and byteLength, or it
// panics with the original's Error ("@smithy/util-base64: toBase64 encoder function only accepts string |
// Uint8Array."). Each group of up to three elements input[j] (to Math.min(i + 3, input.length)) is shifted into the
// bits (ToInt32 of each element, so a value past 255 spills into the next), and written as two to four letters, with
// "=" padding to four.
func ToBase64(_input any) string {
	var input any
	if _, ok := _input.(string); ok {
		input = utf8browser.FromUtf8(_input)
	} else {
		input = _input
	}
	isArrayLike := jsvalue.TypeOf(input) == "object" && jsvalue.TypeOf(jsx.Get(input, "length")) == "number"
	isUint8Array := jsvalue.TypeOf(input) == "object" &&
		jsvalue.TypeOf(jsx.Get(input, "byteOffset")) == "number" &&
		jsvalue.TypeOf(jsx.Get(input, "byteLength")) == "number"
	if !isArrayLike && !isUint8Array {
		panic(&jsvalue.Error{Message: "@smithy/util-base64: toBase64 encoder function only accepts string | Uint8Array."})
	}
	str := ""
	for i := 0.0; jsop.Less(i, jsx.Get(input, "length")); i += 3 {
		var bits int32
		bitLength := 0.0
		limit := math.Min(i+3, jsx.ToNumber(jsx.Get(input, "length"))) // NaN when either is, as Math.min
		for j := i; j < limit; j++ {
			bits |= jsx.ShiftLeft(jsx.Get(input, key(j)), (limit-j-1)*bitsPerByte)
			bitLength += bitsPerByte
		}
		bitClusterCount := math.Ceil(bitLength / bitsPerLetter)
		bits <<= jsnum.ToUint32(bitClusterCount*bitsPerLetter-bitLength) & 31
		for k := 1.0; k <= bitClusterCount; k++ {
			offset := jsnum.ToUint32((bitClusterCount-k)*bitsPerLetter) & 31
			str += letter((bits & (maxLetterValue << offset)) >> offset)
		}
		str += sliceTo("==", 4-bitClusterCount)
	}
	return str
}

// letter is alphabetByValue[index], whose string is "undefined" outside the table.
func letter(index int32) string {
	if index < 0 || int(index) >= len(alphabetByValue) {
		return "undefined"
	}
	return alphabetByValue[index]
}

// sliceTo is s.slice(0, end) for an ASCII s: end is ToIntegerOrInfinity'd, a negative one counts from the end.
func sliceTo(s string, end float64) string {
	if math.IsNaN(end) {
		return ""
	}
	e := math.Trunc(end)
	if e < 0 {
		e = math.Max(float64(len(s))+e, 0)
	}
	return s[:int(math.Min(e, float64(len(s))))]
}
