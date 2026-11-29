// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-core-commonmark 2.0.3 (dev/lib/setext-underline.js, whose
// compiled form is lib/setext-underline.js).

package micromarkcorecommonmark

import (
	"github.com/gav4you/npmgo/pkgs/devlop"
	micromarkfactoryspace "github.com/gav4you/npmgo/pkgs/micromark-factory-space"
	micromarkutilcharacter "github.com/gav4you/npmgo/pkgs/micromark-util-character"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
)

// SetextUnderline is the setext heading underline construct (=== or --- under a paragraph).
var SetextUnderline = &Construct{
	Name:      "setextUnderline",
	ResolveTo: resolveToSetextUnderline,
	Tokenize:  tokenizeSetextUnderline,
}

// resolveToSetextUnderline turns the paragraph before the underline into a setext heading.
func resolveToSetextUnderline(eventsPtr *[]*Event, context *TokenizeContext) *[]*Event {
	events := eventsPtr
	index := len(*events)
	content := -1
	text := -1
	definition := 0 // undefined or 0: the original tests it for truth

	// Find the opening of the content. It’ll always exist: we don’t tokenize if it isn’t there.
	for index != 0 {
		index--
		if (*events)[index].Kind == "enter" {
			if (*events)[index].Token.Type == symbol.Types.Content {
				content = index
				break
			}

			if (*events)[index].Token.Type == symbol.Types.Paragraph {
				text = index
			}
		} else {
			// Exit
			if (*events)[index].Token.Type == symbol.Types.Content {
				// Remove the content end (if needed we’ll add it later)
				spliceEvents(events, index, 1)
			}

			if definition == 0 && (*events)[index].Token.Type == symbol.Types.Definition {
				definition = index
			}
		}
	}

	if devlop.Development {
		devlop.Ok(text != -1, "expected a `text` index to be found")
		devlop.Ok(content != -1, "expected a `text` index to be found")
		devlop.Ok((*events)[content].Context == context, "enter context should be same")
		devlop.Ok((*events)[len(*events)-1].Context == context, "enter context should be same")
	}

	heading := &Token{
		Type:  symbol.Types.SetextHeading,
		Start: (*events)[content].Token.Start,
		End:   (*events)[len(*events)-1].Token.End,
	}

	// Change the paragraph to setext heading text.
	(*events)[text].Token.Type = symbol.Types.SetextHeadingText

	// If we have definitions in the content, we’ll keep on having content, but we need move it.
	if definition != 0 {
		spliceEvents(events, text, 0, &Event{Kind: "enter", Token: heading, Context: context})
		spliceEvents(events, definition+1, 0, &Event{Kind: "exit", Token: (*events)[content].Token, Context: context})
		(*events)[content].Token.End = (*events)[definition].Token.End
	} else {
		(*events)[content].Token = heading
	}

	// Add the heading exit at the end.
	*events = append(*events, &Event{Kind: "exit", Token: heading, Context: context})

	return events
}

func tokenizeSetextUnderline(self *TokenizeContext, effects *Effects, ok, nok State) State {
	var marker Code

	var start, before, inside, after State

	// At start of heading (setext) underline.
	//
	//	  | aa
	//	> | ==
	//	    ^
	start = newState("start", func(code Code) State {
		index := len(*self.Events)
		var paragraph bool

		assert(code == symbol.Codes.Dash || code == symbol.Codes.EqualsTo, "expected `=` or `-`")

		// Find an opening.
		for index != 0 {
			index--
			// Skip enter/exit of line ending, line prefix, and content. We can now either have a definition or a
			// paragraph.
			typ := (*self.Events)[index].Token.Type
			if typ != symbol.Types.LineEnding && typ != symbol.Types.LinePrefix && typ != symbol.Types.Content {
				paragraph = typ == symbol.Types.Paragraph
				break
			}
		}

		// To do: handle lazy/pierce like `markdown-rs`.
		// To do: parse indent like `markdown-rs`.
		if !self.Parser.Lazy[self.Now().Line] && (self.Interrupt || paragraph) {
			effects.Enter(symbol.Types.SetextHeadingLine, nil)
			marker = code
			return before.Fn(code)
		}

		return nok.Fn(code)
	})

	// After optional whitespace, at `-` or `=`.
	//
	//	  | aa
	//	> | ==
	//	    ^
	before = newState("before", func(code Code) State {
		effects.Enter(symbol.Types.SetextHeadingLineSequence, nil)
		return inside.Fn(code)
	})

	// In sequence.
	//
	//	  | aa
	//	> | ==
	//	    ^
	inside = newState("inside", func(code Code) State {
		if code == marker {
			effects.Consume(code)
			return inside
		}

		effects.Exit(symbol.Types.SetextHeadingLineSequence)

		if micromarkutilcharacter.MarkdownSpace(code) {
			return micromarkfactoryspace.FactorySpace(effects, after, symbol.Types.LineSuffix).Fn(code)
		}
		return after.Fn(code)
	})

	// After sequence, after optional whitespace.
	//
	//	  | aa
	//	> | ==
	//	      ^
	after = newState("after", func(code Code) State {
		if code == symbol.Codes.Eof || micromarkutilcharacter.MarkdownLineEnding(code) {
			effects.Exit(symbol.Types.SetextHeadingLine)
			return ok.Fn(code)
		}

		return nok.Fn(code)
	})

	return start
}
