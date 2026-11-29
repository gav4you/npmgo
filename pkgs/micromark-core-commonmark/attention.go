// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-core-commonmark 2.0.3 (dev/lib/attention.js, whose
// compiled form is lib/attention.js).

package micromarkcorecommonmark

import (
	"math"
	"strings"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsnum"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/pkgs/devlop"
	micromarkutilchunked "github.com/gav4you/npmgo/pkgs/micromark-util-chunked"
	micromarkutilclassifycharacter "github.com/gav4you/npmgo/pkgs/micromark-util-classify-character"
	micromarkutilresolveall "github.com/gav4you/npmgo/pkgs/micromark-util-resolve-all"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// Attention is the attention construct: emphasis and strong (*a*, **a**, _a_, __a__).
var Attention = &Construct{Name: "attention", ResolveAll: resolveAllAttention, Tokenize: tokenizeAttention}

// resolveAllAttention takes `attentionSequence`s apart and groups them into strong and emphasis.
func resolveAllAttention(events *[]*Event, context *TokenizeContext) *[]*Event {
	index := -1
	var open int
	var group, text, openingSequence, closingSequence *Token
	var use int
	var nextEvents *[]*Event
	var offset int

	// Walk through all events.
	//
	// Note: performance of this is fine on an mb of normal markdown, but it’s a bottleneck for malicious stuff.
	for index++; index < len(*events); index++ {
		// Find a token that can close.
		if (*events)[index].Kind == "enter" &&
			(*events)[index].Token.Type == "attentionSequence" &&
			(*events)[index].Token.Close {
			open = index

			// Now walk back to find an opener.
			for open != 0 {
				open--
				// Find a token that can open the closer.
				if (*events)[open].Kind == "exit" &&
					(*events)[open].Token.Type == "attentionSequence" &&
					(*events)[open].Token.Open &&
					// If the markers are the same:
					charCodeAt(context.SliceSerialize((*events)[open].Token, false), 0) ==
						charCodeAt(context.SliceSerialize((*events)[index].Token, false), 0) {
					openToken, closeToken := (*events)[open].Token, (*events)[index].Token
					// If the opening can close or the closing can open, and the close size *is not* a multiple of
					// three, but the sum of the opening and closing size *is* multiple of three, then don’t match.
					if (openToken.Close || closeToken.Open) &&
						(closeToken.End.Offset-closeToken.Start.Offset)%3 != 0 &&
						(openToken.End.Offset-openToken.Start.Offset+closeToken.End.Offset-closeToken.Start.Offset)%3 == 0 {
						continue
					}

					// Number of markers to use from the sequence.
					use = 1
					if openToken.End.Offset-openToken.Start.Offset > 1 && closeToken.End.Offset-closeToken.Start.Offset > 1 {
						use = 2
					}

					start := openToken.End
					end := closeToken.Start
					movePoint(&start, -use)
					movePoint(&end, use)

					sequenceType, textType, groupType := symbol.Types.EmphasisSequence, symbol.Types.EmphasisText, symbol.Types.Emphasis
					if use > 1 {
						sequenceType, textType, groupType = symbol.Types.StrongSequence, symbol.Types.StrongText, symbol.Types.Strong
					}

					openingSequence = &Token{Type: sequenceType, Start: start, End: openToken.End}
					closingSequence = &Token{Type: sequenceType, Start: closeToken.Start, End: end}
					text = &Token{Type: textType, Start: openToken.End, End: closeToken.Start}
					group = &Token{Type: groupType, Start: openingSequence.Start, End: closingSequence.End}

					openToken.End = openingSequence.Start
					closeToken.Start = closingSequence.End

					nextEvents = &[]*Event{}

					// If there are more markers in the opening, add them before.
					if openToken.End.Offset-openToken.Start.Offset != 0 {
						nextEvents = micromarkutilchunked.Push(nextEvents, &[]*Event{
							{Kind: "enter", Token: openToken, Context: context},
							{Kind: "exit", Token: openToken, Context: context},
						})
					}

					// Opening.
					nextEvents = micromarkutilchunked.Push(nextEvents, &[]*Event{
						{Kind: "enter", Token: group, Context: context},
						{Kind: "enter", Token: openingSequence, Context: context},
						{Kind: "exit", Token: openingSequence, Context: context},
						{Kind: "enter", Token: text, Context: context},
					})

					// Always populated by defaults.
					insideSpan := insideSpanNull(context, "expected `insideSpan` to be populated")

					// Between.
					between := append([]*Event(nil), (*events)[open+1:index]...)
					nextEvents = micromarkutilchunked.Push(nextEvents,
						micromarkutilresolveall.ResolveAll(insideSpan, &between, context))

					// Closing.
					nextEvents = micromarkutilchunked.Push(nextEvents, &[]*Event{
						{Kind: "exit", Token: text, Context: context},
						{Kind: "enter", Token: closingSequence, Context: context},
						{Kind: "exit", Token: closingSequence, Context: context},
						{Kind: "exit", Token: group, Context: context},
					})

					// If there are more markers in the closing, add them after.
					if closeToken.End.Offset-closeToken.Start.Offset != 0 {
						offset = 2
						nextEvents = micromarkutilchunked.Push(nextEvents, &[]*Event{
							{Kind: "enter", Token: closeToken, Context: context},
							{Kind: "exit", Token: closeToken, Context: context},
						})
					} else {
						offset = 0
					}

					micromarkutilchunked.Splice(events, open-1, index-open+3, nextEvents)

					index = open + len(*nextEvents) - offset - 2
					break
				}
			}
		}
	}

	// Remove remaining sequences.
	index = -1

	for index++; index < len(*events); index++ {
		if (*events)[index].Token.Type == "attentionSequence" {
			(*events)[index].Token.Type = "data"
		}
	}

	return events
}

func tokenizeAttention(self *TokenizeContext, effects *Effects, ok, nok State) State {
	attentionMarkers := attentionMarkersNull(self)
	previous := self.Previous
	before, beforeOk := micromarkutilclassifycharacter.ClassifyCharacter(previous)
	var marker Code

	var start, inside State

	// Before a sequence.
	//
	//	> | **
	//	    ^
	start = newState("start", func(code Code) State {
		assert(code == symbol.Codes.Asterisk || code == symbol.Codes.Underscore, "expected asterisk or underscore")
		marker = code
		effects.Enter("attentionSequence", nil)
		return inside.Fn(code)
	})

	// In a sequence.
	//
	//	> | **
	//	    ^^
	inside = newState("inside", func(code Code) State {
		if code == marker {
			effects.Consume(code)
			return inside
		}

		token := effects.Exit("attentionSequence")

		// To do: next major: move this to resolver, just like `markdown-rs`.
		after, afterOk := micromarkutilclassifycharacter.ClassifyCharacter(code)

		// Always populated by defaults.
		if devlop.Development {
			devlop.Ok(jsvalue.Truthy(attentionMarkers), "expected `attentionMarkers` to be populated")
		}

		beforeTruthy := beforeOk && truthyNumber(before)
		afterTruthy := afterOk && truthyNumber(after)
		open := !afterTruthy ||
			(afterOk && after == symbol.Constants.CharacterGroupPunctuation && beforeTruthy) ||
			includesCode(attentionMarkers, code)
		close := !beforeTruthy ||
			(beforeOk && before == symbol.Constants.CharacterGroupPunctuation && afterTruthy) ||
			includesCode(attentionMarkers, previous)

		if marker == symbol.Codes.Asterisk {
			token.Open = open
			token.Close = close
		} else {
			token.Open = open && (beforeTruthy || !close)
			token.Close = close && (afterTruthy || !open)
		}
		return ok.Fn(code)
	})

	return start
}

// movePoint moves point.
//
// Note: `move` only works inside lines! It’s not possible to move past other chunks (replacement characters, tabs, or
// line endings).
func movePoint(point *micromarkutiltypes.Point, offset int) {
	point.Column += offset
	point.Offset += offset
	point.BufferIndex += offset
}

// truthyNumber is ToBoolean of a number.
func truthyNumber(x float64) bool { return x != 0 && !math.IsNaN(x) }

// attentionMarkersNull is `self.parser.constructs.attentionMarkers.null`: the list of codes that attention treats as
// both whitespace and punctuation, read as JavaScript reads it (of an attentionMarkers that is not there, the
// TypeError; of one that is not a record, undefined).
func attentionMarkersNull(self *TokenizeContext) any {
	return js.Get(self.Parser.Constructs.Get("attentionMarkers"), "null")
}

// includesCode is attentionMarkers.includes(code): SameValueZero, with a list element that is a Code or a number.
// The list is an array as micromark's parse makes it; changed by hand, one that is not there throws the TypeError, a
// string includes the code's digits (String.prototype.includes), and another value has no includes.
func includesCode(attentionMarkers any, code Code) bool {
	if jsvalue.IsNullish(attentionMarkers) {
		panic(js.ReadError(attentionMarkers, "includes"))
	}
	if s, ok := attentionMarkers.(string); ok {
		text := "null"
		if !code.IsNull() {
			text = jsnum.String(code.Value())
		}
		return strings.Contains(s, text)
	}
	if !jsvalue.IsArray(attentionMarkers) {
		panic(js.NotAFunction("attentionMarkers.includes"))
	}
	for _, item := range jsvalue.Items(attentionMarkers) {
		var c Code
		switch x := item.(type) {
		case Code:
			c = x
		default:
			if jsvalue.IsNull(x) {
				c = micromarkutiltypes.Null
			} else if jsvalue.IsNumber(x) {
				c = micromarkutiltypes.Num(jsvalue.Float(x))
			} else {
				continue
			}
		}
		if c.IsNull() != code.IsNull() {
			continue
		}
		if c.IsNull() || c.Value() == code.Value() || (math.IsNaN(c.Value()) && math.IsNaN(code.Value())) {
			return true
		}
	}
	return false
}

// insideSpanNull is `context.parser.constructs.insideSpan.null`: the constructs whose resolveAll resolves the inside
// of a span, as micromark-util-resolve-all takes them (message is the development build's assert that it is
// populated). Changed by hand, an insideSpan or a list that is not there throws the TypeError (resolveAll reads the
// list's length), and a value in the list that is not a construct has no resolveAll.
func insideSpanNull(context *TokenizeContext, message string) []*Construct {
	list := js.Get(context.Parser.Constructs.Get("insideSpan"), "null")
	if devlop.Development {
		devlop.Ok(jsvalue.Truthy(list), message)
	}
	if jsvalue.IsNullish(list) {
		panic(js.ReadError(list, "length"))
	}
	var out []*Construct
	for _, item := range jsvalue.Items(list) {
		c, isConstruct := item.(*Construct)
		if !isConstruct && !jsvalue.IsNullish(item) {
			continue
		}
		out = append(out, c)
	}
	return out
}
