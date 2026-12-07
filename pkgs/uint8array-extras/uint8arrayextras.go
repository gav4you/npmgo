// Copyright (c) Sindre Sorhus <sindresorhus@gmail.com> (https://sindresorhus.com). MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from uint8array-extras 1.5.0 (index.js).

// Package uint8arrayextras is a Go translation of the npm package uint8array-extras@1.5.0
// (https://github.com/sindresorhus/uint8array-extras): utilities for Uint8Arrays: checks, concatenation, comparison,
// and conversion to and from strings, Base64 and hexadecimal. The original copyright notice and MIT license are
// preserved in LICENSE.
//
// The package is an ES module with one build (index.js), which every export condition loads.
//
// The values are JavaScript values in npmgo's model (see internal/js): a Uint8Array is a []byte, or a
// *jsvalue.TypedArray of the Uint8Array kind (a window onto an ArrayBuffer, which the functions read in place), an
// ArrayBuffer a *jsvalue.ArrayBuffer, a DataView a *jsvalue.DataView. isUint8Array reads the value's constructor (an
// object's own constructor property, internal/jsglobal's Uint8Array for a Uint8Array) and its
// Object.prototype.toString tag, as the original does, so that an object whose constructor is Uint8Array passes the
// checks; the functions then read its length and its elements as properties, as the original reads them. toUint8Array
// gives a *jsvalue.TypedArray over the value's bytes (which it shares with the value, as the original's view does).
//
// The globals the original uses are Node's, translated: TextDecoder (the encodings utf-8, utf-16le, utf-16be and
// windows-1252, with every label of each that the WHATWG Encoding standard gives, decoded as it says, a byte order mark
// removed; Node's other encodings, which its ICU supplies, panic with an Error that says they are not modelled, and an
// unknown label throws Node's RangeError), TextEncoder (UTF-8), btoa, and atob (WHATWG's forgiving Base64, with
// Node's DOMException InvalidCharacterError). The cache of decoders is the original's plain object, so an encoding
// that names a property of Object.prototype ("constructor", "toString", ...) finds that property and throws V8's
// TypeError, as in the original.
package uint8arrayextras

import (
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsglobal"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// TypeError is JavaScript's TypeError, which the functions panic with where the original throws one.
	TypeError = jsvalue.TypeError
	// RangeError is JavaScript's RangeError (an unknown encoding, a length or an offset out of bounds).
	RangeError = jsvalue.RangeError
	// Error is JavaScript's Error (an invalid hexadecimal string), and the *jsvalue.Error that the functions panic
	// with for what they do not model.
	Error = jsvalue.Error
)

// DOMException is the error Node's atob throws: its name is "InvalidCharacterError".
type DOMException struct{ Name, Message string }

func (e *DOMException) Error() string { return e.Message }

const (
	uint8ArrayStringified  = "[object Uint8Array]"
	arrayBufferStringified = "[object ArrayBuffer]"
)

func isType(value any, typeConstructor, typeStringified string) bool {
	if !jsvalue.Truthy(value) {
		return false
	}

	if js.Same(jsglobal.ConstructorOf(value), jsglobal.Get(typeConstructor)) {
		return true
	}

	return jsglobal.Tag(value) == typeStringified
}

// IsUint8Array is isUint8Array(value).
func IsUint8Array(value any) bool { return isType(value, "Uint8Array", uint8ArrayStringified) }

func isArrayBuffer(value any) bool { return isType(value, "ArrayBuffer", arrayBufferStringified) }

func isUint8ArrayOrArrayBuffer(value any) bool { return IsUint8Array(value) || isArrayBuffer(value) }

// AssertUint8Array is assertUint8Array(value): TypeError unless IsUint8Array(value).
func AssertUint8Array(value any) {
	if !IsUint8Array(value) {
		panic(&TypeError{Message: "Expected `Uint8Array`, got `" + js.TypeOf(value) + "`"})
	}
}

// AssertUint8ArrayOrArrayBuffer is assertUint8ArrayOrArrayBuffer(value).
func AssertUint8ArrayOrArrayBuffer(value any) {
	if !isUint8ArrayOrArrayBuffer(value) {
		panic(&TypeError{Message: "Expected `Uint8Array` or `ArrayBuffer`, got `" + js.TypeOf(value) + "`"})
	}
}

// viewBytes are the bytes of an ArrayBuffer view (a []byte, a typed array or a DataView): its window onto its buffer,
// the same memory; ok is false for any other value.
func viewBytes(value any) (b []byte, ok bool) {
	switch v := value.(type) {
	case []byte:
		return v, true
	case *jsvalue.TypedArray:
		if v != nil {
			return v.Buffer().Bytes()[v.ByteOffset() : v.ByteOffset()+v.ByteLength()], true
		}
	case *jsvalue.DataView:
		if v != nil {
			return v.Buffer().Bytes()[v.ByteOffset() : v.ByteOffset()+v.ByteLength()], true
		}
	}
	return nil, false
}

// ToUint8Array is toUint8Array(value): a Uint8Array (*jsvalue.TypedArray) over the bytes of an ArrayBuffer or of an
// ArrayBuffer view.
func ToUint8Array(value any) any {
	if ab, ok := value.(*jsvalue.ArrayBuffer); ok && ab != nil {
		return jsvalue.NewTypedArray(jsvalue.Uint8Array, ab, 0)
	}

	if b, ok := viewBytes(value); ok {
		if t, ok := value.(*jsvalue.TypedArray); ok {
			return jsvalue.NewTypedArray(jsvalue.Uint8Array, t.Buffer(), t.ByteOffset(), t.ByteLength())
		}
		if d, ok := value.(*jsvalue.DataView); ok {
			return jsvalue.NewTypedArray(jsvalue.Uint8Array, d.Buffer(), d.ByteOffset(), d.ByteLength())
		}
		return jsvalue.NewTypedArray(jsvalue.Uint8Array, jsvalue.NewArrayBuffer(b), 0)
	}

	panic(&TypeError{Message: "Unsupported value, got `" + js.TypeOf(value) + "`."})
}

// get is v[key]: internal/jsop's Get, with the byteLength of an ArrayBuffer, a typed array (a []byte too) and a
// DataView.
func get(v any, key string) any {
	if key == "byteLength" {
		switch x := v.(type) {
		case []byte:
			return float64(len(x))
		case *jsvalue.TypedArray:
			if x != nil {
				return float64(x.ByteLength())
			}
		case *jsvalue.DataView:
			if x != nil {
				return float64(x.ByteLength())
			}
		case *jsvalue.ArrayBuffer:
			if x != nil {
				return float64(x.ByteLength())
			}
		}
	}
	return jsop.Get(v, key)
}

// at is v[i].
func at(v any, i int) any { return jsop.Get(v, strconv.Itoa(i)) }

// numeric is ToNumeric(v): a float64, or a *big.Int.
func numeric(v any) any {
	if b, ok := v.(*big.Int); ok && b != nil {
		return b
	}
	return jsvalue.ToNumber(v)
}

// sub is a - b.
func sub(a, b any) any {
	x, y := numeric(a), numeric(b)
	xb, xBig := x.(*big.Int)
	yb, yBig := y.(*big.Int)
	if xBig != yBig {
		panic(js.TypeError("Cannot mix BigInt and other types, use explicit conversions"))
	}
	if xBig {
		return new(big.Int).Sub(xb, yb)
	}
	return x.(float64) - y.(float64)
}

// mul is a * b.
func mul(a, b any) any {
	x, y := numeric(a), numeric(b)
	xb, xBig := x.(*big.Int)
	yb, yBig := y.(*big.Int)
	if xBig != yBig {
		panic(js.TypeError("Cannot mix BigInt and other types, use explicit conversions"))
	}
	if xBig {
		return new(big.Int).Mul(xb, yb)
	}
	return x.(float64) * y.(float64)
}

// sign is Math.sign(v).
func sign(v any) float64 {
	f := jsvalue.ToNumber(v)
	switch {
	case math.IsNaN(f) || f == 0:
		return f
	case f > 0:
		return 1
	}
	return -1
}

// toIntegerOrInfinity is ToIntegerOrInfinity(v).
func toIntegerOrInfinity(v any) float64 {
	f := jsvalue.ToNumber(v)
	if math.IsNaN(f) {
		return 0
	}
	return math.Trunc(f) + 0 // -0 becomes 0
}

// maxByteLength is the longest ArrayBuffer V8 makes on 64-bit platforms (2^53 - 1, past which ToIndex throws; Node
// fails earlier for want of memory, which is not modelled).
const maxByteLength = 1<<53 - 1

// newUint8Array is new Uint8Array(length) for a primitive length (ToIndex: V8's RangeError for a negative or too long
// length).
func newUint8Array(length any) []byte {
	if js.IsObject(length) {
		panic(&Error{Message: "uint8array-extras: new Uint8Array of an object (its elements) is not modelled"})
	}
	n := toIntegerOrInfinity(length)
	if n < 0 || n > maxByteLength {
		panic(&RangeError{Message: "Invalid typed array length: " + jsvalue.ToString(length)})
	}
	return make([]byte, int(n), int(n)+1)
}

// toUint8 is ToUint8(v).
func toUint8(v any) byte {
	f := jsvalue.ToNumber(v)
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0
	}
	return byte(int64(math.Mod(math.Trunc(f), 256)))
}

// set is target.set(source, offset) of a Uint8Array target: V8's RangeError for an offset below 0 or a source that
// does not fit.
func set(target []byte, source, offset any) {
	off := toIntegerOrInfinity(offset)
	if off < 0 {
		panic(&RangeError{Message: "offset is out of bounds"})
	}
	if b, ok := viewBytes(source); ok {
		if off+float64(len(b)) > float64(len(target)) {
			panic(&RangeError{Message: "offset is out of bounds"})
		}
		copy(target[int(off):], b)
		return
	}
	n := toIntegerOrInfinity(get(source, "length"))
	if off+n > float64(len(target)) {
		panic(&RangeError{Message: "offset is out of bounds"})
	}
	for i := 0; i < int(n); i++ {
		target[int(off)+i] = toUint8(at(source, i))
	}
}

// iterate is for (const x of v): the values of an array, a Set, a Map's entries, a string's code points, a typed
// array's elements; V8's TypeError for a value that is not iterable (expr is its source text).
func iterate(v any, expr string) []any {
	switch x := v.(type) {
	case string:
		out := []any{}
		for _, r := range x {
			out = append(out, string(r))
		}
		return out
	case *jsvalue.Set:
		if x != nil {
			return x.Values()
		}
	case *jsvalue.Map:
		if x != nil {
			out := []any{}
			keys, values := x.Keys(), x.Values()
			for i := range keys {
				out = append(out, jsvalue.NewArray(keys[i], values[i]))
			}
			return out
		}
	case []byte, *jsvalue.TypedArray:
		out := []any{}
		n := int(jsvalue.ToNumber(get(v, "length")))
		for i := 0; i < n; i++ {
			out = append(out, at(v, i))
		}
		return out
	}
	if jsvalue.IsArray(v) {
		return jsvalue.Items(v)
	}
	if jsvalue.IsNullish(v) {
		panic(js.TypeError(expr + " is not iterable"))
	}
	panic(js.TypeError(expr + " is not iterable"))
}

// ConcatUint8Arrays is concatUint8Arrays(arrays, totalLength): one Uint8Array ([]byte) of the arrays' bytes, of
// totalLength bytes (their total by default).
func ConcatUint8Arrays(arrays any, totalLength ...any) []byte {
	if js.Same(get(arrays, "length"), 0.0) {
		return []byte{}
	}

	var total any = jsvalue.Undefined{}
	if len(totalLength) > 0 {
		total = totalLength[0]
	}
	if jsvalue.IsNullish(total) {
		total = reduceLengths(arrays)
	}

	returnValue := newUint8Array(total)

	var offset any = 0.0
	for _, array := range iterate(arrays, "arrays") {
		AssertUint8Array(array)
		set(returnValue, array, offset)
		offset = jsop.Add(offset, get(array, "length"))
	}

	return returnValue
}

// reduceLengths is arrays.reduce((accumulator, currentValue) => accumulator + currentValue.length, 0).
func reduceLengths(arrays any) any {
	if !jsvalue.IsArray(arrays) {
		if jsvalue.IsNullish(arrays) {
			panic(js.ReadError(arrays, "reduce"))
		}
		if js.IsFunction(get(arrays, "reduce")) {
			panic(&Error{Message: "uint8array-extras: a reduce method of the value's own is not modelled"})
		}
		panic(js.NotAFunction("arrays.reduce"))
	}
	var acc any = 0.0
	for _, current := range jsvalue.Items(arrays) {
		acc = jsop.Add(acc, get(current, "length"))
	}
	return acc
}

// AreUint8ArraysEqual is areUint8ArraysEqual(a, b).
func AreUint8ArraysEqual(a, b any) bool {
	AssertUint8Array(a)
	AssertUint8Array(b)

	if js.Same(a, b) {
		return true
	}

	if !js.Same(get(a, "length"), get(b, "length")) {
		return false
	}

	for index := 0; jsop.Less(float64(index), get(a, "length")); index++ {
		if !js.Same(at(a, index), at(b, index)) {
			return false
		}
	}

	return true
}

// CompareUint8Arrays is compareUint8Arrays(a, b): -1, 0 or 1 (NaN for elements that are no numbers).
func CompareUint8Arrays(a, b any) float64 {
	AssertUint8Array(a)
	AssertUint8Array(b)

	length := math.Min(jsvalue.ToNumber(get(a, "length")), jsvalue.ToNumber(get(b, "length")))

	for index := 0.0; index < length; index++ {
		diff := sub(at(a, int(index)), at(b, int(index)))
		if !js.Same(diff, 0.0) {
			return sign(diff)
		}
	}

	// At this point, all the compared elements are equal.
	// The shorter array should come first if the arrays are of different lengths.
	return sign(sub(get(a, "length"), get(b, "length")))
}

// bufferSource are the bytes TextDecoder.decode reads: an ArrayBuffer's, or a view's.
func bufferSource(input any) []byte {
	if ab, ok := input.(*jsvalue.ArrayBuffer); ok && ab != nil {
		return ab.Bytes()
	}
	if b, ok := viewBytes(input); ok {
		return b
	}
	panic(&TypeError{Message: `The "list" argument must be an instance of SharedArrayBuffer, ArrayBuffer or ArrayBufferView.`})
}

// Uint8ArrayToString is uint8ArrayToString(array, encoding = 'utf8'): the bytes decoded by
// new TextDecoder(encoding).
func Uint8ArrayToString(array any, encoding ...any) string {
	var enc any = "utf8"
	if len(encoding) > 0 && !jsvalue.IsUndefined(encoding[0]) {
		enc = encoding[0]
	}
	AssertUint8ArrayOrArrayBuffer(array)
	decode := decoderFor(enc)
	return decode(bufferSource(array))
}

// decoderFor is cachedDecoders[encoding] ??= new globalThis.TextDecoder(encoding), and its decode.
func decoderFor(encoding any) func([]byte) string {
	if _, ok := encoding.(jsvalue.Symbol); ok {
		panic(js.TypeError("Cannot convert a Symbol value to a string")) // new TextDecoder(symbol)
	}
	key := jsvalue.ToString(encoding)
	if js.ObjectPrototypeNames[key] {
		// Object.prototype's property, which is no decoder
		panic(js.TypeError("cachedDecoders[encoding].decode is not a function"))
	}
	if key == "utf8" {
		return decodeUTF8
	}
	switch label := strings.ToLower(strings.Trim(key, "\t\n\f\r ")); label {
	case "unicode-1-1-utf-8", "unicode11utf8", "unicode20utf8", "utf-8", "utf8", "x-unicode20utf8":
		return decodeUTF8
	case "csunicode", "iso-10646-ucs-2", "ucs-2", "unicode", "unicodefeff", "utf-16", "utf-16le":
		return func(b []byte) string { return decodeUTF16(b, false) }
	case "unicodefffe", "utf-16be":
		return func(b []byte) string { return decodeUTF16(b, true) }
	case "ansi_x3.4-1968", "ascii", "cp1252", "cp819", "csisolatin1", "ibm819", "iso-8859-1", "iso-ir-100", "iso8859-1",
		"iso88591", "iso_8859-1", "iso_8859-1:1987", "l1", "latin1", "us-ascii", "windows-1252", "x-cp1252":
		return decodeWindows1252
	default:
		if otherEncodings[label] {
			panic(&Error{Message: "uint8array-extras: the encoding " + label + " is not modelled"})
		}
	}
	panic(&RangeError{Message: `The "` + key + `" encoding is not supported`})
}

// otherEncodings are the labels of the WHATWG encodings that Node's ICU decodes and this package does not.
var otherEncodings = map[string]bool{
	"iso-8859-2": true, "iso-8859-3": true, "iso-8859-4": true, "iso-8859-5": true, "iso-8859-6": true,
	"iso-8859-7": true, "iso-8859-8": true, "iso-8859-8-i": true, "iso-8859-10": true, "iso-8859-13": true,
	"iso-8859-14": true, "iso-8859-15": true, "iso-8859-16": true, "koi8-r": true, "koi8-u": true, "macintosh": true,
	"windows-874": true, "windows-1250": true, "windows-1251": true, "windows-1253": true, "windows-1254": true,
	"windows-1255": true, "windows-1256": true, "windows-1257": true, "windows-1258": true, "x-mac-cyrillic": true,
	"gbk": true, "gb18030": true, "big5": true, "euc-jp": true, "iso-2022-jp": true, "shift_jis": true, "euc-kr": true,
	"latin2": true, "latin3": true, "latin4": true, "latin6": true, "cyrillic": true, "arabic": true, "greek": true,
	"hebrew": true, "sjis": true, "gb2312": true, "x-gbk": true, "korean": true, "ibm866": true, "x-user-defined": true,
}

// decodeUTF8 is WHATWG's UTF-8 decode: a byte order mark removed, and each maximal ill-formed subsequence replaced
// with U+FFFD.
func decodeUTF8(b []byte) string {
	if len(b) >= 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF {
		b = b[3:]
	}
	var out strings.Builder
	var codePoint rune
	needed, seen := 0, 0
	lower, upper := byte(0x80), byte(0xBF)
	for i := 0; i < len(b); {
		c := b[i]
		if needed == 0 {
			i++
			switch {
			case c <= 0x7F:
				out.WriteByte(c)
			case c >= 0xC2 && c <= 0xDF:
				needed, codePoint = 1, rune(c&0x1F)
			case c >= 0xE0 && c <= 0xEF:
				if c == 0xE0 {
					lower = 0xA0
				}
				if c == 0xED {
					upper = 0x9F
				}
				needed, codePoint = 2, rune(c&0xF)
			case c >= 0xF0 && c <= 0xF4:
				if c == 0xF0 {
					lower = 0x90
				}
				if c == 0xF4 {
					upper = 0x8F
				}
				needed, codePoint = 3, rune(c&0x7)
			default:
				out.WriteRune(utf8.RuneError)
			}
			continue
		}
		if c < lower || c > upper {
			codePoint, needed, seen, lower, upper = 0, 0, 0, 0x80, 0xBF
			out.WriteRune(utf8.RuneError)
			continue // the byte is read again
		}
		lower, upper = 0x80, 0xBF
		codePoint = codePoint<<6 | rune(c&0x3F)
		seen++
		i++
		if seen == needed {
			out.WriteRune(codePoint)
			codePoint, needed, seen = 0, 0, 0
		}
	}
	if needed != 0 {
		out.WriteRune(utf8.RuneError)
	}
	return out.String()
}

// decodeUTF16 is WHATWG's UTF-16LE (or BE) decode: a byte order mark removed, a lone surrogate and an odd last byte
// replaced with U+FFFD.
func decodeUTF16(b []byte, bigEndian bool) string {
	units := make([]uint16, 0, len(b)/2)
	for i := 0; i+1 < len(b); i += 2 {
		if bigEndian {
			units = append(units, uint16(b[i])<<8|uint16(b[i+1]))
		} else {
			units = append(units, uint16(b[i+1])<<8|uint16(b[i]))
		}
	}
	if len(units) > 0 && units[0] == 0xFEFF {
		units = units[1:]
	}
	s := string(utf16.Decode(units)) // a lone surrogate is U+FFFD
	if len(b)%2 == 1 {
		s += "�"
	}
	return s
}

// cp1252 are windows-1252's characters for the bytes 0x80 to 0x9F (the others are Latin-1's).
var cp1252 = [32]rune{
	0x20AC, 0x0081, 0x201A, 0x0192, 0x201E, 0x2026, 0x2020, 0x2021, 0x02C6, 0x2030, 0x0160, 0x2039, 0x0152, 0x008D, 0x017D,
	0x008F, 0x0090, 0x2018, 0x2019, 0x201C, 0x201D, 0x2022, 0x2013, 0x2014, 0x02DC, 0x2122, 0x0161, 0x203A, 0x0153, 0x009D,
	0x017E, 0x0178,
}

// decodeWindows1252 is WHATWG's windows-1252 decode.
func decodeWindows1252(b []byte) string {
	var out strings.Builder
	for _, c := range b {
		if c >= 0x80 && c <= 0x9F {
			out.WriteRune(cp1252[c-0x80])
		} else {
			out.WriteRune(rune(c))
		}
	}
	return out.String()
}

func assertString(value any) {
	if _, ok := value.(string); !ok {
		panic(&TypeError{Message: "Expected `string`, got `" + js.TypeOf(value) + "`"})
	}
}

// StringToUint8Array is stringToUint8Array(string): its UTF-8 bytes (TextEncoder).
func StringToUint8Array(str any) []byte {
	assertString(str)
	b := []byte(str.(string))
	return append(make([]byte, 0, len(b)+1), b...)
}

func base64ToBase64Url(base64 string) string {
	s := strings.ReplaceAll(strings.ReplaceAll(base64, "+", "-"), "/", "_")
	return strings.TrimRight(s, "=")
}

func base64UrlToBase64(base64url string) string {
	base64 := strings.ReplaceAll(strings.ReplaceAll(base64url, "-", "+"), "_", "/")
	padding := (4 - (jsvalue.Len16(base64) % 4)) % 4
	return base64 + strings.Repeat("=", padding)
}

// maxBlockSize is MAX_BLOCK_SIZE: the bytes of each chunk given to btoa.
const maxBlockSize = 65_535

// urlSafeOf is the parameter {urlSafe = false} = {}: options.urlSafe (undefined options are {}), V8's TypeError for
// null.
func urlSafeOf(options []any) any {
	if len(options) == 0 || jsvalue.IsUndefined(options[0]) {
		return false
	}
	if js.Same(options[0], nil) {
		panic(js.ReadError(nil, "urlSafe"))
	}
	v := get(options[0], "urlSafe")
	if jsvalue.IsUndefined(v) {
		return false
	}
	return v
}

const base64Alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

// btoa is btoa of a binary string (the bytes as Latin-1 characters): standard Base64 with padding.
func btoa(b []byte) string {
	var out strings.Builder
	for i := 0; i < len(b); i += 3 {
		n := len(b) - i
		var v uint32
		for j := 0; j < 3; j++ {
			v <<= 8
			if j < n {
				v |= uint32(b[i+j])
			}
		}
		for j := 0; j < 4; j++ {
			if j <= n {
				out.WriteByte(base64Alphabet[v>>(18-6*j)&0x3F])
			} else {
				out.WriteByte('=')
			}
		}
	}
	return out.String()
}

// Uint8ArrayToBase64 is uint8ArrayToBase64(array, {urlSafe = false} = {}).
func Uint8ArrayToBase64(array any, options ...any) string {
	urlSafe := urlSafeOf(options)
	AssertUint8Array(array)

	var base64 strings.Builder
	length := func() any { return get(array, "length") }
	for index := 0; jsop.Less(float64(index), length()); index += maxBlockSize {
		chunk := subarray(array, index, index+maxBlockSize)
		// Required as `btoa` and `atob` don't properly support Unicode: https://developer.mozilla.org/en-US/docs/Glossary/Base64#the_unicode_problem
		base64.WriteString(btoa(chunk))
	}

	if jsvalue.Truthy(urlSafe) {
		return base64ToBase64Url(base64.String())
	}
	return base64.String()
}

// subarray is array.subarray(begin, end) of a Uint8Array: its bytes from begin to end (end at most its length).
func subarray(array any, begin, end int) []byte {
	b, ok := viewBytes(array)
	if !ok {
		if js.IsFunction(get(array, "subarray")) {
			panic(&Error{Message: "uint8array-extras: a subarray method of the value's own is not modelled"})
		}
		panic(js.NotAFunction("array.subarray"))
	}
	return b[begin:min(end, len(b))]
}

// atob is Node's atob: WHATWG's forgiving Base64 decode, as a byte string, or Node's DOMException.
func atob(input string) []byte {
	units := utf16.Encode([]rune(input))
	data := make([]byte, 0, len(units))
	nonWhitespace, equals := 0, 0
	for _, u := range units {
		switch {
		case u == '\t' || u == '\n' || u == '\f' || u == '\r' || u == ' ':
			continue
		case u == '=':
			nonWhitespace++
			equals++
		case u < 0x80 && strings.IndexByte(base64Alphabet, byte(u)) >= 0:
			nonWhitespace++
			if equals > 0 {
				// The `=` char is only allowed at the end.
				panic(&DOMException{Name: "InvalidCharacterError", Message: "Invalid character"})
			}
		default:
			panic(&DOMException{Name: "InvalidCharacterError", Message: "Invalid character"})
		}
		if equals > 2 {
			// Only one more `=` is permitted after the first equal sign.
			panic(&DOMException{Name: "InvalidCharacterError", Message: "Invalid character"})
		}
		data = append(data, byte(u))
	}
	reminder := nonWhitespace % 4
	if reminder == 0 {
		// Remove all trailing `=` characters and get the new reminder.
		reminder = (nonWhitespace - equals) % 4
	} else if equals > 0 {
		// `=` should not in the input if there's a reminder.
		panic(&DOMException{Name: "InvalidCharacterError", Message: "Invalid character"})
	}
	if reminder == 1 {
		panic(&DOMException{Name: "InvalidCharacterError", Message: "The string to be decoded is not correctly encoded."})
	}
	data = data[:len(data)-equals]
	out := make([]byte, 0, len(data)*3/4+1)
	var v uint32
	bits := 0
	for _, c := range data {
		v = v<<6 | uint32(strings.IndexByte(base64Alphabet, c))
		bits += 6
		if bits >= 8 {
			bits -= 8
			out = append(out, byte(v>>bits))
		}
	}
	return out
}

// Base64ToUint8Array is base64ToUint8Array(base64String).
func Base64ToUint8Array(base64String any) []byte {
	assertString(base64String)
	return atob(base64UrlToBase64(base64String.(string)))
}

// StringToBase64 is stringToBase64(string, {urlSafe = false} = {}).
func StringToBase64(str any, options ...any) string {
	urlSafe := urlSafeOf(options)
	assertString(str)
	return Uint8ArrayToBase64(StringToUint8Array(str), jsvalue.NewObject("urlSafe", urlSafe))
}

// Base64ToString is base64ToString(base64String).
func Base64ToString(base64String any) string {
	assertString(base64String)
	return Uint8ArrayToString(Base64ToUint8Array(base64String))
}

// hexByte is byteToHexLookupTable[key]: the hexadecimal of an index from 0 to 255, the table's length (256), or
// undefined for any other key.
func hexByte(v any) any {
	key := jsop.Key(v)
	if n, ok := jsvalue.ArrayIndex(key); ok && n < 256 {
		s := strconv.FormatUint(n, 16)
		if len(s) < 2 {
			s = "0" + s
		}
		return s
	}
	if key == "length" {
		return 256.0
	}
	return jsvalue.Undefined{}
}

// Uint8ArrayToHex is uint8ArrayToHex(array).
func Uint8ArrayToHex(array any) string {
	AssertUint8Array(array)

	// Concatenating a string is faster than using an array.
	var hexString any = ""

	for index := 0; jsop.Less(float64(index), get(array, "length")); index++ {
		hexString = jsop.Add(hexString, hexByte(at(array, index)))
	}

	return hexString.(string)
}

// hexToDecimal is hexToDecimalLookupTable[c] for a one-unit string c: its value, or -1 for undefined.
func hexToDecimal(c uint16) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	}
	return -1
}

// HexToUint8Array is hexToUint8Array(hexString).
func HexToUint8Array(hexString any) []byte {
	assertString(hexString)
	units := utf16.Encode([]rune(hexString.(string)))

	if len(units)%2 != 0 {
		panic(&Error{Message: "Invalid Hex string length."})
	}

	resultLength := len(units) / 2
	bytes := make([]byte, resultLength, resultLength+1)

	for index := 0; index < resultLength; index++ {
		highNibble := hexToDecimal(units[index*2])
		lowNibble := hexToDecimal(units[(index*2)+1])

		if highNibble == -1 || lowNibble == -1 {
			panic(&Error{Message: "Invalid Hex character encountered at position " + strconv.Itoa(index*2)})
		}

		bytes[index] = byte(highNibble<<4 | lowNibble)
	}

	return bytes
}

// method is view.name(offset): a DataView's getUint8, getUint16 or getUint32 (big-endian), or a method of the value's
// own (called with view as this); V8's TypeError for a value with none.
func method(view any, name string, offset int, size int) any {
	if d, ok := view.(*jsvalue.DataView); ok && d != nil {
		b := d.Buffer().Bytes()[d.ByteOffset() : d.ByteOffset()+d.ByteLength()]
		if offset+size > len(b) {
			panic(&RangeError{Message: "Offset is outside the bounds of the DataView"})
		}
		var v uint64
		for _, c := range b[offset : offset+size] {
			v = v<<8 | uint64(c)
		}
		return float64(v)
	}
	m := get(view, name)
	if !js.IsFunction(m) {
		panic(js.NotAFunction("view." + name))
	}
	return jsop.Call(m, view, "view."+name, float64(offset))
}

// GetUintBE is getUintBE(view): the big-endian unsigned integer of a DataView of 1 to 6 bytes, or undefined.
func GetUintBE(view any) any {
	if jsvalue.IsNullish(view) {
		panic(js.TypeError("Cannot destructure property 'byteLength' of 'view' as it is " + jsvalue.ToString(view) + "."))
	}
	byteLength := get(view, "byteLength")

	if js.Same(byteLength, 6.0) {
		return jsop.Add(mul(method(view, "getUint16", 0, 2), math.Pow(2, 32)), method(view, "getUint32", 2, 4))
	}

	if js.Same(byteLength, 5.0) {
		return jsop.Add(mul(method(view, "getUint8", 0, 1), math.Pow(2, 32)), method(view, "getUint32", 1, 4))
	}

	if js.Same(byteLength, 4.0) {
		return method(view, "getUint32", 0, 4)
	}

	if js.Same(byteLength, 3.0) {
		return jsop.Add(mul(method(view, "getUint8", 0, 1), math.Pow(2, 16)), method(view, "getUint16", 1, 2))
	}

	if js.Same(byteLength, 2.0) {
		return method(view, "getUint16", 0, 2)
	}

	if js.Same(byteLength, 1.0) {
		return method(view, "getUint8", 0, 1)
	}
	return jsvalue.Undefined{}
}

// IndexOf is indexOf(array, value): the first index of value's elements in array's (strict equality), or -1.
func IndexOf(array, value any) float64 {
	arrayLength := get(array, "length")
	valueLength := get(value, "length")

	if js.Same(valueLength, 0.0) {
		return -1
	}

	if jsop.Greater(valueLength, arrayLength) {
		return -1
	}

	validOffsetLength := sub(arrayLength, valueLength)

	for index := 0; jsop.Less(float64(index), validOffsetLength) || js.Loose(float64(index), validOffsetLength); index++ {
		isMatch := true
		for index2 := 0; jsop.Less(float64(index2), valueLength); index2++ {
			if !js.Same(at(array, index+index2), at(value, index2)) {
				isMatch = false
				break
			}
		}

		if isMatch {
			return float64(index)
		}
	}

	return -1
}

// Includes is includes(array, value).
func Includes(array, value any) bool { return IndexOf(array, value) != -1 }
