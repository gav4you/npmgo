// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-util-subtokenize 2.1.0 (dev/index.js, whose compiled form
// is index.js).

package micromarkutilsubtokenize

import (
	"math"

	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/pkgs/devlop"
	micromarkutilchunked "github.com/gav4you/npmgo/pkgs/micromark-util-chunked"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

type (
	// Event is micromark-util-types' Event.
	Event = micromarkutiltypes.Event
	// Token is micromark-util-types' Token.
	Token = micromarkutiltypes.Token
	// TypeError is JavaScript's TypeError, which Subtokenize panics with where the original throws one.
	TypeError = jsvalue.TypeError
)

// Subtokenize tokenizes subcontent: for each event of eventsArray that enters a token with a ContentType, it runs the
// token's tokenizer (or a new one of that content type) over the chunks of the token and of the tokens linked to it,
// and puts the events it gives in place of theirs. It also moves the exits of containers to before the line endings
// that end them, and marks the text in the first content of a list item (for the GFM tasklist extension). It reports
// whether no subtokens were found (the original's `!more`: postprocess calls it until it does). It changes eventsArray
// in place.
//
// The development build asserts what it expects of the events (devlop's ok); the port does so only when built with the
// npmgo_development tag (devlop.Development). Where those are not met, the default build does what JavaScript does: a
// RangeError from the buffer, a TypeError for a content type without a tokenizer and for more line endings in a
// token's events than there are linked tokens, and, where there are fewer, an end of the loop at the token's event
// (the original's index is then undefined), which leaves its content for the next call.
func Subtokenize(eventsArray *[]*Event) bool {
	jumps := map[int]int{}
	index := -1
	var event *Event
	lineIndex := 0 // undefined or 0: the original tests it for truth
	var otherIndex int
	var otherEvent *Event
	var parameters []*Event
	var subevents []*Event
	more := false
	events := NewSpliceBuffer(*eventsArray)

	for index++; index < events.Len(); index++ {
		for {
			to, ok := jumps[index]
			if !ok {
				break
			}
			index = to
		}

		event = events.Get(index)

		// Add a hook for the GFM tasklist extension, which needs to know if text is in the first content of a list
		// item.
		if index != 0 &&
			event.Token.Type == symbol.Types.ChunkFlow &&
			events.Get(index-1).Token.Type == symbol.Types.ListItemPrefix {
			if devlop.Development {
				devlop.Ok(event.Token.Tokenizer != nil, "expected `_tokenizer` on subtokens")
			}
			subevents = *event.Token.Tokenizer.Events
			otherIndex = 0

			if otherIndex < len(subevents) && subevents[otherIndex].Token.Type == symbol.Types.LineEndingBlank {
				otherIndex += 2
			}

			if otherIndex < len(subevents) && subevents[otherIndex].Token.Type == symbol.Types.Content {
				for otherIndex++; otherIndex < len(subevents); otherIndex++ {
					if subevents[otherIndex].Token.Type == symbol.Types.Content {
						break
					}

					if subevents[otherIndex].Token.Type == symbol.Types.ChunkText {
						subevents[otherIndex].Token.IsInFirstContentOfListItem = true
						otherIndex++
					}
				}
			}
		}

		if event.Kind == "enter" {
			// Enter.
			if event.Token.ContentType != "" {
				for k, v := range subcontent(events, index) {
					jumps[k] = v
				}
				to, found := jumps[index]
				more = true
				if !found {
					// `index = jumps[index]` is undefined when the subcontent gave no jump from this event (its
					// tokens outnumber the breaks found in their events), and `++index < events.length` is then
					// false (NaN is below nothing): the loop ends here.
					break
				}
				index = to
			}
		} else if event.Token.Container {
			// Exit.
			otherIndex = index
			lineIndex = 0

			for otherIndex != 0 {
				otherIndex--
				otherEvent = events.Get(otherIndex)

				if otherEvent.Token.Type == symbol.Types.LineEnding || otherEvent.Token.Type == symbol.Types.LineEndingBlank {
					if otherEvent.Kind == "enter" {
						if lineIndex != 0 {
							events.Get(lineIndex).Token.Type = symbol.Types.LineEndingBlank
						}

						otherEvent.Token.Type = symbol.Types.LineEnding
						lineIndex = otherIndex
					}
				} else if otherEvent.Token.Type == symbol.Types.LinePrefix || otherEvent.Token.Type == symbol.Types.ListItemIndent {
					// Move past.
				} else {
					break
				}
			}

			if lineIndex != 0 {
				// Fix position.
				event.Token.End = events.Get(lineIndex).Token.Start

				// Switch container exit w/ line endings.
				parameters = events.Slice(lineIndex, index)
				parameters = append([]*Event{event}, parameters...)
				events.Splice(lineIndex, index-lineIndex+1, parameters)
			}
		}
	}

	// The changes to the `events` buffer must be copied back into the eventsArray
	rest := events.Slice(0)
	micromarkutilchunked.Splice(eventsArray, 0, math.MaxInt, &rest)
	return !more
}

// subcontent tokenizes the embedded tokens of the token the event at eventIndex enters, and returns the gaps: for the
// index of each event it put in, the index of its last one.
func subcontent(events *SpliceBuffer[*Event], eventIndex int) map[int]int {
	token := events.Get(eventIndex).Token
	context := events.Get(eventIndex).Context
	startPosition := eventIndex - 1
	var startPositions []int
	if devlop.Development {
		devlop.Ok(token.ContentType != "", "expected `contentType` on subtokens")
	}

	tokenizer := token.Tokenizer

	if tokenizer == nil {
		tokenizer = create(context, token.ContentType)(&token.Start)

		if token.ContentTypeTextTrailing {
			tokenizer.ContentTypeTextTrailing = true
		}
	}

	// The original holds the array itself, which the writes below add to (and which tokenizer.events, set to a new
	// array afterwards, no longer is): the port holds the pointer, and reads the events once the writes are done.
	childEventsRef := tokenizer.Events
	var jumps [][2]int
	gaps := map[int]int{}
	var stream []micromarkutiltypes.Chunk
	var previous *Token
	index := -1
	current := token
	adjust := 0
	start := 0
	breaks := []int{start}

	// Loop forward through the linked tokens to pass them in order to the subtokenizer.
	for current != nil {
		// Find the position of the event for this token.
		for {
			startPosition++
			if events.Get(startPosition).Token == current {
				break
			}
		}

		if devlop.Development {
			devlop.Ok(previous == nil || current.Previous == previous, "expected previous to match")
			devlop.Ok(previous == nil || previous.Next == current, "expected next to match")
		}

		startPositions = append(startPositions, startPosition)

		if current.Tokenizer == nil {
			stream = context.SliceStream(current)

			if current.Next == nil {
				stream = append(stream, micromarkutiltypes.CodeChunk(symbol.Codes.Eof))
			}

			if previous != nil {
				tokenizer.DefineSkip(current.Start)
			}

			if current.IsInFirstContentOfListItem {
				tokenizer.GfmTasklistFirstContentOfListItem = true
			}

			tokenizer.Write(stream)

			if current.IsInFirstContentOfListItem {
				tokenizer.GfmTasklistFirstContentOfListItem = false
			}
		}

		// Unravel the next token.
		previous = current
		current = current.Next
	}

	// Now, loop back through all events (and linked tokens), to figure out which parts belong where.
	childEvents := *childEventsRef
	current = token

	for index++; index < len(childEvents); index++ {
		if
		// Find a void token that includes a break.
		childEvents[index].Kind == "exit" &&
			previousEvent(childEvents, index).Kind == "enter" &&
			childEvents[index].Token.Type == childEvents[index-1].Token.Type &&
			childEvents[index].Token.Start.Line != childEvents[index].Token.End.Line {
			if devlop.Development {
				devlop.Ok(current != nil, "expected a current token")
			}
			start = index + 1
			breaks = append(breaks, start)
			if current == nil {
				// More breaks than tokens: `current._tokenizer = undefined` of the token after the last one.
				panic(&TypeError{Message: "Cannot set properties of undefined (setting '_tokenizer')"})
			}
			// Help GC.
			current.Tokenizer = nil
			current.Previous = nil
			current = current.Next
		}
	}

	// Help GC.
	tokenizer.Events = &[]*Event{}

	// If there’s one more token (which is the cases for lines that end in an EOF), that’s perfect: the last point we
	// found starts it. If there isn’t then make sure any remaining content is added to it.
	if current != nil {
		// Help GC.
		current.Tokenizer = nil
		current.Previous = nil
		if devlop.Development {
			devlop.Ok(current.Next == nil, "expected no next token")
		}
	} else {
		breaks = breaks[:len(breaks)-1]
	}

	// Now splice the events from the subtokenizer into the current events, moving back to front so that splice indices
	// aren’t affected.
	index = len(breaks)

	for index != 0 {
		index--
		end := len(childEvents)
		if index+1 < len(breaks) {
			end = breaks[index+1]
		}
		slice := append([]*Event(nil), childEvents[breaks[index]:end]...)
		if len(startPositions) == 0 && devlop.Development {
			devlop.Ok(false, "expected a start position when splicing")
		}
		start := startPositions[len(startPositions)-1]
		startPositions = startPositions[:len(startPositions)-1]
		jumps = append(jumps, [2]int{start, start + len(slice) - 1})
		events.Splice(start, 2, slice)
	}

	for i, j := 0, len(jumps)-1; i < j; i, j = i+1, j-1 {
		jumps[i], jumps[j] = jumps[j], jumps[i]
	}
	index = -1

	for index++; index < len(jumps); index++ {
		gaps[adjust+jumps[index][0]] = adjust + jumps[index][1]
		adjust += jumps[index][1] - jumps[index][0] - 1
	}

	return gaps
}

// previousEvent is childEvents[index - 1], which JavaScript reads only once the event at index is an exit: an index of
// 0 reads undefined, whose [0] throws the TypeError.
func previousEvent(childEvents []*Event, index int) *Event {
	if index == 0 {
		panic(&TypeError{Message: "Cannot read properties of undefined (reading '0')"})
	}
	return childEvents[index-1]
}

// create is context.parser[contentType]: the creator of the tokenizers of that content type.
func create(context *micromarkutiltypes.TokenizeContext, contentType string) micromarkutiltypes.Create {
	var c micromarkutiltypes.Create
	switch contentType {
	case "content":
		c = context.Parser.Content
	case "document":
		c = context.Parser.Document
	case "flow":
		c = context.Parser.Flow
	case "string":
		c = context.Parser.String
	case "text":
		c = context.Parser.Text
	}
	if c == nil {
		panic(&TypeError{Message: "context.parser[token.contentType] is not a function"})
	}
	return c
}
