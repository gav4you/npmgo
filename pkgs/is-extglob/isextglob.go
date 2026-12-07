// Copyright (c) 2014-2016, Jon Schlinkert. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from is-extglob 2.1.1 (index.js).

// Package isextglob is a Go translation of the npm package is-extglob@2.1.1
// (https://github.com/jonschlinkert/is-extglob): whether a string has an extglob, such as +(a|b). The original
// copyright notice and MIT license are preserved in LICENSE.
//
// The package has one build (index.js), which every export condition loads.
package isextglob

import "regexp"

// extglob is the original's /(\\).|([@?!+*]\(.*\))/g written for Go's regexp with JavaScript's meaning: JavaScript's
// `.` (without the s flag) is any code unit but the line terminators \n, \r, U+2028 and U+2029, where Go's is any
// character but \n, so it is written out as a class. The original evaluates the literal at each turn of its loop, a new
// RegExp each time, whose lastIndex is 0: each search starts at the start of what is left of the string.
//
// JavaScript's `.` matches one code unit, Go's class one character: after a backslash and an astral character the
// original's string goes on with the character's low surrogate, which no match can start with (it is neither \ nor one
// of @?!+*), and its search finds what Go's finds after the character. Inside \(.*\) a run of code units and a run of
// characters end at the same ) (a byte that is not part of valid UTF-8 is U+FFFD to Go's regexp, which the class
// matches, as JavaScript's `.` matches a lone surrogate, which a Go string cannot hold).
var extglob = regexp.MustCompile(`(\\)[^\n\r\x{2028}\x{2029}]|([@?!+*]\([^\n\r\x{2028}\x{2029}]*\))`)

// IsExtglob is the original's isExtglob(str): false for anything but a non-empty string; otherwise whether, after
// every backslash and the character after it are skipped, the string has one of @, ?, !, + or * before a ( that a )
// on the same line closes.
func IsExtglob(value any) bool {
	str, ok := value.(string)
	if !ok || str == "" {
		return false
	}

	for {
		match := extglob.FindStringSubmatchIndex(str)
		if match == nil {
			break
		}
		if match[4] != -1 && match[5] > match[4] {
			return true
		}
		str = str[match[1]:]
	}

	return false
}
