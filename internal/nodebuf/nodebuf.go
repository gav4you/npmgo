// Package nodebuf is a Go translation of the parts of Node's Buffer, TextEncoder and TextDecoder (Node v25.9.0) that
// the @smithy ports call: Buffer.from(string, encoding) and Buffer.from(arrayBuffer, byteOffset, length) from
// lib/buffer.js, with the string writers of src/string_bytes.cc and deps/nbytes that they call; Buffer's
// toString("utf8") and toString("base64"); and TextEncoder's encode and the "utf-8" TextDecoder's decode
// (lib/internal/encoding.js). The Node.js license is kept in LICENSE.
//
// Values follow npmgo's model of JavaScript values (internal/jsvalue). A Buffer is returned as the Uint8Array it is (a
// *jsvalue.TypedArray of the kind Uint8Array): Buffer's own methods, and Buffer.isBuffer, are not modelled. Strings
// are Go strings, read as JavaScript reads its UTF-16 strings (see Units): a lone surrogate is held as its generalized
// UTF-8 (WTF-8), as the mdast-util-to-markdown port holds one.
//
// What is left out is listed in PROGRESS.md (the @smithy section): chiefly Node's 8 KiB pool, from which a short
// string's Buffer is cut (its byteOffset and its buffer depend on what the process allocated before; here each Buffer
// has a buffer of its own, at offset 0).
package nodebuf

// Error is an error that Node's lib/internal/errors.js makes: a JavaScript error of the class Name (TypeError,
// RangeError) with a code, as `throw new ERR_UNKNOWN_ENCODING(encoding)` throws it. Message is Node's message.
type Error struct {
	Name, Code, Message string
}

func (e *Error) Error() string { return e.Message }

// errBufferOutOfBounds is new ERR_BUFFER_OUT_OF_BOUNDS(name) for a name ("offset" or "length"; Node's message for no
// name, "Attempt to access memory outside buffer bounds", is not reached by fromArrayBuffer).
func errBufferOutOfBounds(name string) *Error {
	return &Error{Name: "RangeError", Code: "ERR_BUFFER_OUT_OF_BOUNDS", Message: `"` + name + `" is outside of buffer bounds`}
}

// errUnknownEncoding is new ERR_UNKNOWN_ENCODING(encoding), for a string encoding (util.format's %s of a string is
// the string).
func errUnknownEncoding(encoding string) *Error {
	return &Error{Name: "TypeError", Code: "ERR_UNKNOWN_ENCODING", Message: "Unknown encoding: " + encoding}
}
