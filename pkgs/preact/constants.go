// Copyright (c) 2015-present Jason Miller. MIT License; see LICENSE.
// Translated to Go by the npmgo contributors from preact 10.28.4, src/constants.js.

package preact

import (
	"regexp"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

// The vnode flags (vnode._flags).
const (
	// MODE_HYDRATE is normal hydration that attaches to a DOM tree but does not diff it.
	MODE_HYDRATE = 1 << 5
	// MODE_SUSPENDED signifies this VNode suspended on the previous render.
	MODE_SUSPENDED = 1 << 7
	// INSERT_VNODE indicates that this node needs to be inserted while patching children.
	INSERT_VNODE = 1 << 2
	// MATCHED indicates a VNode has been matched with another VNode in the diff.
	MATCHED = 1 << 1
	// RESET_MODE resets all mode flags.
	RESET_MODE = ^(MODE_HYDRATE | MODE_SUSPENDED)
)

// The namespaces preact creates elements in.
const (
	SVG_NAMESPACE   = "http://www.w3.org/2000/svg"
	XHTML_NAMESPACE = "http://www.w3.org/1999/xhtml"
	MATH_NAMESPACE  = "http://www.w3.org/1998/Math/MathML"
)

// EMPTY_OBJ is preact's shared empty object (the global context of a root, the props of an absent old vnode).
var EMPTY_OBJ = &jsvalue.Object{}

// emptyVNode is EMPTY_OBJ in the places preact uses it as a vnode (the old vnode of a mount): every
// property reads undefined.
var emptyVNode = &VNode{Original: jsvalue.Undefined{}, Props: jsvalue.Undefined{}, Key: jsvalue.Undefined{},
	Ref: jsvalue.Undefined{}, Type: jsvalue.Undefined{}, Children: UndefinedChildren,
	DomUndefined: true, ParentUndefined: true, ComponentUndefined: true, empty: true}

// IS_NON_DIMENSIONAL matches the style properties whose numbers get no "px" unit:
// /acit|ex(?:s|g|n|p|$)|rph|grid|ows|mnc|ntw|ine[ch]|zoo|^ord|itera/i. A JavaScript regular expression without
// the u flag folds case within ASCII only, where Go's (?i) also matches U+017F (long s) for s, so the two s of
// the pattern are written out.
var IS_NON_DIMENSIONAL = regexp.MustCompile(`(?i)acit|ex(?:(?-i:[sS])|g|n|p|$)|rph|grid|ow(?-i:[sS])|mnc|ntw|ine[ch]|zoo|^ord|itera`)
