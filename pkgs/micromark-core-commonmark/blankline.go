// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-core-commonmark 2.0.3 (dev/lib/blank-line.js, whose compiled
// form is lib/blank-line.js).

package micromarkcorecommonmark

import (
	micromarkfactoryspace "github.com/gav4you/npmgo/pkgs/micromark-factory-space"
	micromarkutilcharacter "github.com/gav4you/npmgo/pkgs/micromark-util-character"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
)

// BlankLine is the blank line construct (a partial construct: it tokenizes the spaces and tabs before the end of a
// line, which must follow).
var BlankLine = &Construct{Partial: true, Tokenize: tokenizeBlankLine}

func tokenizeBlankLine(self *TokenizeContext, effects *Effects, ok, nok State) State {
	var start, after State

	// Start of blank line.
	//
	// > 👉 **Note**: `␠` represents a space character.
	//
	//	> | ␠␠␊
	//	    ^
	//	> | ␊
	//	    ^
	start = newState("start", func(code Code) State {
		if micromarkutilcharacter.MarkdownSpace(code) {
			return micromarkfactoryspace.FactorySpace(effects, after, symbol.Types.LinePrefix).Fn(code)
		}
		return after.Fn(code)
	})

	// At eof/eol, after optional whitespace.
	//
	//	> | ␠␠␊
	//	      ^
	//	> | ␊
	//	    ^
	after = newState("after", func(code Code) State {
		if code == symbol.Codes.Eof || micromarkutilcharacter.MarkdownLineEnding(code) {
			return ok.Fn(code)
		}
		return nok.Fn(code)
	})

	return start
}
