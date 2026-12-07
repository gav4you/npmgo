// Copyright (c) 2014 Jameson Little. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from base64-js 1.5.1 (index.js).

// Package base64js is a Go translation of the npm package base64-js@1.5.1 (https://github.com/beatgammit/base64-js):
// base64 encoding and decoding of byte arrays, with the URL-safe characters - and _ decoded too. The original
// copyright notice and MIT license are preserved in LICENSE.
//
// The package has one build (index.js), which every export condition loads (base64js.min.js, a standalone bundle of
// the same code for script tags, is loaded by none).
//
// The original takes any value and reads it as JavaScript does: the length, indexOf and charCodeAt of a string (in
// UTF-16 code units; a byte that is not part of valid UTF-8 is one unit, U+FFFD), and the length and elements of an
// array-like value, with JavaScript's operators on whatever they hold (an element above 255 or a string element is
// shifted, added and looked up as the original does, which can give "undefined" or "NaN" in its result). Values are
// npmgo's model (see internal/js): a Uint8Array is a []byte, and toByteArray's result is one.
package base64js

import (
	"math"
	"math/big"
	"strconv"
	"unicode/utf16"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsnum"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// Undefined is JavaScript's undefined.
	Undefined = jsvalue.Undefined
	// TypeError is JavaScript's TypeError, which the functions panic with where V8 throws one.
	TypeError = jsvalue.TypeError
	// RangeError is JavaScript's RangeError, which ToByteArray panics with where V8 throws one.
	RangeError = jsvalue.RangeError
	// Error is JavaScript's Error, which the functions panic with where the original throws one ("Invalid string.
	// Length must be a multiple of 4"), and for what they do not model.
	Error = jsvalue.Error
)

const code = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

// lookup is the original's lookup: the character of each of the 64 values.
var lookup [64]string

// revLookup is the original's revLookup: the value of each character's code (an array with holes: 0 is no
// character).
var revLookup [123]float64
var revLookupSet [123]bool

func init() {
	for i := 0; i < len(code); i++ {
		lookup[i] = code[i : i+1]
		revLookup[code[i]] = float64(i)
		revLookupSet[code[i]] = true
	}

	// Support decoding URL-safe base64 strings, as Node.js does.
	// See: https://en.wikipedia.org/wiki/Base64#URL_applications
	revLookup['-'] = 62
	revLookupSet['-'] = true
	revLookup['_'] = 63
	revLookupSet['_'] = true
}

// lookupAt is lookup[i] for an int32 i: the character, or undefined.
func lookupAt(i int32) any {
	if i >= 0 && int(i) < len(lookup) {
		return lookup[i]
	}
	return Undefined{}
}

// revLookupAt is revLookup[key] for any key (a code charCodeAt gave): its value, the array's length for "length", or
// undefined for any other key (an inherited method, a function, is NaN to the operators that read it, as undefined is).
func revLookupAt(key any) any {
	var k string
	switch x := key.(type) {
	case jsvalue.Symbol:
		return Undefined{}
	case string:
		k = x
	default:
		if jsvalue.IsNumber(key) {
			k = jsnum.String(jsvalue.Float(key))
		} else {
			k = jsvalue.ToString(key)
		}
	}
	if k == "length" {
		return float64(len(revLookup)) // the array's length: one past 'z'
	}
	if n, ok := jsvalue.ArrayIndex(k); ok && n < uint64(len(revLookup)) && revLookupSet[n] {
		return revLookup[n]
	}
	return Undefined{}
}

// numeric is ToNumeric of an operand of an arithmetic or bitwise operator whose other operand is a number: a
// BigInt panics with V8's TypeError for the mix, a symbol with V8's TypeError for its conversion, and an object is
// converted by its string (internal/js's model).
func numeric(v any) float64 {
	if b, ok := v.(*big.Int); ok && b != nil {
		panic(&TypeError{Message: "Cannot mix BigInt and other types, use explicit conversions"})
	}
	return jsvalue.ToNumber(v)
}

// toInt32 is ToInt32 of a number.
func toInt32(f float64) int32 {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0
	}
	return int32(uint32(int64(math.Mod(math.Trunc(f), 1<<32))))
}

func shl(a any, n uint) int32  { return toInt32(numeric(a)) << n }
func sar(a any, n uint) int32  { return toInt32(numeric(a)) >> n }
func and(a any, m int32) int32 { return toInt32(numeric(a)) & m }

// get is v[key] for a number key (internal/jsop's property read; a []byte's element is read directly).
func get(v any, key float64) any {
	if b, ok := v.([]byte); ok && key >= 0 && key < float64(len(b)) && key == math.Trunc(key) {
		return float64(b[int(key)])
	}
	return jsop.Get(v, jsnum.String(key))
}

func getLens(b64 any) (validLen, placeHoldersLen any) {
	length := jsop.Get(b64, "length")

	if math.Mod(numeric(length), 4) > 0 {
		panic(&Error{Message: "Invalid string. Length must be a multiple of 4"})
	}

	// Trim off extra bytes after placeholder bytes are found
	// See: https://github.com/beatgammit/base64-js/issues/42
	validLen = jsop.IndexOf(b64, "b64.indexOf", "=")
	if js.Same(validLen, -1.0) {
		validLen = length
	}

	if js.Same(validLen, length) {
		placeHoldersLen = 0.0
	} else {
		placeHoldersLen = 4 - math.Mod(numeric(validLen), 4)
	}

	return validLen, placeHoldersLen
}

// ByteLength is the original's byteLength(b64): the number of bytes the base64 string decodes to (a float64, as the
// original's is a number), ((validLen + placeHoldersLen) * 3 / 4) - placeHoldersLen. It panics with an *Error when
// b64's length is no multiple of 4.
func ByteLength(b64 any) float64 {
	validLen, placeHoldersLen := getLens(b64)
	return _byteLength(b64, validLen, placeHoldersLen)
}

func _byteLength(_ any, validLen, placeHoldersLen any) float64 {
	return numeric(jsop.Add(validLen, placeHoldersLen))*3/4 - numeric(placeHoldersLen)
}

// charCodeAtOf gives b64.charCodeAt(i): a string's code unit, or NaN past its end; any other value's own charCodeAt
// function (read at each call), called with b64 as this, or V8's TypeError.
func charCodeAtOf(b64 any) func(i float64) any {
	if s, ok := b64.(string); ok {
		units := utf16.Encode([]rune(s))
		return func(i float64) any {
			if i >= 0 && i < float64(len(units)) {
				return float64(units[int(i)])
			}
			return math.NaN()
		}
	}
	return func(i float64) any {
		fn := jsop.Get(b64, "charCodeAt")
		if !js.IsFunction(fn) {
			panic(js.NotAFunction("b64.charCodeAt"))
		}
		return jsop.Call(fn, b64, "b64.charCodeAt", i)
	}
}

// maxLength is the greatest length of a typed array that ToByteArray makes; V8 makes longer ones (up to 2^53 - 1,
// memory permitting), which are not modelled.
const maxLength = 1 << 32

// newUint8Array is new Uint8Array(length) for a number length.
func newUint8Array(length float64) []byte {
	n := math.Trunc(length)
	if math.IsNaN(n) {
		n = 0
	}
	if n < 0 || n > 1<<53-1 {
		panic(&RangeError{Message: "Invalid typed array length: " + jsnum.String(length)})
	}
	if n > maxLength {
		panic(&Error{Message: "base64-js: a Uint8Array of " + strconv.FormatFloat(n, 'f', -1, 64) + " bytes is not modelled"})
	}
	return make([]byte, int(n))
}

// ToByteArray is the original's toByteArray(b64): the bytes that the base64 string b64 decodes to, as a Uint8Array.
// A character that is not base64 decodes as 0; the length is byteLength's, which can be shorter than what the loop
// writes (the writes past it do nothing) or negative (new Uint8Array of it panics with V8's RangeError). It panics
// with an *Error when b64's length is no multiple of 4.
func ToByteArray(b64 any) []byte {
	var tmp int32
	validLen, placeHoldersLen := getLens(b64)

	arr := newUint8Array(_byteLength(b64, validLen, placeHoldersLen))
	charCodeAt := charCodeAtOf(b64)

	curByte := 0
	put := func(v int32) {
		if curByte < len(arr) {
			arr[curByte] = byte(v)
		}
		curByte++
	}

	// if there are placeholders, only get up to the last complete 4 chars
	var length any
	if numeric(placeHoldersLen) > 0 {
		length = numeric(validLen) - 4
	} else {
		length = validLen
	}

	var i float64
	for i = 0; jsop.Less(i, length); i += 4 {
		tmp = shl(revLookupAt(charCodeAt(i)), 18) |
			shl(revLookupAt(charCodeAt(i+1)), 12) |
			shl(revLookupAt(charCodeAt(i+2)), 6) |
			toInt32(numeric(revLookupAt(charCodeAt(i+3))))
		put((tmp >> 16) & 0xFF)
		put((tmp >> 8) & 0xFF)
		put(tmp & 0xFF)
	}

	if js.Same(placeHoldersLen, 2.0) {
		tmp = shl(revLookupAt(charCodeAt(i)), 2) |
			sar(revLookupAt(charCodeAt(i+1)), 4)
		put(tmp & 0xFF)
	}

	if js.Same(placeHoldersLen, 1.0) {
		tmp = shl(revLookupAt(charCodeAt(i)), 10) |
			shl(revLookupAt(charCodeAt(i+1)), 4) |
			sar(revLookupAt(charCodeAt(i+2)), 2)
		put((tmp >> 8) & 0xFF)
		put(tmp & 0xFF)
	}

	return arr
}

func tripletToBase64(num int32) string {
	return lookup[num>>18&0x3F] +
		lookup[num>>12&0x3F] +
		lookup[num>>6&0x3F] +
		lookup[num&0x3F]
}

func encodeChunk(uint8 any, start, end float64) string {
	var tmp int32
	output := ""
	for i := start; i < end; i += 3 {
		tmp = (shl(get(uint8, i), 16) & 0xFF0000) +
			(shl(get(uint8, i+1), 8) & 0xFF00) +
			and(get(uint8, i+2), 0xFF)
		output += tripletToBase64(tmp)
	}
	return output
}

// FromByteArray is the original's fromByteArray(uint8): the base64 string of an array-like value's elements, each
// read as a byte by JavaScript's operators (a []byte, a typed array, an array, a string, an object with a length and
// indices).
func FromByteArray(uint8 any) string {
	var tmp any
	length := jsop.Get(uint8, "length")
	extraBytes := math.Mod(numeric(length), 3) // if we have 1 byte left, pad 2 bytes
	parts := ""
	maxChunkLength := 16383.0 // must be multiple of 3

	// go through the array every three bytes, we'll deal with trailing stuff later
	for i, len2 := 0.0, numeric(length)-extraBytes; i < len2; i += maxChunkLength {
		end := i + maxChunkLength
		if i+maxChunkLength > len2 {
			end = len2
		}
		parts += encodeChunk(uint8, i, end)
	}

	// pad the end with zeros, but make sure to not forget the extra bytes
	if extraBytes == 1 {
		tmp = get(uint8, numeric(length)-1)
		parts += jsvalue.ToString(jsop.Add(jsop.Add(
			lookupAt(sar(tmp, 2)),
			lookupAt(shl(tmp, 4)&0x3F)),
			"=="))
	} else if extraBytes == 2 {
		tmp = jsop.Add(float64(shl(get(uint8, numeric(length)-2), 8)), get(uint8, numeric(length)-1))
		parts += jsvalue.ToString(jsop.Add(jsop.Add(jsop.Add(
			lookupAt(sar(tmp, 10)),
			lookupAt(sar(tmp, 4)&0x3F)),
			lookupAt(shl(tmp, 2)&0x3F)),
			"="))
	}

	return parts
}
