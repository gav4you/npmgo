// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-core-commonmark 2.0.3 (dev/lib/label-end.js, whose
// compiled form is lib/label-end.js).

package micromarkcorecommonmark

import (
	"slices"

	"github.com/gav4you/npmgo/pkgs/devlop"
	micromarkfactorydestination "github.com/gav4you/npmgo/pkgs/micromark-factory-destination"
	micromarkfactorylabel "github.com/gav4you/npmgo/pkgs/micromark-factory-label"
	micromarkfactorytitle "github.com/gav4you/npmgo/pkgs/micromark-factory-title"
	micromarkfactorywhitespace "github.com/gav4you/npmgo/pkgs/micromark-factory-whitespace"
	micromarkutilcharacter "github.com/gav4you/npmgo/pkgs/micromark-util-character"
	micromarkutilchunked "github.com/gav4you/npmgo/pkgs/micromark-util-chunked"
	micromarkutilnormalizeidentifier "github.com/gav4you/npmgo/pkgs/micromark-util-normalize-identifier"
	micromarkutilresolveall "github.com/gav4you/npmgo/pkgs/micromark-util-resolve-all"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
)

// LabelEnd is the label end construct (the `]` of [a](b), [a][b], [a][], [a], and of their images), which turns a
// label start before it into a link or an image.
var LabelEnd = &Construct{
	Name:       "labelEnd",
	ResolveAll: resolveAllLabelEnd,
	ResolveTo:  resolveToLabelEnd,
	Tokenize:   tokenizeLabelEnd,
}

var resourceConstruct = &Construct{Tokenize: tokenizeResource}

var referenceFullConstruct = &Construct{Tokenize: tokenizeReferenceFull}

var referenceCollapsedConstruct = &Construct{Tokenize: tokenizeReferenceCollapsed}

// resolveAllLabelEnd turns the label starts and ends that did not become a link or an image into data (their markers
// are removed).
func resolveAllLabelEnd(events *[]*Event, _ *TokenizeContext) *[]*Event {
	index := -1
	newEvents := []*Event{}
	for index++; index < len(*events); index++ {
		token := (*events)[index].Token
		newEvents = append(newEvents, (*events)[index])

		if token.Type == symbol.Types.LabelImage ||
			token.Type == symbol.Types.LabelLink ||
			token.Type == symbol.Types.LabelEnd {
			// Remove the marker.
			offset := 2
			if token.Type == symbol.Types.LabelImage {
				offset = 4
			}
			token.Type = symbol.Types.Data
			index += offset
		}
	}

	// If the events are equal, we don't have to copy newEvents to events
	if len(*events) != len(newEvents) {
		micromarkutilchunked.Splice(events, 0, len(*events), &newEvents)
	}

	return events
}

// resolveToLabelEnd groups the label start, the label end, and what is between and after them into a link or an
// image.
func resolveToLabelEnd(events *[]*Event, context *TokenizeContext) *[]*Event {
	index := len(*events)
	offset := 0
	var token *Token
	open := -1  // undefined
	close := -1 // undefined
	var media *[]*Event

	// Find an opening.
	for index != 0 {
		index--
		token = (*events)[index].Token

		// `if (open)` and `else if (close)`: an index is falsy when it is undefined or 0 (0 is the last index the loop
		// visits, so it is truthy wherever it is tested).
		if open > 0 {
			// If we see another link, or inactive link label, we’ve been here before.
			if token.Type == symbol.Types.Link ||
				(token.Type == symbol.Types.LabelLink && token.Inactive) {
				break
			}

			// Mark other link openings as inactive, as we can’t have links in links.
			if (*events)[index].Kind == "enter" && token.Type == symbol.Types.LabelLink {
				token.Inactive = true
			}
		} else if close > 0 {
			if (*events)[index].Kind == "enter" &&
				(token.Type == symbol.Types.LabelImage || token.Type == symbol.Types.LabelLink) &&
				!token.Balanced {
				open = index

				if token.Type != symbol.Types.LabelLink {
					offset = 2
					break
				}
			}
		} else if token.Type == symbol.Types.LabelEnd {
			close = index
		}
	}

	if devlop.Development {
		devlop.Ok(open != -1, "`open` is supposed to be found")
		devlop.Ok(close != -1, "`close` is supposed to be found")
	}
	if open == -1 {
		// The default build reads `events[open][1]` with open undefined.
		panic(&TypeError{Message: "Cannot read properties of undefined (reading '1')"})
	}

	groupType := symbol.Types.Image
	if (*events)[open].Token.Type == symbol.Types.LabelLink {
		groupType = symbol.Types.Link
	}
	group := &Token{
		Type:  groupType,
		Start: (*events)[open].Token.Start,
		End:   (*events)[len(*events)-1].Token.End,
	}

	label := &Token{
		Type:  symbol.Types.Label,
		Start: (*events)[open].Token.Start,
		End:   (*events)[close].Token.End,
	}

	text := &Token{
		Type:  symbol.Types.LabelText,
		Start: (*events)[open+offset+2].Token.End,
		End:   (*events)[close-2].Token.Start,
	}

	media = &[]*Event{
		{Kind: "enter", Token: group, Context: context},
		{Kind: "enter", Token: label, Context: context},
	}

	// Opening marker.
	media = micromarkutilchunked.Push(media, sliceEvents(*events, open+1, open+offset+3))

	// Text open.
	media = micromarkutilchunked.Push(media, &[]*Event{{Kind: "enter", Token: text, Context: context}})

	// Always populated by defaults.
	insideSpan := insideSpanNull(context, "expected `insideSpan.null` to be populated")
	// Between.
	media = micromarkutilchunked.Push(media,
		micromarkutilresolveall.ResolveAll(insideSpan, sliceEvents(*events, open+offset+4, close-3), context))

	// Text close, marker close, label close.
	media = micromarkutilchunked.Push(media, &[]*Event{
		{Kind: "exit", Token: text, Context: context},
		(*events)[close-2],
		(*events)[close-1],
		{Kind: "exit", Token: label, Context: context},
	})

	// Reference, resource, or so.
	media = micromarkutilchunked.Push(media, sliceEvents(*events, close+1, len(*events)))

	// Media close.
	media = micromarkutilchunked.Push(media, &[]*Event{{Kind: "exit", Token: group, Context: context}})

	micromarkutilchunked.Splice(events, open, len(*events), media)

	return events
}

func tokenizeLabelEnd(self *TokenizeContext, effects *Effects, ok, nok State) State {
	events := *self.Events
	index := len(events)
	var labelStart *Token
	var defined bool

	// Find an opening.
	for index != 0 {
		index--
		if (events[index].Token.Type == symbol.Types.LabelImage ||
			events[index].Token.Type == symbol.Types.LabelLink) &&
			!events[index].Token.Balanced {
			labelStart = events[index].Token
			break
		}
	}

	var start, after, referenceNotFull, labelEndOk, labelEndNok State

	// Start of label end.
	//
	//	> | [a](b) c
	//	      ^
	//	> | [a][b] c
	//	      ^
	//	> | [a][] b
	//	      ^
	//	> | [a] b
	start = newState("start", func(code Code) State {
		assert(code == symbol.Codes.RightSquareBracket, "expected `]`")

		// If there is not an okay opening.
		if labelStart == nil {
			return nok.Fn(code)
		}

		// If the corresponding label (link) start is marked as inactive, it means we’d be wrapping a link, like this:
		//
		//	> | a [b [c](d) e](f) g.
		//	                 ^
		//
		// We can’t have that, so it’s just balanced brackets.
		if labelStart.Inactive {
			return labelEndNok.Fn(code)
		}

		defined = slices.Contains(*self.Parser.Defined, micromarkutilnormalizeidentifier.NormalizeIdentifier(
			self.SliceSerialize(&Token{Start: labelStart.End, End: self.Now()}, false),
		))
		effects.Enter(symbol.Types.LabelEnd, nil)
		effects.Enter(symbol.Types.LabelMarker, nil)
		effects.Consume(code)
		effects.Exit(symbol.Types.LabelMarker)
		effects.Exit(symbol.Types.LabelEnd)
		return after
	})

	// After `]`.
	//
	//	> | [a](b) c
	//	      ^
	//	> | [a][b] c
	//	      ^
	//	> | [a][] b
	//	      ^
	//	> | [a] b
	//	      ^
	after = newState("after", func(code Code) State {
		// Note: `markdown-rs` also parses GFM footnotes here, which for us is in an extension.

		// Resource (`[asd](fgh)`)?
		if code == symbol.Codes.LeftParenthesis {
			otherwise := labelEndNok
			if defined {
				otherwise = labelEndOk
			}
			return effects.Attempt(resourceConstruct, labelEndOk, otherwise).Fn(code)
		}

		// Full (`[asd][fgh]`) or collapsed (`[asd][]`) reference?
		if code == symbol.Codes.LeftSquareBracket {
			otherwise := labelEndNok
			if defined {
				otherwise = referenceNotFull
			}
			return effects.Attempt(referenceFullConstruct, labelEndOk, otherwise).Fn(code)
		}

		// Shortcut (`[asd]`) reference?
		if defined {
			return labelEndOk.Fn(code)
		}
		return labelEndNok.Fn(code)
	})

	// After `]`, at `[`, but not at a full reference.
	//
	// Note: we only get here if the label is defined.
	//
	//	> | [a][] b
	//	       ^
	//	> | [a] b
	//	       ^
	referenceNotFull = newState("referenceNotFull", func(code Code) State {
		return effects.Attempt(referenceCollapsedConstruct, labelEndOk, labelEndNok).Fn(code)
	})

	// Done, we found something.
	//
	//	> | [a](b) c
	//	          ^
	//	> | [a][b] c
	//	          ^
	//	> | [a][] b
	//	         ^
	//	> | [a] b
	//	       ^
	labelEndOk = newState("labelEndOk", func(code Code) State {
		// Note: `markdown-rs` does a bunch of stuff here.
		return ok.Fn(code)
	})

	// Done, it’s nothing.
	//
	// There was an okay opening, but we didn’t match anything.
	//
	//	> | [a](b c
	//	       ^
	//	> | [a][b c
	//	       ^
	//	> | [a] b
	//	       ^
	labelEndNok = newState("labelEndNok", func(code Code) State {
		labelStart.Balanced = true
		return nok.Fn(code)
	})

	return start
}

func tokenizeResource(self *TokenizeContext, effects *Effects, ok, nok State) State {
	var resourceStart, resourceBefore, resourceOpen, resourceDestinationAfter, resourceDestinationMissing,
		resourceBetween, resourceTitleAfter, resourceEnd State

	// At a resource.
	//
	//	> | [a](b) c
	//	       ^
	resourceStart = newState("resourceStart", func(code Code) State {
		assert(code == symbol.Codes.LeftParenthesis, "expected left paren")
		effects.Enter(symbol.Types.Resource, nil)
		effects.Enter(symbol.Types.ResourceMarker, nil)
		effects.Consume(code)
		effects.Exit(symbol.Types.ResourceMarker)
		return resourceBefore
	})

	// In resource, after `(`, at optional whitespace.
	//
	//	> | [a](b) c
	//	        ^
	resourceBefore = newState("resourceBefore", func(code Code) State {
		if micromarkutilcharacter.MarkdownLineEndingOrSpace(code) {
			return micromarkfactorywhitespace.FactoryWhitespace(effects, resourceOpen).Fn(code)
		}
		return resourceOpen.Fn(code)
	})

	// In resource, after optional whitespace, at `)` or a destination.
	//
	//	> | [a](b) c
	//	        ^
	resourceOpen = newState("resourceOpen", func(code Code) State {
		if code == symbol.Codes.RightParenthesis {
			return resourceEnd.Fn(code)
		}

		return micromarkfactorydestination.FactoryDestination(effects, resourceDestinationAfter,
			resourceDestinationMissing,
			symbol.Types.ResourceDestination,
			symbol.Types.ResourceDestinationLiteral,
			symbol.Types.ResourceDestinationLiteralMarker,
			symbol.Types.ResourceDestinationRaw,
			symbol.Types.ResourceDestinationString,
			symbol.Constants.LinkResourceDestinationBalanceMax,
		).Fn(code)
	})

	// In resource, after destination, at optional whitespace.
	//
	//	> | [a](b) c
	//	         ^
	resourceDestinationAfter = newState("resourceDestinationAfter", func(code Code) State {
		if micromarkutilcharacter.MarkdownLineEndingOrSpace(code) {
			return micromarkfactorywhitespace.FactoryWhitespace(effects, resourceBetween).Fn(code)
		}
		return resourceEnd.Fn(code)
	})

	// At invalid destination.
	//
	//	> | [a](<<) b
	//	        ^
	resourceDestinationMissing = newState("resourceDestinationMissing", func(code Code) State {
		return nok.Fn(code)
	})

	// In resource, after destination and whitespace, at `(` or title.
	//
	//	> | [a](b ) c
	//	          ^
	resourceBetween = newState("resourceBetween", func(code Code) State {
		if code == symbol.Codes.QuotationMark ||
			code == symbol.Codes.Apostrophe ||
			code == symbol.Codes.LeftParenthesis {
			return micromarkfactorytitle.FactoryTitle(effects, resourceTitleAfter, nok,
				symbol.Types.ResourceTitle,
				symbol.Types.ResourceTitleMarker,
				symbol.Types.ResourceTitleString,
			).Fn(code)
		}

		return resourceEnd.Fn(code)
	})

	// In resource, after title, at optional whitespace.
	//
	//	> | [a](b "c") d
	//	             ^
	resourceTitleAfter = newState("resourceTitleAfter", func(code Code) State {
		if micromarkutilcharacter.MarkdownLineEndingOrSpace(code) {
			return micromarkfactorywhitespace.FactoryWhitespace(effects, resourceEnd).Fn(code)
		}
		return resourceEnd.Fn(code)
	})

	// In resource, at `)`.
	//
	//	> | [a](b) d
	//	         ^
	resourceEnd = newState("resourceEnd", func(code Code) State {
		if code == symbol.Codes.RightParenthesis {
			effects.Enter(symbol.Types.ResourceMarker, nil)
			effects.Consume(code)
			effects.Exit(symbol.Types.ResourceMarker)
			effects.Exit(symbol.Types.Resource)
			return ok
		}

		return nok.Fn(code)
	})

	return resourceStart
}

func tokenizeReferenceFull(self *TokenizeContext, effects *Effects, ok, nok State) State {
	var referenceFull, referenceFullAfter, referenceFullMissing State

	// In a reference (full), at the `[`.
	//
	//	> | [a][b] d
	//	       ^
	referenceFull = newState("referenceFull", func(code Code) State {
		assert(code == symbol.Codes.LeftSquareBracket, "expected left bracket")
		return micromarkfactorylabel.FactoryLabel(self, effects, referenceFullAfter, referenceFullMissing,
			symbol.Types.Reference,
			symbol.Types.ReferenceMarker,
			symbol.Types.ReferenceString,
		).Fn(code)
	})

	// In a reference (full), after `]`.
	//
	//	> | [a][b] d
	//	         ^
	referenceFullAfter = newState("referenceFullAfter", func(code Code) State {
		events := *self.Events
		label := self.SliceSerialize(events[len(events)-1].Token, false)
		// .slice(1, -1): the label's first and last characters are the brackets (one UTF-16 unit and one byte each).
		if slices.Contains(*self.Parser.Defined,
			micromarkutilnormalizeidentifier.NormalizeIdentifier(label[1:len(label)-1])) {
			return ok.Fn(code)
		}
		return nok.Fn(code)
	})

	// In reference (full) that was missing.
	//
	//	> | [a][b d
	//	       ^
	referenceFullMissing = newState("referenceFullMissing", func(code Code) State {
		return nok.Fn(code)
	})

	return referenceFull
}

func tokenizeReferenceCollapsed(self *TokenizeContext, effects *Effects, ok, nok State) State {
	var referenceCollapsedStart, referenceCollapsedOpen State

	// In reference (collapsed), at `[`.
	//
	// Note: we only get here if the label is defined.
	//
	//	> | [a][] d
	//	       ^
	referenceCollapsedStart = newState("referenceCollapsedStart", func(code Code) State {
		// We only attempt a collapsed label if there’s a `[`.
		assert(code == symbol.Codes.LeftSquareBracket, "expected left bracket")
		effects.Enter(symbol.Types.Reference, nil)
		effects.Enter(symbol.Types.ReferenceMarker, nil)
		effects.Consume(code)
		effects.Exit(symbol.Types.ReferenceMarker)
		return referenceCollapsedOpen
	})

	// In reference (collapsed), at `]`.
	//
	// Note: we only get here if the label is defined.
	//
	//	> | [a][] d
	//	        ^
	referenceCollapsedOpen = newState("referenceCollapsedOpen", func(code Code) State {
		if code == symbol.Codes.RightSquareBracket {
			effects.Enter(symbol.Types.ReferenceMarker, nil)
			effects.Consume(code)
			effects.Exit(symbol.Types.ReferenceMarker)
			effects.Exit(symbol.Types.Reference)
			return ok
		}

		return nok.Fn(code)
	})

	return referenceCollapsedStart
}
