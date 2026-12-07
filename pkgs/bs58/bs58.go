// Copyright (c) 2018 cryptocoinjs. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from bs58 5.0.0 (index.js).

// Package bs58 is a Go translation of the npm package bs58@5.0.0 (https://github.com/cryptocoinjs/bs58): Bitcoin's
// base58 encoding and decoding. The original copyright notice and MIT license are preserved in LICENSE.
//
// The package has one build (index.js), which every export condition loads: base-x (^4.0.0, which resolves to
// base-x 4.0.1, pkgs/base-x) of the base58 alphabet. Module is that codec; Encode, DecodeUnsafe and Decode are its
// functions.
package bs58

import basex "github.com/gav4you/npmgo/pkgs/base-x"

// alphabet is ALPHABET.
const alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

// Module is the module, basex(ALPHABET).
var Module = basex.Base(alphabet)

// Encode is encode(source).
func Encode(source any) string { return Module.Encode(source) }

// DecodeUnsafe is decodeUnsafe(source): the bytes, or undefined.
func DecodeUnsafe(source any) any { return Module.DecodeUnsafe(source) }

// Decode is decode(string).
func Decode(s any) []byte { return Module.Decode(s) }
