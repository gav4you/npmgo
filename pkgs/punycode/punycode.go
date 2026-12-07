// Copyright Mathias Bynens <https://mathiasbynens.be/>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from punycode 2.3.1 (punycode.js, punycode.es6.js).

// Package punycode is a Go translation of the npm package punycode@2.3.1 (https://github.com/mathiasbynens/punycode.js):
// Punycode (RFC 3492) and its use in domain names and email addresses (RFC 3490). The original copyright notice and
// MIT license are preserved in LICENSE.
//
// The package's "main" is punycode.js; its "module" field (which bundlers read, not Node) names punycode.es6.js, the
// same code as an ES module. Both are this package. (In Node, require('punycode') loads Node's own deprecated punycode
// module, not this package: a built-in module wins over node_modules; require('punycode/') loads the package.)
//
// Strings: the original works on UTF-16 code units. A Go string is read as UTF-16 (a byte that is not part of valid
// UTF-8 is one unit, U+FFFD, as jsvalue.Len16 reads it). A result that holds a lone surrogate (a code point between
// U+D800 and U+DFFF that Decode or Ucs2Encode gives without its other half) cannot be a Go string: that unit is U+FFFD
// in the result.
//
// Values: the functions take any JavaScript value in npmgo's model (see internal/js) and throw V8's TypeErrors where the
// original reads a property or calls a method that the value lacks (a string's methods are only a string's; an array
// has lastIndexOf but no charCodeAt or split). An object with a method of that name of its own (which the original
// would call) is not modelled: an *Error says so.
package punycode

import (
	"math"
	"math/big"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsnum"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// RangeError is JavaScript's RangeError, which the functions panic with for invalid or overflowing input.
	RangeError = jsvalue.RangeError
	// TypeError is JavaScript's TypeError.
	TypeError = jsvalue.TypeError
	// Error is the *jsvalue.Error that the functions panic with for what the model does not hold.
	Error = jsvalue.Error
)

// Version is punycode.version.
const Version = "2.3.1"

/** Highest positive signed 32-bit float value */
const maxInt = 2147483647 // aka. 0x7FFFFFFF or 2^31-1

/** Bootstring parameters */
const (
	base        = 36
	tMin        = 1
	tMax        = 26
	skew        = 38
	damp        = 700
	initialBias = 72
	initialN    = 128 // 0x80
	delimiter   = '-' // '\x2D'
)

/** Error messages */
var errors = map[string]string{
	"overflow":      "Overflow: input needs wider integers to process",
	"not-basic":     "Illegal input >= 0x80 (not a basic code point)",
	"invalid-input": "Invalid input",
}

/** Convenience shortcuts */
const baseMinusTMin = base - tMin

var floor = math.Floor

// fail is the original's error(type): it throws a RangeError with the applicable error message.
func fail(typ string) {
	panic(&RangeError{Message: errors[typ]})
}

// units is a Go string as UTF-16 code units.
func units(s string) []uint16 {
	if utf8.ValidString(s) {
		return utf16.Encode([]rune(s))
	}
	out := make([]uint16, 0, len(s))
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			r = 0xFFFD
		}
		out = utf16.AppendRune(out, r)
		i += size
	}
	return out
}

// fromUnits is the Go string of UTF-16 code units: a pair of surrogates is its astral character, a lone surrogate is
// U+FFFD.
func fromUnits(u []uint16) string { return string(utf16.Decode(u)) }

func notModelled(what string) *Error {
	return &Error{Message: "punycode: " + what + " is not modelled"}
}

// stringMethod checks that v, the value of a call v.name(...) whose source text is expr, has the String.prototype
// method name: a string has it; null and undefined throw V8's TypeError for the read; any other value has no such
// method (an array's that it has, and an object's own one, are handled by the caller).
func stringMethod(v any, name, expr string) string {
	if s, ok := v.(string); ok {
		return s
	}
	if jsvalue.IsNullish(v) {
		panic(js.ReadError(v, name))
	}
	if o, ok := v.(*jsvalue.Object); ok && js.IsFunction(o.Get(name)) {
		panic(notModelled("an object's own " + name + " method"))
	}
	panic(js.NotAFunction(expr))
}

// mapLabels is the original's map(array, callback): a new array of the callback's results, from the last element to
// the first.
func mapLabels(array []string, callback func(string) string) []string {
	result := make([]string, len(array))
	length := len(array)
	for length > 0 {
		length--
		result[length] = callback(array[length])
	}
	return result
}

// mapDomain is the original's mapDomain(domain, callback): the labels of a domain name (split at the RFC 3490
// separators), each given to callback; in an email address only the part after the first "@" (up to a second one).
func mapDomain(domain any, callback func(string) string) string {
	d := stringMethod(domain, "split", "domain.split")
	parts := strings.Split(d, "@")
	result := ""
	if len(parts) > 1 {
		// In email addresses, only the domain name should be punycoded. Leave
		// the local part (i.e. everything up to `@`) intact.
		result = parts[0] + "@"
		d = parts[1]
	}
	// Avoid `split(regex)` for IE8 compatibility. See #17.
	d = strings.NewReplacer(string(rune(0x3002)), ".", string(rune(0xFF0E)), ".", string(rune(0xFF61)), ".").Replace(d)
	labels := strings.Split(d, ".")
	encoded := strings.Join(mapLabels(labels, callback), ".")
	return result + encoded
}

// ucs2decode is the original's ucs2decode(string): the code points of a string, a pair of surrogate halves as one
// code point and an unmatched surrogate as itself. Any other value's length is read, and its charCodeAt called.
func ucs2decode(str any) []float64 {
	output := []float64{}
	u, ok := str.([]uint16)
	if !ok {
		if s, isString := str.(string); isString {
			u = units(s)
		} else {
			length := jsop.Get(str, "length")
			if jsop.Less(0.0, length) {
				stringMethod(str, "charCodeAt", "string.charCodeAt")
			}
			return output
		}
	}
	counter := 0
	length := len(u)
	for counter < length {
		value := u[counter]
		counter++
		if value >= 0xD800 && value <= 0xDBFF && counter < length {
			// It's a high surrogate, and there is a next character.
			extra := u[counter]
			counter++
			if (extra & 0xFC00) == 0xDC00 { // Low surrogate.
				output = append(output, float64((int(value&0x3FF)<<10)+int(extra&0x3FF)+0x10000))
			} else {
				// It's an unmatched surrogate; only append this code unit, in case the
				// next code unit is the high surrogate of a surrogate pair.
				output = append(output, float64(value))
				counter--
			}
		} else {
			output = append(output, float64(value))
		}
	}
	return output
}

// Ucs2Decode is punycode.ucs2.decode(string): the code points of a string (see ucs2decode).
func Ucs2Decode(str any) []float64 { return ucs2decode(str) }

// Ucs2Encode is punycode.ucs2.encode(codePoints), String.fromCodePoint(...codePoints): the string of the code points of
// an iterable (an array's elements, a string's characters, a typed array's elements, a Map's entries, a Set's values; a
// []byte is a Uint8Array), each
// converted to a number. It panics with V8's RangeError "Invalid code point" for one that is no integer from 0 to
// 0x10FFFF, and V8's TypeError for a value that is not iterable or an element that cannot be a number.
func Ucs2Encode(codePoints any) string {
	var items []any
	switch x := codePoints.(type) {
	case string:
		for _, r := range x {
			items = append(items, string(r))
		}
	case []byte:
		for _, b := range x {
			items = append(items, float64(b))
		}
	case *jsvalue.TypedArray:
		for i := 0; i < x.Length(); i++ {
			items = append(items, x.At(i))
		}
	case []float64:
		for _, f := range x {
			items = append(items, f)
		}
	case *jsvalue.Map:
		keys, values := x.Keys(), x.Values()
		for i := range keys {
			items = append(items, jsvalue.NewArray(keys[i], values[i]))
		}
	case *jsvalue.Set:
		items = x.Values()
	default:
		if !jsvalue.IsArray(codePoints) {
			if jsvalue.IsNullish(codePoints) {
				panic(js.TypeError("codePoints is not iterable (cannot read property " + jsvalue.ToString(codePoints) + ")"))
			}
			panic(js.TypeError("Spread syntax requires ...iterable[Symbol.iterator] to be a function"))
		}
		items = jsvalue.Items(codePoints)
	}
	return fromCodePoint(items)
}

// fromCodePoint is String.fromCodePoint(...items).
func fromCodePoint(items []any) string {
	var out []uint16
	for _, item := range items {
		if _, isBigInt := item.(*big.Int); isBigInt {
			panic(js.TypeError("Cannot convert a BigInt value to a number"))
		}
		n := jsvalue.ToNumber(item)
		if n != math.Trunc(n) || n < 0 || n > 0x10FFFF || math.IsNaN(n) {
			panic(&RangeError{Message: "Invalid code point " + jsnum.String(n)})
		}
		out = utf16.AppendRune(out, rune(n))
		if n >= 0xD800 && n <= 0xDFFF {
			out[len(out)-1] = uint16(n) // AppendRune writes U+FFFD for a surrogate
		}
	}
	return fromUnits(out)
}

// basicToDigit converts a basic code point into a digit/integer: its value (when used for representing integers) in
// the range 0 to base - 1, or base if the code point does not represent a value.
func basicToDigit(codePoint uint16) int {
	if codePoint >= 0x30 && codePoint < 0x3A {
		return 26 + (int(codePoint) - 0x30)
	}
	if codePoint >= 0x41 && codePoint < 0x5B {
		return int(codePoint) - 0x41
	}
	if codePoint >= 0x61 && codePoint < 0x7B {
		return int(codePoint) - 0x61
	}
	return base
}

// digitToBasic converts a digit/integer into a basic code point: 0..25 map to ASCII a..z or A..Z, 26..35 to ASCII
// 0..9. If flag is non-zero, the uppercase form is used.
func digitToBasic(digit float64, flag int) float64 {
	lower := 0.0
	if digit < 26 {
		lower = 1
	}
	upper := 0.0
	if flag != 0 {
		upper = 1 << 5
	}
	return digit + 22 + 75*lower - upper
}

// adapt is the bias adaptation function as per section 3.4 of RFC 3492.
func adapt(delta, numPoints float64, firstTime bool) float64 {
	k := 0.0
	if firstTime {
		delta = floor(delta / damp)
	} else {
		delta = float64(int32(delta) >> 1)
	}
	delta += floor(delta / numPoints)
	for ; delta > baseMinusTMin*tMax>>1; k += base {
		delta = floor(delta / baseMinusTMin)
	}
	return floor(k + (baseMinusTMin+1)*delta/(delta+skew))
}

// Decode is punycode.decode(input): the string of Unicode symbols of a Punycode string of ASCII-only symbols. It
// panics with a RangeError for input that is not basic, invalid or overflowing.
func Decode(input any) string {
	// Don't use UCS-2.
	output := []float64{}
	var u []uint16
	inputLength := 0
	basic := 0
	switch x := input.(type) {
	case string:
		u = units(x)
		inputLength = len(u)
		basic = -1
		for j := len(u) - 1; j >= 0; j-- {
			if u[j] == delimiter {
				basic = j
				break
			}
		}
	default:
		length := jsop.Get(input, "length")
		switch input.(type) {
		case []byte, *jsvalue.TypedArray:
			// %TypedArray%.prototype.lastIndexOf: no element is the string "-"
			if jsop.Less(0.0, length) {
				panic(js.NotAFunction("input.charCodeAt"))
			}
			return ""
		}
		if jsvalue.IsArray(input) {
			// Array.prototype.lastIndexOf: an element that is the string "-"
			basic = -1
			items := jsvalue.Items(input)
			for j := len(items) - 1; j >= 0; j-- {
				if items[j] == "-" {
					basic = j
					break
				}
			}
			if basic < 0 {
				basic = 0
			}
			if basic > 0 || jsop.Less(0.0, length) {
				panic(js.NotAFunction("input.charCodeAt"))
			}
			return ""
		}
		stringMethod(input, "lastIndexOf", "input.lastIndexOf")
	}
	i := 0.0
	n := float64(initialN)
	bias := float64(initialBias)

	// Handle the basic code points: let `basic` be the number of input code
	// points before the last delimiter, or `0` if there is none, then copy
	// the first basic code points to the output.

	if basic < 0 {
		basic = 0
	}

	for j := 0; j < basic; j++ {
		// if it's not a basic code point
		if u[j] >= 0x80 {
			fail("not-basic")
		}
		output = append(output, float64(u[j]))
	}

	// Main decoding loop: start just after the last delimiter if any basic code
	// points were copied; start at the beginning otherwise.

	index := 0
	if basic > 0 {
		index = basic + 1
	}
	for index < inputLength {
		// `index` is the index of the next character to be consumed.
		// Decode a generalized variable-length integer into `delta`,
		// which gets added to `i`. The overflow checking is easier
		// if we increase `i` as we go, then subtract off its starting
		// value at the end to obtain `delta`.
		oldi := i
		for w, k := 1.0, float64(base); ; k += base {
			if index >= inputLength {
				fail("invalid-input")
			}

			digit := float64(basicToDigit(u[index]))
			index++

			if digit >= base {
				fail("invalid-input")
			}
			if digit > floor((maxInt-i)/w) {
				fail("overflow")
			}

			i += digit * w
			var t float64
			if k <= bias {
				t = tMin
			} else if k >= bias+tMax {
				t = tMax
			} else {
				t = k - bias
			}

			if digit < t {
				break
			}

			baseMinusT := base - t
			if w > floor(maxInt/baseMinusT) {
				fail("overflow")
			}

			w *= baseMinusT
		}

		out := float64(len(output) + 1)
		bias = adapt(i-oldi, out, oldi == 0)

		// `i` was supposed to wrap around from `out` to `0`,
		// incrementing `n` each time, so we'll fix that now:
		if floor(i/out) > maxInt-n {
			fail("overflow")
		}

		n += floor(i / out)
		i = math.Mod(i, out)

		// Insert `n` at position `i` of the output.
		at := int(i)
		output = append(output, 0)
		copy(output[at+1:], output[at:])
		output[at] = n
		i++
	}

	items := make([]any, len(output))
	for j, cp := range output {
		items[j] = cp
	}
	return fromCodePoint(items)
}

// Encode is punycode.encode(input): the Punycode string of ASCII-only symbols of a string of Unicode symbols. It panics
// with a RangeError on overflow.
func Encode(input any) string {
	output := []string{}

	// Convert the input in UCS-2 to an array of Unicode code points.
	cps := ucs2decode(input)

	// Cache the length.
	inputLength := float64(len(cps))

	// Initialize the state.
	n := float64(initialN)
	delta := 0.0
	bias := float64(initialBias)

	// Handle the basic code points.
	for _, currentValue := range cps {
		if currentValue < 0x80 {
			output = append(output, string(rune(currentValue)))
		}
	}

	basicLength := float64(len(output))
	handledCPCount := basicLength

	// `handledCPCount` is the number of code points that have been handled;
	// `basicLength` is the number of basic code points.

	// Finish the basic string with a delimiter unless it's empty.
	if basicLength != 0 {
		output = append(output, string(delimiter))
	}

	// Main encoding loop:
	for handledCPCount < inputLength {
		// All non-basic code points < n have been handled already. Find the next
		// larger one:
		m := float64(maxInt)
		for _, currentValue := range cps {
			if currentValue >= n && currentValue < m {
				m = currentValue
			}
		}

		// Increase `delta` enough to advance the decoder's <n,i> state to <m,0>,
		// but guard against overflow.
		handledCPCountPlusOne := handledCPCount + 1
		if m-n > floor((maxInt-delta)/handledCPCountPlusOne) {
			fail("overflow")
		}

		delta += (m - n) * handledCPCountPlusOne
		n = m

		for _, currentValue := range cps {
			if currentValue < n {
				delta++
				if delta > maxInt {
					fail("overflow")
				}
			}
			if currentValue == n {
				// Represent delta as a generalized variable-length integer.
				q := delta
				for k := float64(base); ; k += base {
					var t float64
					if k <= bias {
						t = tMin
					} else if k >= bias+tMax {
						t = tMax
					} else {
						t = k - bias
					}
					if q < t {
						break
					}
					qMinusT := q - t
					baseMinusT := base - t
					output = append(output, string(rune(digitToBasic(t+math.Mod(qMinusT, baseMinusT), 0))))
					q = floor(qMinusT / baseMinusT)
				}

				output = append(output, string(rune(digitToBasic(q, 0))))
				bias = adapt(delta, handledCPCountPlusOne, handledCPCount == basicLength)
				delta = 0
				handledCPCount++
			}
		}

		delta++
		n++
	}
	return strings.Join(output, "")
}

// ToUnicode is punycode.toUnicode(input): a Punycoded domain name or email address in Unicode; only the labels that
// begin with "xn--" are decoded (in lower case).
func ToUnicode(input any) string {
	return mapDomain(input, func(s string) string {
		if strings.HasPrefix(s, "xn--") {
			return Decode(jsvalue.ToLowerCase(s[4:]))
		}
		return s
	})
}

// ToASCII is punycode.toASCII(input): a Unicode domain name or email address in Punycode; only the labels that hold a
// character above U+007F are encoded ("xn--" and their Punycode).
func ToASCII(input any) string {
	return mapDomain(input, func(s string) string {
		for _, r := range s {
			if r > 0x7F {
				return "xn--" + Encode(s)
			}
		}
		return s
	})
}
