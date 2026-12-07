// Copyright (c) Sindre Sorhus <sindresorhus@gmail.com> (https://sindresorhus.com). MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from is-stream 2.0.1 (index.js).

// Package isstream is a Go translation of the npm package is-stream@2.0.1 (https://github.com/sindresorhus/is-stream):
// it tells whether a value is a Node.js stream, and of which kind, by the properties the value has. The original
// copyright notice and MIT license are preserved in LICENSE.
//
// The package has one build (index.js), which every export condition loads.
//
// The checks read properties and nothing else, so any value of npmgo's model of JavaScript values can be given (see
// internal/js): a stream is an object (typeof "object", not null) whose pipe is a function; a writable one also has
// writable not false, a function _write and an object (or null) _writableState; a readable one readable not false, a
// function _read and an object (or null) _readableState; a duplex one is both; a transform one is a duplex one with a
// function _transform. The properties are read as JavaScript reads them, a host object's through its Get. npmgo has no
// port of Node's streams: a Go value that stands for one is a value with those properties.
package isstream

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
)

// IsStream is the module, isStream(stream).
func IsStream(stream any) bool {
	return !js.Same(stream, nil) &&
		js.TypeOf(stream) == "object" &&
		js.TypeOf(jsop.Get(stream, "pipe")) == "function"
}

// Writable is isStream.writable(stream).
func Writable(stream any) bool {
	return IsStream(stream) &&
		!js.Same(jsop.Get(stream, "writable"), false) &&
		js.TypeOf(jsop.Get(stream, "_write")) == "function" &&
		js.TypeOf(jsop.Get(stream, "_writableState")) == "object"
}

// Readable is isStream.readable(stream).
func Readable(stream any) bool {
	return IsStream(stream) &&
		!js.Same(jsop.Get(stream, "readable"), false) &&
		js.TypeOf(jsop.Get(stream, "_read")) == "function" &&
		js.TypeOf(jsop.Get(stream, "_readableState")) == "object"
}

// Duplex is isStream.duplex(stream).
func Duplex(stream any) bool {
	return Writable(stream) &&
		Readable(stream)
}

// Transform is isStream.transform(stream).
func Transform(stream any) bool {
	return Duplex(stream) &&
		js.TypeOf(jsop.Get(stream, "_transform")) == "function"
}
