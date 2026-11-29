// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-core-commonmark 2.0.3 (dev/lib/heading-atx.js, whose
// compiled form is lib/heading-atx.js).

package micromarkcorecommonmark

import (
	micromarkfactoryspace "github.com/gav4you/npmgo/pkgs/micromark-factory-space"
	micromarkutilcharacter "github.com/gav4you/npmgo/pkgs/micromark-util-character"
	micromarkutilchunked "github.com/gav4you/npmgo/pkgs/micromark-util-chunked"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
)

// HeadingAtx is the heading (atx) construct (# a).
var HeadingAtx = &Construct{Name: "headingAtx", Resolve: resolveHeadingAtx, Tokenize: tokenizeHeadingAtx}

// resolveHeadingAtx puts the heading's text, without the closing sequence and the whitespace around it, in a text
// chunk.
func resolveHeadingAtx(events *[]*Event, context *TokenizeContext) *[]*Event {
	contentEnd := len(*events) - 2
	contentStart := 3

	// Prefix whitespace, part of the opening.
	if (*events)[contentStart].Token.Type == symbol.Types.Whitespace {
		contentStart += 2
	}

	// Suffix whitespace, part of the closing.
	if contentEnd-2 > contentStart && (*events)[contentEnd].Token.Type == symbol.Types.Whitespace {
		contentEnd -= 2
	}

	if (*events)[contentEnd].Token.Type == symbol.Types.AtxHeadingSequence &&
		(contentStart == contentEnd-1 ||
			(contentEnd-4 > contentStart && (*events)[contentEnd-2].Token.Type == symbol.Types.Whitespace)) {
		if contentStart+1 == contentEnd {
			contentEnd -= 2
		} else {
			contentEnd -= 4
		}
	}

	if contentEnd > contentStart {
		content := &Token{
			Type:  symbol.Types.AtxHeadingText,
			Start: (*events)[contentStart].Token.Start,
			End:   (*events)[contentEnd].Token.End,
		}
		text := &Token{
			Type:        symbol.Types.ChunkText,
			Start:       (*events)[contentStart].Token.Start,
			End:         (*events)[contentEnd].Token.End,
			ContentType: symbol.Constants.ContentTypeText,
		}

		micromarkutilchunked.Splice(events, contentStart, contentEnd-contentStart+1, &[]*Event{
			{Kind: "enter", Token: content, Context: context},
			{Kind: "enter", Token: text, Context: context},
			{Kind: "exit", Token: text, Context: context},
			{Kind: "exit", Token: content, Context: context},
		})
	}

	return events
}

func tokenizeHeadingAtx(self *TokenizeContext, effects *Effects, ok, nok State) State {
	size := 0

	var start, before, sequenceOpen, atBreak, sequenceFurther, data State

	// Start of a heading (atx).
	//
	//	> | ## aa
	//	    ^
	start = newState("start", func(code Code) State {
		// To do: parse indent like `markdown-rs`.
		effects.Enter(symbol.Types.AtxHeading, nil)
		return before.Fn(code)
	})

	// After optional whitespace, at `#`.
	//
	//	> | ## aa
	//	    ^
	before = newState("before", func(code Code) State {
		assert(code == symbol.Codes.NumberSign, "expected `#`")
		effects.Enter(symbol.Types.AtxHeadingSequence, nil)
		return sequenceOpen.Fn(code)
	})

	// In opening sequence.
	//
	//	> | ## aa
	//	    ^
	sequenceOpen = newState("sequenceOpen", func(code Code) State {
		if code == symbol.Codes.NumberSign {
			before := size
			size++
			if float64(before) < symbol.Constants.AtxHeadingOpeningFenceSizeMax {
				effects.Consume(code)
				return sequenceOpen
			}
		}

		// Always at least one `#`.
		if code == symbol.Codes.Eof || micromarkutilcharacter.MarkdownLineEndingOrSpace(code) {
			effects.Exit(symbol.Types.AtxHeadingSequence)
			return atBreak.Fn(code)
		}

		return nok.Fn(code)
	})

	// After something, before something else.
	//
	//	> | ## aa
	//	      ^
	atBreak = newState("atBreak", func(code Code) State {
		if code == symbol.Codes.NumberSign {
			effects.Enter(symbol.Types.AtxHeadingSequence, nil)
			return sequenceFurther.Fn(code)
		}

		if code == symbol.Codes.Eof || micromarkutilcharacter.MarkdownLineEnding(code) {
			effects.Exit(symbol.Types.AtxHeading)
			// To do: interrupt like `markdown-rs`.
			// // Feel free to interrupt.
			// tokenizer.interrupt = false
			return ok.Fn(code)
		}

		if micromarkutilcharacter.MarkdownSpace(code) {
			return micromarkfactoryspace.FactorySpace(effects, atBreak, symbol.Types.Whitespace).Fn(code)
		}

		// To do: generate `data` tokens, add the `text` token later. Needs edit map, see: `markdown.rs`.
		effects.Enter(symbol.Types.AtxHeadingText, nil)
		return data.Fn(code)
	})

	// In further sequence (after whitespace).
	//
	// Could be normal “visible” hashes in the heading or a final sequence.
	//
	//	> | ## aa ##
	//	          ^
	sequenceFurther = newState("sequenceFurther", func(code Code) State {
		if code == symbol.Codes.NumberSign {
			effects.Consume(code)
			return sequenceFurther
		}

		effects.Exit(symbol.Types.AtxHeadingSequence)
		return atBreak.Fn(code)
	})

	// In text.
	//
	//	> | ## aa
	//	       ^
	data = newState("data", func(code Code) State {
		if code == symbol.Codes.Eof ||
			code == symbol.Codes.NumberSign ||
			micromarkutilcharacter.MarkdownLineEndingOrSpace(code) {
			effects.Exit(symbol.Types.AtxHeadingText)
			return atBreak.Fn(code)
		}

		effects.Consume(code)
		return data
	})

	return start
}
