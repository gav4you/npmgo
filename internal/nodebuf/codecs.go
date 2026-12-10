// Translated to Go by the npmgo contributors from Node.js v25.9.0 (the sources at the tag v25.9.0): the string writers
// Buffer uses (StringBytes::Write of src/string_bytes.cc, with Base64Decode, Base64DecodeGroupSlow, Base64DecodedSize,
// HexDecode and their tables of deps/nbytes), and TextEncoder's encode and the "utf-8" TextDecoder's decode
// (lib/internal/encoding.js; EncodeUtf8String and DecodeUTF8 of src/encoding_binding.cc). V8's UTF-8 writer and
// reader, which those call, and simdutf are not read: they are written to their observed behaviour (the WHATWG
// decoder) and checked by differential tests against Node. Copyright Node.js contributors; MIT License (see LICENSE).
// nbytes is a library of the Node.js project with a repository of its own, under the MIT license there; Node's LICENSE
// (v25.9.0) has no entry of its own for deps/nbytes, so its code is carried here under Node's license, as Node ships
// it.

package nodebuf

import (
	"encoding/base64"
	"unicode/utf8"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

// utf8Bytes is the UTF-8 of UTF-16 code units, each lone surrogate written as U+FFFD (EF BF BD), as V8 writes it for
// Buffer and TextEncoder.
func utf8Bytes(units []uint16) []byte {
	b := make([]byte, 0, len(units))
	for i := 0; i < len(units); i++ {
		u := units[i]
		switch {
		case u >= 0xD800 && u <= 0xDBFF && i+1 < len(units) && units[i+1] >= 0xDC00 && units[i+1] <= 0xDFFF:
			b = utf8.AppendRune(b, 0x10000+(rune(u)-0xD800)<<10+(rune(units[i+1])-0xDC00))
			i++
		case u >= 0xD800 && u <= 0xDFFF:
			b = append(b, 0xEF, 0xBF, 0xBD)
		default:
			b = utf8.AppendRune(b, rune(u))
		}
	}
	return b
}

// DecodeUTF8 decodes bytes as UTF-8 by the WHATWG Encoding Standard's decoder, which V8 follows: a byte that cannot
// start a sequence, and each maximal prefix of a sequence that a byte breaks or the end cuts short, is one U+FFFD (the
// byte that breaks it starts again). The result is valid UTF-8.
func DecodeUTF8(b []byte) []byte {
	out := make([]byte, 0, len(b))
	var codePoint rune
	needed, seen := 0, 0
	lower, upper := byte(0x80), byte(0xBF)
	for i := 0; i < len(b); i++ {
		c := b[i]
		if needed == 0 {
			switch {
			case c <= 0x7F:
				out = append(out, c)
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
				out = utf8.AppendRune(out, utf8.RuneError)
			}
			continue
		}
		if c < lower || c > upper {
			codePoint, needed, seen = 0, 0, 0
			lower, upper = 0x80, 0xBF
			out = utf8.AppendRune(out, utf8.RuneError)
			i-- // the byte is read again
			continue
		}
		lower, upper = 0x80, 0xBF
		codePoint = codePoint<<6 | rune(c&0x3F)
		seen++
		if seen == needed {
			out = utf8.AppendRune(out, codePoint)
			codePoint, needed, seen = 0, 0, 0
		}
	}
	if needed != 0 {
		out = utf8.AppendRune(out, utf8.RuneError)
	}
	return out
}

// unbase64 is nbytes' unbase64: the value of a base64 character of either alphabet ("+" and "-" are 62, "/" and "_"
// are 63), or 0xFF (a byte with its top bit set) for any other byte.
func unbase64(c byte) byte {
	switch {
	case c >= 'A' && c <= 'Z':
		return c - 'A'
	case c >= 'a' && c <= 'z':
		return c - 'a' + 26
	case c >= '0' && c <= '9':
		return c - '0' + 52
	case c == '+' || c == '-':
		return 62
	case c == '/' || c == '_':
		return 63
	}
	return 0xFF
}

// base64Decode is Buffer's base64 and base64url write (both accept both alphabets) of at most dstlen bytes: nbytes'
// Base64Decode, which reads each unit by its low byte (V8's two-byte strings are read through a cast to uint8_t, so
// U+0141 is "A" and U+013D is "="): groups of four characters are decoded fast; a group with a character outside the
// alphabets is decoded one character at a time, skipping such characters, until an "=" or the end stops it.
//
// StringBytes::Write first tries simdutf's base64_to_binary_safe (the WHATWG forgiving-base64 decode) and keeps its
// bytes when it succeeds, which needs an input with no "=" but at most two at the end once white space is dropped, no
// other character outside the alphabet, and room for the bytes. For such an input this decoder gives the same bytes
// (it skips the white space and stops at the final "="), so only this one is translated; simdutf's source is not
// read, and the claim is checked by differential tests against Node.
func base64Decode(units []uint16, dstlen int) []byte {
	srclen := len(units)
	decodedSize := base64DecodedSize(units)
	available := min(dstlen, decodedSize)
	dst := make([]byte, 0, min(dstlen, decodedSize+3))
	maxK := available / 3 * 3
	maxI := srclen / 4 * 4
	i := 0
	put := func(c byte) { dst = append(dst, c) }
	for i < maxI && len(dst) < maxK {
		a := unbase64(byte(units[i]))
		b := unbase64(byte(units[i+1]))
		c := unbase64(byte(units[i+2]))
		d := unbase64(byte(units[i+3]))
		if (a|b|c|d)&0x80 != 0 {
			if !base64DecodeGroupSlow(units, dstlen, &i, put, func() int { return len(dst) }) {
				return dst
			}
			maxI = i + (srclen-i)/4*4
			continue
		}
		put(a<<2 | b>>4)
		put(b<<4 | c>>2)
		put(c<<6 | d)
		i += 4
	}
	if i < srclen && len(dst) < dstlen {
		base64DecodeGroupSlow(units, dstlen, &i, put, func() int { return len(dst) })
	}
	return dst
}

// base64DecodedSize is nbytes' Base64DecodedSize: 0 for fewer than two units; otherwise, after up to two "=" at the
// end (compared as whole units), three bytes for each four units and one for each two left over.
func base64DecodedSize(units []uint16) int {
	size := len(units)
	if size < 2 {
		return 0
	}
	if units[size-1] == '=' {
		size--
		if units[size-1] == '=' {
			size--
		}
	}
	if size <= 1 {
		return 0
	}
	return size/4*3 + (size%4+1)/2
}

// base64DecodeGroupSlow is nbytes' Base64DecodeGroupSlow: one group of four characters, skipping characters outside
// the alphabets; it reports false when an "=" (by its low byte) or the end of the string stops the decoding, or the
// output is full.
func base64DecodeGroupSlow(units []uint16, dstlen int, i *int, put func(byte), k func() int) bool {
	srclen := len(units)
	var hi, lo byte
	// next reads the next character of the alphabets into lo; false when the decoding stops first.
	next := func() bool {
		for {
			c := byte(units[*i])
			lo = unbase64(c)
			*i++
			if lo < 64 {
				return true
			}
			if c == '=' || *i >= srclen {
				return false
			}
		}
	}
	// after is the check that follows each character (and its byte).
	after := func() bool {
		if *i >= srclen || k() >= dstlen {
			return false
		}
		hi = lo
		return true
	}
	if !next() || !after() {
		return false
	}
	if !next() {
		return false
	}
	put(hi&0x3F<<2 | lo&0x30>>4)
	if !after() || !next() {
		return false
	}
	put(hi&0x0F<<4 | lo&0x3C>>2)
	if !after() || !next() {
		return false
	}
	put(hi&0x03<<6 | lo&0x3F)
	return after()
}

// unhex is the value of a hexadecimal digit, or -1.
func unhex(c byte) int {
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

// hexDecode is Buffer's hex write of at most dstlen bytes (nbytes' HexDecode): a byte for each pair of hexadecimal
// digits, read by their low byte as base64Decode reads them, until a pair that is not two digits; an odd last digit is
// dropped.
func hexDecode(units []uint16, dstlen int) []byte {
	var out []byte
	for i := 0; i < dstlen && i*2+1 < len(units); i++ {
		a, b := unhex(byte(units[i*2])), unhex(byte(units[i*2+1]))
		if a < 0 || b < 0 {
			break
		}
		out = append(out, byte(a<<4|b))
	}
	return out
}

// encodeBase64 is Buffer's base64 toString: the standard alphabet, padded with "=".
func encodeBase64(b []byte) string { return base64.StdEncoding.EncodeToString(b) }

// TextEncoderEncode is new TextEncoder().encode(input): input is "" when undefined, otherwise its string (`${input}`,
// which panics with V8's TypeError for a symbol), encoded as UTF-8 with each lone surrogate as U+FFFD. The result is a
// Uint8Array over a new buffer.
func TextEncoderEncode(input any) *jsvalue.TypedArray {
	s := ""
	if !jsvalue.IsUndefined(input) {
		s = jsvalue.ToString(input)
	}
	return view(utf8Bytes(Units(s)))
}

// TextDecoderDecode is new TextDecoder("utf-8").decode(input): the bytes of an ArrayBuffer, a typed array (a []byte is a
// Uint8Array) or a DataView, decoded as DecodeUTF8 decodes them after a leading byte order mark (EF BB BF) is dropped;
// "" for undefined. Any other value panics with Node's TypeError ERR_INVALID_ARG_TYPE.
func TextDecoderDecode(input any) string {
	var b []byte
	switch x := input.(type) {
	case jsvalue.Undefined:
		return ""
	case *jsvalue.ArrayBuffer:
		if x != nil {
			b = x.Bytes()
		}
	case *jsvalue.TypedArray:
		if x != nil {
			b = x.Buffer().Bytes()[x.ByteOffset() : x.ByteOffset()+x.ByteLength()]
		}
	case *jsvalue.DataView:
		if x != nil {
			b = x.Buffer().Bytes()[x.ByteOffset() : x.ByteOffset()+x.ByteLength()]
		}
	case []byte:
		b = x
	}
	if b == nil && !isBytes(input) {
		panic(&Error{Name: "TypeError", Code: "ERR_INVALID_ARG_TYPE",
			Message: `The "list" argument must be an instance of SharedArrayBuffer, ArrayBuffer or ArrayBufferView.`})
	}
	if len(b) >= 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF {
		b = b[3:]
	}
	return string(DecodeUTF8(b))
}

// isBytes reports whether v is a non-nil ArrayBuffer, typed array, DataView or []byte (whose bytes may be empty).
func isBytes(v any) bool {
	switch x := v.(type) {
	case *jsvalue.ArrayBuffer:
		return x != nil
	case *jsvalue.TypedArray:
		return x != nil
	case *jsvalue.DataView:
		return x != nil
	case []byte:
		return true
	}
	return false
}
