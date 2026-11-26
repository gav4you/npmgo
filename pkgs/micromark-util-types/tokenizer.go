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

// Token is a token (index.d.ts's `Token`), held by pointer: micromark links tokens, finds them by identity and changes
// them in place. Its other fields are translated with the micromark ports that read them.
type Token struct {
	// Type is the token type.
	Type string
}

// TokenizeContext is a tokenize context (index.d.ts's `TokenizeContext`), held by pointer. Its other fields and its
// methods are translated with the micromark ports that read them.
type TokenizeContext struct {
	// Events are the tokenizer's events.
	Events *[]*Event
}

// Resolver is a resolver (index.d.ts's `Resolver`): it changes the events that come from the tokenizer, and returns
// them or other events. Resolvers are compared by identity, as JavaScript compares functions (micromark-util-resolve-all
// calls each one once): two Go func values are the same resolver when they are the same closure, so a top-level func
// is one resolver, and each evaluation of a func literal that captures a variable makes another. A func literal that
// captures nothing can be one value however often it is evaluated, where JavaScript makes a new function each time.
// And a method value (x.M) is a new func value each time it is evaluated, where JavaScript's x.m is one function:
// keep it in a variable to have one resolver.
type Resolver func(events *[]*Event, context *TokenizeContext) *[]*Event

// Construct is a construct (index.d.ts's `Construct`), held by pointer: micromark compares constructs by identity.
// Its other fields are translated with the micromark ports that read them.
type Construct struct {
	// Add is where micromark-util-combine-extensions puts the construct among those of an extension combined before
	// it for the same character code: "after" them, or before them for any other value ("" stands for undefined).
	Add string
	// ResolveAll resolves all the events of the content type, once however many constructs have it.
	ResolveAll Resolver
}
