// Copyright Mathias Bynens <https://mathiasbynens.be/>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from emoji-regex 8.0.0 (index.js).

// Package emojiregex is a Go translation of the npm package emoji-regex@8.0.0
// (https://github.com/mathiasbynens/emoji-regex): a regular expression that matches the emoji symbols and sequences of
// the Unicode Standard (Unicode 12, as of the package). The original copyright notice and MIT license are preserved in
// LICENSE (the package's LICENSE-MIT.txt).
//
// The package's entry point ("main", index.js; it has no "exports") is ported. Its other files, which a program loads
// only by their paths (emoji-regex/text.js, whose expression differs in one place, and the es2015 builds, the same two
// expressions with the u flag), are not.
//
// The expression is generated from the original's by tools/gen_emoji_regex.cjs (regex.go), which reads it and checks
// what makes the Go expression mean the same: each surrogate of it is half of a pair, which becomes one class of
// astral characters; nothing else in it is a surrogate or U+FFFD; and it matches no empty string. It has no assertion
// and no capturing group, and no match of it starts with a low surrogate, as internal/jsregexp needs.
package emojiregex

import (
	"regexp"
	"sync"

	"github.com/gav4you/npmgo/internal/jsregexp"
)

type (
	// RegExp is the JavaScript RegExp that EmojiRegex returns: its Source, Flags and LastIndex, Exec and Test, and
	// Regexp, the Go expression.
	RegExp = jsregexp.RegExp
	// Match is what RegExp.Exec returns.
	Match = jsregexp.Match
)

// expression is pattern compiled, when it is first needed. A Go regexp is safe for concurrent use and has no state;
// each RegExp that EmojiRegex returns has its own lastIndex.
var expression = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(pattern) })

// EmojiRegex is the original's function: a new RegExp of the expression, global (flags "g").
func EmojiRegex() *RegExp { return jsregexp.New(Source, "g", expression()) }
