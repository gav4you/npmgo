// Translated to Go by the npmgo contributors from Node.js v25.9.0 (lib/buffer.js: Buffer.from's string and
// ArrayBuffer paths, fromString, fromStringFast, fromArrayBuffer, getEncodingOps, base64ByteLength and
// Buffer.prototype.toString). Copyright Node.js contributors; MIT License (see LICENSE).

package nodebuf

import (
	"math"

	"github.com/gav4you/npmgo/internal/jsnum"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// encoding is one of the encodingOps of lib/buffer.js.
type encoding int

const (
	encUTF8 encoding = iota
	encUCS2
	encUTF16LE
	encLatin1
	encASCII
	encBase64
	encBase64URL
	encHex
)

// poolHalf is Buffer.poolSize >>> 1: a string whose Buffer may need this many bytes or more gets a buffer of its own
// (createFromString), sized by the encoding's byteLength; a shorter one is written into the pool with room for
// 4 bytes a unit (fromStringFast).
const poolHalf = 8 * 1024 >> 1

// getEncodingOps is getEncodingOps(encoding): the encoding a name stands for, compared as it is and then in lower
// case, by the name's length in UTF-16 units.
func getEncodingOps(name string) (encoding, bool) {
	lower := func() string { return jsvalue.ToLowerCase(name) }
	switch len(Units(name)) {
	case 4:
		if name == "utf8" {
			return encUTF8, true
		}
		if name == "ucs2" {
			return encUCS2, true
		}
		name = lower()
		if name == "utf8" {
			return encUTF8, true
		}
		if name == "ucs2" {
			return encUCS2, true
		}
	case 5:
		if name == "utf-8" {
			return encUTF8, true
		}
		if name == "ascii" {
			return encASCII, true
		}
		if name == "ucs-2" {
			return encUCS2, true
		}
		name = lower()
		if name == "utf-8" {
			return encUTF8, true
		}
		if name == "ascii" {
			return encASCII, true
		}
		if name == "ucs-2" {
			return encUCS2, true
		}
	case 7:
		if name == "utf16le" || lower() == "utf16le" {
			return encUTF16LE, true
		}
	case 8:
		if name == "utf-16le" || lower() == "utf-16le" {
			return encUTF16LE, true
		}
	case 6:
		if name == "latin1" || name == "binary" {
			return encLatin1, true
		}
		if name == "base64" {
			return encBase64, true
		}
		name = lower()
		if name == "latin1" || name == "binary" {
			return encLatin1, true
		}
		if name == "base64" {
			return encBase64, true
		}
	case 3:
		if name == "hex" || lower() == "hex" {
			return encHex, true
		}
	case 9:
		if name == "base64url" || lower() == "base64url" {
			return encBase64URL, true
		}
	}
	return 0, false
}

// FromString is Buffer.from(s, encoding) for a string s (Node's fromString): encoding is utf8 when it is falsy, "utf8"
// or not a string, and otherwise one of Node's names, in any case ("utf8", "utf-8", "ucs2", "ucs-2", "utf16le",
// "utf-16le", "latin1", "binary", "ascii", "base64", "base64url", "hex"); any other string panics with Node's TypeError
// ERR_UNKNOWN_ENCODING, before the string is looked at. The Buffer is a Uint8Array over a buffer of its own.
func FromString(s string, encoding any) *jsvalue.TypedArray {
	op := encUTF8
	if name, ok := encoding.(string); ok && jsvalue.Truthy(encoding) && name != "utf8" {
		var found bool
		if op, found = getEncodingOps(name); !found {
			panic(errUnknownEncoding(name))
		}
	}
	units := Units(s)
	if len(units) == 0 {
		return view(nil)
	}
	return fromStringFast(units, op)
}

// fromStringFast is fromStringFast and createFromString: the most bytes the write may give (room for 4 a unit in the
// pool, or the encoding's byteLength for a long string), then the bytes the write gives. A short string's Buffer is cut
// from Node's pool, at an offset that depends on what the process allocated before; here it has a buffer of its own.
func fromStringFast(units []uint16, op encoding) *jsvalue.TypedArray {
	length := len(units)
	if length >= poolHalf {
		return view(write(units, op, byteLength(units, op)))
	}
	length *= 4
	if length >= poolHalf {
		length = byteLength(units, op)
	}
	return view(write(units, op, length))
}

// byteLength is the encoding's byteLength(string).
func byteLength(units []uint16, op encoding) int {
	switch op {
	case encUTF8:
		return len(utf8Bytes(units))
	case encUCS2, encUTF16LE:
		return len(units) * 2
	case encLatin1, encASCII:
		return len(units)
	case encBase64, encBase64URL:
		return base64ByteLength(units, len(units))
	default: // hex
		return len(units) >> 1
	}
}

// base64ByteLength is base64ByteLength(str, bytes): three bytes for each four units, after up to two "=" at the end.
func base64ByteLength(units []uint16, n int) int {
	if n > 0 && units[n-1] == '=' {
		n--
	}
	if n > 1 && units[n-1] == '=' {
		n--
	}
	return int(uint32(n*3) >> 2)
}

// write is the encoding's write: at most limit bytes of the string.
func write(units []uint16, op encoding, limit int) []byte {
	var b []byte
	switch op {
	case encUTF8:
		b = utf8Bytes(units)
	case encUCS2, encUTF16LE:
		b = make([]byte, 0, 2*len(units))
		for _, u := range units {
			b = append(b, byte(u), byte(u>>8))
		}
	case encLatin1, encASCII:
		b = make([]byte, len(units))
		for i, u := range units {
			b[i] = byte(u) // V8's WriteOneByte keeps the low byte of each unit
		}
	case encBase64, encBase64URL:
		return base64Decode(units, limit)
	default:
		return hexDecode(units, limit)
	}
	if len(b) > limit {
		b = b[:limit]
	}
	return b
}

// view is a Uint8Array over a new buffer of b (new FastBuffer()).
func view(b []byte) *jsvalue.TypedArray {
	if b == nil {
		b = []byte{}
	}
	return jsvalue.NewTypedArray(jsvalue.Uint8Array, jsvalue.NewArrayBuffer(b), 0)
}

// FromArrayBuffer is Buffer.from(buffer, byteOffset, length) for an ArrayBuffer (Node's fromArrayBuffer): byteOffset
// is 0 when it is undefined or +byteOffset is NaN; ERR_BUFFER_OUT_OF_BOUNDS ("offset") when it is past the buffer's
// end; a length that is not undefined is +length, 0 unless it is above 0, and ERR_BUFFER_OUT_OF_BOUNDS ("length") when
// it is above what is left. The result is a view of the buffer's own bytes (new FastBuffer(buffer, byteOffset,
// length)), which may still throw a RangeError for a negative offset (see Uint8View). +x panics with V8's TypeError for
// a BigInt or a symbol.
func FromArrayBuffer(buffer *jsvalue.ArrayBuffer, byteOffset, length any) *jsvalue.TypedArray {
	var offset float64
	if !jsvalue.IsUndefined(byteOffset) {
		offset = jsvalue.ToNumber(byteOffset)
		if math.IsNaN(offset) {
			offset = 0
		}
	}
	maxLength := float64(buffer.ByteLength()) - offset
	if maxLength < 0 {
		panic(errBufferOutOfBounds("offset"))
	}
	if jsvalue.IsUndefined(length) {
		return Uint8View(buffer, offset, nil)
	}
	n := jsvalue.ToNumber(length)
	if n > 0 {
		if n > maxLength {
			panic(errBufferOutOfBounds("length"))
		}
	} else {
		n = 0
	}
	return Uint8View(buffer, offset, &n)
}

// Uint8View is new Uint8Array(buffer, byteOffset, length) for numbers (a nil length is one left out): ToIndex of
// each, with V8's RangeErrors, which print the number as given ("Start offset -1.5 is outside the bounds of the
// buffer", "Invalid typed array length: 4.5").
func Uint8View(buffer *jsvalue.ArrayBuffer, byteOffset float64, length *float64) *jsvalue.TypedArray {
	offset := toIntegerOrInfinity(byteOffset)
	if offset < 0 || offset > maxIndex {
		panic(startOffsetError(byteOffset))
	}
	bufferLength := float64(buffer.ByteLength())
	if length == nil {
		if bufferLength-offset < 0 {
			panic(startOffsetError(byteOffset))
		}
		return jsvalue.NewTypedArray(jsvalue.Uint8Array, buffer, int(offset))
	}
	n := toIntegerOrInfinity(*length)
	if n < 0 || n > maxIndex || offset+n > bufferLength {
		panic(&jsvalue.RangeError{Message: "Invalid typed array length: " + jsnum.String(*length)})
	}
	return jsvalue.NewTypedArray(jsvalue.Uint8Array, buffer, int(offset), int(n))
}

// maxIndex is 2^53-1, the greatest index ToIndex takes.
const maxIndex = 1<<53 - 1

// toIntegerOrInfinity is ToIntegerOrInfinity of a number (-0 is 0).
func toIntegerOrInfinity(f float64) float64 {
	if math.IsNaN(f) {
		return 0
	}
	return math.Trunc(f) + 0
}

func startOffsetError(offset float64) *jsvalue.RangeError {
	return &jsvalue.RangeError{Message: "Start offset " + jsnum.String(offset) + " is outside the bounds of the buffer"}
}

// bytesOf returns the bytes a Uint8Array views.
func bytesOf(a *jsvalue.TypedArray) []byte {
	return a.Buffer().Bytes()[a.ByteOffset() : a.ByteOffset()+a.ByteLength()]
}

// ToStringUTF8 is buf.toString("utf8") of a Buffer (a Uint8Array): its bytes decoded as UTF-8, each maximal ill-formed
// subsequence a U+FFFD (WHATWG's decoder, which V8's is); a byte order mark is kept.
func ToStringUTF8(buf *jsvalue.TypedArray) string { return string(DecodeUTF8(bytesOf(buf))) }

// ToStringBase64 is buf.toString("base64") of a Buffer (a Uint8Array): standard base64, with padding.
func ToStringBase64(buf *jsvalue.TypedArray) string { return encodeBase64(bytesOf(buf)) }
