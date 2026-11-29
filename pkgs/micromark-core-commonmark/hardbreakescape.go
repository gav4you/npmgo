// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-core-commonmark 2.0.3 (dev/lib/hard-break-escape.js, whose compiled
// form is lib/hard-break-escape.js).

package micromarkcorecommonmark

import (
	micromarkutilcharacter "github.com/gav4you/npmgo/pkgs/micromark-util-character"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
)

// HardBreakEscape is the hard break (escape) construct: a backslash at the end of a line.
var HardBreakEscape = &Construct{Name: "hardBreakEscape", Tokenize: tokenizeHardBreakEscape}

func tokenizeHardBreakEscape(self *TokenizeContext, effects *Effects, ok, nok State) State {
	var start, after State

	// Start of a hard break (escape).
	//
	//	> | a\
	//	     ^
	//	  | b
	start = newState("start", func(code Code) State {
		assert(code == symbol.Codes.Backslash, "expected `\\`")
		effects.Enter(symbol.Types.HardBreakEscape, nil)
		effects.Consume(code)
		return after
	})

	// After `\`, at eol.
	//
	//	> | a\
	//	      ^
	//	  | b
	after = newState("after", func(code Code) State {
		if micromarkutilcharacter.MarkdownLineEnding(code) {
			effects.Exit(symbol.Types.HardBreakEscape)
			return ok.Fn(code)
		}

		return nok.Fn(code)
	})

	return start
}
