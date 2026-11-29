// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark 4.0.2 (dev/index.js, whose compiled form is index.js).

// Package micromark is a Go translation of the npm package micromark@4.0.2
// (https://github.com/micromark/micromark/tree/main/packages/micromark): a CommonMark parser with positional info and
// concrete tokens. The original copyright notice and MIT license are preserved in LICENSE.
//
// Micromark compiles markdown to HTML (MicromarkBytes, markdown in bytes):
//
//	html := micromark.Micromark("## Hello, *world*!", nil)
//
// It puts the parts together, which can also be used on their own: Preprocess turns markdown into chunks, Parse makes
// a parser whose Document tokenizer turns chunks into events, Postprocess tokenizes the content embedded in those
// events, and Compile turns events into HTML:
//
//	events := micromark.Postprocess(micromark.Parse(nil).Document(nil).Write(micromark.Preprocess()(value, "", true)))
//	html := micromark.Compile(nil)(*events)
//
// Not translated: micromark/stream (Node streams).
//
// Strings are JavaScript's: offsets, columns and buffer indices count UTF-16 code units, and chunks hold UTF-16 code
// units (micromark-util-types' Chunk). A Go string passed to Preprocess becomes UTF-16 code units as unicode/utf16
// encodes its runes, an invalid UTF-8 byte becoming U+FFFD; bytes are decoded as UTF-8, the only encoding supported
// (see Preprocess).
//
// The package's "development" export condition (dev/) asserts what it expects (devlop's ok) and writes debug lines
// (debug's micromark namespace: DEBUG=micromark), which the port does only when built with the npmgo_development tag
// (devlop.Development); the default one does neither. Each state of the tokenizers carries the name of the original's
// function, which the debug lines show.
package micromark

import (
	"slices"

	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/pkgs/devlop"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

type (
	// Code is micromark-util-types' Code.
	Code = micromarkutiltypes.Code
	// Chunk is micromark-util-types' Chunk.
	Chunk = micromarkutiltypes.Chunk
	// State is micromark-util-types' State.
	State = micromarkutiltypes.State
	// Construct is micromark-util-types' Construct.
	Construct = micromarkutiltypes.Construct
	// InitialConstruct is micromark-util-types' InitialConstruct.
	InitialConstruct = micromarkutiltypes.InitialConstruct
	// ContainerState is micromark-util-types' ContainerState.
	ContainerState = micromarkutiltypes.ContainerState
	// Effects is micromark-util-types' Effects.
	Effects = micromarkutiltypes.Effects
	// TokenizeContext is micromark-util-types' TokenizeContext.
	TokenizeContext = micromarkutiltypes.TokenizeContext
	// ParseContext is micromark-util-types' ParseContext.
	ParseContext = micromarkutiltypes.ParseContext
	// Token is micromark-util-types' Token.
	Token = micromarkutiltypes.Token
	// Event is micromark-util-types' Event.
	Event = micromarkutiltypes.Event
	// Point is micromark-util-types' Point.
	Point = micromarkutiltypes.Point
	// Object is micromark-util-types' Object.
	Object = micromarkutiltypes.Object
	// Extension is micromark-util-types' Extension.
	Extension = micromarkutiltypes.Extension
	// HtmlExtension is micromark-util-types' HtmlExtension.
	HtmlExtension = micromarkutiltypes.HtmlExtension
	// ParseOptions is micromark-util-types' ParseOptions, the configuration of Parse.
	ParseOptions = micromarkutiltypes.ParseOptions
	// CompileOptions is micromark-util-types' CompileOptions, the configuration of Compile.
	CompileOptions = micromarkutiltypes.CompileOptions
	// Options is micromark-util-types' Options, the configuration of Micromark: CompileOptions and ParseOptions.
	Options = micromarkutiltypes.Options
	// CompileContext is micromark-util-types' CompileContext.
	CompileContext = micromarkutiltypes.CompileContext
	// Definition is micromark-util-types' Definition.
	Definition = micromarkutiltypes.Definition
	// TypeError is JavaScript's TypeError, which the package panics with where the original throws one.
	TypeError = jsvalue.TypeError
	// RangeError is JavaScript's RangeError, which the package panics with where the original throws one.
	RangeError = jsvalue.RangeError
)

// newState is micromark-util-types' NewState.
func newState(name string, fn func(code Code) State) State {
	return micromarkutiltypes.NewState(name, fn)
}

// assert is the development build's assert (devlop's ok) for a condition that has no effect and cannot fail to be
// evaluated: the default build of the original has the whole call removed, and Go evaluates value either way. A check
// whose evaluation can fail is written as `if devlop.Development { ... }` instead.
func assert(value bool, message ...any) {
	if devlop.Development {
		devlop.Ok(value, message...)
	}
}

// spliceEvents is events.splice(start, deleteCount, ...items) for an array of events (Array.prototype.splice, with
// start and deleteCount within the array, as the package gives them).
func spliceEvents(events *[]*Event, start, deleteCount int, items ...*Event) {
	*events = slices.Replace(*events, start, start+deleteCount, items...)
}

// sliceEvents is events.slice(start): a new array of the same events from start on (start is not negative).
func sliceEvents(events []*Event, start int) *[]*Event {
	out := []*Event{}
	if start < len(events) {
		out = append(out, events[start:]...)
	}
	return &out
}

// Micromark compiles markdown to HTML (the original's micromark, for a string). options can be nil.
func Micromark(value string, options *Options) string {
	return micromark(value, "", options)
}

// MicromarkBytes compiles markdown in bytes to HTML (the original's micromark, for a Uint8Array and an encoding).
// encoding is "" for undefined, which is UTF-8, the only encoding supported (see Preprocessor). options can be nil.
func MicromarkBytes(value []byte, encoding string, options *Options) string {
	return micromark(value, encoding, options)
}

// micromark compiles value: `compile(options)(postprocess(parse(options).document().write(preprocess()(value,
// encoding, true))))`, with the compiler made first, as the original makes it.
func micromark(value any, encoding string, options *Options) string {
	var compileOptions *CompileOptions
	var parseOptions *ParseOptions
	if options != nil {
		compileOptions = &options.CompileOptions
		parseOptions = &options.ParseOptions
	}
	compile := Compile(compileOptions)
	return compile(*Postprocess(Parse(parseOptions).Document(nil).Write(Preprocess()(value, encoding, true))))
}
