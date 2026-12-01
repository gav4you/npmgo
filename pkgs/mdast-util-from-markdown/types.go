// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from mdast-util-from-markdown 2.0.3 (lib/types.d.ts, index.d.ts).

package mdastutilfrommarkdown

import (
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/pkgs/devlop"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

type (
	// Undefined is JavaScript's undefined.
	Undefined = jsvalue.Undefined
	// Object is an ordered JavaScript plain object: a node of the tree.
	Object = jsvalue.Object
	// Array is a JavaScript array, held by reference: a node's children, and the stack of nodes.
	Array = jsvalue.Array
	// Token is micromark-util-types' Token (whose Spread is this package's `_spread`).
	Token = micromarkutiltypes.Token
	// Event is micromark-util-types' Event.
	Event = micromarkutiltypes.Event
	// Point is micromark-util-types' Point: where a token starts and ends.
	Point = micromarkutiltypes.Point
	// ParseOptions is micromark-util-types' ParseOptions: micromark's syntax extensions.
	ParseOptions = micromarkutiltypes.ParseOptions
	// Error is JavaScript's Error, which the package panics with where the original throws one.
	Error = jsvalue.Error
	// TypeError is JavaScript's TypeError, which the package panics with where V8 throws one.
	TypeError = jsvalue.TypeError
	// RangeError is JavaScript's RangeError: V8's "Maximum call stack size exceeded" (see MaxDepth), and the "Invalid
	// array length" of mdast-util-to-string's MaxLength, which Resume can meet.
	RangeError = jsvalue.RangeError
	// AssertionError is devlop's AssertionError, which the development build panics with where an assertion of the
	// original's development build fails.
	AssertionError = devlop.AssertionError
)

// Options is the configuration (the original's Options, which extends micromark's ParseOptions).
type Options struct {
	// ParseOptions holds micromark's syntax extensions (Extensions).
	ParseOptions
	// MdastExtensions are extensions for this utility, to change how tokens are turned into a tree (none when nil).
	MdastExtensions []MdastExtension
}

// MdastExtension is an element of Options.MdastExtensions: an *Extension, or an Extensions list (the original's
// `Array<Extension | Array<Extension>>`, whose arrays it configures in order at any depth). A nil *Extension is none,
// as the original's null or undefined is.
type MdastExtension interface {
	mdastExtension()
}

func (*Extension) mdastExtension() {}

// Extensions is a list of extensions among the MdastExtensions (an array in the original's array).
type Extensions []MdastExtension

func (Extensions) mdastExtension() {}

// Extension changes how markdown tokens from micromark are turned into mdast (the original's Extension). A nil field
// is none.
type Extension struct {
	// CanContainEols are token types where line endings are used.
	CanContainEols []string
	// Enter are the opening handles.
	Enter Handles
	// Exit are the closing handles.
	Exit Handles
	// Transforms are tree transforms.
	Transforms []Transform
}

// Config is the configuration of a compiler: its defaults and what the extensions add (the original's Config). A
// handler sees it as its context's Config, which is the compiler's own: what it changes there, the compiler uses for
// the events after it. A nil field is undefined, which the compiler throws V8's TypeError for when it reads it.
type Config struct {
	// CanContainEols are token types where line endings are used.
	CanContainEols []string
	// Enter are the opening handles.
	Enter Handles
	// Exit are the closing handles.
	Exit Handles
	// Transforms are tree transforms.
	Transforms []Transform
}

// Handles maps token types to handles (the original's Handles, `Record<string, Handle>`). A type in the map whose
// handle is nil is the original's own property whose value is undefined: calling it throws V8's TypeError.
type Handles map[string]Handle

// Handle handles a token (the original's Handle): self is the context, the original's this.
type Handle func(self *CompileContext, token *Token)

// OnEnterError handles the case where the right token is open, but it is closed by the left token, or (left nil, the
// original's undefined) because the end of the document is reached (the original's OnEnterError).
type OnEnterError func(self *CompileContext, left, right *Token)

// OnExitError handles the case where the right token is open but it is closed by exiting the left token (the
// original's OnExitError).
type OnExitError func(self *CompileContext, left, right *Token)

// Transform is an extra transform, to change the tree afterwards (the original's Transform): it returns a new tree, or
// nil (the original's nothing), in which case the current tree is used.
type Transform func(tree *Object) *Object

// TokenTuple is an open token on the stack, with an optional error handler (nil for undefined) for when that token
// isn't closed properly (the original's TokenTuple, `[token, onError]`).
type TokenTuple struct {
	Token   *Token
	OnError OnEnterError
}

// CompileContext is the compiler's context (the original's CompileContext), which a handle gets as self, the
// original's this.
//
// A handle gets a copy of the compiler's own, with the SliceSerialize of its event's tokenizer (the original calls it
// with a new object, `Object.assign({sliceSerialize}, context)`): what it assigns to the copy's fields is gone after it,
// but the stack, the token stack, the data and the config are the compiler's own, behind the pointers, and what it
// changes in them stays. An OnEnterError called because the document ended gets the compiler's own context, whose
// SliceSerialize panics with V8's TypeError ("this.sliceSerialize is not a function": the original's context has
// none). A nil Stack, TokenStack or Data (in a copy a handle changed before it called another handle) is undefined,
// which the compiler throws V8's TypeError for when it reads it.
//
// The original's buffer, enter, exit and resume are the methods Buffer, Enter, Exit and Resume, which work on the
// context they are called on (its Stack and TokenStack), as the original's work on their this. The original's default
// handles call enter, exit and (but for one) buffer directly, whatever a handle has assigned to its this; they call
// `this.resume()`, and the handle of a code fence `this.buffer()`: a handle that assigns another function to those two
// before it calls a default handle changes what that handle does in JavaScript, and cannot here.
type CompileContext struct {
	// Config is the configuration.
	Config *Config
	// Data is info passed around: a key/value store (the original's CompileData), which extensions use too.
	Data *Object
	// Stack is the stack of nodes: the tree, the nodes being built, and the fragments that Buffer adds. Its elements are
	// any values: what an extension puts there, the compiler reads as JavaScript reads it.
	Stack *Array
	// TokenStack is the stack of open tokens.
	TokenStack *[]TokenTuple
	// SliceSerialize gets the source text that spans a token (only its Start and End are read), with tabs expanded when
	// expandTabs is true.
	SliceSerialize func(token *Token, expandTabs bool) string
}
