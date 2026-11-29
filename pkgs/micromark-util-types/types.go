// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-util-types 2.0.2 (index.d.ts).

// Package micromarkutiltypes holds Go translations of the types of the npm package micromark-util-types@2.0.2
// (https://github.com/micromark/micromark/tree/main/packages/micromark-util-types). The original copyright notice
// and MIT license are preserved in LICENSE.
//
// The package is types only: its index.js exports nothing and all of it is TypeScript declarations (index.d.ts).
// The declarations are translated here as the Go ports of the other micromark packages need them: Code (this file);
// what micromark's tokenizer declares (tokenizer.go: Point, Chunk, Token, Event, State, Effects, Construct, Resolver,
// ContainerState, TokenizeContext, ParseContext and the extension records); and what its HTML compiler declares
// (compile.go: the options, CompileContext, Compile, the handles and Definition). The declarations that only name a
// string or a union of them (ContentType, TokenType, Encoding, Value, LineEnding, and CompileData, the keys of the
// compiler's data) have no Go type: the fields and parameters they describe are strings, or any.
package micromarkutiltypes

// Code is a character code (index.d.ts's `Code`, which is `number | null`).
//
// This is often the same as what `String#charCodeAt()` yields but micromark adds meaning to certain other values.
//
// `null` represents the end of the input stream (called eof). Negative integers are used instead of certain sequences
// of characters (such as line endings and tabs).
//
// A Code is either a number or null. Make one with Num or use Null; the zero Code is the number 0 (codes.nul), not
// null. The number is a float64 because JavaScript lets any number through: a fraction, NaN, an infinity or a value
// outside the range of code units reaches the functions of micromark-util-character as it does there.
//
// Codes compare with == as JavaScript compares them with ===: null equals only null, NaN equals nothing, and -0
// equals 0.
type Code struct {
	num  float64
	null bool
}

// Null is the Code null, the end of the input stream (codes.eof). It is a variable only because Go has no constants
// of a struct type: do not assign to it.
var Null = Code{null: true}

// Num returns the Code of the number x.
func Num(x float64) Code { return Code{num: x} }

// IsNull reports whether c is null (in JavaScript, code === null).
func (c Code) IsNull() bool { return c.null }

// Value is the number c holds, and +0 for null: ToNumber(code), the number JavaScript compares when code meets a
// relational operator (null < 32 is true). Check IsNull first where the original checks code !== null.
func (c Code) Value() float64 { return c.num }
