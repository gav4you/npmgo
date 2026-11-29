// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-core-commonmark 2.0.3 (dev/lib/definition.js, whose
// compiled form is lib/definition.js).

package micromarkcorecommonmark

import (
	micromarkfactorydestination "github.com/gav4you/npmgo/pkgs/micromark-factory-destination"
	micromarkfactorylabel "github.com/gav4you/npmgo/pkgs/micromark-factory-label"
	micromarkfactoryspace "github.com/gav4you/npmgo/pkgs/micromark-factory-space"
	micromarkfactorytitle "github.com/gav4you/npmgo/pkgs/micromark-factory-title"
	micromarkfactorywhitespace "github.com/gav4you/npmgo/pkgs/micromark-factory-whitespace"
	micromarkutilcharacter "github.com/gav4you/npmgo/pkgs/micromark-util-character"
	micromarkutilnormalizeidentifier "github.com/gav4you/npmgo/pkgs/micromark-util-normalize-identifier"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
)

// Definition is the definition construct ([a]: b "c").
var Definition = &Construct{Name: "definition", Tokenize: tokenizeDefinition}

// titleBeforeConstruct is the original's `titleBefore` construct (its state of the same name is in
// tokenizeTitleBefore).
var titleBeforeConstruct = &Construct{Partial: true, Tokenize: tokenizeTitleBefore}

func tokenizeDefinition(self *TokenizeContext, effects *Effects, ok, nok State) State {
	var identifier string

	var start, before, labelAfter, markerAfter, destinationBefore, destinationAfter, after, afterWhitespace State

	// At start of a definition.
	//
	//	> | [a]: b "c"
	//	    ^
	start = newState("start", func(code Code) State {
		// Do not interrupt paragraphs (but do follow definitions).
		// To do: do `interrupt` the way `markdown-rs` does.
		// To do: parse whitespace the way `markdown-rs` does.
		effects.Enter(symbol.Types.Definition, nil)
		return before.Fn(code)
	})

	// After optional whitespace, at `[`.
	//
	//	> | [a]: b "c"
	//	    ^
	before = newState("before", func(code Code) State {
		// To do: parse whitespace the way `markdown-rs` does.
		assert(code == symbol.Codes.LeftSquareBracket, "expected `[`")
		return micromarkfactorylabel.FactoryLabel(self, effects, labelAfter,
			// Note: we don’t need to reset the way `markdown-rs` does.
			nok,
			symbol.Types.DefinitionLabel,
			symbol.Types.DefinitionLabelMarker,
			symbol.Types.DefinitionLabelString,
		).Fn(code)
	})

	// After label.
	//
	//	> | [a]: b "c"
	//	       ^
	labelAfter = newState("labelAfter", func(code Code) State {
		events := *self.Events
		label := self.SliceSerialize(events[len(events)-1].Token, false)
		// .slice(1, -1): the label's first and last characters are the brackets (one UTF-16 unit and one byte each).
		identifier = micromarkutilnormalizeidentifier.NormalizeIdentifier(label[1 : len(label)-1])

		if code == symbol.Codes.Colon {
			effects.Enter(symbol.Types.DefinitionMarker, nil)
			effects.Consume(code)
			effects.Exit(symbol.Types.DefinitionMarker)
			return markerAfter
		}

		return nok.Fn(code)
	})

	// After marker.
	//
	//	> | [a]: b "c"
	//	        ^
	markerAfter = newState("markerAfter", func(code Code) State {
		// Note: whitespace is optional.
		if micromarkutilcharacter.MarkdownLineEndingOrSpace(code) {
			return micromarkfactorywhitespace.FactoryWhitespace(effects, destinationBefore).Fn(code)
		}
		return destinationBefore.Fn(code)
	})

	// Before destination.
	//
	//	> | [a]: b "c"
	//	         ^
	destinationBefore = newState("destinationBefore", func(code Code) State {
		return micromarkfactorydestination.FactoryDestination(effects, destinationAfter,
			// Note: we don’t need to reset the way `markdown-rs` does.
			nok,
			symbol.Types.DefinitionDestination,
			symbol.Types.DefinitionDestinationLiteral,
			symbol.Types.DefinitionDestinationLiteralMarker,
			symbol.Types.DefinitionDestinationRaw,
			symbol.Types.DefinitionDestinationString,
		).Fn(code)
	})

	// After destination.
	//
	//	> | [a]: b "c"
	//	          ^
	destinationAfter = newState("destinationAfter", func(code Code) State {
		return effects.Attempt(titleBeforeConstruct, after, after).Fn(code)
	})

	// After definition.
	//
	//	> | [a]: b
	//	          ^
	//	> | [a]: b "c"
	//	              ^
	after = newState("after", func(code Code) State {
		if micromarkutilcharacter.MarkdownSpace(code) {
			return micromarkfactoryspace.FactorySpace(effects, afterWhitespace, symbol.Types.Whitespace).Fn(code)
		}
		return afterWhitespace.Fn(code)
	})

	// After definition, after optional whitespace.
	//
	//	> | [a]: b
	//	          ^
	//	> | [a]: b "c"
	//	              ^
	afterWhitespace = newState("afterWhitespace", func(code Code) State {
		if code == symbol.Codes.Eof || micromarkutilcharacter.MarkdownLineEnding(code) {
			effects.Exit(symbol.Types.Definition)

			// Note: we don’t care about uniqueness. It’s likely that that doesn’t happen very frequently. It is more
			// likely that it wastes precious time.
			*self.Parser.Defined = append(*self.Parser.Defined, identifier)

			// To do: `markdown-rs` interrupt.
			// // You’d be interrupting.
			// tokenizer.interrupt = true
			return ok.Fn(code)
		}

		return nok.Fn(code)
	})

	return start
}

func tokenizeTitleBefore(self *TokenizeContext, effects *Effects, ok, nok State) State {
	var titleBefore, beforeMarker, titleAfter, titleAfterOptionalWhitespace State

	// After destination, at whitespace.
	//
	//	> | [a]: b
	//	          ^
	//	> | [a]: b "c"
	//	          ^
	titleBefore = newState("titleBefore", func(code Code) State {
		if micromarkutilcharacter.MarkdownLineEndingOrSpace(code) {
			return micromarkfactorywhitespace.FactoryWhitespace(effects, beforeMarker).Fn(code)
		}
		return nok.Fn(code)
	})

	// At title.
	//
	//	  | [a]: b
	//	> | "c"
	//	    ^
	beforeMarker = newState("beforeMarker", func(code Code) State {
		return micromarkfactorytitle.FactoryTitle(effects, titleAfter, nok,
			symbol.Types.DefinitionTitle,
			symbol.Types.DefinitionTitleMarker,
			symbol.Types.DefinitionTitleString,
		).Fn(code)
	})

	// After title.
	//
	//	> | [a]: b "c"
	//	              ^
	titleAfter = newState("titleAfter", func(code Code) State {
		if micromarkutilcharacter.MarkdownSpace(code) {
			return micromarkfactoryspace.FactorySpace(effects, titleAfterOptionalWhitespace, symbol.Types.Whitespace).Fn(code)
		}
		return titleAfterOptionalWhitespace.Fn(code)
	})

	// After title, after optional whitespace.
	//
	//	> | [a]: b "c"
	//	              ^
	titleAfterOptionalWhitespace = newState("titleAfterOptionalWhitespace", func(code Code) State {
		if code == symbol.Codes.Eof || micromarkutilcharacter.MarkdownLineEnding(code) {
			return ok.Fn(code)
		}
		return nok.Fn(code)
	})

	return titleBefore
}
