// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from mdast-util-from-markdown 2.0.3 (dev/lib/index.js, whose compiled
// form is lib/index.js).

// Package mdastutilfrommarkdown is a Go translation of the npm package mdast-util-from-markdown@2.0.3
// (https://github.com/syntax-tree/mdast-util-from-markdown): it turns markdown into a syntax tree, mdast, by parsing it
// with micromark and compiling micromark's events. The original copyright notice and MIT license are preserved in
// LICENSE.
//
//	tree := mdastutilfrommarkdown.FromMarkdown("## Hello, *World*!", nil)
//
// The tree is made of JavaScript values in npmgo's model, as the unist utilities take them (see unist-util-is): each
// node is an *Object whose keys are in the original's order, its children an *Array, a number a float64, the
// original's null nil. Markdown in bytes is FromMarkdownBytes.
//
// Extensions (Options.MdastExtensions) add handles, which get the compiler's context (CompileContext) and can change
// the tree and the context in any way the original's can: a node, the stack and a node's properties hold any values,
// and the compiler reads and writes them as the original's strict-mode code does, with V8's TypeError where it throws
// one. micromark's syntax extensions (Options.Extensions) change the events the compiler gets.
//
// The package's "development" export condition (dev/) asserts what it expects (devlop's ok), which the port does only
// when built with the npmgo_development tag (devlop.Development); the default one does not. Both read the tables of
// micromark-util-symbol when they run (the default build of the original has their values inlined), as npmgo's ports
// of micromark do.
package mdastutilfrommarkdown

import (
	"math/big"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsnum"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
	decodenamedcharacterreference "github.com/gav4you/npmgo/pkgs/decode-named-character-reference"
	"github.com/gav4you/npmgo/pkgs/devlop"
	mdastutiltostring "github.com/gav4you/npmgo/pkgs/mdast-util-to-string"
	"github.com/gav4you/npmgo/pkgs/micromark"
	micromarkutildecodenumericcharacterreference "github.com/gav4you/npmgo/pkgs/micromark-util-decode-numeric-character-reference"
	micromarkutildecodestring "github.com/gav4you/npmgo/pkgs/micromark-util-decode-string"
	micromarkutilnormalizeidentifier "github.com/gav4you/npmgo/pkgs/micromark-util-normalize-identifier"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
	unistutilstringifyposition "github.com/gav4you/npmgo/pkgs/unist-util-stringify-position"
)

// MaxDepth is the depth of nested Extensions lists at which FromMarkdown panics with a *RangeError, V8's "Maximum call
// stack size exceeded": the original configures a list in a list by a nested call, so a list that holds itself never
// returns. The text of a node that Resume serializes has mdast-util-to-string's bounds (its MaxDepth, and its MaxLength
// for a list's elements, with V8's "Invalid array length").
const MaxDepth = 25000

// FromMarkdown turns markdown into a syntax tree (the original's fromMarkdown(value, options)): micromark parses value
// with options' syntax extensions, and the compiler, made first with options' mdast extensions, turns the events into
// a tree of the type "root". options can be nil.
//
// The compiler only understands complete buffering, not streaming. Where the original throws, FromMarkdown panics with
// the same error: an *Error with the original's message (a token that is still open at the end of the document, or
// closed by another one, as an extension's handles can leave them), V8's *TypeError, or, in the development build, an
// *AssertionError; a panic of an extension's handle or transform passes through.
func FromMarkdown(value string, options *Options) *Object {
	return fromMarkdown(value, "", options)
}

// FromMarkdownBytes turns markdown in bytes into a syntax tree (the original's fromMarkdown(value, encoding, options)
// for a Uint8Array). encoding is "" for undefined, which is UTF-8, the only encoding supported (see micromark's
// Preprocessor). options can be nil.
func FromMarkdownBytes(value []byte, encoding string, options *Options) *Object {
	return fromMarkdown(value, encoding, options)
}

// fromMarkdown is `compiler(options)(postprocess(parse(options).document().write(preprocess()(value, encoding,
// true))))`: the compiler is made first, as the original makes it.
func fromMarkdown(value any, encoding string, options *Options) *Object {
	var parseOptions *ParseOptions
	var extensions []MdastExtension
	if options != nil {
		parseOptions = &options.ParseOptions
		extensions = options.MdastExtensions
	}
	compile := compiler(extensions)
	return compile(micromark.Postprocess(micromark.Parse(parseOptions).Document(nil).Write(
		micromark.Preprocess()(value, encoding, true))))
}

// compiler makes a compiler with the extensions: the compile function, which turns micromark events into an mdast tree.
// Note this compiler only understand complete buffering, not streaming.
func compiler(extensions []MdastExtension) func(events *[]*Event) *Object {
	config := &Config{
		Transforms:     []Transform{},
		CanContainEols: []string{"emphasis", "fragment", "heading", "paragraph", "strong"},
		Enter: Handles{
			"autolink":                    opener(link, nil),
			"autolinkProtocol":            onenterdata,
			"autolinkEmail":               onenterdata,
			"atxHeading":                  opener(heading, nil),
			"blockQuote":                  opener(blockQuote, nil),
			"characterEscape":             onenterdata,
			"characterReference":          onenterdata,
			"codeFenced":                  opener(codeFlow, nil),
			"codeFencedFenceInfo":         buffer,
			"codeFencedFenceMeta":         buffer,
			"codeIndented":                opener(codeFlow, buffer),
			"codeText":                    opener(codeText, buffer),
			"codeTextData":                onenterdata,
			"data":                        onenterdata,
			"codeFlowValue":               onenterdata,
			"definition":                  opener(definition, nil),
			"definitionDestinationString": buffer,
			"definitionLabelString":       buffer,
			"definitionTitleString":       buffer,
			"emphasis":                    opener(emphasis, nil),
			"hardBreakEscape":             opener(hardBreak, nil),
			"hardBreakTrailing":           opener(hardBreak, nil),
			"htmlFlow":                    opener(html, buffer),
			"htmlFlowData":                onenterdata,
			"htmlText":                    opener(html, buffer),
			"htmlTextData":                onenterdata,
			"image":                       opener(image, nil),
			"label":                       buffer,
			"link":                        opener(link, nil),
			"listItem":                    opener(listItem, nil),
			"listItemValue":               onenterlistitemvalue,
			"listOrdered":                 opener(list, onenterlistordered),
			"listUnordered":               opener(list, nil),
			"paragraph":                   opener(paragraph, nil),
			"reference":                   onenterreference,
			"referenceString":             buffer,
			"resourceDestinationString":   buffer,
			"resourceTitleString":         buffer,
			"setextHeading":               opener(heading, nil),
			"strong":                      opener(strong, nil),
			"thematicBreak":               opener(thematicBreak, nil),
		},
	}
	config.Exit = Handles{
		"atxHeading":                          closer(nil),
		"atxHeadingSequence":                  onexitatxheadingsequence,
		"autolink":                            closer(nil),
		"autolinkEmail":                       onexitautolinkemail,
		"autolinkProtocol":                    onexitautolinkprotocol,
		"blockQuote":                          closer(nil),
		"characterEscapeValue":                onexitdata,
		"characterReferenceMarkerHexadecimal": onexitcharacterreferencemarker,
		"characterReferenceMarkerNumeric":     onexitcharacterreferencemarker,
		"characterReferenceValue":             onexitcharacterreferencevalue,
		"characterReference":                  onexitcharacterreference,
		"codeFenced":                          closer(onexitcodefenced),
		"codeFencedFence":                     onexitcodefencedfence,
		"codeFencedFenceInfo":                 onexitcodefencedfenceinfo,
		"codeFencedFenceMeta":                 onexitcodefencedfencemeta,
		"codeFlowValue":                       onexitdata,
		"codeIndented":                        closer(onexitcodeindented),
		"codeText":                            closer(onexitcodetext),
		"codeTextData":                        onexitdata,
		"data":                                onexitdata,
		"definition":                          closer(nil),
		"definitionDestinationString":         onexitdefinitiondestinationstring,
		"definitionLabelString":               onexitdefinitionlabelstring,
		"definitionTitleString":               onexitdefinitiontitlestring,
		"emphasis":                            closer(nil),
		"hardBreakEscape":                     closer(onexithardbreak),
		"hardBreakTrailing":                   closer(onexithardbreak),
		"htmlFlow":                            closer(onexithtmlflow),
		"htmlFlowData":                        onexitdata,
		"htmlText":                            closer(onexithtmltext),
		"htmlTextData":                        onexitdata,
		"image":                               closer(onexitimage),
		"label":                               onexitlabel,
		"labelText":                           onexitlabeltext,
		"lineEnding":                          onexitlineending(config),
		"link":                                closer(onexitlink),
		"listItem":                            closer(nil),
		"listOrdered":                         closer(nil),
		"listUnordered":                       closer(nil),
		"paragraph":                           closer(nil),
		"referenceString":                     onexitreferencestring,
		"resourceDestinationString":           onexitresourcedestinationstring,
		"resourceTitleString":                 onexitresourcetitlestring,
		"resource":                            onexitresource,
		"setextHeading":                       closer(onexitsetextheading),
		"setextHeadingLineSequence":           onexitsetextheadinglinesequence,
		"setextHeadingText":                   onexitsetextheadingtext,
		"strong":                              closer(nil),
		"thematicBreak":                       closer(nil),
	}

	configure(config, extensions, 1)

	data := jsvalue.NewObject()

	return func(events *[]*Event) *Object { return compile(config, data, events) }
}

// compile turns micromark events into an mdast tree.
func compile(config *Config, data *Object, events *[]*Event) *Object {
	tree := jsvalue.NewObject("type", "root", "children", jsvalue.NewArray())
	context := &CompileContext{
		Stack:          jsvalue.NewArray(tree),
		TokenStack:     &[]TokenTuple{},
		Config:         config,
		Data:           data,
		SliceSerialize: noSliceSerialize,
	}
	listStack := []int{}
	index := -1

	for index++; index < len(*events); index++ {
		// We preprocess lists to add `listItem` tokens, and to infer whether items the list itself are spread out.
		token := eventToken((*events)[index])
		if token.Type == symbol.Types.ListOrdered || token.Type == symbol.Types.ListUnordered {
			if (*events)[index].Kind == "enter" {
				listStack = append(listStack, index)
			} else {
				if len(listStack) == 0 {
					// listStack.pop() is undefined: prepareList(events, undefined, index) reads events[undefined][1].
					if devlop.Development {
						devlop.Ok(false, "expected list to be open")
					}
					panic(js.ReadError(Undefined{}, "1"))
				}
				tail := listStack[len(listStack)-1]
				listStack = listStack[:len(listStack)-1]
				index = prepareList(events, tail, index)
			}
		}
	}

	index = -1

	for index++; index < len(*events); index++ {
		event := (*events)[index]
		if event == nil {
			panic(js.ReadError(Undefined{}, "0"))
		}
		var handler Handles
		switch event.Kind {
		case "enter":
			handler = config.Enter
		case "exit":
			handler = config.Exit
		}
		typ := eventToken(event).Type
		if handler == nil {
			// own.call(undefined, type): hasOwnProperty of undefined (an event kind other than "enter" and "exit"
			// reads another property of the config, which the model leaves undefined).
			panic(js.TypeError("Cannot convert undefined or null to object"))
		}

		if handle, ok := handler[typ]; ok {
			if handle == nil {
				panic(js.ReadError(Undefined{}, "call"))
			}
			self := *context
			self.SliceSerialize = eventSliceSerialize(event)
			handle(&self, event.Token)
		}
	}

	// Handle tokens still being open.
	if len(*context.TokenStack) > 0 {
		tail := (*context.TokenStack)[len(*context.TokenStack)-1]
		handler := tail.OnError
		if handler == nil {
			handler = defaultOnError
		}
		handler(context, nil, tail.Token)
	}

	// Figure out `root` position.
	start := micromarkutiltypes.Point{Line: 1, Column: 1, Offset: 0}
	end := start
	if len(*events) > 0 {
		start = eventToken((*events)[0]).Start
		if len(*events) < 2 {
			panic(js.ReadError(Undefined{}, "1"))
		}
		end = eventToken((*events)[len(*events)-2]).End
	}
	tree.Set("position", jsvalue.NewObject("start", point(start), "end", point(end)))

	// Call transforms.
	for index = 0; ; index++ {
		if config.Transforms == nil {
			panic(js.ReadError(Undefined{}, "length"))
		}
		if index >= len(config.Transforms) {
			break
		}
		transform := config.Transforms[index]
		if transform == nil {
			panic(js.NotAFunction("config.transforms[index]"))
		}
		if result := transform(tree); result != nil {
			tree = result
		}
	}

	return tree
}

// eventToken is an event's token (`events[index][1]`), which the compiler reads the type of: for a hole in the events,
// or an event without a token, V8's TypeError.
func eventToken(event *Event) *Token {
	if event == nil {
		panic(js.ReadError(Undefined{}, "1"))
	}
	if event.Token == nil {
		panic(js.ReadError(Undefined{}, "type"))
	}
	return event.Token
}

// eventSliceSerialize is the sliceSerialize of an event's context (`events[index][2].sliceSerialize`): for an event
// without a context, V8's TypeError; a context without one gives undefined, which throws when a handle calls it.
func eventSliceSerialize(event *Event) func(token *Token, expandTabs bool) string {
	if event.Context == nil {
		panic(js.ReadError(Undefined{}, "sliceSerialize"))
	}
	if event.Context.SliceSerialize == nil {
		return noSliceSerialize
	}
	return event.Context.SliceSerialize
}

// noSliceSerialize is the SliceSerialize of a context that has none (the compiler's own, and one whose event's tokenizer
// has none): calling it throws the TypeError the original's handles get.
func noSliceSerialize(*Token, bool) string { panic(js.NotAFunction("this.sliceSerialize")) }

// sliceSerialize is the handles' `this.sliceSerialize(token)`: a nil SliceSerialize (one a handle set to undefined in
// its copy of the context before it called another handle) throws the TypeError too.
func sliceSerialize(self *CompileContext, token *Token) string {
	if self.SliceSerialize == nil {
		return noSliceSerialize(token, false)
	}
	return self.SliceSerialize(token, false)
}

// prepareList adds the list item tokens of the list whose events are from start to length (the index of its exit),
// and infers whether its items, and the list, are spread out; it returns the index of the list's exit after the
// tokens it added.
func prepareList(events *[]*Event, start, length int) int {
	index := start - 1
	containerBalance := -1
	listSpread := false
	var listItem *Token
	// The original's lineIndex and firstBlankLineIndex are undefined or an index, and tested for truth: -1 here for
	// undefined, and so truthy when above 0.
	lineIndex := -1
	firstBlankLineIndex := -1
	atMarker := false

	for index++; index <= length; index++ {
		event := (*events)[index]

		switch event.Token.Type {
		case symbol.Types.ListUnordered, symbol.Types.ListOrdered, symbol.Types.BlockQuote:
			if event.Kind == "enter" {
				containerBalance++
			} else {
				containerBalance--
			}

			atMarker = false

		case symbol.Types.LineEndingBlank:
			if event.Kind == "enter" {
				if listItem != nil && !atMarker && containerBalance == 0 && firstBlankLineIndex <= 0 {
					firstBlankLineIndex = index
				}

				atMarker = false
			}

		case symbol.Types.LinePrefix, symbol.Types.ListItemValue, symbol.Types.ListItemMarker,
			symbol.Types.ListItemPrefix, symbol.Types.ListItemPrefixWhitespace:
			// Empty.

		default:
			atMarker = false
		}

		if (containerBalance == 0 && event.Kind == "enter" && event.Token.Type == symbol.Types.ListItemPrefix) ||
			(containerBalance == -1 && event.Kind == "exit" &&
				(event.Token.Type == symbol.Types.ListUnordered || event.Token.Type == symbol.Types.ListOrdered)) {
			if listItem != nil {
				tailIndex := index
				lineIndex = -1

				// while (tailIndex--)
				for tailIndex != 0 {
					tailIndex--
					tailEvent := (*events)[tailIndex]

					if tailEvent.Token.Type == symbol.Types.LineEnding || tailEvent.Token.Type == symbol.Types.LineEndingBlank {
						if tailEvent.Kind == "exit" {
							continue
						}

						if lineIndex > 0 {
							(*events)[lineIndex].Token.Type = symbol.Types.LineEndingBlank
							listSpread = true
						}

						tailEvent.Token.Type = symbol.Types.LineEnding
						lineIndex = tailIndex
					} else if tailEvent.Token.Type == symbol.Types.LinePrefix ||
						tailEvent.Token.Type == symbol.Types.BlockQuotePrefix ||
						tailEvent.Token.Type == symbol.Types.BlockQuotePrefixWhitespace ||
						tailEvent.Token.Type == symbol.Types.BlockQuoteMarker ||
						tailEvent.Token.Type == symbol.Types.ListItemIndent {
						// Empty
					} else {
						break
					}
				}

				if firstBlankLineIndex > 0 && (lineIndex <= 0 || firstBlankLineIndex < lineIndex) {
					listItem.Spread = boolean(true)
				}

				// Fix position.
				at := index
				if lineIndex > 0 {
					listItem.End = (*events)[lineIndex].Token.Start
					at = lineIndex
				} else {
					listItem.End = event.Token.End
				}

				spliceEvents(events, at, &Event{Kind: "exit", Token: listItem, Context: event.Context})
				index++
				length++
			}

			// Create a new list item.
			if event.Token.Type == symbol.Types.ListItemPrefix {
				item := &Token{
					Type:   "listItem",
					Spread: boolean(false),
					Start:  event.Token.Start,
					// End is added in a second.
				}
				listItem = item
				spliceEvents(events, index, &Event{Kind: "enter", Token: item, Context: event.Context})
				index++
				length++
				firstBlankLineIndex = -1
				atMarker = true
			}
		}
	}

	(*events)[start].Token.Spread = boolean(listSpread)
	return length
}

// spliceEvents is events.splice(at, 0, event).
func spliceEvents(events *[]*Event, at int, event *Event) {
	*events = append(*events, nil)
	copy((*events)[at+1:], (*events)[at:])
	(*events)[at] = event
}

// opener creates an opener handle: it enters the node that create makes, and then calls and, when there is one.
func opener(create func(token *Token) *Object, and Handle) Handle {
	return func(self *CompileContext, token *Token) {
		self.Enter(create(token), token, nil)
		if and != nil {
			and(self, token)
		}
	}
}

// buffer is the handle of the original's buffer: it captures some of the output data.
func buffer(self *CompileContext, _ *Token) { self.Buffer() }

// Buffer captures some of the output data: it pushes a fragment onto the stack, which Resume takes off.
func (c *CompileContext) Buffer() {
	stack(c, "push").Push(jsvalue.NewObject("type", "fragment", "children", jsvalue.NewArray()))
}

// Enter enters a node: it adds node to the children of the node on top of the stack, pushes it onto the stack, pushes
// token onto the token stack with errorHandler (nil for none), and gives node a position that starts where token does
// (its end is undefined until Exit sets it).
func (c *CompileContext) Enter(node any, token *Token, errorHandler OnEnterError) {
	parent := top(c, 1)
	if devlop.Development {
		devlop.Ok(parent, "expected `parent`")
		devlop.Ok(has(parent, "children"), "expected `parent`")
	}
	siblings := get(parent, "children")
	push(siblings, "siblings.push", node)
	stack(c, "push").Push(node)
	tokenStack := c.TokenStack
	if tokenStack == nil {
		panic(js.ReadError(Undefined{}, "push"))
	}
	*tokenStack = append(*tokenStack, TokenTuple{Token: token, OnError: errorHandler})
	set(node, "position", jsvalue.NewObject("start", point(tokenStart(token)), "end", Undefined{}))
}

// closer creates a closer handle: it calls and, when there is one, and then exits.
func closer(and Handle) Handle {
	return func(self *CompileContext, token *Token) {
		if and != nil {
			and(self, token)
		}
		self.Exit(token, nil)
	}
}

// Exit exits a node: it pops the node off the stack and the token off the token stack, and sets the end of the node's
// position to where token ends. When the open token is of another type than token, onExitError is called with token and
// the open one, or, without one (nil), the open token's error handler, or the default one, which panics with an
// *Error; when no token is open, Exit panics with an *Error.
func (c *CompileContext) Exit(token *Token, onExitError OnExitError) {
	node := stack(c, "pop").Pop()
	if devlop.Development {
		devlop.Ok(node, "expected `node`")
	}
	tokenStack := c.TokenStack
	if tokenStack == nil {
		panic(js.ReadError(Undefined{}, "pop"))
	}

	if len(*tokenStack) == 0 {
		typ := tokenType(token)
		panic(&Error{Message: "Cannot close `" + typ + "` (" + stringifyToken(token) + "): it’s not open"})
	}
	open := (*tokenStack)[len(*tokenStack)-1]
	*tokenStack = (*tokenStack)[:len(*tokenStack)-1]
	if tokenType(open.Token) != tokenType(token) {
		if onExitError != nil {
			onExitError(c, token, open.Token)
		} else {
			handler := open.OnError
			if handler == nil {
				handler = defaultOnError
			}
			handler(c, token, open.Token)
		}
	}

	if devlop.Development {
		devlop.Ok(!js.Same(get(node, "type"), "fragment"), "unexpected fragment `exit`ed")
		devlop.Ok(get(node, "position"), "expected `position` to be defined")
	}
	position := get(node, "position")
	set(position, "end", point(tokenEnd(token)))
}

// Resume stops capturing and accesses the output data: it pops the node off the stack (the fragment that Buffer
// pushed) and returns its text, mdast-util-to-string's ToString of it (a string, unless the node has a value that is
// not one, which ToString returns as it is).
func (c *CompileContext) Resume() any {
	return mdastutiltostring.ToString(stack(c, "pop").Pop())
}

//
// Handlers.
//

func onenterlistordered(self *CompileContext, _ *Token) {
	setData(self, "expectingFirstListItemValue", true)
}

func onenterlistitemvalue(self *CompileContext, token *Token) {
	if js.Truthy(getData(self, "expectingFirstListItemValue")) {
		ancestor := top(self, 2)
		if devlop.Development {
			devlop.Ok(ancestor, "expected nodes on stack")
			devlop.Ok(js.Same(get(ancestor, "type"), "list"), "expected list on stack")
		}
		start := jsnum.ParseIntRadix(sliceSerialize(self, token), int(jsnum.ToInt32(symbol.Constants.NumericBaseDecimal)))
		set(ancestor, "start", start)
		setData(self, "expectingFirstListItemValue", Undefined{})
	}
}

func onexitcodefencedfenceinfo(self *CompileContext, _ *Token) {
	data := self.Resume()
	node := top(self, 1)
	assertType(node, "code", "expected code on stack")
	set(node, "lang", data)
}

func onexitcodefencedfencemeta(self *CompileContext, _ *Token) {
	data := self.Resume()
	node := top(self, 1)
	assertType(node, "code", "expected code on stack")
	set(node, "meta", data)
}

func onexitcodefencedfence(self *CompileContext, _ *Token) {
	// Exit if this is the closing fence.
	if js.Truthy(getData(self, "flowCodeInside")) {
		return
	}
	self.Buffer()
	setData(self, "flowCodeInside", true)
}

func onexitcodefenced(self *CompileContext, _ *Token) {
	data := self.Resume()
	node := top(self, 1)
	assertType(node, "code", "expected code on stack")

	set(node, "value", replace(data, `^(\r?\n|\r)|(\r?\n|\r)$`, trimLineEndings))
	setData(self, "flowCodeInside", Undefined{})
}

func onexitcodeindented(self *CompileContext, _ *Token) {
	data := self.Resume()
	node := top(self, 1)
	assertType(node, "code", "expected code on stack")

	set(node, "value", replace(data, `(\r?\n|\r)$`, trimFinalLineEnding))
}

func onexitdefinitionlabelstring(self *CompileContext, token *Token) {
	label := self.Resume()
	node := top(self, 1)
	assertType(node, "definition", "expected definition on stack")

	set(node, "label", label)
	set(node, "identifier", identifier(sliceSerialize(self, token)))
}

func onexitdefinitiontitlestring(self *CompileContext, _ *Token) {
	data := self.Resume()
	node := top(self, 1)
	assertType(node, "definition", "expected definition on stack")

	set(node, "title", data)
}

func onexitdefinitiondestinationstring(self *CompileContext, _ *Token) {
	data := self.Resume()
	node := top(self, 1)
	assertType(node, "definition", "expected definition on stack")

	set(node, "url", data)
}

func onexitatxheadingsequence(self *CompileContext, token *Token) {
	node := top(self, 1)
	assertType(node, "heading", "expected heading on stack")

	if !js.Truthy(get(node, "depth")) {
		depth := jsvalue.Len16(sliceSerialize(self, token))

		if devlop.Development {
			devlop.Ok(depth >= 1 && depth <= 6, "expected `depth` between `1` and `6`")
		}

		set(node, "depth", float64(depth))
	}
}

func onexitsetextheadingtext(self *CompileContext, _ *Token) {
	setData(self, "setextHeadingSlurpLineEnding", true)
}

func onexitsetextheadinglinesequence(self *CompileContext, token *Token) {
	node := top(self, 1)
	assertType(node, "heading", "expected heading on stack")

	depth := 2.0
	if s := sliceSerialize(self, token); s != "" {
		// codePointAt(0): the first code point (a lone surrogate, which a Go string cannot hold, is no `=` either).
		r, _ := utf8.DecodeRuneInString(s)
		if micromarkutiltypes.Num(float64(r)) == symbol.Codes.EqualsTo {
			depth = 1
		}
	}
	set(node, "depth", depth)
}

func onexitsetextheading(self *CompileContext, _ *Token) {
	setData(self, "setextHeadingSlurpLineEnding", Undefined{})
}

func onenterdata(self *CompileContext, token *Token) {
	node := top(self, 1)
	if devlop.Development {
		devlop.Ok(node, "expected node on stack")
		devlop.Ok(has(node, "children"), "expected parent on stack")
	}
	siblings := get(node, "children")

	tail := last(siblings)

	if !js.Truthy(tail) || !js.Same(get(tail, "type"), "text") {
		// Add a new text node.
		tail = text()
		set(tail, "position", jsvalue.NewObject("start", point(tokenStart(token)), "end", Undefined{}))
		push(siblings, "siblings.push", tail)
	}

	stack(self, "push").Push(tail)
}

func onexitdata(self *CompileContext, token *Token) {
	tail := stack(self, "pop").Pop()
	if devlop.Development {
		devlop.Ok(tail, "expected a `node` to be on the stack")
		devlop.Ok(has(tail, "value"), "expected a `literal` to be on the stack")
		devlop.Ok(get(tail, "position"), "expected `node` to have an open position")
	}
	value := get(tail, "value")
	set(tail, "value", jsop.Add(value, sliceSerialize(self, token)))
	position := get(tail, "position")
	set(position, "end", point(tokenEnd(token)))
}

// onexitlineending is the handle of line endings, which reads the compiler's config.
func onexitlineending(config *Config) Handle {
	return func(self *CompileContext, token *Token) {
		context := top(self, 1)
		if devlop.Development {
			devlop.Ok(context, "expected `node`")
		}

		// If we’re at a hard break, include the line ending in there.
		if js.Truthy(getData(self, "atHardBreak")) {
			if devlop.Development {
				devlop.Ok(has(context, "children"), "expected `parent`")
			}
			children := get(context, "children")
			tail := get(children, jsop.Key(minusOne(get(get(context, "children"), "length"))))
			if devlop.Development {
				devlop.Ok(get(tail, "position"), "expected tail to have a starting position")
			}
			position := get(tail, "position")
			set(position, "end", point(tokenEnd(token)))
			setData(self, "atHardBreak", Undefined{})
			return
		}

		if !js.Truthy(getData(self, "setextHeadingSlurpLineEnding")) {
			if config.CanContainEols == nil {
				panic(js.ReadError(Undefined{}, "includes"))
			}
			typ := get(context, "type")
			for _, eol := range config.CanContainEols {
				if s, ok := typ.(string); ok && s == eol {
					onenterdata(self, token)
					onexitdata(self, token)
					break
				}
			}
		}
	}
}

func onexithardbreak(self *CompileContext, _ *Token) {
	setData(self, "atHardBreak", true)
}

func onexithtmlflow(self *CompileContext, _ *Token) {
	data := self.Resume()
	node := top(self, 1)
	assertType(node, "html", "expected html on stack")

	set(node, "value", data)
}

func onexithtmltext(self *CompileContext, _ *Token) {
	data := self.Resume()
	node := top(self, 1)
	assertType(node, "html", "expected html on stack")

	set(node, "value", data)
}

func onexitcodetext(self *CompileContext, _ *Token) {
	data := self.Resume()
	node := top(self, 1)
	assertType(node, "inlineCode", "expected inline code on stack")

	set(node, "value", data)
}

func onexitlink(self *CompileContext, _ *Token) {
	node := top(self, 1)
	assertType(node, "link", "expected link on stack")
	exitReference(self, node)
}

func onexitimage(self *CompileContext, _ *Token) {
	node := top(self, 1)
	assertType(node, "image", "expected image on stack")
	exitReference(self, node)
}

// exitReference is what onexitlink and onexitimage do once they have the node: there are also `identifier` and `label`
// fields on a link or an image node, which are used or cleaned here.
func exitReference(self *CompileContext, node any) {
	if js.Truthy(getData(self, "inReference")) {
		referenceType := getData(self, "referenceType")
		if !js.Truthy(referenceType) {
			referenceType = "shortcut"
		}

		set(node, "type", jsop.Add(get(node, "type"), "Reference"))
		set(node, "referenceType", referenceType)
		del(node, "url")
		del(node, "title")
	} else {
		del(node, "identifier")
		del(node, "label")
	}

	setData(self, "referenceType", Undefined{})
}

func onexitlabeltext(self *CompileContext, token *Token) {
	s := sliceSerialize(self, token)
	ancestor := top(self, 2)
	if devlop.Development {
		devlop.Ok(ancestor, "expected ancestor on stack")
		devlop.Ok(isType(ancestor, "image") || isType(ancestor, "link"), "expected image or link on stack")
	}

	set(ancestor, "label", micromarkutildecodestring.DecodeString(s))
	set(ancestor, "identifier", identifier(s))
}

func onexitlabel(self *CompileContext, _ *Token) {
	fragment := top(self, 1)
	if devlop.Development {
		devlop.Ok(fragment, "expected node on stack")
		devlop.Ok(js.Same(get(fragment, "type"), "fragment"), "expected fragment on stack")
	}
	value := self.Resume()
	node := top(self, 1)
	if devlop.Development {
		devlop.Ok(node, "expected node on stack")
		devlop.Ok(isType(node, "image") || isType(node, "link"), "expected image or link on stack")
	}

	// Assume a reference.
	setData(self, "inReference", true)

	if js.Same(get(node, "type"), "link") {
		children := get(fragment, "children")
		set(node, "children", children)
	} else {
		set(node, "alt", value)
	}
}

func onexitresourcedestinationstring(self *CompileContext, _ *Token) {
	data := self.Resume()
	node := top(self, 1)
	if devlop.Development {
		devlop.Ok(node, "expected node on stack")
		devlop.Ok(isType(node, "image") || isType(node, "link"), "expected image or link on stack")
	}
	set(node, "url", data)
}

func onexitresourcetitlestring(self *CompileContext, _ *Token) {
	data := self.Resume()
	node := top(self, 1)
	if devlop.Development {
		devlop.Ok(node, "expected node on stack")
		devlop.Ok(isType(node, "image") || isType(node, "link"), "expected image or link on stack")
	}
	set(node, "title", data)
}

func onexitresource(self *CompileContext, _ *Token) {
	setData(self, "inReference", Undefined{})
}

func onenterreference(self *CompileContext, _ *Token) {
	setData(self, "referenceType", "collapsed")
}

func onexitreferencestring(self *CompileContext, token *Token) {
	label := self.Resume()
	node := top(self, 1)
	if devlop.Development {
		devlop.Ok(node, "expected node on stack")
		devlop.Ok(isType(node, "image") || isType(node, "link"),
			"expected image reference or link reference on stack")
	}

	set(node, "label", label)
	set(node, "identifier", identifier(sliceSerialize(self, token)))
	setData(self, "referenceType", "full")
}

func onexitcharacterreferencemarker(self *CompileContext, token *Token) {
	if devlop.Development {
		typ := tokenType(token)
		devlop.Ok(typ == "characterReferenceMarkerNumeric" || typ == "characterReferenceMarkerHexadecimal")
	}
	setData(self, "characterReferenceType", tokenType(token))
}

func onexitcharacterreferencevalue(self *CompileContext, token *Token) {
	data := sliceSerialize(self, token)
	typ := getData(self, "characterReferenceType")
	var value any

	if js.Truthy(typ) {
		base := symbol.Constants.NumericBaseHexadecimal
		if js.Same(typ, symbol.Types.CharacterReferenceMarkerNumeric) {
			base = symbol.Constants.NumericBaseDecimal
		}
		value = micromarkutildecodenumericcharacterreference.DecodeNumericCharacterReference(data, base)
		setData(self, "characterReferenceType", Undefined{})
	} else {
		result, ok := decodenamedcharacterreference.DecodeNamedCharacterReference(data)
		if devlop.Development {
			devlop.Ok(ok, "expected reference to decode")
		}
		if ok {
			value = result
		} else {
			value = false
		}
	}

	tail := top(self, 1)
	if devlop.Development {
		devlop.Ok(tail, "expected `node`")
		devlop.Ok(has(tail, "value"), "expected `node.value`")
	}
	set(tail, "value", jsop.Add(get(tail, "value"), value))
}

func onexitcharacterreference(self *CompileContext, token *Token) {
	tail := stack(self, "pop").Pop()
	if devlop.Development {
		devlop.Ok(tail, "expected `node`")
		devlop.Ok(get(tail, "position"), "expected `node.position`")
	}
	position := get(tail, "position")
	set(position, "end", point(tokenEnd(token)))
}

func onexitautolinkprotocol(self *CompileContext, token *Token) {
	onexitdata(self, token)
	node := top(self, 1)
	assertType(node, "link", "expected link on stack")

	set(node, "url", sliceSerialize(self, token))
}

func onexitautolinkemail(self *CompileContext, token *Token) {
	onexitdata(self, token)
	node := top(self, 1)
	assertType(node, "link", "expected link on stack")

	set(node, "url", "mailto:"+sliceSerialize(self, token))
}

//
// Creaters.
//

func blockQuote(*Token) *Object {
	return jsvalue.NewObject("type", "blockquote", "children", jsvalue.NewArray())
}

func codeFlow(*Token) *Object {
	return jsvalue.NewObject("type", "code", "lang", nil, "meta", nil, "value", "")
}

func codeText(*Token) *Object {
	return jsvalue.NewObject("type", "inlineCode", "value", "")
}

func definition(*Token) *Object {
	return jsvalue.NewObject("type", "definition", "identifier", "", "label", nil, "title", nil, "url", "")
}

func emphasis(*Token) *Object {
	return jsvalue.NewObject("type", "emphasis", "children", jsvalue.NewArray())
}

func heading(*Token) *Object {
	// depth is set later.
	return jsvalue.NewObject("type", "heading", "depth", 0.0, "children", jsvalue.NewArray())
}

func hardBreak(*Token) *Object {
	return jsvalue.NewObject("type", "break")
}

func html(*Token) *Object {
	return jsvalue.NewObject("type", "html", "value", "")
}

func image(*Token) *Object {
	return jsvalue.NewObject("type", "image", "title", nil, "url", "", "alt", nil)
}

func link(*Token) *Object {
	return jsvalue.NewObject("type", "link", "title", nil, "url", "", "children", jsvalue.NewArray())
}

func list(token *Token) *Object {
	return jsvalue.NewObject(
		"type", "list",
		"ordered", tokenType(token) == "listOrdered",
		"start", nil,
		"spread", tokenSpread(token),
		"children", jsvalue.NewArray(),
	)
}

func listItem(token *Token) *Object {
	spread := tokenSpread(token)
	return jsvalue.NewObject("type", "listItem", "spread", spread, "checked", nil, "children", jsvalue.NewArray())
}

func paragraph(*Token) *Object {
	return jsvalue.NewObject("type", "paragraph", "children", jsvalue.NewArray())
}

func strong(*Token) *Object {
	return jsvalue.NewObject("type", "strong", "children", jsvalue.NewArray())
}

func text() *Object {
	return jsvalue.NewObject("type", "text", "value", "")
}

func thematicBreak(*Token) *Object {
	return jsvalue.NewObject("type", "thematicBreak")
}

// point copies a point: `{line: d.line, column: d.column, offset: d.offset}`.
func point(d micromarkutiltypes.Point) *Object {
	return jsvalue.NewObject("line", float64(d.Line), "column", float64(d.Column), "offset", float64(d.Offset))
}

// configure adds the extensions to the configuration, in order, going into lists (depth counts the nested calls).
func configure(combined *Config, extensions []MdastExtension, depth int) {
	if depth > MaxDepth {
		panic(&RangeError{Message: "Maximum call stack size exceeded"})
	}
	for _, value := range extensions {
		switch x := value.(type) {
		case Extensions:
			configure(combined, x, depth+1)
		case *Extension:
			extension(combined, x)
		}
	}
}

// extension adds one extension to the configuration: its line ending types and transforms after the others, and its
// handles over the others of the same types.
func extension(combined *Config, extension *Extension) {
	if extension == nil {
		return
	}
	if extension.CanContainEols != nil {
		combined.CanContainEols = append(combined.CanContainEols, extension.CanContainEols...)
	}
	if extension.Transforms != nil {
		combined.Transforms = append(combined.Transforms, extension.Transforms...)
	}
	if extension.Enter != nil {
		for k, v := range extension.Enter {
			combined.Enter[k] = v
		}
	}
	if extension.Exit != nil {
		for k, v := range extension.Exit {
			combined.Exit[k] = v
		}
	}
}

// defaultOnError is the error handler of a token without one: it panics with an *Error.
func defaultOnError(_ *CompileContext, left, right *Token) {
	if left != nil {
		message := "Cannot close `" + left.Type + "` (" + stringifyToken(left) + "): a different token (`"
		message += tokenType(right) + "`, " + stringifyToken(right) + ") is open"
		panic(&Error{Message: message})
	}
	message := "Cannot close document, a token (`" + tokenType(right) + "`, " + stringifyToken(right) + ") is still open"
	panic(&Error{Message: message})
}

//
// The value model: what the original's code does to values that an extension can put anywhere.
//

// stack is this.stack, whose property key the caller reads: for an undefined stack, V8's TypeError.
func stack(c *CompileContext, key string) *Array {
	if c.Stack == nil {
		panic(js.ReadError(Undefined{}, key))
	}
	return c.Stack
}

// top is `this.stack[this.stack.length - n]`.
func top(c *CompileContext, n int) any {
	s := stack(c, "length")
	return s.At(s.Len() - n)
}

// getData is this.data[key]: for undefined data, V8's TypeError.
func getData(c *CompileContext, key string) any {
	if c.Data == nil {
		panic(js.ReadError(Undefined{}, key))
	}
	return c.Data.Get(key)
}

// setData is the assignment this.data[key] = value: for undefined data, V8's TypeError.
func setData(c *CompileContext, key string, value any) {
	if c.Data == nil {
		panic(js.SetError(Undefined{}, key))
	}
	c.Data.Put(key, value)
}

// get is v[key] (V8's TypeError for null and undefined).
func get(v any, key string) any {
	return jsop.Get(v, key)
}

// set is the assignment v[key] = value in the original's strict-mode code: an object's property is set; for null and
// undefined, and for a primitive (which strict mode does not let a property be created on), V8's TypeError. A host
// object with a Set method gets the assignment. Not modelled: the properties of an array, a function or a typed array,
// which the model does not hold (the assignment does nothing, as internal/js's Set does).
func set(v any, key string, value any) {
	switch x := v.(type) {
	case Undefined, nil:
		panic(js.SetError(v, key))
	case *Object:
		if x == nil {
			panic(js.SetError(nil, key))
		}
		x.Put(key, value)
		return
	case *big.Int:
		if x == nil {
			panic(js.SetError(nil, key))
		}
		panic(createError(v, key))
	case bool, string, jsvalue.Symbol:
		panic(createError(v, key))
	case interface{ Set(string, any) }:
		if jsvalue.IsNull(v) {
			panic(js.SetError(nil, key))
		}
		x.Set(key, value)
		return
	}
	if jsvalue.IsNumber(v) {
		panic(createError(v, key))
	}
	if jsvalue.IsNull(v) {
		panic(js.SetError(nil, key))
	}
}

// createError is V8's TypeError for creating a property on a primitive in strict mode.
func createError(v any, key string) *TypeError {
	return js.TypeError("Cannot create property '" + key + "' on " + js.TypeOf(v) + " '" + describe(v) + "'")
}

// describe is a primitive as V8 writes it in its TypeErrors: its string, but for a symbol whose description is longer
// than 128 UTF-16 code units, of which V8 writes the first 56 and the last 56 with "...<omitted>..." between them
// (Node v25.9.0; a string is written whole whatever its length). internal/js's Describe writes such a symbol whole.
func describe(v any) string {
	if symbol, ok := v.(jsvalue.Symbol); ok {
		if units := utf16.Encode([]rune(symbol.Description())); len(units) > 128 {
			return "Symbol(" + string(utf16.Decode(units[:56])) + "...<omitted>..." +
				string(utf16.Decode(units[len(units)-56:])) + ")"
		}
	}
	return jsvalue.String(v)
}

// has is `key in v` (internal/js's Has), with V8's TypeError for a value that is no object written as describe
// writes it.
func has(v any, key string) bool {
	if !js.IsObject(v) {
		panic(js.TypeError("Cannot use 'in' operator to search for '" + key + "' in " + describe(v)))
	}
	return js.Has(v, key)
}

// del is `delete v[key]` in strict mode: an object's own property is removed; for null and undefined, V8's TypeError;
// anything else has no such property to delete.
func del(v any, key string) {
	if jsvalue.IsNullish(v) {
		panic(js.TypeError("Cannot convert undefined or null to object"))
	}
	switch x := v.(type) {
	case *Object:
		x.Delete(key)
	case interface{ Delete(string) bool }:
		x.Delete(key)
	}
}

// push is the method call v.push(item), expr being its source text: Array.prototype.push on an *Array, and an object's
// own push function; the read of push throws V8's TypeError for null and undefined, and a value without a push
// function throws it too. A Go slice is an array nothing else holds: what is pushed onto it is lost, as the model
// cannot grow it in place.
func push(v any, expr string, item any) {
	if a, ok := v.(*Array); ok && a != nil {
		a.Push(item)
		return
	}
	if jsvalue.IsArray(v) {
		return
	}
	method := jsop.Get(v, "push")
	if !js.IsFunction(method) {
		panic(js.NotAFunction(expr))
	}
	jsop.Call(method, v, expr, item)
}

// last is `v[v.length - 1]`.
func last(v any) any {
	if a, ok := v.(*Array); ok && a != nil {
		return a.At(a.Len() - 1)
	}
	return jsop.Get(v, jsop.Key(minusOne(jsop.Get(v, "length"))))
}

// minusOne is `n - 1`: an object (a function too) is converted by its string form (internal/jsop's), a BigInt and a
// symbol throw V8's TypeError.
func minusOne(n any) float64 {
	switch x := n.(type) {
	case *big.Int:
		if x != nil {
			panic(js.TypeError("Cannot mix BigInt and other types, use explicit conversions"))
		}
	case jsvalue.Symbol:
		panic(js.TypeError("Cannot convert a Symbol value to a number"))
	}
	if js.IsObject(n) {
		return jsvalue.StringToNumber(jsop.Add("", n).(string)) - 1
	}
	return jsvalue.ToNumber(n) - 1
}

// replace is `data.replace(regex, "")` for data that Resume returned, the regular expression having source and the flag
// g: a string's replacement, which fn makes. Any other value has its replace property read, as the original reads it
// (null and undefined throw V8's TypeError there; a host object sees the read): a function there (an object's own, or
// what a host object gives) is called with a new regular expression and "", data being its this, and what it returns
// is the result; without one, V8's TypeError.
func replace(data any, source string, fn func(string) string) any {
	if s, ok := data.(string); ok {
		return fn(s)
	}
	method := get(data, "replace")
	if !js.IsFunction(method) {
		panic(js.NotAFunction("data.replace"))
	}
	return jsop.Call(method, data, "data.replace", &jsvalue.RegExp{Source: source, Flags: "g"}, "")
}

// trimLineEndings is `data.replace(/^(\r?\n|\r)|(\r?\n|\r)$/g, "")`: a line ending at the start, and then one at the
// end of what is after it, removed.
func trimLineEndings(s string) string {
	switch {
	case strings.HasPrefix(s, "\r\n"):
		s = s[2:]
	case strings.HasPrefix(s, "\n"), strings.HasPrefix(s, "\r"):
		s = s[1:]
	}
	return trimFinalLineEnding(s)
}

// trimFinalLineEnding is `data.replace(/(\r?\n|\r)$/g, "")`: a line ending at the end removed.
func trimFinalLineEnding(s string) string {
	switch {
	case strings.HasSuffix(s, "\r\n"):
		return s[:len(s)-2]
	case strings.HasSuffix(s, "\n"), strings.HasSuffix(s, "\r"):
		return s[:len(s)-1]
	}
	return s
}

// identifier is `normalizeIdentifier(value).toLowerCase()`.
func identifier(value string) string {
	return jsvalue.ToLowerCase(micromarkutilnormalizeidentifier.NormalizeIdentifier(value))
}

// isType is `node.type === typ` (V8's TypeError for null and undefined).
func isType(node any, typ string) bool {
	return js.Same(get(node, "type"), typ)
}

// assertType is the development build's `assert(node, 'expected node on stack')` and `assert(node.type === typ,
// message)`.
func assertType(node any, typ, message string) {
	if devlop.Development {
		devlop.Ok(node, "expected node on stack")
		devlop.Ok(isType(node, typ), message)
	}
}

// tokenType is token.type: for an undefined token, V8's TypeError.
func tokenType(token *Token) string {
	if token == nil {
		panic(js.ReadError(Undefined{}, "type"))
	}
	return token.Type
}

// tokenSpread is token._spread: a boolean, or undefined for a token the compiler has not prepared (not a list's or a
// list item's); for an undefined token, V8's TypeError.
func tokenSpread(token *Token) any {
	if token == nil {
		panic(js.ReadError(Undefined{}, "_spread"))
	}
	if token.Spread == nil {
		return Undefined{}
	}
	return *token.Spread
}

// boolean is a new *bool of b, for a token's Spread.
func boolean(b bool) *bool { return &b }

// tokenStart is token.start: for an undefined token, V8's TypeError.
func tokenStart(token *Token) micromarkutiltypes.Point {
	if token == nil {
		panic(js.ReadError(Undefined{}, "start"))
	}
	return token.Start
}

// tokenEnd is token.end: for an undefined token, V8's TypeError.
func tokenEnd(token *Token) micromarkutiltypes.Point {
	if token == nil {
		panic(js.ReadError(Undefined{}, "end"))
	}
	return token.End
}

// stringifyToken is `stringifyPosition({start: token.start, end: token.end})`.
func stringifyToken(token *Token) string {
	start, end := tokenStart(token), tokenEnd(token)
	return unistutilstringifyposition.StringifyPosition(jsvalue.NewObject(
		"start", jsvalue.NewObject("line", float64(start.Line), "column", float64(start.Column)),
		"end", jsvalue.NewObject("line", float64(end.Line), "column", float64(end.Column)),
	))
}
