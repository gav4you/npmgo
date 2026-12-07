// Copyright 2018-2020 Amazon.com, Inc. or its affiliates. All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0
//
// Translated to Go by the npmgo contributors from @smithy/is-array-buffer 4.2.2 (dist-cjs/index.js; dist-es/index.js
// is the same code).

// Package isarraybuffer is a Go translation of the npm package @smithy/is-array-buffer@4.2.2
// (https://github.com/smithy-lang/smithy-typescript): it tells whether a value is an ArrayBuffer. The original
// copyright notice and Apache License 2.0 are preserved in LICENSE.
//
// Values are JavaScript values in npmgo's model (internal/jsvalue): an ArrayBuffer is a *jsvalue.ArrayBuffer.
//
// The package has one build: Node loads dist-cjs (its "main"), bundlers dist-es (its "module"), which is the same code;
// it has no "exports", "browser" or "react-native" field.
package isarraybuffer

import "github.com/gav4you/npmgo/internal/jsvalue"

// IsArrayBuffer is isArrayBuffer(arg): arg instanceof ArrayBuffer, or Object.prototype.toString.call(arg) is
// "[object ArrayBuffer]".
//
// The second clause also holds in JavaScript for an object whose Symbol.toStringTag is "ArrayBuffer" and for an
// ArrayBuffer of another realm; the model has neither (it has no well-known symbols and one realm), so only an
// ArrayBuffer (a non-nil *jsvalue.ArrayBuffer) is one here. A SharedArrayBuffer is not one in JavaScript either.
func IsArrayBuffer(arg any) bool {
	b, ok := arg.(*jsvalue.ArrayBuffer)
	return ok && b != nil
}
