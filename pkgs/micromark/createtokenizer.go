// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark 4.0.2 (dev/lib/create-tokenizer.js, whose compiled form
// is lib/create-tokenizer.js).

package micromark

import (
	"math"
	"slices"
	"strings"
	"unicode/utf16"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsnum"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/nodeutil"
	"github.com/gav4you/npmgo/pkgs/debug"
	"github.com/gav4you/npmgo/pkgs/devlop"
	micromarkutilcharacter "github.com/gav4you/npmgo/pkgs/micromark-util-character"
	micromarkutilchunked "github.com/gav4you/npmgo/pkgs/micromark-util-chunked"
	micromarkutilresolveall "github.com/gav4you/npmgo/pkgs/micromark-util-resolve-all"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// mmDebug is the development build's debug('micromark'), which writes when DEBUG names micromark. The default build
// has no debug output.
var mmDebug = debug.New("micromark")

// debugEnabled reports whether the development build's debug lines are written.
func debugEnabled() bool { return devlop.Development && mmDebug.Enabled() }

// debugCode is a code as the original passes it to debug: a number, or null.
func debugCode(code Code) any {
	if code.IsNull() {
		return nil
	}
	return code.Value()
}

// debugPoint is a point as the original passes it to debug (for `%j`): an object with its keys in the original's
// order.
func debugPoint(p *Point) *nodeutil.Object {
	return &nodeutil.Object{Props: []nodeutil.Prop{
		{Key: "_bufferIndex", Value: float64(p.BufferIndex)},
		{Key: "_index", Value: float64(p.Index)},
		{Key: "line", Value: float64(p.Line)},
		{Key: "column", Value: float64(p.Column)},
		{Key: "offset", Value: float64(p.Offset)},
	}}
}

// info is the original's Info: where the events of an attempt start, and how to restore the state from before it.
type info struct {
	from    int
	restore func()
}

// returnHandle is the original's ReturnHandle: it handles a successful run.
type returnHandle func(construct *Construct, info *info)

// createTokenizer creates a tokenizer. Tokenizers deal with one type of data (e.g., containers, flow, text). The
// parser is the object dealing with it all. initialize works like other constructs, except that only its Initialize
// is used, which receives no ok or nok. from can be given to set the point before the first character (its Index and
// BufferIndex are not used), although when further lines are indented, they must be set with DefineSkip.
//
// The tokenizer's point is held by pointer, and so is its stack of open tokens, as the original holds objects: a
// restore makes the point the one stored before the attempt, which the tokenizer then moves on, as the original does.
func createTokenizer(parser *ParseContext, initialize *InitialConstruct, from *Point) *TokenizeContext {
	point := &Point{BufferIndex: -1, Index: 0, Line: 1, Column: 1, Offset: 0}
	if from != nil {
		// (from && from.line) || 1, and the same for the column; (from && from.offset) || 0.
		if from.Line != 0 {
			point.Line = from.Line
		}
		if from.Column != 0 {
			point.Column = from.Column
		}
		point.Offset = from.Offset
	}
	columnStart := map[int]int{}
	resolveAllConstructs := []*Construct{}
	chunks := []Chunk{}
	stack := &[]*Token{}
	consumed := true // true, or undefined (false)

	var (
		effects  *Effects
		context  *TokenizeContext
		state    State // undefined (nil) once the initializer is done
		expected Code  // the code expected to be consumed, to catch bugs

		write                   func(slice []Chunk) *[]*Event
		sliceSerialize          func(token *Token, expandTabs bool) string
		sliceStream             func(token *Token) []Chunk
		now                     func() Point
		defineSkip              func(value Point)
		mainLoop                func()
		goCode                  func(code Code)
		consume                 func(code Code)
		enter                   func(typ string, fields *Token) *Token
		exit                    func(typ string) *Token
		onsuccessfulconstruct   returnHandle
		onsuccessfulcheck       returnHandle
		constructFactory        func(onreturn returnHandle, interrupt bool) micromarkutiltypes.Attempt
		addResult               func(construct *Construct, from int)
		store                   func() *info
		accountForPotentialSkip func()
	)

	write = func(slice []Chunk) *[]*Event {
		chunks = *micromarkutilchunked.Push(&chunks, &slice)

		mainLoop()

		// Exit if we’re not done, resolve might change stuff.
		if n := len(chunks); n == 0 || chunks[n-1].IsString || chunks[n-1].Code != symbol.Codes.Eof {
			return &[]*Event{}
		}

		addResult(initialize, 0)

		// Otherwise, resolve, and exit.
		context.Events = micromarkutilresolveall.ResolveAll(resolveAllConstructs, context.Events, context)

		return context.Events
	}

	//
	// Tools.
	//

	sliceSerialize = func(token *Token, expandTabs bool) string {
		return serializeChunks(sliceStream(token), expandTabs)
	}

	sliceStream = func(token *Token) []Chunk {
		return sliceChunks(chunks, token)
	}

	now = func() Point {
		return *point
	}

	defineSkip = func(value Point) {
		columnStart[value.Line] = value.Column
		accountForPotentialSkip()
		if debugEnabled() {
			mmDebug.Print("position: define skip: `%j`", debugPoint(point))
		}
	}

	//
	// State management.
	//

	// mainLoop is the original's main: the main loop (note that Index and BufferIndex in the point are changed by
	// consume). Here is where we walk through the chunks, which either include strings of several characters, or
	// numerical character codes. The reason to do this in a loop instead of a call is so the stack can drain.
	mainLoop = func() {
		var chunkIndex int

		for point.Index < len(chunks) {
			chunk := chunks[point.Index]

			// If we’re in a buffer chunk, loop through it.
			if chunk.IsString {
				chunkIndex = point.Index

				if point.BufferIndex < 0 {
					point.BufferIndex = 0
				}

				for point.Index == chunkIndex && point.BufferIndex < len(chunk.Units) {
					goCode(micromarkutiltypes.Num(float64(chunk.Units[point.BufferIndex])))
				}
			} else {
				goCode(chunk.Code)
			}
		}
	}

	// goCode is the original's go: it deals with one code.
	goCode = func(code Code) {
		assert(consumed, "expected character to be consumed")
		consumed = false
		if debugEnabled() {
			var name any = nodeutil.Undefined{}
			if state != nil {
				name = state.Name
			}
			mmDebug.Print("main: passing `%s` to %s", debugCode(code), name)
		}
		expected = code
		assert(state != nil, "expected state")
		if state == nil {
			panic(js.NotAFunction("state"))
		}
		state = state.Fn(code)
	}

	consume = func(code Code) {
		assert(code == expected, "expected given code to equal expected code")

		if debugEnabled() {
			mmDebug.Print("consume: `%s`", debugCode(code))
		}

		assert(
			!consumed,
			"expected code to not have been consumed: this might be because `return x(code)` instead of `return x` was used",
		)
		if devlop.Development {
			// Evaluated only in the development build, as the original's default build has the call removed (reading
			// the last event can throw).
			var open bool
			if code.IsNull() {
				open = len(*context.Events) == 0 || lastEventKind(*context.Events) == "exit"
			} else {
				open = lastEventKind(*context.Events) == "enter"
			}
			devlop.Ok(open, "expected last token to be open")
		}

		if micromarkutilcharacter.MarkdownLineEnding(code) {
			point.Line++
			point.Column = 1
			if code == symbol.Codes.CarriageReturnLineFeed {
				point.Offset += 2
			} else {
				point.Offset++
			}
			accountForPotentialSkip()
			if debugEnabled() {
				mmDebug.Print("position: after eol: `%j`", debugPoint(point))
			}
		} else if code != symbol.Codes.VirtualSpace {
			point.Column++
			point.Offset++
		}

		// Not in a string chunk.
		if point.BufferIndex < 0 {
			point.Index++
		} else {
			point.BufferIndex++

			// At end of string chunk. (Points with a non-negative BufferIndex reference strings.)
			if point.BufferIndex == chunkLength(chunks, point.Index) {
				point.BufferIndex = -1
				point.Index++
			}
		}

		// Expose the previous character.
		context.Previous = code

		// Mark as consumed.
		consumed = true
	}

	enter = func(typ string, fields *Token) *Token {
		// Patch instead of assign required fields to help GC.
		token := fields
		if token == nil {
			token = &Token{}
		}
		token.Type = typ
		token.Start = now()

		// (The original also asserts that type is a string, which a Go string always is.)
		assert(len(typ) > 0, "expected non-empty string")
		if debugEnabled() {
			mmDebug.Print("enter: `%s`", typ)
		}

		*context.Events = append(*context.Events, &Event{Kind: "enter", Token: token, Context: context})

		*stack = append(*stack, token)

		return token
	}

	exit = func(typ string) *Token {
		// (The original also asserts that type is a string, which a Go string always is.)
		assert(len(typ) > 0, "expected non-empty string")

		var token *Token
		if n := len(*stack); n > 0 {
			token = (*stack)[n-1]
			*stack = (*stack)[:n-1]
		}
		assert(token != nil, "cannot close w/o open tokens")
		if token == nil {
			panic(js.SetError(jsvalue.Undefined{}, "end"))
		}
		token.End = now()

		assert(typ == token.Type, "expected exit token to match current token")

		assert(
			!(token.Start.Index == token.End.Index && token.Start.BufferIndex == token.End.BufferIndex),
			"expected non-empty token (`"+typ+"`)",
		)

		if debugEnabled() {
			mmDebug.Print("exit: `%s`", token.Type)
		}
		*context.Events = append(*context.Events, &Event{Kind: "exit", Token: token, Context: context})

		return token
	}

	// onsuccessfulconstruct uses results.
	onsuccessfulconstruct = func(construct *Construct, info *info) {
		addResult(construct, info.from)
	}

	// onsuccessfulcheck discards results.
	onsuccessfulcheck = func(_ *Construct, info *info) {
		info.restore()
	}

	// constructFactory is the factory of attempt, check and interrupt: interrupt is the original's fields
	// ({interrupt: true} for interrupt).
	constructFactory = func(onreturn returnHandle, interrupt bool) micromarkutiltypes.Attempt {
		// hook handles either an object mapping codes to constructs, a list of constructs, or a single construct.
		return func(constructs any, returnState, bogusState State) State {
			var listOfConstructs *jsvalue.Array
			var constructIndex int
			var currentConstruct *Construct
			var attemptInfo *info

			var handleMapOfConstructs func(record *Object) State
			var handleListOfConstructs func(list *jsvalue.Array) State
			var handleConstruct func(construct any) State
			var ok, nok State

			// handleMapOfConstructs handles a record of constructs, keyed by code.
			handleMapOfConstructs = func(record *Object) State {
				return newState("start", func(code Code) State {
					var left, all any = false, false
					if !code.IsNull() {
						left = record.Get(jsnum.String(code.Value()))
						all = record.Get("null")
					}
					list := []any{}
					// To do: add more extension tests.
					if jsvalue.IsArray(left) {
						list = append(list, jsvalue.Items(left)...)
					} else if jsvalue.Truthy(left) {
						list = append(list, left)
					}
					if jsvalue.IsArray(all) {
						list = append(list, jsvalue.Items(all)...)
					} else if jsvalue.Truthy(all) {
						list = append(list, all)
					}

					next := handleListOfConstructs(jsvalue.NewArray(list...))
					if next == nil {
						panic(js.NotAFunction("handleListOfConstructs(...)"))
					}
					return next.Fn(code)
				})
			}

			// handleListOfConstructs handles a list of constructs.
			handleListOfConstructs = func(list *jsvalue.Array) State {
				listOfConstructs = list
				constructIndex = 0

				if list.Len() == 0 {
					assert(bogusState != nil, "expected `bogusState` to be given")
					return bogusState
				}

				return handleConstruct(list.At(constructIndex))
			}

			// handleConstruct handles a single construct.
			handleConstruct = func(construct any) State {
				return newState("start", func(code Code) State {
					// To do: not needed to store if there is no bogus state, probably? Currently doesn’t work because
					// `inspect` in document does a check w/o a bogus, which doesn’t make sense. But it does seem to
					// help perf by not storing.
					attemptInfo = store()
					c, isConstruct := construct.(*Construct)
					if !isConstruct || c == nil {
						if value := nullishOf(construct); jsvalue.IsNullish(value) {
							panic(js.ReadError(value, "partial"))
						}
						// A value that is not a construct has no partial, name or tokenize: the original throws where
						// it calls tokenize (after the development build's assert).
						assertDisablePopulated(context)
						panic(js.ReadError(jsvalue.Undefined{}, "call"))
					}
					currentConstruct = c

					if !c.Partial {
						context.CurrentConstruct = c
					}

					// Always populated by defaults.
					assertDisablePopulated(context)

					if c.Name != "" && disableIncludes(context, c.Name, "context") {
						return nok.Fn(code)
					}

					if c.Tokenize == nil {
						panic(js.ReadError(jsvalue.Undefined{}, "call"))
					}
					// If we do have fields, create a context that reads the live context for all but its interrupt,
					// which is true. This allows a “live binding”, which is needed for `interrupt`.
					self := context
					if interrupt {
						self = context.WithInterrupt()
					}
					next := c.Tokenize(self, effects, ok, nok)
					if next == nil {
						panic(js.NotAFunction("construct.tokenize.call(...)"))
					}
					return next.Fn(code)
				})
			}

			ok = newState("ok", func(code Code) State {
				assert(code == expected, "expected code")
				consumed = true
				onreturn(currentConstruct, attemptInfo)
				return returnState
			})

			nok = newState("nok", func(code Code) State {
				assert(code == expected, "expected code")
				consumed = true
				attemptInfo.restore()

				constructIndex++
				if constructIndex < listOfConstructs.Len() {
					return handleConstruct(listOfConstructs.At(constructIndex))
				}

				return bogusState
			})

			switch c := constructs.(type) {
			case *Construct:
				if c != nil {
					// Looks like a construct.
					return handleListOfConstructs(jsvalue.NewArray(c))
				}
			case *Object:
				if c != nil {
					return handleMapOfConstructs(c)
				}
			case *jsvalue.Array:
				if c != nil {
					return handleListOfConstructs(c)
				}
			default:
				if jsvalue.IsArray(constructs) {
					return handleListOfConstructs(jsvalue.NewArray(jsvalue.Items(constructs)...))
				}
			}
			// 'tokenize' in constructs, of null, undefined or a primitive.
			panic(js.TypeError("Cannot use 'in' operator to search for 'tokenize' in " + js.Describe(nullishOf(constructs))))
		}
	}

	addResult = func(construct *Construct, from int) {
		if construct.ResolveAll != nil && !slices.Contains(resolveAllConstructs, construct) {
			resolveAllConstructs = append(resolveAllConstructs, construct)
		}

		if construct.Resolve != nil {
			// The original reads the events and their length before it calls the resolver.
			events := context.Events
			remove := len(*events) - from
			micromarkutilchunked.Splice(events, from, remove, construct.Resolve(sliceEvents(*events, from), context))
		}

		if construct.ResolveTo != nil {
			context.Events = construct.ResolveTo(context.Events, context)
		}

		if devlop.Development {
			events := *context.Events
			devlop.Ok(
				construct.Partial || len(events) == 0 || lastEventKind(events) == "exit",
				"expected last token to end",
			)
		}
	}

	// store stores state.
	store = func() *info {
		startPoint := new(Point)
		*startPoint = now()
		startPrevious := context.Previous
		startCurrentConstruct := context.CurrentConstruct
		startEventsIndex := len(*context.Events)
		startStack := &[]*Token{}
		*startStack = append(*startStack, *stack...)

		// restore restores state.
		restore := func() {
			point = startPoint
			context.Previous = startPrevious
			context.CurrentConstruct = startCurrentConstruct
			setEventsLength(context.Events, startEventsIndex)
			stack = startStack
			accountForPotentialSkip()
			if debugEnabled() {
				mmDebug.Print("position: restore: `%j`", debugPoint(point))
			}
		}

		return &info{from: startEventsIndex, restore: restore}
	}

	// accountForPotentialSkip moves the current point a bit forward in the line when it’s on a column skip.
	accountForPotentialSkip = func() {
		if column, ok := columnStart[point.Line]; ok && point.Column < 2 {
			point.Column = column
			point.Offset += column - 1
		}
	}

	// Tools used for tokenizing.
	effects = &Effects{
		Attempt:   constructFactory(onsuccessfulconstruct, false),
		Check:     constructFactory(onsuccessfulcheck, false),
		Consume:   consume,
		Enter:     enter,
		Exit:      exit,
		Interrupt: constructFactory(onsuccessfulcheck, true),
	}

	// State and tools for resolving and serializing.
	context = micromarkutiltypes.NewTokenizeContext()
	context.Code = symbol.Codes.Eof
	context.ContainerState = &ContainerState{}
	context.DefineSkip = defineSkip
	context.Events = &[]*Event{}
	context.Now = now
	context.Parser = parser
	context.Previous = symbol.Codes.Eof
	context.SliceSerialize = sliceSerialize
	context.SliceStream = sliceStream
	context.Write = write

	// The state function.
	if initialize.Initialize == nil {
		panic(js.ReadError(jsvalue.Undefined{}, "call"))
	}
	state = initialize.Initialize(context, effects)

	if initialize.ResolveAll != nil {
		resolveAllConstructs = append(resolveAllConstructs, initialize)
	}

	return context
}

// nullishOf is v as the original's value: a nil construct, record or list (a Go caller's, who has none) is undefined;
// nil itself is null, as in the model of JavaScript's values.
func nullishOf(v any) any {
	switch x := v.(type) {
	case *Construct:
		if x == nil {
			return jsvalue.Undefined{}
		}
	case *Object:
		if x == nil {
			return jsvalue.Undefined{}
		}
	case *jsvalue.Array:
		if x == nil {
			return jsvalue.Undefined{}
		}
	}
	return v
}

// disableNull is `context.parser.constructs.disable.null`, read as JavaScript reads it: of a disable that is not
// there (or is null), the TypeError; of one that is not a record, undefined.
func disableNull(context *TokenizeContext) any {
	return js.Get(context.Parser.Constructs.Get("disable"), "null")
}

// assertDisablePopulated is the development build's assert that `context.parser.constructs.disable.null` is populated
// (which defaults always do, with an array).
func assertDisablePopulated(context *TokenizeContext) {
	if devlop.Development {
		devlop.Ok(jsvalue.Truthy(disableNull(context)), "expected `disable.null` to be populated")
	}
}

// disableIncludes is `<object>.parser.constructs.disable.null.includes(name)`: whether the construct named name is
// turned off. The list is an array as Parse makes it; changed by hand, one that is not there throws the TypeError, a
// string includes the names it contains (String.prototype.includes), and another value has no includes (object is
// the original's name for the context where it is read, "context" or "this", which the TypeError shows).
func disableIncludes(context *TokenizeContext, name, object string) bool {
	list := disableNull(context)
	if jsvalue.IsNullish(list) {
		panic(js.ReadError(list, "includes"))
	}
	if s, ok := list.(string); ok {
		return strings.Contains(s, name)
	}
	if !jsvalue.IsArray(list) {
		panic(js.NotAFunction(object + ".parser.constructs.disable.null.includes"))
	}
	for _, item := range jsvalue.Items(list) {
		if jsvalue.SameValueZero(item, name) {
			return true
		}
	}
	return false
}

// lastEventKind is events[events.length - 1][0], which throws the TypeError when there is no such event.
func lastEventKind(events []*Event) string {
	if len(events) == 0 || events[len(events)-1] == nil {
		panic(js.ReadError(jsvalue.Undefined{}, "0"))
	}
	return events[len(events)-1].Kind
}

// setEventsLength is `events.length = n`: it removes the events from n on, or, when n is past the end, adds holes
// (nil events, which are undefined) up to it, as JavaScript does (Go's [:n] would bring back removed events).
func setEventsLength(events *[]*Event, n int) {
	if n <= len(*events) {
		clear((*events)[n:])
		*events = (*events)[:n]
		return
	}
	for len(*events) < n {
		*events = append(*events, nil)
	}
}

// chunkLength is chunks[index].length, which the original compares with a buffer index: a string chunk's length in
// UTF-16 code units, and -1 (undefined, equal to no buffer index) for a code chunk. A chunk that is null or not there
// throws the TypeError.
func chunkLength(chunks []Chunk, index int) int {
	if index < 0 || index >= len(chunks) {
		panic(js.ReadError(jsvalue.Undefined{}, "length"))
	}
	chunk := chunks[index]
	if chunk.IsString {
		return len(chunk.Units)
	}
	if chunk.Code.IsNull() {
		panic(js.ReadError(nil, "length"))
	}
	return -1
}

// stringChunkAt is chunks[index] for the original's chunks[index].slice(...), where the chunk must be a string: a
// chunk that is not there, null or a number throws the TypeError (expr is the callee's source text).
func stringChunkAt(chunks []Chunk, index int, expr string) []uint16 {
	if index < 0 || index >= len(chunks) {
		panic(js.ReadError(jsvalue.Undefined{}, "slice"))
	}
	chunk := chunks[index]
	if chunk.IsString {
		return chunk.Units
	}
	if chunk.Code.IsNull() {
		panic(js.ReadError(nil, "slice"))
	}
	panic(js.NotAFunction(expr + ".slice"))
}

// sliceChunks gets the chunks from a slice of chunks in the range of a token.
func sliceChunks(chunks []Chunk, token *Token) []Chunk {
	startIndex := token.Start.Index
	startBufferIndex := token.Start.BufferIndex
	endIndex := token.End.Index
	endBufferIndex := token.End.BufferIndex
	var view []Chunk

	if startIndex == endIndex {
		assert(endBufferIndex > -1, "expected non-negative end buffer index")
		assert(startBufferIndex > -1, "expected non-negative start buffer index")
		view = []Chunk{micromarkutiltypes.StringChunk(
			sliceUnits(stringChunkAt(chunks, startIndex, "chunks[startIndex]"), startBufferIndex, endBufferIndex),
		)}
	} else {
		view = sliceList(chunks, startIndex, endIndex)

		if startBufferIndex > -1 {
			if len(view) > 0 && view[0].IsString {
				head := view[0].Units
				view[0] = micromarkutiltypes.StringChunk(sliceUnits(head, startBufferIndex, len(head)))
			} else {
				assert(startBufferIndex == 0, "expected `startBufferIndex` to be `0`")
				if len(view) > 0 {
					view = view[1:]
				}
			}
		}

		if endBufferIndex > 0 {
			view = append(view, micromarkutiltypes.StringChunk(
				sliceUnits(stringChunkAt(chunks, endIndex, "chunks[endIndex]"), 0, endBufferIndex),
			))
		}
	}

	return view
}

// relativeIndex is the index that Array.prototype.slice and String.prototype.slice take i for, in a list of n:
// counted from the end when negative, and within 0 and n.
func relativeIndex(i, n int) int {
	if i < 0 {
		return max(n+i, 0)
	}
	return min(i, n)
}

// sliceList is list.slice(start, end): a new list.
func sliceList(list []Chunk, start, end int) []Chunk {
	from, to := relativeIndex(start, len(list)), relativeIndex(end, len(list))
	out := []Chunk{}
	if from < to {
		out = append(out, list[from:to]...)
	}
	return out
}

// sliceUnits is a string's slice(start, end), of its UTF-16 code units.
func sliceUnits(units []uint16, start, end int) []uint16 {
	from, to := relativeIndex(start, len(units)), relativeIndex(end, len(units))
	if from >= to {
		return []uint16{}
	}
	return units[from:to:to]
}

// serializeChunks gets the string value of a slice of chunks. Its UTF-16 code units become a Go string as
// unicode/utf16 decodes them: a lone surrogate (which no core construct leaves at a token's edge) becomes U+FFFD.
func serializeChunks(chunks []Chunk, expandTabs bool) string {
	index := -1
	result := []uint16{}
	atTab := false

	for index++; index < len(chunks); index++ {
		chunk := chunks[index]
		var value []uint16

		if chunk.IsString {
			value = chunk.Units
		} else {
			switch chunk.Code {
			case symbol.Codes.CarriageReturn:
				value = utf16.Encode([]rune(symbol.Values.Cr))
			case symbol.Codes.LineFeed:
				value = utf16.Encode([]rune(symbol.Values.Lf))
			case symbol.Codes.CarriageReturnLineFeed:
				value = utf16.Encode([]rune(symbol.Values.Cr + symbol.Values.Lf))
			case symbol.Codes.HorizontalTab:
				if expandTabs {
					value = utf16.Encode([]rune(symbol.Values.Space))
				} else {
					value = utf16.Encode([]rune(symbol.Values.Ht))
				}
			case symbol.Codes.VirtualSpace:
				if !expandTabs && atTab {
					continue
				}
				value = utf16.Encode([]rune(symbol.Values.Space))
			default:
				assert(!chunk.Code.IsNull(), "expected number")
				// Currently only replacement character. (String.fromCharCode(null) is "\0".)
				value = []uint16{toUint16(chunk.Code.Value())}
			}
		}

		atTab = !chunk.IsString && chunk.Code == symbol.Codes.HorizontalTab
		result = append(result, value...)
	}

	return string(utf16.Decode(result))
}

// toUint16 is ToUint16, which String.fromCharCode applies to its argument.
func toUint16(x float64) uint16 {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return 0
	}
	m := math.Mod(math.Trunc(x), 65536)
	if m < 0 {
		m += 65536
	}
	return uint16(m)
}
