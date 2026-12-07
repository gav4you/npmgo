// Copyright (c) 2014-2017, Jon Schlinkert. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from is-glob 4.0.3 (index.js).

// Package isglob is a Go translation of the npm package is-glob@4.0.3 (https://github.com/micromatch/is-glob):
// whether a string is a glob pattern. The original copyright notice and MIT license are preserved in LICENSE.
//
// The package has one build (index.js), which every export condition loads. Its one dependency, is-extglob@2.1.1, is
// pkgs/is-extglob.
//
// The original reads the string by its UTF-16 code units (str[index], str.indexOf(c, index)); so does the port (a byte
// that is not part of valid UTF-8 is one unit, U+FFFD). Its regular expressions test one unit, or undefined past the
// end of the string, which they test as the string "undefined" and which none of their characters is in: they are
// tests of the unit here.
package isglob

import (
	"unicode/utf16"

	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
	isextglob "github.com/gav4you/npmgo/pkgs/is-extglob"
)

// Undefined is JavaScript's undefined.
type Undefined = jsvalue.Undefined

// none is str[index] past the end of the string: undefined, which is none of the characters the port compares a unit
// with.
const none = -1

// units is a string's UTF-16 code units, read as str[index] reads them.
type units []uint16

func (s units) at(i int) int {
	if i >= 0 && i < len(s) {
		return int(s[i])
	}
	return none
}

// indexOf is str.indexOf(c, from) for one ASCII character and a from that is not negative.
func (s units) indexOf(c byte, from int) int {
	for i := from; i < len(s); i++ {
		if s[i] == uint16(c) {
			return i
		}
	}
	return -1
}

// chars is the original's { '{': '}', '(': ')', '[': ']'}: the closing character of an opening one, or 0.
func chars(open int) int {
	switch open {
	case '{':
		return '}'
	case '(':
		return ')'
	case '[':
		return ']'
	}
	return 0
}

func strictCheck(str units) bool {
	if str.at(0) == '!' {
		return true
	}
	index := 0
	pipeIndex := -2
	closeSquareIndex := -2
	closeCurlyIndex := -2
	closeParenIndex := -2
	backSlashIndex := -2
	for index < len(str) {
		if str.at(index) == '*' {
			return true
		}

		if str.at(index+1) == '?' && isOneOf(str.at(index), "].+)") {
			return true
		}

		if closeSquareIndex != -1 && str.at(index) == '[' && str.at(index+1) != ']' {
			if closeSquareIndex < index {
				closeSquareIndex = str.indexOf(']', index)
			}
			if closeSquareIndex > index {
				if backSlashIndex == -1 || backSlashIndex > closeSquareIndex {
					return true
				}
				backSlashIndex = str.indexOf('\\', index)
				if backSlashIndex == -1 || backSlashIndex > closeSquareIndex {
					return true
				}
			}
		}

		if closeCurlyIndex != -1 && str.at(index) == '{' && str.at(index+1) != '}' {
			closeCurlyIndex = str.indexOf('}', index)
			if closeCurlyIndex > index {
				backSlashIndex = str.indexOf('\\', index)
				if backSlashIndex == -1 || backSlashIndex > closeCurlyIndex {
					return true
				}
			}
		}

		if closeParenIndex != -1 && str.at(index) == '(' && str.at(index+1) == '?' && isOneOf(str.at(index+2), ":!=") &&
			str.at(index+3) != ')' {
			closeParenIndex = str.indexOf(')', index)
			if closeParenIndex > index {
				backSlashIndex = str.indexOf('\\', index)
				if backSlashIndex == -1 || backSlashIndex > closeParenIndex {
					return true
				}
			}
		}

		if pipeIndex != -1 && str.at(index) == '(' && str.at(index+1) != '|' {
			if pipeIndex < index {
				pipeIndex = str.indexOf('|', index)
			}
			if pipeIndex != -1 && str.at(pipeIndex+1) != ')' {
				closeParenIndex = str.indexOf(')', pipeIndex)
				if closeParenIndex > pipeIndex {
					backSlashIndex = str.indexOf('\\', pipeIndex)
					if backSlashIndex == -1 || backSlashIndex > closeParenIndex {
						return true
					}
				}
			}
		}

		if str.at(index) == '\\' {
			open := str.at(index + 1)
			index += 2
			if close := chars(open); close != 0 {
				if n := str.indexOf(byte(close), index); n != -1 {
					index = n + 1
				}
			}

			if str.at(index) == '!' {
				return true
			}
		} else {
			index++
		}
	}
	return false
}

func relaxedCheck(str units) bool {
	if str.at(0) == '!' {
		return true
	}
	index := 0
	for index < len(str) {
		if isOneOf(str.at(index), "*?{}()[]") {
			return true
		}

		if str.at(index) == '\\' {
			open := str.at(index + 1)
			index += 2
			if close := chars(open); close != 0 {
				if n := str.indexOf(byte(close), index); n != -1 {
					index = n + 1
				}
			}

			if str.at(index) == '!' {
				return true
			}
		} else {
			index++
		}
	}
	return false
}

// isOneOf is the test of a class of ASCII characters (/[\].+)]/, /[:!=]/, /[*?{}()[\]]/) on str[index]: false past the
// end, where the original tests "undefined".
func isOneOf(unit int, set string) bool {
	for i := 0; i < len(set); i++ {
		if unit == int(set[i]) {
			return true
		}
	}
	return false
}

// IsGlob is the original's isGlob(str, options): false for anything but a non-empty string, true for an extglob
// (is-extglob), and otherwise the strict check, or the relaxed one when options is truthy and its strict is false
// (options.strict, read by internal/jsop's property read). Arguments after the second are ignored.
func IsGlob(value any, options ...any) bool {
	s, ok := value.(string)
	if !ok || s == "" {
		return false
	}

	if isextglob.IsExtglob(s) {
		return true
	}

	check := strictCheck

	// optionally relax check
	var opts any = Undefined{}
	if len(options) > 0 {
		opts = options[0]
	}
	if jsvalue.Truthy(opts) {
		if strict, isBool := jsop.Get(opts, "strict").(bool); isBool && !strict {
			check = relaxedCheck
		}
	}

	return check(units(utf16.Encode([]rune(s))))
}
