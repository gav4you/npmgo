// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark 4.0.2 (dev/lib/initialize/text.js, whose compiled form is
// lib/initialize/text.js).

package micromark

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsnum"
	"github.com/gav4you/npmgo/internal/jsvalue"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// resolver is the original's `resolver` (resolveText in the default insideSpan): its ResolveAll merges adjacent data.
var resolver = &Construct{ResolveAll: createResolver(nil)}

// stringConstruct is the original's `string`: the initial construct of strings (character escapes and references,
// and data).
var stringConstruct = initializeFactory("string")

// textConstruct is the original's `text`: the initial construct of text (phrasing).
var textConstruct = initializeFactory("text")

// initializeFactory makes the initial construct of field ("string" or "text"). Each has a resolver of its own
// (createResolver makes a new one each time), as micromark-util-resolve-all tells resolvers apart by identity.
func initializeFactory(field string) *InitialConstruct {
	var extraResolver micromarkutiltypes.Resolver
	if field == "text" {
		extraResolver = resolveAllLineSuffixes
	}

	initializeText := func(self *TokenizeContext, effects *Effects) State {
		constructs := self.Parser.Constructs.Get(field)

		var start, notText, data, text State

		// atBreak reports whether the code is a break.
		atBreak := func(code Code) bool {
			if code == symbol.Codes.Eof {
				return true
			}

			list := recordAt(constructs, code)
			index := -1

			if jsvalue.Truthy(list) {
				// Always populated by defaults.
				assert(jsvalue.IsArray(list), "expected `disable.null` to be populated")

				for index++; index < listLength(list); index++ {
					item := listAt(list, index)
					construct, isConstruct := item.(*Construct)
					if !isConstruct || construct == nil {
						if value := nullishOf(item); jsvalue.IsNullish(value) {
							panic(js.ReadError(value, "previous"))
						}
						// A value that is not a construct has no previous.
						return true
					}
					if construct.Previous == nil || construct.Previous(self, self.Previous) {
						return true
					}
				}
			}

			return false
		}

		start = newState("start", func(code Code) State {
			if atBreak(code) {
				return text.Fn(code)
			}
			return notText.Fn(code)
		})

		notText = newState("notText", func(code Code) State {
			if code == symbol.Codes.Eof {
				effects.Consume(code)
				return nil
			}

			effects.Enter(symbol.Types.Data, nil)
			effects.Consume(code)
			return data
		})

		data = newState("data", func(code Code) State {
			if atBreak(code) {
				effects.Exit(symbol.Types.Data)
				return text.Fn(code)
			}

			// Data.
			effects.Consume(code)
			return data
		})

		text = effects.Attempt(constructs, start, notText)

		return start
	}

	return &InitialConstruct{
		ResolveAll: createResolver(extraResolver),
		Initialize: initializeText,
	}
}

// recordAt is record[code], of a record of constructs: a record that is not an object throws the TypeError (null or
// undefined), or has no such key (another primitive).
func recordAt(record any, code Code) any {
	key := jsnum.String(code.Value())
	if r, ok := record.(*Object); ok && r != nil {
		return r.Get(key)
	}
	if jsvalue.IsNullish(nullishOf(record)) {
		panic(js.ReadError(nullishOf(record), key))
	}
	return jsvalue.Undefined{}
}

// listLength is list.length, read each time as the original does: the length of an array or of a string (which Parse
// never puts there), and undefined (no elements) for anything else.
func listLength(list any) int {
	if s, ok := list.(string); ok {
		return jsvalue.Len16(s)
	}
	if jsvalue.IsArray(list) {
		if a, ok := list.(*jsvalue.Array); ok {
			return a.Len()
		}
		return len(jsvalue.Items(list))
	}
	return 0
}

// listAt is list[index] of an array (or of a string: one of its characters, which is not a construct).
func listAt(list any, index int) any {
	if s, ok := list.(string); ok {
		return s
	}
	if a, ok := list.(*jsvalue.Array); ok {
		return a.At(index)
	}
	return jsvalue.Items(list)[index]
}

// createResolver makes a resolver that merges adjacent data, and then calls extraResolver (when there is one). Each
// call makes a new resolver, as the original's does.
func createResolver(extraResolver micromarkutiltypes.Resolver) micromarkutiltypes.Resolver {
	// resolveAllText is the resolver.
	return func(events *[]*Event, context *TokenizeContext) *[]*Event {
		index := -1
		enter := -1 // undefined while -1

		// isData is `events[index] && events[index][1].type === types.data`.
		isData := func(index int) bool {
			return index < len(*events) && (*events)[index] != nil && (*events)[index].Token.Type == symbol.Types.Data
		}

		// A rather boring computation (to merge adjacent `data` events) which improves mm performance by 29%.
		for index++; index <= len(*events); index++ {
			if enter == -1 {
				if isData(index) {
					enter = index
					index++
				}
			} else if !isData(index) {
				// Don’t do anything if there is one data token.
				if index != enter+2 {
					(*events)[enter].Token.End = (*events)[index-1].Token.End
					spliceEvents(events, enter+2, index-enter-2)
					index = enter + 2
				}

				enter = -1
			}
		}

		if extraResolver != nil {
			return extraResolver(events, context)
		}
		return events
	}
}

// resolveAllLineSuffixes is a rather ugly set of instructions which again looks at chunks in the input stream. The
// reason to do this here is that it is *much* faster to parse in reverse. And that we can’t hook into `null` to split
// the line suffix before an EOF. To do: figure out if we can make this into a clean utility, or even in core. As it
// will be useful for GFMs literal autolink extension (and maybe even tables?)
func resolveAllLineSuffixes(events *[]*Event, context *TokenizeContext) *[]*Event {
	eventIndex := 0 // Skip first.

	for eventIndex++; eventIndex <= len(*events); eventIndex++ {
		if (eventIndex == len(*events) || (*events)[eventIndex].Token.Type == symbol.Types.LineEnding) &&
			(*events)[eventIndex-1].Token.Type == symbol.Types.Data {
			data := (*events)[eventIndex-1].Token
			chunks := context.SliceStream(data)
			index := len(chunks)
			bufferIndex := -1
			size := 0
			tabs := false

			// `while (index--)`, which leaves index at -1 when it goes through all chunks.
			for index--; index >= 0; index-- {
				chunk := chunks[index]

				if chunk.IsString {
					bufferIndex = len(chunk.Units)

					for bufferIndex-1 >= 0 && bufferIndex-1 < len(chunk.Units) &&
						chunk.Units[bufferIndex-1] == uint16(symbol.Codes.Space.Value()) {
						size++
						bufferIndex--
					}

					if bufferIndex != 0 {
						break
					}
					bufferIndex = -1
				} else if chunk.Code == symbol.Codes.HorizontalTab {
					// Number
					tabs = true
					size++
				} else if chunk.Code == symbol.Codes.VirtualSpace {
					// Empty
				} else {
					// Replacement character, exit.
					index++
					break
				}
			}

			// Allow final trailing whitespace.
			if context.ContentTypeTextTrailing && eventIndex == len(*events) {
				size = 0
			}

			if size != 0 {
				typ := symbol.Types.HardBreakTrailing
				if eventIndex == len(*events) || tabs || float64(size) < symbol.Constants.HardBreakPrefixSizeMin {
					typ = symbol.Types.LineSuffix
				}
				// `index ? bufferIndex : data.start._bufferIndex + bufferIndex`: an index of -1 is truthy.
				startBufferIndex := bufferIndex
				if index == 0 {
					startBufferIndex = data.Start.BufferIndex + bufferIndex
				}
				token := &Token{
					Type: typ,
					Start: Point{
						BufferIndex: startBufferIndex,
						Index:       data.Start.Index + index,
						Line:        data.End.Line,
						Column:      data.End.Column - size,
						Offset:      data.End.Offset - size,
					},
					End: data.End,
				}

				data.End = token.Start

				if data.Start.Offset == data.End.Offset {
					// Object.assign(data, token).
					data.Type = token.Type
					data.Start = token.Start
					data.End = token.End
				} else {
					spliceEvents(events, eventIndex, 0,
						&Event{Kind: "enter", Token: token, Context: context},
						&Event{Kind: "exit", Token: token, Context: context},
					)
					eventIndex += 2
				}
			}

			eventIndex++
		}
	}

	return events
}
