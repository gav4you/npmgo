// Copyright (c) 2017 Evgeny Poberezkin. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from fast-deep-equal 3.1.3 (es6/react.js).

// Package react is the Go translation of fast-deep-equal@3.1.3's es6/react.js: the deep equality of
// pkgs/fast-deep-equal/es6 (Maps, Sets and ArrayBuffer views) that skips the _owner property of a React element, as
// pkgs/fast-deep-equal/react does. The package has no "exports", so a program loads this build by its path
// ("fast-deep-equal/es6/react"). The original copyright notice and MIT license are preserved in LICENSE.
package react

import "github.com/gav4you/npmgo/pkgs/fast-deep-equal/internal/variant"

// MaxDepth bounds the nested calls of Equal (see pkgs/fast-deep-equal).
const MaxDepth = variant.MaxDepth

// Equal is the module, equal(a, b).
func Equal(a, b any) bool { return variant.Equal{ES6: true, React: true}.Equal(a, b) }
