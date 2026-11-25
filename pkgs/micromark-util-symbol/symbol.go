// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-util-symbol 2.0.1 (lib/default.js; the tables of
// lib/codes.js, constants.js, types.js and values.js are generated into tables.go).

// Package micromarkutilsymbol is a Go translation of the npm package micromark-util-symbol@2.0.1
// (https://github.com/micromark/micromark/tree/main/packages/micromark-util-symbol): micromark's symbols, the
// character codes, constants, token types and string values that micromark's packages name instead of writing
// literals. The original copyright notice and MIT license are preserved in LICENSE.
//
// The module exports four plain objects, codes, constants, types and values (lib/default.js). Each is a struct value
// here, Codes, Constants, Types and Values, with one field per key, in key order; the js tag of a field is its key
// (carriageReturn is CarriageReturn `js:"carriageReturn"`). The tables are generated from the original by
// tools/gen_micromark.cjs, with the comments of the original.
//
// Value types: every code is a micromarkutiltypes.Code (codes.eof is null, the others are numbers), and a constant is
// a float64 (a JavaScript number) or a string as its value is. Types and Values hold strings.
//
// In JavaScript the objects are not frozen, so a program can assign to them, and in Go the four variables can be
// assigned to as well; micromark itself never does either. micromark's build replaces the uses of these objects
// with their values ("This module is compiled away!"), so a change made at run time reaches only code that reads the
// objects.
package micromarkutilsymbol
