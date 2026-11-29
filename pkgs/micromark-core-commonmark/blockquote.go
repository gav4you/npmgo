// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-core-commonmark 2.0.3 (dev/lib/block-quote.js, whose
// compiled form is lib/block-quote.js).

package micromarkcorecommonmark

import (
	micromarkfactoryspace "github.com/gav4you/npmgo/pkgs/micromark-factory-space"
	micromarkutilcharacter "github.com/gav4you/npmgo/pkgs/micromark-util-character"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// BlockQuote is the block quote construct (> a). Its Continuation is set in init: the continuation attempts BlockQuote
// itself, which Go's initialization of package variables cannot have in BlockQuote's own initializer.
var BlockQuote = &Construct{Exit: exitBlockQuote, Name: "blockQuote", Tokenize: tokenizeBlockQuoteStart}

func init() {
	BlockQuote.Continuation = &Construct{Tokenize: tokenizeBlockQuoteContinuation}
}

// tokenizeBlockQuoteStart starts a block quote.
func tokenizeBlockQuoteStart(self *TokenizeContext, effects *Effects, ok, nok State) State {
	var start, after State

	// Start of block quote.
	//
	//	> | > a
	//	    ^
	start = newState("start", func(code Code) State {
		if code == symbol.Codes.GreaterThan {
			state := self.ContainerState
			assert(state != nil, "expected `containerState` to be defined in container")

			if !state.Open {
				effects.Enter(symbol.Types.BlockQuote, &micromarkutiltypes.Token{Container: true})
				state.Open = true
			}

			effects.Enter(symbol.Types.BlockQuotePrefix, nil)
			effects.Enter(symbol.Types.BlockQuoteMarker, nil)
			effects.Consume(code)
			effects.Exit(symbol.Types.BlockQuoteMarker)
			return after
		}

		return nok.Fn(code)
	})

	// After `>`, before optional whitespace.
	//
	//	> | > a
	//	     ^
	after = newState("after", func(code Code) State {
		if micromarkutilcharacter.MarkdownSpace(code) {
			effects.Enter(symbol.Types.BlockQuotePrefixWhitespace, nil)
			effects.Consume(code)
			effects.Exit(symbol.Types.BlockQuotePrefixWhitespace)
			effects.Exit(symbol.Types.BlockQuotePrefix)
			return ok
		}

		effects.Exit(symbol.Types.BlockQuotePrefix)
		return ok.Fn(code)
	})

	return start
}

// tokenizeBlockQuoteContinuation is the start of block quote continuation.
//
//	  | > a
//	> | > b
//	    ^
func tokenizeBlockQuoteContinuation(self *TokenizeContext, effects *Effects, ok, nok State) State {
	var contStart, contBefore State

	// Start of block quote continuation.
	//
	// Also used to parse the first block quote opening.
	//
	//	  | > a
	//	> | > b
	//	    ^
	contStart = newState("contStart", func(code Code) State {
		if micromarkutilcharacter.MarkdownSpace(code) {
			return micromarkfactoryspace.FactorySpace(effects, contBefore, symbol.Types.LinePrefix,
				tabSizeUnlessCodeIndentedDisabled(self)...).Fn(code)
		}

		return contBefore.Fn(code)
	})

	// At `>`, after optional whitespace.
	//
	// Also used to parse the first block quote opening.
	//
	//	  | > a
	//	> | > b
	//	    ^
	contBefore = newState("contBefore", func(code Code) State {
		return effects.Attempt(BlockQuote, ok, nok).Fn(code)
	})

	return contStart
}

// exitBlockQuote exits a block quote (the original's `exit`).
func exitBlockQuote(self *TokenizeContext, effects *Effects) {
	effects.Exit(symbol.Types.BlockQuote)
}
