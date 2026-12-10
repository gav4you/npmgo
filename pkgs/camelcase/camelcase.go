// Copyright (c) Sindre Sorhus <sindresorhus@gmail.com> (https://sindresorhus.com). MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from camelcase 6.3.0 (index.js).

// Package camelcase is a Go translation of the npm package camelcase@6.3.0 (https://github.com/sindresorhus/camelcase):
// it converts a dash, dot, underscore or space separated string to camelCase (or PascalCase). The original copyright
// notice and MIT license are preserved in LICENSE.
//
// The package has one build (index.js), which every export condition loads. The module is the function camelCase, with
// itself as its default property, which Go has no use for.
//
// Strings: the original walks the string by UTF-16 code units (preserveCamelCase reads string[i], and pascalCase
// uppercases input.charAt(0)), and its expressions match code points (the u flag): the port does both. Its Unicode
// properties (\p{Lu}, \p{Ll}, \p{Alpha}, \p{N}) are V8's, generated into tables.go by tools/gen_camelcase.cjs. The
// case mappings are String.prototype.toLowerCase and toUpperCase (internal/jsvalue) when options.locale is false, and
// toLocaleLowerCase and toLocaleUpperCase (internal/jslocale, with its limits: the default locale is taken to be en-US)
// otherwise.
//
// Values are JavaScript values in npmgo's model (see internal/js): input is a string or an array of strings (an
// element that is no string throws V8's TypeError when it is trimmed); options are spread into a new object
// ({...options}: a *jsvalue.Object's own enumerable properties, a *jsfunc.Func's, a string's characters, a host
// object's through OwnPropertyKeys, HasOwnProperty and Get), whose pascalCase, preserveConsecutiveUppercase and locale
// are read.
package camelcase

import (
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jslocale"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// TypeError is JavaScript's TypeError, which CamelCase panics with for an input that is no string and no array, and
// where the original throws one otherwise.
type TypeError = jsvalue.TypeError

func in(table [][2]rune, c rune) bool {
	i := sort.Search(len(table), func(i int) bool { return table[i][1] >= c })
	return i < len(table) && table[i][0] <= c
}

// isUpper is UPPERCASE.test(character) and isLower LOWERCASE.test(character), for a code unit (a lone surrogate is in
// neither).
func isUpper(u uint16) bool { return !utf16.IsSurrogate(rune(u)) && in(luRanges, rune(u)) }
func isLower(u uint16) bool { return !utf16.IsSurrogate(rune(u)) && in(llRanges, rune(u)) }

// isIdentifier is [\p{Alpha}\p{N}_] for a code point.
func isIdentifier(c rune) bool { return c == '_' || in(alphaRanges, c) || in(nRanges, c) }

func isSeparator(c rune) bool { return c == '_' || c == '.' || c == '-' || c == ' ' }

type mapping func(string) string

// unitMap is a mapping of a string of one code unit: a lone surrogate maps to itself (the mapping is still called, on
// an empty string, for what it reads of the locale).
func unitMap(f mapping, u uint16) []uint16 {
	if utf16.IsSurrogate(rune(u)) {
		f("")
		return []uint16{u}
	}
	return utf16.Encode([]rune(f(string(rune(u)))))
}

func equalUnits(a []uint16, u uint16) bool { return len(a) == 1 && a[0] == u }

func preserveCamelCase(str []uint16, toLowerCase, toUpperCase mapping) []uint16 {
	isLastCharLower := false
	isLastCharUpper := false
	isLastLastCharUpper := false

	for i := 0; i < len(str); i++ {
		character := str[i]

		if isLastCharLower && isUpper(character) {
			str = append(str[:i:i], append([]uint16{'-'}, str[i:]...)...)
			isLastCharLower = false
			isLastLastCharUpper = isLastCharUpper
			isLastCharUpper = true
			i++
		} else if isLastCharUpper && isLastLastCharUpper && isLower(character) {
			str = append(str[:i-1:i-1], append([]uint16{'-'}, str[i-1:]...)...)
			isLastLastCharUpper = isLastCharUpper
			isLastCharUpper = false
			isLastCharLower = true
		} else {
			isLastCharLower = equalUnits(unitMap(toLowerCase, character), character) &&
				!equalUnits(unitMap(toUpperCase, character), character)
			isLastLastCharUpper = isLastCharUpper
			isLastCharUpper = equalUnits(unitMap(toUpperCase, character), character) &&
				!equalUnits(unitMap(toLowerCase, character), character)
		}
	}

	return str
}

// preserveConsecutiveUppercase replaces /^[\p{Lu}](?![\p{Lu}])/gu with its lower case: a first code point that is
// upper case and is not followed by another.
func preserveConsecutiveUppercase(input string, toLowerCase mapping) string {
	rs := []rune(input)
	if len(rs) > 0 && in(luRanges, rs[0]) && (len(rs) == 1 || !in(luRanges, rs[1])) {
		return toLowerCase(string(rs[0])) + string(rs[1:])
	}
	return input
}

// postProcess replaces SEPARATORS_AND_IDENTIFIER (/[_.\- ]+([\p{Alpha}\p{N}_]|$)/gu) with the upper case of the
// identifier, then NUMBERS_AND_IDENTIFIER (/\d+([\p{Alpha}\p{N}_]|$)/gu) with the upper case of the match.
func postProcess(input string, toUpperCase mapping) string {
	rs := []rune(input)
	var b strings.Builder
	for i := 0; i < len(rs); {
		if !isSeparator(rs[i]) {
			b.WriteRune(rs[i])
			i++
			continue
		}
		j := i
		for j < len(rs) && isSeparator(rs[j]) {
			j++
		}
		switch {
		case j == len(rs):
			// the run, then $: the identifier is empty
			b.WriteString(toUpperCase(""))
			i = j
		case isIdentifier(rs[j]):
			b.WriteString(toUpperCase(string(rs[j])))
			i = j + 1
		default:
			// backtracking: a shorter run whose next code point, a separator, is an identifier: only "_" is
			k := j - 1
			for k > i && rs[k] != '_' {
				k--
			}
			if k > i {
				b.WriteString(toUpperCase("_"))
				i = k + 1
			} else {
				// no match here: the search goes on from the next code point
				b.WriteRune(rs[i])
				i++
			}
		}
	}
	rs = []rune(b.String())
	b.Reset()
	for i := 0; i < len(rs); {
		if !(rs[i] >= '0' && rs[i] <= '9') {
			b.WriteRune(rs[i])
			i++
			continue
		}
		j := i
		for j < len(rs) && rs[j] >= '0' && rs[j] <= '9' {
			j++
		}
		switch {
		case j == len(rs):
			b.WriteString(toUpperCase(string(rs[i:j])))
			i = j
		case isIdentifier(rs[j]):
			b.WriteString(toUpperCase(string(rs[i : j+1])))
			i = j + 1
		case j-i >= 2:
			// backtracking: the last digit is the identifier
			b.WriteString(toUpperCase(string(rs[i:j])))
			i = j
		default:
			b.WriteRune(rs[i])
			i++
		}
	}
	return b.String()
}

// spread is {pascalCase: false, preserveConsecutiveUppercase: false, ...options}: the three properties the original
// reads, as the merged object gives them.
func spread(options any) (pascalCase, preserveConsecutive, locale any) {
	pascalCase, preserveConsecutive, locale = false, false, jsvalue.Undefined{}
	assign := func(k string, v any) {
		switch k {
		case "pascalCase":
			pascalCase = v
		case "preserveConsecutiveUppercase":
			preserveConsecutive = v
		case "locale":
			locale = v
		}
	}
	switch x := options.(type) {
	case *jsvalue.Object:
		for _, k := range x.Keys() {
			assign(k, x.Get(k))
		}
	case string:
		for i, u := range utf16.Encode([]rune(x)) {
			assign(strconv.Itoa(i), string(rune(u)))
		}
	case *jsfunc.Func:
		if x != nil {
			for _, k := range x.Keys() {
				assign(k, x.Get(k))
			}
		}
	case interface {
		OwnPropertyKeys() []string
		HasOwnProperty(key string) bool
	}:
		for _, k := range x.OwnPropertyKeys() {
			if x.HasOwnProperty(k) {
				assign(k, jsop.Get(options, k))
			}
		}
	}
	return
}

// CamelCase is the module, camelCase(input, options): input (a string, or an array of strings joined with "-" after
// they are trimmed and the empty ones dropped) in camelCase, or in PascalCase with options.pascalCase; with
// options.preserveConsecutiveUppercase, runs of upper case letters are kept. options.locale is the locale of the case
// mappings (false for none). It panics with a TypeError for an input that is no string and no array.
func CamelCase(input any, options any) string {
	var str string
	switch x := input.(type) {
	case string:
		str = x
	default:
		if !jsvalue.IsArray(input) {
			panic(&TypeError{Message: "Expected the input to be `string | string[]`"})
		}
	}

	pascalCase, preserveConsecutive, locale := spread(options)

	if jsvalue.IsArray(input) {
		parts := []string{}
		for _, x := range jsvalue.Items(input) {
			s, ok := x.(string)
			if !ok {
				if jsvalue.IsNullish(x) {
					panic(js.ReadError(x, "trim"))
				}
				panic(js.NotAFunction("x.trim"))
			}
			parts = append(parts, jsvalue.Trim(s))
		}
		kept := parts[:0]
		for _, x := range parts {
			if x != "" {
				kept = append(kept, x)
			}
		}
		str = strings.Join(kept, "-")
	} else {
		str = jsvalue.Trim(str)
	}

	if str == "" {
		return ""
	}

	var toLowerCase, toUpperCase mapping
	if locale == false {
		toLowerCase, toUpperCase = jsvalue.ToLowerCase, jsvalue.ToUpperCase
	} else {
		toLowerCase = func(s string) string { return jslocale.ToLocaleLowerCase(s, locale) }
		toUpperCase = func(s string) string { return jslocale.ToLocaleUpperCase(s, locale) }
	}

	units := utf16.Encode([]rune(str))
	if len(units) == 1 {
		if jsvalue.Truthy(pascalCase) {
			return toUpperCase(str)
		}
		return toLowerCase(str)
	}

	hasUpperCase := str != toLowerCase(str)

	if hasUpperCase {
		str = string(utf16.Decode(preserveCamelCase(units, toLowerCase, toUpperCase)))
	}

	str = strings.TrimLeft(str, "_.- ")

	if jsvalue.Truthy(preserveConsecutive) {
		str = preserveConsecutiveUppercase(str, toLowerCase)
	} else {
		str = toLowerCase(str)
	}

	if jsvalue.Truthy(pascalCase) {
		u := utf16.Encode([]rune(str))
		if len(u) > 0 && !utf16.IsSurrogate(rune(u[0])) {
			str = toUpperCase(string(rune(u[0]))) + string(utf16.Decode(u[1:]))
		} else {
			// toUpperCase of an empty string or of a lone surrogate (half of an astral character) is itself
			str = toUpperCase("") + str
		}
	}

	return postProcess(str, toUpperCase)
}
