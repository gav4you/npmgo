// Copyright (c) 2018 base-x contributors, Copyright (c) 2014-2018 The Bitcoin Core developers. MIT License (see
// LICENSE).
// Translated to Go by the npmgo contributors from base-x 4.0.1 (src/index.js).

// Package basex is a Go translation of the npm package base-x@4.0.1 (https://github.com/cryptocoinjs/base-x): base
// encoding and decoding of bytes with any alphabet of fewer than 255 characters, as Bitcoin's base58 does it. The
// original copyright notice and MIT license are preserved in LICENSE.
//
// The package has one build (src/index.js), which every export condition loads. It is the version that bs58 5.0.0
// requires (^4.0.0).
//
// Base is the module, base(ALPHABET): the alphabet is read as JavaScript reads it (its length, and each character by
// charAt and charCodeAt, in UTF-16 code units), so a string is the alphabet; another value throws V8's TypeError
// where the original's reads throw, or panics with an Error that says it is not modelled where the original would
// call a charAt of the value's own. A character whose code is above 255 is "ambiguous", as in the original (its slot
// of the 256-entry map reads undefined). The ratios FACTOR and iFACTOR are Math.log(BASE) / Math.log(256) and its
// inverse, with V8's Math.log (fdlibm's, in log.go: Go's math.Log differs from it in the last bit for some bases).
//
// The bytes are a []byte (a Uint8Array): Encode takes a []byte, a *jsvalue.TypedArray or a *jsvalue.DataView (whose
// bytes it reads, as new Uint8Array(view.buffer, view.byteOffset, view.byteLength) does) or an array of numbers (each
// converted as Uint8Array.from converts it: ToNumber, then modulo 256); Decode and DecodeUnsafe give a []byte.
package basex

import (
	"math"
	"unicode/utf16"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// TypeError is JavaScript's TypeError, which the functions panic with where the original throws one.
	TypeError = jsvalue.TypeError
	// Error is JavaScript's Error ("Non-base58 character"), and the *jsvalue.Error the functions panic with for what
	// they do not model.
	Error = jsvalue.Error
	// Undefined is JavaScript's undefined, which DecodeUnsafe gives for a string it cannot decode.
	Undefined = jsvalue.Undefined
)

// Codec is what base returns: {encode, decodeUnsafe, decode}.
type Codec struct {
	alphabet []uint16
	baseMap  [256]byte
	base     float64  // BASE, ALPHABET.length
	leader   []uint16 // LEADER, ALPHABET.charAt(0): its unit, or none for an empty alphabet
	factor   float64
	iFactor  float64
}

// Base is the module, base(ALPHABET).
func Base(alphabet any) *Codec {
	if length := jsop.Get(alphabet, "length"); jsop.Greater(length, 255.0) || js.Loose(length, 255.0) {
		panic(&TypeError{Message: "Alphabet too long"})
	}
	c := &Codec{}
	for j := range c.baseMap {
		c.baseMap[j] = 255
	}
	str, isString := alphabet.(string)
	if !isString {
		// the loop's condition and its first ALPHABET.charAt(i), or, after a loop of no turns, BASE and LEADER's
		// ALPHABET.charAt(0)
		if !jsop.Less(0.0, jsop.Get(alphabet, "length")) {
			jsop.Get(alphabet, "length")
		}
		charAtOf(alphabet)
	}
	c.alphabet = utf16.Encode([]rune(str))
	for i, xc := range c.alphabet {
		x := string(utf16.Decode([]uint16{xc}))
		if xc > 255 || c.baseMap[xc] != 255 {
			panic(&TypeError{Message: x + " is ambiguous"})
		}
		c.baseMap[xc] = byte(i)
	}
	c.base = float64(len(c.alphabet))
	c.leader = c.alphabet[:min(1, len(c.alphabet))]
	c.factor = jsLog(c.base) / jsLog(256)  // log(BASE) / log(256), rounded up
	c.iFactor = jsLog(256) / jsLog(c.base) // log(256) / log(BASE), rounded up
	return c
}

// charAtOf panics as ALPHABET.charAt(i) does for an alphabet that is no string.
func charAtOf(alphabet any) {
	if js.IsFunction(jsop.Get(alphabet, "charAt")) {
		panic(&Error{Message: "base-x: a charAt method of the alphabet's own is not modelled"})
	}
	panic(js.NotAFunction("ALPHABET.charAt"))
}

// Encode is encode(source).
func (c *Codec) Encode(source any) string {
	var src []byte
	switch s := source.(type) {
	case []byte:
		src = s
	case *jsvalue.TypedArray:
		if s == nil {
			panic(&TypeError{Message: "Expected Uint8Array"})
		}
		src = s.Buffer().Bytes()[s.ByteOffset() : s.ByteOffset()+s.ByteLength()]
	case *jsvalue.DataView:
		if s == nil {
			panic(&TypeError{Message: "Expected Uint8Array"})
		}
		src = s.Buffer().Bytes()[s.ByteOffset() : s.ByteOffset()+s.ByteLength()]
	default:
		if !jsvalue.IsArray(source) {
			panic(&TypeError{Message: "Expected Uint8Array"})
		}
		// Uint8Array.from(source)
		items := jsvalue.Items(source)
		src = make([]byte, len(items))
		for i, v := range items {
			src[i] = toUint8(jsvalue.ToNumber(v))
		}
	}
	if len(src) == 0 {
		return ""
	}
	// Skip & count leading zeroes.
	zeroes := 0
	length := 0
	pbegin := 0
	pend := len(src)
	for pbegin != pend && src[pbegin] == 0 {
		pbegin++
		zeroes++
	}
	// Allocate enough space in big-endian base58 representation.
	// (the product is rounded before the sum, as in JavaScript: a fused multiply-add would not round it)
	size := int(toUint32(float64(float64(pend-pbegin)*c.iFactor) + 1))
	b58 := make([]byte, size)
	// Process the bytes.
	for pbegin != pend {
		carry := float64(src[pbegin])
		// Apply "b58 = b58 * 256 + ch".
		i := 0
		for it1 := size - 1; (carry != 0 || i < length) && (it1 != -1); it1, i = it1-1, i+1 {
			carry += toUint32(256 * float64(b58[it1]))
			b58[it1] = toUint8(toUint32(jsMod(carry, c.base)))
			carry = toUint32(carry / c.base)
		}
		if carry != 0 {
			panic(&Error{Message: "Non-zero carry"})
		}
		length = i
		pbegin++
	}
	// Skip leading zeroes in base58 result.
	it2 := size - length
	for it2 != size && b58[it2] == 0 {
		it2++
	}
	// Translate the result into a string.
	out := make([]uint16, 0, zeroes+size-it2)
	for range zeroes {
		out = append(out, c.leader...)
	}
	for ; it2 < size; it2++ {
		out = append(out, c.charAt(float64(b58[it2]))...)
	}
	return string(utf16.Decode(out))
}

// charAt is ALPHABET.charAt(i): the unit at i, or none past the end.
func (c *Codec) charAt(i float64) []uint16 {
	if i >= 0 && i < float64(len(c.alphabet)) {
		return c.alphabet[int(i) : int(i)+1]
	}
	return nil
}

// toUint8 is the conversion of a number to a Uint8Array's element (ToUint8).
func toUint8(f float64) byte {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0
	}
	return byte(int64(math.Mod(math.Trunc(f), 256)) & 0xff)
}

// toUint32 is x >>> 0 (ToUint32).
func toUint32(x float64) float64 {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return 0
	}
	m := math.Mod(math.Trunc(x), 4294967296)
	if m < 0 {
		m += 4294967296
	}
	return m
}

// jsMod is a % b on numbers.
func jsMod(a, b float64) float64 { return math.Mod(a, b) }

// DecodeUnsafe is decodeUnsafe(source): the bytes, or undefined (Undefined{}) for a string with a character that is
// not in the alphabet.
func (c *Codec) DecodeUnsafe(source any) any {
	s, ok := source.(string)
	if !ok {
		panic(&TypeError{Message: "Expected String"})
	}
	if s == "" {
		return []byte{}
	}
	src := utf16.Encode([]rune(s))
	unit := func(i int) (uint16, bool) {
		if i < len(src) {
			return src[i], true
		}
		return 0, false
	}
	psz := 0
	// Skip and count leading '1's.
	zeroes := 0
	length := 0
	for {
		u, ok := unit(psz)
		if !ok || len(c.leader) == 0 || u != c.leader[0] {
			break
		}
		zeroes++
		psz++
	}
	// Allocate enough space in big-endian base256 representation.
	size := int(toUint32(float64(float64(len(src)-psz)*c.factor) + 1)) // log(58) / log(256), rounded up.
	b256 := make([]byte, size)
	// Process the characters.
	for {
		if _, ok := unit(psz); !ok {
			break
		}
		// Find code of next character
		charCode := src[psz]
		// Base map can not be indexed using char code
		if charCode > 255 {
			return Undefined{}
		}
		// Decode character
		carry := float64(c.baseMap[charCode])
		// Invalid character
		if carry == 255 {
			return Undefined{}
		}
		i := 0
		for it3 := size - 1; (carry != 0 || i < length) && (it3 != -1); it3, i = it3-1, i+1 {
			carry += toUint32(c.base * float64(b256[it3]))
			b256[it3] = toUint8(toUint32(jsMod(carry, 256)))
			carry = toUint32(carry / 256)
		}
		if carry != 0 {
			panic(&Error{Message: "Non-zero carry"})
		}
		length = i
		psz++
	}
	// Skip leading zeroes in b256.
	it4 := size - length
	for it4 != size && b256[it4] == 0 {
		it4++
	}
	vch := make([]byte, zeroes+(size-it4), zeroes+(size-it4)+1)
	j := zeroes
	for it4 != size {
		vch[j] = b256[it4]
		j++
		it4++
	}
	return vch
}

// Decode is decode(string): the bytes, or Error "Non-base<BASE> character".
func (c *Codec) Decode(s any) []byte {
	if buffer, ok := c.DecodeUnsafe(s).([]byte); ok {
		return buffer
	}
	panic(&Error{Message: "Non-base" + js.Number(c.base) + " character"})
}
