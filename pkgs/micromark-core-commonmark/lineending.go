// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-core-commonmark 2.0.3 (dev/lib/line-ending.js, whose compiled
// form is lib/line-ending.js).

package micromarkcorecommonmark

import (
	micromarkfactoryspace "github.com/gav4you/npmgo/pkgs/micromark-factory-space"
	micromarkutilcharacter "github.com/gav4you/npmgo/pkgs/micromark-util-character"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
)

// LineEnding is the line ending construct (in text).
var LineEnding = &Construct{Name: "lineEnding", Tokenize: tokenizeLineEnding}

func tokenizeLineEnding(self *TokenizeContext, effects *Effects, ok, nok State) State {
	var start State

	start = newState("start", func(code Code) State {
		assert(micromarkutilcharacter.MarkdownLineEnding(code), "expected eol")
		effects.Enter(symbol.Types.LineEnding, nil)
		effects.Consume(code)
		effects.Exit(symbol.Types.LineEnding)
		return micromarkfactoryspace.FactorySpace(effects, ok, symbol.Types.LinePrefix)
	})

	return start
}
