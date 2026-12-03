// Written for the mdast-util-to-markdown port (MIT, Copyright (c) 2026 npmgo contributors): JavaScript's strings and
// the operations the original makes on them and on the values of the tree.

package mdastutiltomarkdown

import (
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsnum"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// The original works in UTF-16 code units: lengths, charCodeAt, charAt, slice, indexOf and the indices of its regular
// expressions' matches count them, and it cuts astral characters in two (emphasis and strong encode the first or last
// unit of what they hold, containerPhrasing keeps the last unit of a child and peeks at the first unit of the next).
// A lone surrogate that such a cut makes is classified as a letter by micromark-util-classify-character, where U+FFFD
// is punctuation, and is written as a character reference by its own value; so the port keeps it while it works, in
// a Go string, as the three bytes of its generalized UTF-8 (WTF-8: ED A0..BF 80..BF), which the functions here read as
// one code unit. Every other byte that is not part of valid UTF-8 is one unit, U+FFFD, as jsvalue.Len16 reads it.
// ToMarkdown's result has U+FFFD for each lone surrogate (see output).

// units decodes s into UTF-16 code units: a character of valid UTF-8 is its one or two units, the generalized UTF-8 of
// a surrogate is that unit, and any other byte that is not part of valid UTF-8 is U+FFFD.
func units(s string) []uint16 {
	out := make([]uint16, 0, len(s))
	for i := 0; i < len(s); {
		c := s[i]
		if c < utf8.RuneSelf {
			out = append(out, uint16(c))
			i++
			continue
		}
		if u, ok := surrogateAt(s, i); ok {
			out = append(out, u)
			i += 3
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if r > 0xFFFF {
			hi, lo := utf16.EncodeRune(r)
			out = append(out, uint16(hi), uint16(lo))
		} else {
			out = append(out, uint16(r))
		}
		i += size
	}
	return out
}

// surrogateAt reports the surrogate whose generalized UTF-8 is at s[i:].
func surrogateAt(s string, i int) (uint16, bool) {
	if i+2 < len(s) && s[i] == 0xED && s[i+1] >= 0xA0 && s[i+1] <= 0xBF && s[i+2] >= 0x80 && s[i+2] <= 0xBF {
		return 0xD000 | uint16(s[i+1]&0x3F)<<6 | uint16(s[i+2]&0x3F), true
	}
	return 0, false
}

// fromUnits encodes UTF-16 code units: a surrogate pair as its character, a lone surrogate as its generalized UTF-8,
// any other unit as its UTF-8.
func fromUnits(u []uint16) string {
	var b strings.Builder
	b.Grow(len(u))
	for i := 0; i < len(u); i++ {
		c := u[i]
		switch {
		case c < utf8.RuneSelf:
			b.WriteByte(byte(c))
		case c >= 0xD800 && c <= 0xDBFF && i+1 < len(u) && u[i+1] >= 0xDC00 && u[i+1] <= 0xDFFF:
			b.WriteRune(utf16.DecodeRune(rune(c), rune(u[i+1])))
			i++
		case c >= 0xD800 && c <= 0xDFFF:
			b.WriteByte(0xED)
			b.WriteByte(0x80 | byte(c>>6&0x3F))
			b.WriteByte(0x80 | byte(c&0x3F))
		default:
			b.WriteRune(rune(c))
		}
	}
	return b.String()
}

// output is s as ToMarkdown returns it: each lone surrogate is U+FFFD (a Go string cannot hold one), and a surrogate
// pair whose halves were joined again from the generalized UTF-8 of each is its character. The other bytes are kept.
func output(s string) string {
	if !strings.Contains(s, "\xed") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		hi, ok := surrogateAt(s, i)
		if !ok {
			b.WriteByte(s[i])
			i++
			continue
		}
		if lo, ok := surrogateAt(s, i+3); ok && hi <= 0xDBFF && lo >= 0xDC00 {
			b.WriteRune(utf16.DecodeRune(rune(hi), rune(lo)))
			i += 6
			continue
		}
		b.WriteRune(utf8.RuneError)
		i += 3
	}
	return b.String()
}

// length16 is s.length: its UTF-16 code units.
func length16(s string) int {
	n := 0
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c < utf8.RuneSelf:
			i++
		case c == 0xED:
			if _, ok := surrogateAt(s, i); ok {
				i += 3
				break
			}
			_, size := utf8.DecodeRuneInString(s[i:])
			i += size
		default:
			r, size := utf8.DecodeRuneInString(s[i:])
			if r > 0xFFFF {
				n++
			}
			i += size
		}
		n++
	}
	return n
}

// charCodeAt is s.charCodeAt(i): the unit at index i, or NaN when there is none.
func charCodeAt(s string, i int) float64 {
	u := units(s)
	if i < 0 || i >= len(u) {
		return math.NaN()
	}
	return float64(u[i])
}

// charAt is s.charAt(i): the unit at index i as a string, or "" when there is none.
func charAt(s string, i int) string {
	u := units(s)
	if i < 0 || i >= len(u) {
		return ""
	}
	return fromUnits(u[i : i+1])
}

// sliceFrom is s.slice(start) and slice16 is s.slice(start, end): the units from start to end, a negative index
// counting from the end, clamped to the string.
func sliceFrom(s string, start int) string { return slice16(s, start, math.MaxInt) }

func slice16(s string, start, end int) string {
	u := units(s)
	from, to := clamp(start, len(u)), clamp(end, len(u))
	if from >= to {
		return ""
	}
	return fromUnits(u[from:to])
}

// clamp is a relative index of slice: from the end when negative, within 0 and n.
func clamp(i, n int) int {
	if i < 0 {
		i += n
		if i < 0 {
			return 0
		}
	}
	if i > n {
		return n
	}
	return i
}

// lastIndexOf is s.lastIndexOf(c) for a character c of one unit: the index of its last unit, or -1.
func lastIndexOf(s string, c uint16) int {
	u := units(s)
	for i := len(u) - 1; i >= 0; i-- {
		if u[i] == c {
			return i
		}
	}
	return -1
}

// sameString is a === b for two strings of the port: the same units.
func sameString(a, b string) bool {
	if a == b {
		return true
	}
	ua, ub := units(a), units(b)
	if len(ua) != len(ub) {
		return false
	}
	for i := range ua {
		if ua[i] != ub[i] {
			return false
		}
	}
	return true
}

// unitOffset is the number of UTF-16 units of s before byte offset i, an offset Go's regexp gives: the start of a
// character, of a lone surrogate (which the regexp is given as U+FFFD, see searchable) or of a byte that is not part of
// valid UTF-8 (one character to the regexp, and one unit).
func unitOffset(s string, i int) int { return length16(s[:i]) }

// byteOffset is the byte offset of unit index n of s (len(s) past the end).
func byteOffset(s string, n int) int {
	count := 0
	for i := 0; i < len(s); {
		if count >= n {
			return i
		}
		c := s[i]
		switch {
		case c < utf8.RuneSelf:
			i++
			count++
		default:
			if _, ok := surrogateAt(s, i); ok {
				i += 3
				count++
				break
			}
			r, size := utf8.DecodeRuneInString(s[i:])
			if r > 0xFFFF {
				count += 2
			} else {
				count++
			}
			i += size
		}
	}
	return len(s)
}

// toStr is the string JavaScript makes of a value where the original concatenates it or gives it to a regular
// expression ("" + v, and the ToString of RegExp.prototype.test and exec): internal/jsop's string of a value, which
// joins an array that holds itself as JavaScript does; a symbol panics with V8's TypeError.
func toStr(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return jsop.Add("", v).(string)
}

// add is a + b, internal/jsop's.
func add(a, b any) any { return jsop.Add(a, b) }

// concat is the string parts[0] + parts[1] + ..., JavaScript's + from the left, for parts of which one is a string
// (so that the sum is a string from it on: a number and a number before it are added as numbers).
func concat(parts ...any) string {
	out := parts[0]
	for _, p := range parts[1:] {
		out = jsop.Add(out, p)
	}
	return out.(string)
}

// toNumber is ToNumber(v) where the original makes a number of a value (Math.min and Math.max, String.prototype.repeat,
// the operands of - ): a typed nil is null, 0; an object is made a number by its string (jsop's, which joins an array
// that holds itself as JavaScript does); and anything else as jsvalue.ToNumber makes it, with V8's TypeErrors for a
// symbol and a BigInt.
func toNumber(v any) float64 {
	if jsvalue.IsNull(v) {
		return 0
	}
	if js.IsObject(v) {
		return jsvalue.StringToNumber(toStr(v))
	}
	return jsvalue.ToNumber(v)
}

// minus is a - b for a number b: ToNumeric of a, where a BigInt cannot be mixed with the number (V8's TypeError) and a
// symbol cannot be made a number.
func minus(a any, b float64) float64 {
	switch x := a.(type) {
	case *big.Int:
		if x != nil {
			panic(jsTypeError("Cannot mix BigInt and other types, use explicit conversions"))
		}
	}
	return toNumber(a) - b
}

// repeat is s.repeat(count): count as an integer (ToIntegerOrInfinity of ToNumber), V8's RangeError for a negative or
// infinite count ("Invalid count value: -1", the count as V8 names it, see countName) and for a string longer than
// V8's greatest ("Invalid string length", 2^29 - 24 UTF-16 code units).
func repeat(s string, count any) string {
	n := toNumber(count)
	if math.IsNaN(n) {
		n = 0
	}
	n = math.Trunc(n)
	if n < 0 || math.IsInf(n, 0) {
		panic(&RangeError{Message: "Invalid count value: " + countName(count)})
	}
	if n == 0 || s == "" {
		return ""
	}
	if float64(length16(s))*n > maxStringLength {
		panic(&RangeError{Message: "Invalid string length"})
	}
	return strings.Repeat(s, int(n))
}

// maxStringLength is the length of V8's longest string (String::kMaxLength on 64-bit: 2^29 - 24 UTF-16 code units).
const maxStringLength = 1<<29 - 24

// countName is the count of a repeat as V8's RangeError names it: the argument as it was given, made a string without
// side effects, not the number it was made. A number is written as JavaScript writes it and a string as it is
// ("1e400", " Infinity "); an array is "[object Array]" and a typed array "[object Float64Array]" (the name of its
// kind), which only their strings make a count that repeat rejects. Nothing else of the model is such a count: an
// object or a function is made a number by its string, which is no number, and the bytes of a []byte are none.
func countName(count any) string {
	switch x := count.(type) {
	case string:
		return x
	case *jsvalue.TypedArray:
		return "[object " + x.Kind().String() + "]"
	}
	if jsvalue.IsArray(count) {
		return "[object Array]"
	}
	return jsnum.String(toNumber(count))
}

// itoa is a property key of an index.
func itoa(i int) string { return strconv.Itoa(i) }

// get is v[key], internal/jsop's read (V8's TypeError for null and undefined).
func get(v any, key string) any { return jsop.Get(v, key) }

// has is the in operator, key in v (internal/js's Has), with V8's TypeError for a value that is no object written as
// describe writes it.
func has(v any, key string) bool {
	if !js.IsObject(v) {
		panic(jsTypeError("Cannot use 'in' operator to search for '" + key + "' in " + describe(v)))
	}
	return js.Has(v, key)
}

// describe is a primitive as V8 writes it in its TypeErrors (the value of the in operator, the key of a property it
// could not read): its string, but for a symbol whose description is longer than 128 UTF-16 code units, of which V8
// writes the first 56 and the last 56 with "...<omitted>..." between them (Node v25.9.0; a string is written whole
// whatever its length). internal/js's Describe writes such a symbol whole.
func describe(v any) string {
	if symbol, ok := v.(jsvalue.Symbol); ok {
		if u := utf16.Encode([]rune(symbol.Description())); len(u) > 128 {
			return "Symbol(" + string(utf16.Decode(u[:56])) + "...<omitted>..." + string(utf16.Decode(u[len(u)-56:])) + ")"
		}
	}
	return jsvalue.String(v)
}

// truthy is ToBoolean.
func truthy(v any) bool { return js.Truthy(v) }

// same is ===.
func same(a, b any) bool { return js.Same(a, b) }
