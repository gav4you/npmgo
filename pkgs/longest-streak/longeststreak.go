// Copyright (c) 2015 Titus Wormer <mailto:tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from longest-streak 3.1.0 (index.js).

// Package longeststreak is a Go translation of the npm package longest-streak@3.1.0
// (https://github.com/wooorm/longest-streak): it counts the longest repeating streak of a substring. The original
// copyright notice and MIT license are preserved in LICENSE.
//
// Values are JavaScript values in npmgo's model, as the original takes any value: undefined is Undefined{}, null is
// nil, a number is a float64 (any Go number type is accepted). Strings are Go strings, whose UTF-16 code units the
// original counts and searches: a byte that is not part of valid UTF-8 is one unit, U+FFFD (as jsvalue.Len16 reads
// it), and a lone surrogate cannot be given (a Go string cannot hold one).
//
// The package has one build (index.js), which every export condition loads.
package longeststreak

import (
	"unicode/utf16"

	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// Undefined is JavaScript's undefined.
	Undefined = jsvalue.Undefined
	// TypeError is JavaScript's TypeError, which LongestStreak panics with where the original throws one, and where V8
	// throws one.
	TypeError = jsvalue.TypeError
)

// LongestStreak gets the count of the longest repeating streak of substring in value (the original's
// longestStreak(value, substring)): the greatest number of occurrences of substring right after each other.
//
// value is made a string as String(value) makes it (a symbol's is Symbol(description)), and substring as indexOf
// makes it ("" + substring, which panics with V8's TypeError for a symbol) before substring is checked: anything but a
// string then panics with a *TypeError, "Expected substring". The count is a float64, as the original's is a number.
//
// An empty substring is found at the same index for ever: the original never returns, and neither does LongestStreak.
func LongestStreak(value, substring any) float64 {
	source := units(stringOf(value))
	sub := units(jsop.Add("", substring).(string))
	index := indexOf(source, sub, 0)
	expected := index
	count := 0.0
	max := 0.0

	s, isString := substring.(string)
	if !isString {
		panic(&TypeError{Message: "Expected substring"})
	}
	length := len(units(s))

	for index != -1 {
		if index == expected {
			count++
			if count > max {
				max = count
			}
		} else {
			count = 1
		}

		expected = index + length
		index = indexOf(source, sub, expected)
	}

	return max
}

// stringOf is String(v): a symbol's description in Symbol(...), anything else as "" + v (internal/jsop's string of a
// value, which joins an array that holds itself as JavaScript does).
func stringOf(v any) string {
	if s, ok := v.(jsvalue.Symbol); ok {
		return s.String()
	}
	return jsop.Add("", v).(string)
}

// units is the UTF-16 code units of s: a byte that is not part of valid UTF-8 is U+FFFD.
func units(s string) []uint16 { return utf16.Encode([]rune(s)) }

// indexOf is source.indexOf(search, position): the first index at or after position (clamped to the string) at which
// search is, or -1.
func indexOf(source, search []uint16, position int) int {
	start := position
	if start < 0 {
		start = 0
	}
	if start > len(source) {
		start = len(source)
	}
	for i := start; i+len(search) <= len(source); i++ {
		found := true
		for j := range search {
			if source[i+j] != search[j] {
				found = false
				break
			}
		}
		if found {
			return i
		}
	}
	return -1
}
