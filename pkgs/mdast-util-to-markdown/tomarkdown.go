// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from mdast-util-to-markdown 2.1.2 (lib/index.js, lib/configure.js,
// lib/join.js, lib/unsafe.js, index.js).

// Package mdastutiltomarkdown is a Go translation of the npm package mdast-util-to-markdown@2.1.2
// (https://github.com/syntax-tree/mdast-util-to-markdown): it turns an mdast syntax tree into markdown. The original
// copyright notice and MIT license are preserved in LICENSE.
//
//	md := mdastutiltomarkdown.ToMarkdown(tree, nil) // "## Hello, *World*!\n"
//
// The tree is made of JavaScript values in npmgo's model, as the unist utilities and mdast-util-from-markdown's trees
// are (see unist-util-is): a node is an *Object (any value is taken: the original takes any), its children an *Array,
// a number a float64, null nil and undefined Undefined{}. The port makes the property reads, `in` checks and
// own-property checks of the tree's values that the original makes, in its order, and no others: a host object
// (internal/js's Getter and Haser, and zwitch's OwnPropertyHaser) sees each of them. What the original does with a
// value of a node that is not what mdast says (a number for a string, an object for a number, a symbol), the port
// does: it makes strings, numbers and comparisons of them as JavaScript makes them, and panics with V8's TypeError
// where the engine throws one.
//
// Handlers (Options.Handlers and the defaults, DefaultHandlers) serialize nodes by their type; they get the state of
// the serializer (State), whose functions they call and can replace, as the original's handlers get its state. Join
// functions decide how blocks are joined, and unsafe patterns (Unsafe) which characters are escaped where.
//
// Strings are UTF-16 code units to the original, which cuts astral characters in two in places; the port works on Go
// strings that hold such halves in a form of their own while it works (see strings.go), and the result has U+FFFD for
// each lone surrogate the original's result holds.
//
// The package has one build (index.js), which every export condition loads. Of its dependencies,
// micromark-util-classify-character and micromark-util-decode-string have a development build, which answers as their
// default one; their ports read micromark-util-symbol's tables when they run (see those packages).
package mdastutiltomarkdown

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/pkgs/zwitch"
)

// MaxDepth is the depth of nested calls at which ToMarkdown panics with a *RangeError, V8's "Maximum call stack size
// exceeded": of containerFlow and containerPhrasing, which serialize the children of a node by calls nested in the
// call for the node (so a tree that holds itself never returns), and of the configuration of extensions nested in
// extensions (an extension that holds itself never returns either). The original's recursion ends where V8's stack runs
// out, which on Node's main thread depends on the kind of node and on how far V8 has compiled the serializer, so it
// moves within a process and from one process to the next: in the probes of the design notes and of the review, Node
// v25.9.0 ran out of stack at depths from 782 (lists in list items) up and serialized chains of up to 2,712 (roots),
// and 2,500 nested block quotes serialized in one process where 2,000 did not in another. These are measurements, not
// bounds, and a worker thread's stack is four times as large by default. MaxDepth is far above them, as dequal's is.
const MaxDepth = 25000

// ToMarkdown turns an mdast syntax tree into markdown (the original's toMarkdown(tree, options)). options can be nil.
//
// It returns what the handler of the tree returns, with a line feed added when that is truthy and does not end with a
// line ending: a string for every tree the default handlers serialize (a lone surrogate in it is U+FFFD). A handler
// that returns a falsy value that is no string (undefined, null, false, 0, NaN) for the tree makes it return that
// value, as the original does. Where the original throws, ToMarkdown panics with the same error: an *Error with the
// original's message (a value that is no node, a node of a type without a handler, an option that is not one of the
// values it can be), V8's *TypeError or *RangeError for what the engine throws (see MaxDepth); a panic of a handler or a
// join function passes through.
func ToMarkdown(tree any, options *Options) any {
	result := serialize(tree, options)
	if s, ok := result.(string); ok {
		return output(s)
	}
	return result
}

// serialize is ToMarkdown's work: its result, a string of the port, can hold lone surrogates (see strings.go).
func serialize(tree any, options *Options) any {
	settings := options
	if settings == nil {
		settings = &Options{}
	}

	state := &State{}
	state.AssociationId = association
	state.ContainerPhrasing = func(parent any, info *Info) string { return containerPhrasing(parent, state, info) }
	state.ContainerFlow = func(parent any, info *TrackFields) string { return containerFlow(parent, state, info) }
	state.CreateTracker = track
	state.CompilePattern = compilePattern
	state.Enter = func(name ConstructName) func() {
		if state.Stack == nil {
			panic(js.ReadError(Undefined{}, "push"))
		}
		*state.Stack = append(*state.Stack, name)
		return func() {
			if state.Stack == nil {
				panic(js.ReadError(Undefined{}, "pop"))
			}
			if n := len(*state.Stack); n > 0 {
				*state.Stack = (*state.Stack)[:n-1]
			}
		}
	}
	state.Handlers = Handlers{}
	for key, handler := range DefaultHandlers {
		state.Handlers[key] = handler
	}
	state.IndentLines = func(value any, mapFn Map) string { return indentLines(state, value, mapFn) }
	state.IndexStack = &[]int{}
	state.Join = append([]Join{}, join...)
	state.Options = &Options{}
	state.Safe = func(input any, config *SafeConfig) string { return safe(state, input, config) }
	state.Stack = &[]ConstructName{}
	state.Unsafe = append([]*Unsafe{}, unsafePatterns...)

	configure(state, settings, 1)

	if truthy(option(state, "tightDefinitions")) {
		state.Join = append(state.Join, joinDefinition)
	}

	state.Handle = zwitch.Zwitch("type", &zwitch.Options[*Handler]{
		Invalid:  invalid,
		Unknown:  unknown,
		Handlers: state.Handlers,
	})

	result := state.handle(tree, Undefined{}, &Info{
		SafeFields:  SafeFields{Before: "\n", After: "\n"},
		TrackFields: TrackFields{Now: Point{Line: 1, Column: 1}, LineShift: 0},
	})

	if truthy(result) && !same(lastCode(result), 10.0) && !same(lastCode(result), 13.0) {
		result = add(result, "\n")
	}

	return result
}

// lastCode is result.charCodeAt(result.length - 1) of a truthy result: of a string, its last unit; of anything else,
// the method read and called as JavaScript calls it (the length read before the call, and V8's TypeError when the
// method is no function: "result.charCodeAt is not a function").
func lastCode(result any) any {
	if s, ok := result.(string); ok {
		return charCodeAt(s, length16(s)-1)
	}
	method := get(result, "charCodeAt")
	index := minus(get(result, "length"), 1)
	return jsop.Call(method, result, "result.charCodeAt", index)
}

// invalid is the handler of a value that is no node (zwitch's invalid).
var invalid = &Handler{Handle: func(value, _ any, _ *State, _ *Info) any {
	panic(&Error{Message: concat("Cannot handle value `", value, "`, expected node")})
}}

// unknown is the handler of a node of a type without a handler (zwitch's unknown).
var unknown = &Handler{Handle: func(value, _ any, _ *State, _ *Info) any {
	// Always a node.
	panic(&Error{Message: concat("Cannot handle unknown node `", get(value, "type"), "`")})
}}

// joinDefinition puts no blank line between adjacent definitions (TightDefinitions).
func joinDefinition(left, right, _ any, _ *State) any {
	// No blank line between adjacent definitions.
	if same(get(left, "type"), "definition") && same(get(left, "type"), get(right, "type")) {
		return 0.0
	}
	return Undefined{}
}

// configure merges an extension (the options, or one of their extensions) into the state: its extensions first, in
// order and at any depth, then its unsafe patterns and join functions (added to the state's), its handlers (assigned
// to the state's) and its other options (assigned to the state's options). depth is the number of nested calls, this
// one included (see MaxDepth).
func configure(base *State, extension *Options, depth int) *State {
	if depth > MaxDepth {
		panic(&RangeError{Message: "Maximum call stack size exceeded"})
	}
	if extension == nil {
		panic(js.ReadError(nil, "extensions"))
	}

	// First do subextensions.
	if extension.Extensions != nil {
		for index := 0; index < len(extension.Extensions); index++ {
			configure(base, extension.Extensions[index], depth+1)
		}
	}

	// The original's for-in loop over the extension's own keys: each key the extension has (a field that is not nil),
	// in the order of the fields (no order shows: each key goes to a place of its own).
	if extension.Unsafe != nil {
		base.Unsafe = append(base.Unsafe, extension.Unsafe...)
	}
	if extension.Join != nil {
		base.Join = append(base.Join, extension.Join...)
	}
	if extension.Handlers != nil {
		for key, handler := range extension.Handlers {
			base.Handlers[key] = handler
		}
	}
	for _, key := range optionNames {
		if value := optionField(extension, key); value != nil {
			*optionPointer(base.Options, key) = value
		}
	}

	return base
}

// optionNames are the named options, in the order of the fields of Options.
var optionNames = []string{
	"bullet", "bulletOrdered", "bulletOther", "closeAtx", "emphasis", "fence", "fences", "incrementListMarker",
	"listItemIndent", "quote", "resourceLink", "ruleRepetition", "ruleSpaces", "rule", "setext", "strong",
	"tightDefinitions",
}

// optionPointer is the field of the option named key.
func optionPointer(o *Options, key string) *any {
	switch key {
	case "bullet":
		return &o.Bullet
	case "bulletOrdered":
		return &o.BulletOrdered
	case "bulletOther":
		return &o.BulletOther
	case "closeAtx":
		return &o.CloseAtx
	case "emphasis":
		return &o.Emphasis
	case "fence":
		return &o.Fence
	case "fences":
		return &o.Fences
	case "incrementListMarker":
		return &o.IncrementListMarker
	case "listItemIndent":
		return &o.ListItemIndent
	case "quote":
		return &o.Quote
	case "resourceLink":
		return &o.ResourceLink
	case "ruleRepetition":
		return &o.RuleRepetition
	case "ruleSpaces":
		return &o.RuleSpaces
	case "rule":
		return &o.Rule
	case "setext":
		return &o.Setext
	case "strong":
		return &o.Strong
	case "tightDefinitions":
		return &o.TightDefinitions
	}
	panic("mdast-util-to-markdown: no option " + key)
}

// optionField is the value of the option named key: nil when it is left out.
func optionField(o *Options, key string) any { return *optionPointer(o, key) }

// option is state.options[key] as a handler reads it: undefined for an option that is left out (a nil field), and V8's
// TypeError when the state has no options (a handler set them to nil, the original's undefined).
func option(state *State, key string) any {
	if state.Options == nil {
		panic(js.ReadError(Undefined{}, key))
	}
	if value := optionField(state.Options, key); value != nil {
		return value
	}
	return Undefined{}
}

// join are the default join functions.
var join = []Join{joinDefaults}

// joinDefaults joins indented code after a list or another indented code with a comment between them, and the children
// of a list or an item by its spread.
func joinDefaults(left, right, parent any, state *State) any {
	// Indented code after list or another indented code.
	if same(get(right, "type"), "code") &&
		formatCodeAsIndented(right, state) &&
		(same(get(left, "type"), "list") ||
			(same(get(left, "type"), get(right, "type")) && formatCodeAsIndented(left, state))) {
		return false
	}

	// Join children of a list or an item.
	// In which case, `parent` has a `spread` field.
	if has(parent, "spread") && js.TypeOf(get(parent, "spread")) == "boolean" {
		if same(get(left, "type"), "paragraph") &&
			// Two paragraphs.
			(same(get(left, "type"), get(right, "type")) ||
				same(get(right, "type"), "definition") ||
				// Paragraph followed by a setext heading.
				(same(get(right, "type"), "heading") && formatHeadingAsSetext(right, state))) {
			return Undefined{}
		}

		if truthy(get(parent, "spread")) {
			return 1.0
		}
		return 0.0
	}

	return Undefined{}
}

// fullPhrasingSpans are the constructs that occur in phrasing (paragraphs, headings), but cannot contain things like
// attention (emphasis, strong), images, or links. So they sort of cancel each other out.
// Note: could use a better name.
var fullPhrasingSpans = []ConstructName{
	"autolink",
	"destinationLiteral",
	"destinationRaw",
	"reference",
	"titleQuote",
	"titleApostrophe",
}

// unsafePatterns are the default unsafe patterns, compiled when the package starts (the original compiles each the
// first time it is needed and keeps the expression on the pattern, which every call shares: here no call has to write
// it, so that calls on separate goroutines can share the patterns).
var unsafePatterns = compileEach([]*Unsafe{
	{Character: "\t", After: "[\\r\\n]", InConstruct: "phrasing"},
	{Character: "\t", Before: "[\\r\\n]", InConstruct: "phrasing"},
	{
		Character:   "\t",
		InConstruct: []ConstructName{"codeFencedLangGraveAccent", "codeFencedLangTilde"},
	},
	{
		Character: "\r",
		InConstruct: []ConstructName{
			"codeFencedLangGraveAccent",
			"codeFencedLangTilde",
			"codeFencedMetaGraveAccent",
			"codeFencedMetaTilde",
			"destinationLiteral",
			"headingAtx",
		},
	},
	{
		Character: "\n",
		InConstruct: []ConstructName{
			"codeFencedLangGraveAccent",
			"codeFencedLangTilde",
			"codeFencedMetaGraveAccent",
			"codeFencedMetaTilde",
			"destinationLiteral",
			"headingAtx",
		},
	},
	{Character: " ", After: "[\\r\\n]", InConstruct: "phrasing"},
	{Character: " ", Before: "[\\r\\n]", InConstruct: "phrasing"},
	{
		Character:   " ",
		InConstruct: []ConstructName{"codeFencedLangGraveAccent", "codeFencedLangTilde"},
	},
	// An exclamation mark can start an image, if it is followed by a link or
	// a link reference.
	{
		Character:      "!",
		After:          "\\[",
		InConstruct:    "phrasing",
		NotInConstruct: fullPhrasingSpans,
	},
	// A quote can break out of a title.
	{Character: "\"", InConstruct: "titleQuote"},
	// A number sign could start an ATX heading if it starts a line.
	{AtBreak: true, Character: "#"},
	{Character: "#", InConstruct: "headingAtx", After: "(?:[\r\n]|$)"},
	// Dollar sign and percentage are not used in markdown.
	// An ampersand could start a character reference.
	{Character: "&", After: "[#A-Za-z]", InConstruct: "phrasing"},
	// An apostrophe can break out of a title.
	{Character: "'", InConstruct: "titleApostrophe"},
	// A left paren could break out of a destination raw.
	{Character: "(", InConstruct: "destinationRaw"},
	// A left paren followed by `]` could make something into a link or image.
	{
		Before:         "\\]",
		Character:      "(",
		InConstruct:    "phrasing",
		NotInConstruct: fullPhrasingSpans,
	},
	// A right paren could start a list item or break out of a destination
	// raw.
	{AtBreak: true, Before: "\\d+", Character: ")"},
	{Character: ")", InConstruct: "destinationRaw"},
	// An asterisk can start thematic breaks, list items, emphasis, strong.
	{AtBreak: true, Character: "*", After: "(?:[ \t\r\n*])"},
	{Character: "*", InConstruct: "phrasing", NotInConstruct: fullPhrasingSpans},
	// A plus sign could start a list item.
	{AtBreak: true, Character: "+", After: "(?:[ \t\r\n])"},
	// A dash can start thematic breaks, list items, and setext heading
	// underlines.
	{AtBreak: true, Character: "-", After: "(?:[ \t\r\n-])"},
	// A dot could start a list item.
	{AtBreak: true, Before: "\\d+", Character: ".", After: "(?:[ \t\r\n]|$)"},
	// Slash, colon, and semicolon are not used in markdown for constructs.
	// A less than can start html (flow or text) or an autolink.
	// HTML could start with an exclamation mark (declaration, cdata, comment),
	// slash (closing tag), question mark (instruction), or a letter (tag).
	// An autolink also starts with a letter.
	// Finally, it could break out of a destination literal.
	{AtBreak: true, Character: "<", After: "[!/?A-Za-z]"},
	{
		Character:      "<",
		After:          "[!/?A-Za-z]",
		InConstruct:    "phrasing",
		NotInConstruct: fullPhrasingSpans,
	},
	{Character: "<", InConstruct: "destinationLiteral"},
	// An equals to can start setext heading underlines.
	{AtBreak: true, Character: "="},
	// A greater than can start block quotes and it can break out of a
	// destination literal.
	{AtBreak: true, Character: ">"},
	{Character: ">", InConstruct: "destinationLiteral"},
	// Question mark and at sign are not used in markdown for constructs.
	// A left bracket can start definitions, references, labels,
	{AtBreak: true, Character: "["},
	{Character: "[", InConstruct: "phrasing", NotInConstruct: fullPhrasingSpans},
	{Character: "[", InConstruct: []ConstructName{"label", "reference"}},
	// A backslash can start an escape (when followed by punctuation) or a
	// hard break (when followed by an eol).
	// Note: typical escapes are handled in `safe`!
	{Character: "\\", After: "[\\r\\n]", InConstruct: "phrasing"},
	// A right bracket can exit labels.
	{Character: "]", InConstruct: []ConstructName{"label", "reference"}},
	// Caret is not used in markdown for constructs.
	// An underscore can start emphasis, strong, or a thematic break.
	{AtBreak: true, Character: "_"},
	{Character: "_", InConstruct: "phrasing", NotInConstruct: fullPhrasingSpans},
	// A grave accent can start code (fenced or text), or it can break out of
	// a grave accent code fence.
	{AtBreak: true, Character: "`"},
	{
		Character:   "`",
		InConstruct: []ConstructName{"codeFencedLangGraveAccent", "codeFencedMetaGraveAccent"},
	},
	{Character: "`", InConstruct: "phrasing", NotInConstruct: fullPhrasingSpans},
	// Left brace, vertical bar, right brace are not used in markdown for
	// constructs.
	// A tilde can start code (fenced).
	{AtBreak: true, Character: "~"},
})

// compileEach compiles each pattern (see unsafePatterns).
func compileEach(patterns []*Unsafe) []*Unsafe {
	for _, pattern := range patterns {
		compilePattern(pattern)
	}
	return patterns
}
