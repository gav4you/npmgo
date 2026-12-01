// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-util-types 2.0.2 (index.d.ts).

package micromarkutiltypes

import "github.com/gav4you/npmgo/internal/jsvalue"

// Object is a JavaScript plain object in npmgo's model of JavaScript values: its own keys in JavaScript's order
// (array-index keys ascending, then the other keys in insertion order), with any values. micromark's extensions, its
// records of constructs keyed by character code and its records of HTML handlers keyed by token type are plain
// objects in JavaScript, and are Objects here (see Extension). The model has no prototypes: an assignment to the key
// "__proto__" of an object without such an own key (Object.Put) changes nothing, where JavaScript changes the object's
// prototype.
type Object = jsvalue.Object

// NewObject returns a new object with the given alternating keys and values, each an own property in that order, as
// JSON.parse makes them (so "__proto__" is a key like any other here).
func NewObject(kv ...any) *Object { return jsvalue.NewObject(kv...) }

// Undefined is JavaScript's undefined in npmgo's model of JavaScript values (where nil is null): what the HTML
// compiler's data holds for a key that is not set (CompileContext's GetData).
type Undefined = jsvalue.Undefined

// Array is a JavaScript array held by reference: every holder of an *Array sees a change made through any of them.
// Where an original reads an array (Array.isArray), an *Array and a Go slice serve (jsvalue.IsArray).
type Array = jsvalue.Array

// NewArray returns a new array of the given elements.
func NewArray(items ...any) *Array { return jsvalue.NewArray(items...) }

// Extension is a syntax extension (index.d.ts's `Extension`): an object whose keys are hooks (document,
// contentInitial, flowInitial, flow, string, text, attentionMarkers, disable, insideSpan) and whose values are
// objects keyed by character code ("null" for the constructs tried at every code, "42", "-5", ...) whose values are a
// construct, an array of them, or undefined. attentionMarkers, disable and insideSpan have the key "null" only, with
// an array of codes, of names of constructs, or of constructs with a ResolveAll.
type Extension = Object

// ConstructRecord is the value of a hook of an Extension (index.d.ts's `ConstructRecord`): an object keyed by
// character code.
type ConstructRecord = Object

// NormalizedExtension is a combined extension (index.d.ts's `NormalizedExtension`, an Extension none of whose hooks
// is undefined). micromark-util-combine-extensions makes one, in which every value of every record is an array.
type NormalizedExtension = Object

// HtmlExtension is an HTML extension (index.d.ts's `HtmlExtension`): an object with the keys enter and exit, whose
// values are Handles.
type HtmlExtension = Object

// Handles is an object of HTML handlers keyed by token type, with "null" for the document handler (index.d.ts's
// `Handles`).
type Handles = Object

// Event is an event (index.d.ts's `Event`, the tuple ['enter' | 'exit', Token, TokenizeContext]); Kind is "enter" or
// "exit". An event is held by pointer: the tuple is an object, which arrays of events share and which micromark
// changes in place (setext-underline replaces an event's token). Arrays of events are *[]*Event, held by pointer so
// that every holder of one sees a change made through another (see micromark-util-chunked).
type Event struct {
	Kind    string
	Token   *Token
	Context *TokenizeContext
}

// Point is a location in the document (line, column, offset) and in the chunks (Index, BufferIndex) (index.d.ts's
// `Point`). It is a value: micromark copies points ({...point}) wherever it changes one. Columns, offsets and buffer
// indices count UTF-16 code units, as JavaScript's strings do.
type Point struct {
	// BufferIndex is the position in a string chunk, or -1 when Index points to a code chunk (`_bufferIndex`).
	BufferIndex int
	// Index is the position in the list of chunks (`_index`).
	Index int
	// Column is the 1-indexed column number.
	Column int
	// Line is the 1-indexed line number.
	Line int
	// Offset is the 0-indexed position in the document.
	Offset int
}

// Chunk is a chunk (index.d.ts's `Chunk`, `Code | string`): a character code, or a slice of the input, which is a
// string in JavaScript and its UTF-16 code units here, so that micromark's indices into it count as JavaScript's do.
type Chunk struct {
	// Code is the chunk's code, when IsString is false.
	Code Code
	// Units are the chunk's UTF-16 code units, when IsString is true.
	Units []uint16
	// IsString reports whether the chunk is a string (typeof chunk === 'string').
	IsString bool
}

// CodeChunk returns the chunk of the code c.
func CodeChunk(c Code) Chunk { return Chunk{Code: c} }

// StringChunk returns the string chunk of the UTF-16 code units units.
func StringChunk(units []uint16) Chunk { return Chunk{Units: units, IsString: true} }

// Token is a token: a span of chunks (index.d.ts's `Token`). It is held by pointer: micromark links tokens, finds them
// by identity and changes them in place. Its flags are booleans (the original's `boolean | undefined`: micromark and
// its extensions only test them for truth).
type Token struct {
	// Type is the token type.
	Type string
	// Start is the point where the token starts.
	Start Point
	// End is the point where the token ends.
	End Point
	// Previous is the previous token in a list of linked tokens.
	Previous *Token
	// Next is the next token in a list of linked tokens.
	Next *Token
	// ContentType declares the token as having content of a type ("content", "document", "flow", "string" or "text";
	// "" for undefined).
	ContentType string
	// ContentTypeTextTrailing declares that trailing whitespace is sensitive when ContentType is "text" or "string"
	// (`_contentTypeTextTrailing`).
	ContentTypeTextTrailing bool
	// Tokenizer is the connected tokenizer (`_tokenizer`).
	Tokenizer *TokenizeContext
	// Open is a field to help parse attention (`_open`).
	Open bool
	// Close is a field to help parse attention (`_close`).
	Close bool
	// IsInFirstContentOfListItem is a field to help parse GFM task lists (`_isInFirstContentOfListItem`).
	IsInFirstContentOfListItem bool
	// Container is a field to help parse containers (`_container`).
	Container bool
	// Loose is a field to help parse lists (`_loose`).
	Loose bool
	// Inactive is a field to help parse links (`_inactive`).
	Inactive bool
	// Balanced is a field to help parse links (`_balanced`).
	Balanced bool
	// Spread is a field mdast-util-from-markdown sets on list and list item tokens: whether the list or item is spread
	// out (`_spread`, which mdast-util-from-markdown's index.d.ts declares on micromark-util-types' Token; Go has no
	// such augmentation, so the field is here). nil is the original's undefined: it is not a flag tested for truth but
	// a value mdast-util-from-markdown copies into its tree, so a token it never set reads as undefined there.
	// micromark does not use it.
	Spread *bool
}

// State is the main unit in the state machine: a function that gets a character code and has certain effects
// (index.d.ts's `State`, `(code) => State | undefined`). A nil State is undefined. A State carries the name of the
// JavaScript function it translates (JavaScript's `state.name`), which the development build's debug lines print.
type State = *StateFunc

// StateFunc is what a State points to.
type StateFunc struct {
	// Name is the name of the JavaScript function the state translates ("" for an anonymous function).
	Name string
	// Fn is the state's function.
	Fn func(code Code) State
}

// NewState returns the state with the name name and the function fn.
func NewState(name string, fn func(code Code) State) State { return &StateFunc{Name: name, Fn: fn} }

// Attempt deals with several values, and tries to parse according to those values (index.d.ts's `Attempt`). constructs
// is a *Construct, an array of them (a []*Construct, an *Array or a Go slice), or a record of them keyed by character
// code (an *Object, a ConstructRecord); nok may be nil (undefined).
type Attempt func(constructs any, ok, nok State) State

// Effects is a context object to transition the state machine (index.d.ts's `Effects`).
type Effects struct {
	// Attempt tries to tokenize a construct.
	Attempt Attempt
	// Check is Attempt, then revert.
	Check Attempt
	// Consume deals with the character and moves to the next.
	Consume func(code Code)
	// Enter starts a new token of the type typ. The original's fields object becomes the token itself: Enter returns
	// fields, with its Type and Start set, or a new token when fields is nil.
	Enter func(typ string, fields *Token) *Token
	// Exit ends a started token of the type typ and returns it.
	Exit func(typ string) *Token
	// Interrupt is used for stuff right after a line of content.
	Interrupt Attempt
}

// Tokenizer sets up a state machine to handle character codes streaming in (index.d.ts's `Tokenizer`). self is the
// original's `this`.
type Tokenizer func(self *TokenizeContext, effects *Effects, ok, nok State) State

// Initializer is like a Tokenizer, but without ok or nok (index.d.ts's `Initializer`).
type Initializer func(self *TokenizeContext, effects *Effects) State

// Exiter is like a Tokenizer, but without ok or nok, and returning nothing (index.d.ts's `Exiter`).
type Exiter func(self *TokenizeContext, effects *Effects)

// Previous guards whether code can come before the construct (index.d.ts's `Previous`).
type Previous func(self *TokenizeContext, code Code) bool

// ContainerState is the state shared between container calls (index.d.ts's `ContainerState`). It is held by pointer:
// micromark's document tokenizer keeps one per open container and swaps them.
type ContainerState struct {
	// CloseFlow is a special field to close the current flow (or containers) (`_closeFlow`).
	CloseFlow bool
	// FurtherBlankLines reports whether there are further blank lines, used by lists.
	FurtherBlankLines bool
	// InitialBlankLine reports whether the first line is blank, used by lists.
	InitialBlankLine bool
	// Marker is the current marker, used by lists.
	Marker Code
	// Open is used by block quotes.
	Open bool
	// Size is the current size, used by lists.
	Size int
	// Type is the current token type, used by lists.
	Type string
}

// Create creates a tokenize context, starting at from (only its Line, Column and Offset are read; nil for undefined)
// (index.d.ts's `Create`).
type Create func(from *Point) *TokenizeContext

// ParseContext is a context object that helps with parsing markdown (index.d.ts's `ParseContext`).
type ParseContext struct {
	// Constructs are all the constructs (a FullNormalizedExtension).
	Constructs *NormalizedExtension
	// Defined is the list of defined identifiers.
	Defined *[]string
	// Lazy maps line numbers to whether they are lazy (as opposed to the line before them).
	Lazy map[int]bool
	// Content creates a content tokenizer.
	Content Create
	// Document creates a document tokenizer.
	Document Create
	// Flow creates a flow tokenizer.
	Flow Create
	// String creates a string tokenizer.
	String Create
	// Text creates a text tokenizer.
	Text Create
}

// TokenizeContext is a context object that helps with tokenizing markdown constructs (index.d.ts's `TokenizeContext`),
// held by pointer. Its fields but Interrupt are shared, behind a pointer, with the contexts derived from it: an
// interrupt check gives its construct `Object.assign(Object.create(context), {interrupt: true})`, which reads every
// other field of the context as it is at that moment (through the prototype) and has an interrupt of its own
// (WithInterrupt). Make one with NewTokenizeContext.
type TokenizeContext struct {
	*tokenizeContext
	// Interrupt reports whether we're currently interrupting (`interrupt`).
	Interrupt bool
}

// tokenizeContext holds the fields that a TokenizeContext shares with the contexts derived from it.
type tokenizeContext struct {
	// GfmTableDynamicInterruptHack is an internal boolean shared with micromark-extension-gfm-table, whose body rows
	// are not affected by normal interruption rules (`_gfmTableDynamicInterruptHack`).
	GfmTableDynamicInterruptHack bool
	// GfmTasklistFirstContentOfListItem is an internal boolean shared with micromark-extension-gfm-task-list-item, to
	// signal whether the tokenizer is tokenizing the first content of a list item construct
	// (`_gfmTasklistFirstContentOfListItem`).
	GfmTasklistFirstContentOfListItem bool
	// ContentTypeTextTrailing declares that trailing whitespace is sensitive when tokenizing "text" or "string"
	// (`_contentTypeTextTrailing`).
	ContentTypeTextTrailing bool
	// Code is the current code.
	Code Code
	// ContainerState is the state shared when parsing containers.
	ContainerState *ContainerState
	// CurrentConstruct is the current construct.
	CurrentConstruct *Construct
	// Events is the current list of events.
	Events *[]*Event
	// Parser is the relevant parsing context.
	Parser *ParseContext
	// Previous is the previous code.
	Previous Code

	// DefineSkip defines a skip: containers (block quotes, lists) "nibble" a prefix from the margins, and a line
	// starts after that prefix (`defineSkip`).
	DefineSkip func(point Point)
	// Now gets the current place.
	Now func() Point
	// SliceSerialize gets the source text that spans a token (or location; only its Start and End are read), with tabs
	// expanded when expandTabs is true.
	SliceSerialize func(token *Token, expandTabs bool) string
	// SliceStream gets the chunks that span a token (or location; only its Start and End are read).
	SliceStream func(token *Token) []Chunk
	// Write writes a slice of chunks, and returns the events once the slice holds the end of the input (an empty
	// array otherwise).
	Write func(slice []Chunk) *[]*Event
}

// NewTokenizeContext returns a new context, with nothing set (the zero Code is the number 0: set Code and Previous to
// Null where the original starts them as codes.eof).
func NewTokenizeContext() *TokenizeContext {
	return &TokenizeContext{tokenizeContext: &tokenizeContext{}}
}

// WithInterrupt returns the context an interrupt check gives its construct: one that shares every field of c but
// Interrupt, which is true (the original's `Object.assign(Object.create(context), {interrupt: true})`).
func (c *TokenizeContext) WithInterrupt() *TokenizeContext {
	return &TokenizeContext{tokenizeContext: c.tokenizeContext, Interrupt: true}
}

// Resolver is a resolver (index.d.ts's `Resolver`): it changes the events that come from the tokenizer, and returns
// them or other events. Resolvers are compared by identity, as JavaScript compares functions (micromark-util-resolve-all
// calls each one once): two Go func values are the same resolver when they are the same closure, so a top-level func
// is one resolver, and each evaluation of a func literal that captures a variable makes another. A func literal that
// captures nothing can be one value however often it is evaluated, where JavaScript makes a new function each time.
// And a method value (x.M) is a new func value each time it is evaluated, where JavaScript's x.m is one function:
// keep it in a variable to have one resolver.
type Resolver func(events *[]*Event, context *TokenizeContext) *[]*Event

// Construct is an object describing how to parse a markdown construct (index.d.ts's `Construct`), held by pointer:
// micromark compares constructs by identity. An initial construct (index.d.ts's `InitialConstruct`, whose tokenize
// takes no ok or nok) is a Construct whose Initialize is set instead of Tokenize, so that micromark's tokenizer can
// list and resolve it with the others, as the original does.
type Construct struct {
	// Add is where micromark-util-combine-extensions puts the construct among those of an extension combined before
	// it for the same character code: "after" them, or before them for any other value ("" stands for undefined).
	Add string
	// Concrete reports whether the construct cannot be interrupted by more containers.
	Concrete bool
	// Continuation is, for containers, a continuation construct.
	Continuation *Construct
	// Exit is, for containers, a final hook.
	Exit Exiter
	// Name is the name of the construct, used to toggle constructs off ("" for undefined).
	Name string
	// Partial reports whether the construct is a partial construct.
	Partial bool
	// Previous guards whether the previous character can come before the construct.
	Previous Previous
	// ResolveAll resolves all the events of the content type, once however many constructs have it.
	ResolveAll Resolver
	// ResolveTo resolves the events from the start of the content (which includes other constructs) to the last one
	// parsed by Tokenize.
	ResolveTo Resolver
	// Resolve resolves the events parsed by Tokenize.
	Resolve Resolver
	// Tokenize sets up a state machine to handle character codes streaming in.
	Tokenize Tokenizer
	// Initialize is the tokenize of an initial construct.
	Initialize Initializer
}

// InitialConstruct is a construct whose Initialize is set (index.d.ts's `InitialConstruct`).
type InitialConstruct = Construct
