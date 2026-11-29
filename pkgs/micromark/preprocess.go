// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark 4.0.2 (dev/lib/preprocess.js, whose compiled form is
// lib/preprocess.js).

package micromark

import (
	"math"
	"unicode/utf16"

	"github.com/gav4you/npmgo/internal/jsvalue"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// Preprocessor turns a value into chunks (micromark-util-types' Preprocessor). value is markdown: a string, or bytes
// in encoding ("" for undefined, which is UTF-8), or undefined, which decodes to nothing: nil, as a Go caller leaves a
// value out, or the model's jsvalue.Undefined{} (JavaScript's null, which the original's TextDecoder throws for, has
// no counterpart here). end reports whether value is the last of the document. A preprocessor keeps what may continue
// in the next value (the rest of a line, a carriage return) for the next call.
//
// Bytes are decoded as the original decodes them, with a new TextDecoder for each value (so a character split
// between two values decodes to replacement characters, and each value loses a leading byte order mark), for the UTF-8
// labels of the Encoding Standard only: another label panics with Node's RangeError, which Node throws only for a
// label it does not know (Node decodes UTF-16 and the legacy encodings too; the port does not). A value of another
// type panics with the TypeError Node's TextDecoder throws.
type Preprocessor func(value any, encoding string, end bool) []Chunk

// Preprocess makes a preprocessor.
func Preprocess() Preprocessor {
	column := 1
	buffer := []uint16{}
	start := true             // true, or undefined (false)
	atCarriageReturn := false // undefined (false), or true

	return func(value any, encoding string, end bool) []Chunk {
		chunks := []Chunk{}
		var endPosition int

		var units []uint16
		if s, ok := value.(string); ok {
			units = utf16.Encode([]rune(s))
		} else {
			units = textDecode(value, encoding)
		}
		// buffer + value, a new string.
		joined := make([]uint16, 0, len(buffer)+len(units))
		joined = append(joined, buffer...)
		joined = append(joined, units...)

		startPosition := 0
		buffer = []uint16{}

		if start {
			// To do: `markdown-rs` actually parses BOMs (byte order mark).
			if len(joined) > 0 && float64(joined[0]) == symbol.Codes.ByteOrderMarker.Value() {
				startPosition++
			}

			start = false
		}

		for startPosition < len(joined) {
			match := searchBreak(joined, startPosition)
			endPosition = len(joined)
			if match != -1 {
				endPosition = match
			}

			if match == -1 {
				buffer = joined[startPosition:]
				break
			}

			code := micromarkutiltypes.Num(float64(joined[endPosition]))

			if code == symbol.Codes.Lf && startPosition == endPosition && atCarriageReturn {
				chunks = append(chunks, micromarkutiltypes.CodeChunk(symbol.Codes.CarriageReturnLineFeed))
				atCarriageReturn = false
			} else {
				if atCarriageReturn {
					chunks = append(chunks, micromarkutiltypes.CodeChunk(symbol.Codes.CarriageReturn))
					atCarriageReturn = false
				}

				if startPosition < endPosition {
					chunks = append(chunks, micromarkutiltypes.StringChunk(joined[startPosition:endPosition:endPosition]))
					column += endPosition - startPosition
				}

				switch code {
				case symbol.Codes.Nul:
					chunks = append(chunks, micromarkutiltypes.CodeChunk(symbol.Codes.ReplacementCharacter))
					column++

				case symbol.Codes.Ht:
					next := math.Ceil(float64(column)/symbol.Constants.TabSize) * symbol.Constants.TabSize
					chunks = append(chunks, micromarkutiltypes.CodeChunk(symbol.Codes.HorizontalTab))
					// while (column++ < next) chunks.push(codes.virtualSpace)
					for {
						before := column
						column++
						if !(float64(before) < next) {
							break
						}
						chunks = append(chunks, micromarkutiltypes.CodeChunk(symbol.Codes.VirtualSpace))
					}

				case symbol.Codes.Lf:
					chunks = append(chunks, micromarkutiltypes.CodeChunk(symbol.Codes.LineFeed))
					column = 1

				default:
					atCarriageReturn = true
					column = 1
				}
			}

			startPosition = endPosition + 1
		}

		if end {
			if atCarriageReturn {
				chunks = append(chunks, micromarkutiltypes.CodeChunk(symbol.Codes.CarriageReturn))
			}
			if len(buffer) > 0 {
				chunks = append(chunks, micromarkutiltypes.StringChunk(buffer))
			}
			chunks = append(chunks, micromarkutiltypes.CodeChunk(symbol.Codes.Eof))
		}

		return chunks
	}
}

// searchBreak is the original's search (/[\0\t\n\r]/g) from position from: the index of the first NUL, tab, line feed
// or carriage return there or after, or -1.
func searchBreak(units []uint16, from int) int {
	for i := from; i < len(units); i++ {
		switch units[i] {
		case 0x00, 0x09, 0x0A, 0x0D:
			return i
		}
	}
	return -1
}

// utf8Labels are the labels of the UTF-8 encoding in the Encoding Standard (which Node's TextDecoder knows).
var utf8Labels = map[string]bool{
	"unicode-1-1-utf-8": true,
	"unicode11utf8":     true,
	"unicode20utf8":     true,
	"utf-8":             true,
	"utf8":              true,
	"x-unicode20utf8":   true,
}

// isUTF8Label is Node's getEncodingFromLabel(label) === 'utf-8': the label as given, or lower-cased with ASCII
// whitespace trimmed from both ends.
func isUTF8Label(label string) bool {
	if utf8Labels[label] {
		return true
	}
	lower := jsvalue.ToLowerCase(label)
	from, to := 0, len(lower)
	for from < to && isASCIIWhitespace(lower[from]) {
		from++
	}
	for to > from && isASCIIWhitespace(lower[to-1]) {
		to--
	}
	return utf8Labels[lower[from:to]]
}

// isASCIIWhitespace is the Encoding Standard's ASCII whitespace: tab, line feed, form feed, carriage return, space.
func isASCIIWhitespace(b byte) bool {
	return b == '\t' || b == '\n' || b == '\f' || b == '\r' || b == ' '
}

// textDecode is `new TextDecoder(encoding || undefined).decode(value)` for a value that is not a string: bytes, or
// undefined (nil or jsvalue.Undefined{}), which decodes to nothing.
func textDecode(value any, encoding string) []uint16 {
	// new TextDecoder(encoding || undefined), whose label is checked first.
	if encoding != "" && !isUTF8Label(encoding) {
		panic(&RangeError{Message: `The "` + encoding + `" encoding is not supported`})
	}

	switch v := value.(type) {
	case nil, jsvalue.Undefined:
		return []uint16{}
	case []byte:
		return decodeUTF8(v)
	}
	panic(&TypeError{
		Message: `The "list" argument must be an instance of SharedArrayBuffer, ArrayBuffer or ArrayBufferView.`,
	})
}

// decodeUTF8 is the Encoding Standard's UTF-8 decode (TextDecoder's, which is not fatal and does not ignore the byte
// order mark): each maximal subpart of an invalid sequence becomes U+FFFD, and a leading U+FEFF is removed. Code
// points become UTF-16 code units.
func decodeUTF8(input []byte) []uint16 {
	out := make([]uint16, 0, len(input))
	var codePoint rune
	needed, seen := 0, 0
	lower, upper := byte(0x80), byte(0xBF)
	bomSeen := false

	emit := func(r rune) {
		// Serialize: the first code point is dropped when it is a byte order mark.
		if !bomSeen {
			bomSeen = true
			if r == 0xFEFF {
				return
			}
		}
		out = utf16.AppendRune(out, r)
	}

	for i := 0; i < len(input); {
		b := input[i]

		if needed == 0 {
			switch {
			case b <= 0x7F:
				emit(rune(b))
			case b >= 0xC2 && b <= 0xDF:
				needed = 1
				codePoint = rune(b & 0x1F)
			case b >= 0xE0 && b <= 0xEF:
				if b == 0xE0 {
					lower = 0xA0
				}
				if b == 0xED {
					upper = 0x9F
				}
				needed = 2
				codePoint = rune(b & 0x0F)
			case b >= 0xF0 && b <= 0xF4:
				if b == 0xF0 {
					lower = 0x90
				}
				if b == 0xF4 {
					upper = 0x8F
				}
				needed = 3
				codePoint = rune(b & 0x07)
			default:
				emit(0xFFFD)
			}
			i++
			continue
		}

		if b < lower || b > upper {
			// The byte is read again, as the start of what follows.
			codePoint, needed, seen = 0, 0, 0
			lower, upper = 0x80, 0xBF
			emit(0xFFFD)
			continue
		}

		lower, upper = 0x80, 0xBF
		codePoint = codePoint<<6 | rune(b&0x3F)
		seen++
		i++

		if seen == needed {
			emit(codePoint)
			codePoint, needed, seen = 0, 0, 0
		}
	}

	if needed != 0 {
		emit(0xFFFD)
	}

	return out
}
