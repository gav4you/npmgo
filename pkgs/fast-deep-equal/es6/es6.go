// Copyright (c) 2017 Evgeny Poberezkin. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from fast-deep-equal 3.1.3 (es6/index.js).

// Package es6 is the Go translation of fast-deep-equal@3.1.3's es6/index.js: the deep equality of pkgs/fast-deep-equal
// that also compares Maps (their keys by SameValueZero, their values deeply), Sets (their values by SameValueZero) and
// ArrayBuffer views (typed arrays, a []byte, DataViews: their elements by strict equality). The package has no
// "exports", so a program loads this build by its path ("fast-deep-equal/es6"). The original copyright notice and MIT
// license are preserved in LICENSE.
//
// Two distinct DataViews of the same constructor never compare: the original's loop counts down from their length,
// which a DataView does not have (undefined), and never ends; neither does Equal (the tests check both).
package es6

import "github.com/gav4you/npmgo/pkgs/fast-deep-equal/internal/variant"

// MaxDepth bounds the nested calls of Equal (see pkgs/fast-deep-equal).
const MaxDepth = variant.MaxDepth

// Equal is the module, equal(a, b).
func Equal(a, b any) bool { return variant.Equal{ES6: true}.Equal(a, b) }
