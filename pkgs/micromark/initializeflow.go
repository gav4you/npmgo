// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark 4.0.2 (dev/lib/initialize/flow.js, whose compiled form is
// lib/initialize/flow.js).

package micromark

import (
	micromarkcorecommonmark "github.com/gav4you/npmgo/pkgs/micromark-core-commonmark"
	micromarkfactoryspace "github.com/gav4you/npmgo/pkgs/micromark-factory-space"
	micromarkutilcharacter "github.com/gav4you/npmgo/pkgs/micromark-util-character"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
)

// flowConstruct is the original's `flow`: the initial construct of flow (blocks: code, headings, paragraphs, ...).
var flowConstruct = &InitialConstruct{Initialize: initializeFlow}

func initializeFlow(self *TokenizeContext, effects *Effects) State {
	var initial, atBlankEnding, afterConstruct State

	atBlankEnding = newState("atBlankEnding", func(code Code) State {
		assert(code == symbol.Codes.Eof || micromarkutilcharacter.MarkdownLineEnding(code), "expected eol or eof")

		if code == symbol.Codes.Eof {
			effects.Consume(code)
			return nil
		}

		effects.Enter(symbol.Types.LineEndingBlank, nil)
		effects.Consume(code)
		effects.Exit(symbol.Types.LineEndingBlank)
		self.CurrentConstruct = nil
		return initial
	})

	afterConstruct = newState("afterConstruct", func(code Code) State {
		assert(code == symbol.Codes.Eof || micromarkutilcharacter.MarkdownLineEnding(code), "expected eol or eof")

		if code == symbol.Codes.Eof {
			effects.Consume(code)
			return nil
		}

		effects.Enter(symbol.Types.LineEnding, nil)
		effects.Consume(code)
		effects.Exit(symbol.Types.LineEnding)
		self.CurrentConstruct = nil
		return initial
	})

	initial = effects.Attempt(
		// Try to parse a blank line.
		micromarkcorecommonmark.BlankLine,
		atBlankEnding,
		// Try to parse initial flow (essentially, only code).
		effects.Attempt(
			self.Parser.Constructs.Get("flowInitial"),
			afterConstruct,
			micromarkfactoryspace.FactorySpace(
				effects,
				effects.Attempt(
					self.Parser.Constructs.Get("flow"),
					afterConstruct,
					effects.Attempt(micromarkcorecommonmark.Content, afterConstruct, nil),
				),
				symbol.Types.LinePrefix,
			),
		),
	)

	return initial
}
