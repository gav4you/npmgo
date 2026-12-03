// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from mdast-util-to-markdown 2.1.2 (lib/types.d.ts, index.d.ts).

package mdastutiltomarkdown

import (
	"regexp"

	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/pkgs/zwitch"
)

type (
	// Undefined is JavaScript's undefined.
	Undefined = jsvalue.Undefined
	// Object is an ordered JavaScript plain object: a node of the tree.
	Object = jsvalue.Object
	// Array is a JavaScript array, held by reference: a node's children.
	Array = jsvalue.Array
	// Error is JavaScript's Error, which the package panics with where the original throws one.
	Error = jsvalue.Error
	// TypeError is JavaScript's TypeError, which the package panics with where V8 throws one.
	TypeError = jsvalue.TypeError
	// RangeError is JavaScript's RangeError: V8's "Maximum call stack size exceeded" (see MaxDepth), and what
	// String.prototype.repeat throws for a count it cannot repeat.
	RangeError = jsvalue.RangeError
)

// ConstructName is the name of a construct that the serializer is in (the original's ConstructName, the values of its
// ConstructNameMap, which extensions add to). The package itself enters autolink, blockquote, codeIndented, codeFenced,
// codeFencedLangGraveAccent, codeFencedLangTilde, codeFencedMetaGraveAccent, codeFencedMetaTilde, definition,
// destinationLiteral, destinationRaw, emphasis, headingAtx, headingSetext, image, imageReference, label, link,
// linkReference, list, listItem, paragraph, phrasing, reference, strong, titleApostrophe and titleQuote.
type ConstructName = string

// Options is the configuration (the original's Options), which ToMarkdown and the extensions in Extensions give.
//
// The original copies each option that an options object has, whatever its value, into state.options, where the
// handlers read it when they use it. So each named option here is an any: nil when it is left out (the original's
// absent key), and anything else when it is given, Undefined{} and a typed nil (null, such as a nil *Object) among
// them; a later extension's value, or the options' own, replaces an earlier one even when it is undefined, as in the
// original. The values the original checks are checked when they are used, with its errors: "Cannot serialize items
// with `%` for `options.bullet`, expected `*`, `+`, or `-`" and the like, and V8's TypeError or RangeError where the
// engine throws one (a symbol where a string is made, a count that String.prototype.repeat cannot repeat).
//
// Keys the original does not name, which it also copies into state.options for handlers to read, have no field: an
// extension's handler takes its own settings from where it is made, as the original's extensions do.
type Options struct {
	// Bullet is the marker to use for bullets of items in unordered lists: "*", "+" or "-" ("*" by default).
	Bullet any
	// BulletOrdered is the marker to use for bullets of items in ordered lists: "." or ")" ("." by default).
	BulletOrdered any
	// BulletOther is the marker to use in certain cases where the primary bullet doesn't work ("-" when Bullet is
	// "*", "*" otherwise, by default; it cannot be Bullet).
	BulletOther any
	// CloseAtx is whether to add the same number of number signs (#) at the end of an ATX heading as the opening
	// sequence (false by default).
	CloseAtx any
	// Emphasis is the marker to use for emphasis: "*" or "_" ("*" by default).
	Emphasis any
	// Fence is the marker to use for fenced code: "`" or "~" ("`" by default).
	Fence any
	// Fences is whether to use fenced code always: false (exactly) uses indented code where it can (true by
	// default).
	Fences any
	// IncrementListMarker is whether to increment the counter of ordered lists items: false (exactly) does not
	// (true by default).
	IncrementListMarker any
	// ListItemIndent is how to indent the content of list items: "mixed", "one" or "tab" ("one" by default).
	ListItemIndent any
	// Quote is the marker to use for titles: `"` or "'" (`"` by default).
	Quote any
	// ResourceLink is whether to always use resource links (false by default).
	ResourceLink any
	// RuleRepetition is the number of markers to use for thematic breaks: 3 or more (3 by default).
	RuleRepetition any
	// RuleSpaces is whether to add spaces between markers in thematic breaks (false by default).
	RuleSpaces any
	// Rule is the marker to use for thematic breaks: "*", "-" or "_" ("*" by default).
	Rule any
	// Setext is whether to use setext headings when possible (false by default).
	Setext any
	// Strong is the marker to use for strong: "*" or "_" ("*" by default).
	Strong any
	// TightDefinitions is whether to join definitions without a blank line (false by default).
	TightDefinitions any

	// Extensions are other configurations, configured in order before these options (a nil element is null).
	Extensions []*Options
	// Handlers are handlers for nodes, added to (and replacing) the defaults.
	Handlers Handlers
	// Join are how to join blocks, added to the defaults (the last first).
	Join []Join
	// Unsafe are schemas that define when characters cannot occur, added to the defaults.
	Unsafe []*Unsafe
}

// Handle handles a node (the original's Handle, called as handle(node, parent, state, info)): node is the node, parent
// its parent (Undefined{} for the root), state the serializer's state and info where the node is in the markdown that
// is made. It returns the node serialized, a string. The serializer works with what a handle returns as the original
// works with what a handler returns, whatever it is: a value that is no string, which the original reads as JavaScript
// reads it, makes the serializer panic with V8's TypeError at the point where the original throws (tracker.move's
// value.split, containerPhrasing's value.slice), or, falsy in a list of flow children, adds nothing.
type Handle func(node, parent any, state *State, info *Info) any

// Handler is a handler in Handlers: the original's handler function with its optional property peek.
//
// Handle serializes the node. Peek, when not nil, is what containerPhrasing calls in place of Handle to know the
// first character that will come after the node before it (the original's handle.peek): it should not have Handle's
// effects on the state. A Handler with a nil Handle is an object that is no function (typeof "object"): a call of it
// panics with V8's TypeError, though its Peek can still be used.
type Handler struct {
	// Handle serializes a node.
	Handle Handle
	// Peek gives the start of what Handle would give, or nil.
	Peek Handle
}

// JSTypeOf reports "function" for a handler with a Handle, "object" for one without (jsvalue's TypeOfer).
func (h *Handler) JSTypeOf() string {
	if h == nil || h.Handle == nil {
		return "object"
	}
	return "function"
}

// CallThis calls the handler's Handle as fn.call(this, node, parent, state, info), as zwitch calls a handler: the
// arguments are the node, its parent, the *State and the *Info (another type of value for the last two is nil), and a
// missing one is undefined.
func (h *Handler) CallThis(_ any, args ...any) any {
	if h == nil || h.Handle == nil {
		panic(jsTypeError("fn.call is not a function"))
	}
	var node, parent any = Undefined{}, Undefined{}
	if len(args) > 0 {
		node = args[0]
	}
	if len(args) > 1 {
		parent = args[1]
	}
	var state *State
	var info *Info
	if len(args) > 2 {
		state, _ = args[2].(*State)
	}
	if len(args) > 3 {
		info, _ = args[3].(*Info)
	}
	return h.Handle(node, parent, state, info)
}

// Get reads a property of the handler as JavaScript reads a function's (internal/js's Getter): its peek, undefined
// when it has none.
func (h *Handler) Get(key string) any {
	if h != nil && key == "peek" && h.Peek != nil {
		return h.Peek
	}
	return Undefined{}
}

// Handlers maps node types to handlers (the original's Handlers). A type whose *Handler is nil is the original's own
// property whose value is undefined: zwitch finds it and calls nothing, and containerPhrasing peeks at nothing.
type Handlers map[string]*Handler

// Join decides how to join two adjacent blocks (the original's Join): left and right are the flow children, parent
// their parent and state the state. It returns a number, the number of blank lines to put between them (0 puts
// them right after each other), true or 1 to leave the choice to the next join function (the ones added earlier),
// false to put a comment between them (they cannot be joined), and anything else (undefined) to let the next join
// function decide. Join functions are called from the last to the first.
type Join func(left, right, parent any, state *State) any

// Map maps one line of a value that indentLines indents (the original's Map): value is the line (the value given to
// indentLines when it is no string, as the original slices it), line its index and blank whether it is empty (the
// original's !value). It returns the line as it should be.
type Map func(value any, line int, blank bool) string

// Unsafe is a schema that defines when a character cannot occur (the original's Unsafe).
type Unsafe struct {
	// Character is the single unsafe character.
	Character string
	// AtBreak is whether the character is unsafe when it is at a break (the start of a line, after spaces and tabs).
	AtBreak bool
	// Before is the source of a regular expression that matches what must be before Character for it to be unsafe,
	// and After that of what must be after it: Go regexp syntax (RE2), which the package joins into one expression as
	// the original joins its sources. nil is the original's absent key (safe asks whether the key is there, the
	// expression whether its value is truthy: another value is a string, as JavaScript makes it one).
	Before, After any
	// InConstruct are the constructs that the stack must contain for Character to be unsafe, and NotInConstruct those
	// that it must not contain: a ConstructName, a []ConstructName, or nil for none.
	InConstruct, NotInConstruct any
	// Compiled is the expression of the schema, made from the others the first time it is needed and kept (the
	// original's _compiled, which is cached on the object). It is used as the original uses its global expression:
	// each match in turn. It is the one field of the options that ToMarkdown writes, under a lock of the package's: a
	// schema can be shared by calls on several goroutines, but a program that reads or writes this field itself must
	// not do so while a call runs.
	Compiled *regexp.Regexp
}

// Point is a place in the markdown that is made (unist's Point: line and column, 1-indexed).
type Point struct {
	// Line is the line (1-indexed).
	Line int
	// Column is the column (1-indexed).
	Column int
}

// TrackFields are the info on where the serializer is in the markdown it makes (the original's TrackFields).
type TrackFields struct {
	// LineShift is the number of columns each line will be shifted by wrapping nodes.
	LineShift int
	// Now is the current point.
	Now Point
}

// SafeFields are the info on the characters around something (the original's SafeFields).
type SafeFields struct {
	// After are the characters after this (guaranteed to be one, can be more).
	After string
	// Before are the characters before this (guaranteed to be one, can be more).
	Before string
}

// Info is the info on the surrounding of the node that is serialized (the original's Info): its SafeFields and its
// TrackFields.
type Info struct {
	SafeFields
	TrackFields
}

// SafeConfig is the configuration of safe (the original's SafeConfig): the characters around the value, and the
// characters (Encode) to encode as character references instead of escaping them.
type SafeConfig struct {
	SafeFields
	// Encode are extra characters that must be encoded (as character references) instead of escaped (character
	// escapes). Only ASCII punctuation is ever escaped, so this has an effect on it only.
	Encode []string
}

// EncodeSurrounding is whether to encode the characters before and after an attention run (the original's
// EncodeSurrounding), which emphasis and strong set on the state for containerPhrasing.
type EncodeSurrounding struct {
	// After is whether to encode the character after.
	After bool
	// Before is whether to encode the character before.
	Before bool
}

// EncodeSides is whether to encode the characters on each side of an attention run (the original's EncodeSides).
type EncodeSides struct {
	// Inside is whether to encode the character on the inner side.
	Inside bool
	// Outside is whether to encode the character on the outer side.
	Outside bool
}

// State is the info passed around about the current state (the original's State): what the handlers read and call.
//
// The functions are fields, as the original's are properties of the state: the default handlers call them through the
// state (state.Safe(...), state.ContainerPhrasing(...)), so that a handler that assigns another function to one of
// them changes what the handlers after it do, as in the original. ContainerPhrasing, ContainerFlow and Safe, which
// use their this in the original, are closures over the state that ToMarkdown makes. Stack and IndexStack are
// references to the arrays, as the original's are (a handler that keeps one sees what is pushed onto it later); a
// nil one is undefined.
type State struct {
	// AssociationId gets an identifier from an association (a definition or a reference) to match it to others: its
	// label when that is truthy or the identifier is falsy (the label as it is, or "" for a falsy one), otherwise the
	// identifier with its character escapes and references decoded.
	AssociationId func(node any) any
	// AttentionEncodeSurroundingInfo is the info on whether to encode the characters around the attention run that
	// was serialized last (nil for undefined): emphasis and strong set it, containerPhrasing reads and clears it.
	AttentionEncodeSurroundingInfo *EncodeSurrounding
	// BulletCurrent is the marker of the list being serialized ("" for undefined).
	BulletCurrent string
	// BulletLastUsed is the marker of the list serialized last ("" for undefined).
	BulletLastUsed string
	// CompilePattern compiles an unsafe pattern to a regular expression.
	CompilePattern func(pattern *Unsafe) *regexp.Regexp
	// ContainerPhrasing serializes the children of a parent that contains phrasing children, joined flush together.
	ContainerPhrasing func(parent any, info *Info) string
	// ContainerFlow serializes the children of a parent that contains flow children, joined by (blank) lines as the
	// join functions say.
	ContainerFlow func(parent any, info *TrackFields) string
	// CreateTracker tracks positional info in the output.
	CreateTracker func(info *TrackFields) *Tracker
	// Enter enters a construct (it is put on Stack), and returns the function that exits it (pops Stack).
	Enter func(name ConstructName) func()
	// Handlers are the handlers of the serializer (the defaults, and what the options added).
	Handlers Handlers
	// Handle calls the handler of a node by its type (a zwitch over Handlers, which calls the original's invalid and
	// unknown handlers for a value that is no node and for a node of a type without a handler).
	Handle *zwitch.Switch[*Handler]
	// IndentLines puts each line of a value through a map, keeping the line endings.
	IndentLines func(value any, mapFn Map) string
	// IndexStack is the positions of the children being serialized in their parents, from the root down.
	IndexStack *[]int
	// Join are the join functions (the defaults, those of the options, and one for TightDefinitions).
	Join []Join
	// Options are the options (copied from the configurations' options).
	Options *Options
	// Safe makes a string safe for embedding in markdown constructs.
	Safe func(input any, config *SafeConfig) string
	// Stack is the constructs the serializer is in.
	Stack *[]ConstructName
	// Unsafe are the unsafe patterns (the defaults, and those of the options).
	Unsafe []*Unsafe

	// depth is the number of calls of containerFlow and containerPhrasing being made (see MaxDepth).
	depth int
	// eolLastIndex is the lastIndex of indentLines' expression of line endings (see indentLines).
	eolLastIndex int
}

// Tracker tracks positional info in the output (the original's Tracker).
type Tracker struct {
	lineShift int
	line      int
	column    int
}

// SyntaxError is JavaScript's SyntaxError, which the package panics with for the source of an unsafe pattern that Go's
// regexp cannot compile (see Unsafe).
type SyntaxError struct{ Message string }

func (e *SyntaxError) Error() string { return e.Message }

// jsTypeError is V8's TypeError with message.
func jsTypeError(message string) *TypeError { return &TypeError{Message: message} }
