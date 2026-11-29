// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-core-commonmark 2.0.3 (dev/lib/content.js, whose compiled
// form is lib/content.js).

package micromarkcorecommonmark

import (
	"github.com/gav4you/npmgo/internal/jsvalue"
	micromarkfactoryspace "github.com/gav4you/npmgo/pkgs/micromark-factory-space"
	micromarkutilcharacter "github.com/gav4you/npmgo/pkgs/micromark-util-character"
	micromarkutilsubtokenize "github.com/gav4you/npmgo/pkgs/micromark-util-subtokenize"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// Content is the content construct: zero or more definitions, and then zero or one paragraph. It is a whole lot of
// chunks of content, linked together, which subtokenize tokenizes.
var Content = &Construct{Resolve: resolveContent, Tokenize: tokenizeContent}

// continuationConstruct checks whether content continues on the next line.
var continuationConstruct = &Construct{Partial: true, Tokenize: tokenizeContinuation}

// resolveContent subtokenizes content.
func resolveContent(events *[]*Event, context *TokenizeContext) *[]*Event {
	micromarkutilsubtokenize.Subtokenize(events)
	return events
}

func tokenizeContent(self *TokenizeContext, effects *Effects, ok, nok State) State {
	var previous *Token

	var chunkStart, chunkInside, contentEnd, contentContinue State

	// Before a content chunk.
	//
	//	> | abc
	//	    ^
	chunkStart = newState("chunkStart", func(code Code) State {
		assert(code != symbol.Codes.Eof && !micromarkutilcharacter.MarkdownLineEnding(code), "expected no eof or eol")

		effects.Enter(symbol.Types.Content, nil)
		previous = effects.Enter(symbol.Types.ChunkContent, &micromarkutiltypes.Token{
			ContentType: symbol.Constants.ContentTypeContent,
		})
		return chunkInside.Fn(code)
	})

	// In a content chunk.
	//
	//	> | abc
	//	    ^^^
	chunkInside = newState("chunkInside", func(code Code) State {
		if code == symbol.Codes.Eof {
			return contentEnd.Fn(code)
		}

		// To do: in `markdown-rs`, each line is parsed on its own, and everything is stitched together resolving.
		if micromarkutilcharacter.MarkdownLineEnding(code) {
			return effects.Check(continuationConstruct, contentContinue, contentEnd).Fn(code)
		}

		// Data.
		effects.Consume(code)
		return chunkInside
	})

	contentEnd = newState("contentEnd", func(code Code) State {
		effects.Exit(symbol.Types.ChunkContent)
		effects.Exit(symbol.Types.Content)
		return ok.Fn(code)
	})

	contentContinue = newState("contentContinue", func(code Code) State {
		assert(micromarkutilcharacter.MarkdownLineEnding(code), "expected eol")
		effects.Consume(code)
		effects.Exit(symbol.Types.ChunkContent)
		assert(previous != nil, "expected previous token")
		previous.Next = effects.Enter(symbol.Types.ChunkContent, &micromarkutiltypes.Token{
			ContentType: symbol.Constants.ContentTypeContent,
			Previous:    previous,
		})
		previous = previous.Next
		return chunkInside
	})

	return chunkStart
}

func tokenizeContinuation(self *TokenizeContext, effects *Effects, ok, nok State) State {
	var startLookahead, prefixed State

	startLookahead = newState("startLookahead", func(code Code) State {
		assert(micromarkutilcharacter.MarkdownLineEnding(code), "expected a line ending")
		effects.Exit(symbol.Types.ChunkContent)
		effects.Enter(symbol.Types.LineEnding, nil)
		effects.Consume(code)
		effects.Exit(symbol.Types.LineEnding)
		return micromarkfactoryspace.FactorySpace(effects, prefixed, symbol.Types.LinePrefix)
	})

	prefixed = newState("prefixed", func(code Code) State {
		if code == symbol.Codes.Eof || micromarkutilcharacter.MarkdownLineEnding(code) {
			return nok.Fn(code)
		}

		// Always populated by defaults.
		events := *self.Events
		var tail *Event
		if len(events) > 0 {
			tail = events[len(events)-1]
		}

		if !disabled(self, "codeIndented") &&
			tail != nil &&
			tail.Token.Type == symbol.Types.LinePrefix &&
			float64(jsvalue.Len16(tail.Context.SliceSerialize(tail.Token, true))) >= symbol.Constants.TabSize {
			return ok.Fn(code)
		}

		return effects.Interrupt(self.Parser.Constructs.Get("flow"), nok, ok).Fn(code)
	})

	return startLookahead
}
