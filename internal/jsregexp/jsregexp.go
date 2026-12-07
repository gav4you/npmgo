// Package jsregexp is a JavaScript RegExp object over a fixed expression written for Go's regexp with the
// JavaScript expression's meaning: its source and flags as JavaScript reports them, its lastIndex in UTF-16 code
// units, and exec and test as RegExp.prototype's (RegExpBuiltinExec).
//
// It serves expressions that the ports write out once (ansi-regex's and emoji-regex's), of which each port states why
// the Go expression means what the JavaScript one means. The searches here need two more things of the expression,
// which those ports check: it has no assertion (^, $, \b, \B, lookaround), so that a search from lastIndex sees nothing
// before it; and no match of it starts with a low surrogate, so that a lastIndex between the two halves of an astral
// character, where JavaScript's search starts at the second half, searches from after the character (JavaScript's
// fails at the low surrogate and moves on). Neither ever matches the empty string.
//
// Strings are Go strings: a byte that is not part of valid UTF-8 is one code unit, U+FFFD, as jsvalue.Len16 reads it
// and as Go's regexp reads it; a lone surrogate cannot be given.
//
// Written for the small-utils-1 batch (MIT, Copyright (c) 2026 npmgo contributors).
package jsregexp

import (
	"regexp"
	"unicode/utf8"
)

// RegExp is a JavaScript RegExp: the expression, its flags and its lastIndex.
type RegExp struct {
	source string
	flags  string
	global bool
	re     *regexp.Regexp

	// LastIndex is the RegExp's lastIndex, in UTF-16 code units, which exec and test read and write when the
	// expression is global (a negative value is 0, as ToLength makes it).
	LastIndex int
}

// New makes a RegExp of the JavaScript source and flags (only "g" is read) and the Go expression re that means the
// same.
func New(source, flags string, re *regexp.Regexp) *RegExp {
	global := false
	for _, f := range flags {
		if f == 'g' {
			global = true
		}
	}
	return &RegExp{source: source, flags: flags, global: global, re: re}
}

// Source is the RegExp's source, as JavaScript gives it.
func (r *RegExp) Source() string { return r.source }

// Flags is the RegExp's flags ("g" or "").
func (r *RegExp) Flags() string { return r.flags }

// Global is the RegExp's global property: whether it has the g flag.
func (r *RegExp) Global() bool { return r.global }

// String is RegExp.prototype.toString: "/" + source + "/" + flags.
func (r *RegExp) String() string { return "/" + r.source + "/" + r.flags }

// Regexp is the Go expression, which matches what the JavaScript expression matches in a Go string (it has no
// lastIndex: use it for Go's own operations, such as ReplaceAllString).
func (r *RegExp) Regexp() *regexp.Regexp { return r.re }

// Match is what exec returns: the index of the match in UTF-16 code units and the text matched (the expressions
// served here have no capturing groups).
type Match struct {
	Index int
	Text  string
}

// Exec is RegExp.prototype.exec(s): the first match at or after lastIndex (a global expression) or 0 (any other),
// or nil. A global expression's lastIndex becomes the end of the match, or 0 when there is none.
func (r *RegExp) Exec(s string) *Match {
	lastIndex := 0
	if r.global {
		lastIndex = max(r.LastIndex, 0)
	}
	// the byte offset of the first character at or after code unit lastIndex
	start, units := 0, 0
	for start < len(s) && units < lastIndex {
		c, size := utf8.DecodeRuneInString(s[start:])
		start += size
		units++
		if c > 0xFFFF {
			units++
		}
	}
	if units < lastIndex {
		// lastIndex is past the end
		if r.global {
			r.LastIndex = 0
		}
		return nil
	}
	loc := r.re.FindStringIndex(s[start:])
	if loc == nil {
		if r.global {
			r.LastIndex = 0
		}
		return nil
	}
	index := units + len16(s[start:start+loc[0]])
	text := s[start+loc[0] : start+loc[1]]
	if r.global {
		r.LastIndex = index + len16(text)
	}
	return &Match{Index: index, Text: text}
}

// Test is RegExp.prototype.test(s): whether exec finds a match (with exec's change of lastIndex).
func (r *RegExp) Test(s string) bool { return r.Exec(s) != nil }

// len16 is s's length in UTF-16 code units (a byte that is not part of valid UTF-8 is one).
func len16(s string) int {
	n := 0
	for _, c := range s {
		n++
		if c > 0xFFFF {
			n++
		}
	}
	return n
}
