// Copyright (c) 2016 Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from unist-util-visit-parents 6.0.2 (lib/index.js).

// Package unistutilvisitparents is a Go translation of the npm package unist-util-visit-parents@6.0.2
// (https://github.com/syntax-tree/unist-util-visit-parents): it walks a tree, depth-first in preorder, and calls a
// visitor with each node that passes a test and the node's ancestors. The original copyright notice and MIT license
// are preserved in LICENSE.
//
// Values are JavaScript values in npmgo's model, as in unist-util-is (see that package): a tree is typically an
// *Object whose "children" is an *Array of nodes, a test is anything unist-util-is's Convert takes, and a visitor is a
// function: a Go func, which jsvalue.Call calls (missing arguments are undefined), or a function value of another Go
// type (one whose JSTypeOf method reports "function", see unist-util-is), whose CallThis method gets undefined as this.
//
// The visitor may change the tree, as the original's may: each read of a node's children is made again where the
// original makes it, so a visitor that replaces, empties or splices a parent's children (an *Array, which is held by
// reference) changes what the walk visits next, as it does in JavaScript.
//
// The package has one build (lib/index.js), which every export condition loads. Its export "./do-not-use-color" is the
// package do-not-use-color.
package unistutilvisitparents

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
	unistutilis "github.com/gav4you/npmgo/pkgs/unist-util-is"
)

type (
	// Undefined is JavaScript's undefined.
	Undefined = jsvalue.Undefined
	// Object is an ordered JavaScript plain object.
	Object = jsvalue.Object
	// Array is a JavaScript array, held by reference.
	Array = jsvalue.Array
	// Error is JavaScript's Error, which unist-util-is panics with for a test that is no test.
	Error = jsvalue.Error
	// TypeError is JavaScript's TypeError, which VisitParents panics with where V8 throws one.
	TypeError = jsvalue.TypeError
	// RangeError is JavaScript's RangeError: V8's "Maximum call stack size exceeded" (see MaxDepth).
	RangeError = jsvalue.RangeError
	// ThisCaller is a function value that receives this.
	ThisCaller = jsop.ThisCaller
)

const (
	// CONTINUE continues traversing as normal.
	CONTINUE = true
	// EXIT stops traversing immediately.
	EXIT = false
	// SKIP does not traverse this node's children.
	SKIP = "skip"
)

// MaxDepth is the depth of the tree at which VisitParents panics with a *RangeError, V8's "Maximum call stack size
// exceeded": the walk visits a node by a call nested in the calls of its ancestors, and the visit of a node that has
// MaxDepth ancestors panics before the visitor sees it. A tree that holds itself reaches it. The original's recursion
// ends where V8's stack runs out: on Node's main thread, Node v25.9.0 walks a chain of 6,270 nodes at most (6,269
// with unist-util-visit), the same whether V8 has compiled the walk or not; a worker thread's stack is four times as
// large by default. MaxDepth is just above the first, because the walk's memory grows with the square of the depth:
// each node's ancestors are an array of their own (the original's parents.concat(node)), all of them held until the
// walk comes back up: 0.32 GB at MaxDepth.
const MaxDepth = 6300

// empty is the original's const empty = []: the result of a visitor that returns null or undefined. Nothing outside
// the walk sees it.
var empty = jsvalue.NewArray()

// VisitParents visits nodes, with ancestral information.
//
// This algorithm performs depth-first tree traversal in preorder (NLR) or if reverse is given, in reverse preorder
// (NRL).
//
// args are, in order, the original's test, visitor and reverse; a missing one is undefined. As in the original, the
// test may be left out: when the first is a function and the second is not, the first is the visitor and the second
// reverse.
//
// The visitor is called as visitor(node, parents), where parents is an *Array of the node's ancestors (the same array
// for the children of one parent: a visitor that changes it changes what their test sees). What it returns says what
// to do next:
//   - EXIT (false), or an array whose first element is false: stop the walk;
//   - SKIP ("skip"), or an array whose first element is "skip": do not walk the node's children;
//   - a number, or an array whose second element is a number: walk on from that index of the parent's children (for
//     the parent's children, which may have been changed);
//   - anything else (CONTINUE, nil, undefined): walk on.
//
// A test that is not falsy is checked with unist-util-is's Convert, as check(node, index, parent): the visitor is
// called only for the nodes that pass. Without a test (or with "", which is falsy), the visitor is called for every
// value the walk reaches, nodes or not. The walk reaches each value of the children of a node with truthy children
// (by index, while the index is within children.length); reaching a value that is not an object (or a function)
// panics with V8's TypeError, as the original's `'children' in node` throws, after the visitor has been called with it
// if there is no test.
func VisitParents(tree any, args ...any) {
	test, visitor, reverse := arg(args, 0), arg(args, 1), arg(args, 2)
	var check any = Undefined{}

	if js.IsFunction(test) && !js.IsFunction(visitor) {
		reverse = visitor
		visitor = test
	} else {
		check = test
	}

	w := &walk{
		test:    test,
		visitor: visitor,
		reverse: reverse,
		is:      unistutilis.Convert(check),
		step:    1,
	}
	if js.Truthy(reverse) {
		w.step = -1
	}

	w.factory(tree, Undefined{}, jsvalue.NewArray(), 0)
}

// walk holds VisitParents's arguments and what it made of them, which the original's closures share.
type walk struct {
	test, visitor, reverse any
	is                     *unistutilis.Check
	step                   float64
}

// factory visits node, at index of the last of parents; depth is the number of its ancestors.
//
// The original's factory names the function it returns for V8's stack traces, 'node (' + color(type<name>) + ')'
// (see do-not-use-color), and returns it to be called. Only a stack trace shows the name, and Go has no function names
// to set, so the port keeps none and visits the node at once; but it first makes what the naming does to the node
// (nameReads), which a getter sees.
func (w *walk) factory(node, index any, parents *Array, depth int) any {
	if depth >= MaxDepth {
		panic(&RangeError{Message: "Maximum call stack size exceeded"})
	}
	nameReads(node)
	return w.visit(node, index, parents, depth)
}

// nameReads makes the reads of node's properties that the original's factory makes to name the function that visits
// node, in its order, and the + of them, which throws V8's TypeError for a symbol:
//
//	const value = node && typeof node === 'object' ? node : {}
//	if (typeof value.type === 'string') {
//	  const name = typeof value.tagName === 'string' ? value.tagName
//	    : typeof value.name === 'string' ? value.name : undefined
//	  ... color(node.type + (name ? '<' + name + '>' : '')) ...
//	}
//
// The model's plain objects have no getters, so only a host object (internal/js's Getter) can tell; a getter may also
// give another value at each read, which is why the second reads are made. A value that is not an object (or is a
// function) reads as {}, whose type is undefined. color and the rest of the name only join strings.
func nameReads(node any) {
	if !js.Truthy(node) || js.TypeOf(node) != "object" {
		return
	}
	if js.TypeOf(jsop.Get(node, "type")) != "string" {
		return
	}
	var name any = Undefined{}
	if js.TypeOf(jsop.Get(node, "tagName")) == "string" {
		name = jsop.Get(node, "tagName")
	} else if js.TypeOf(jsop.Get(node, "name")) == "string" {
		name = jsop.Get(node, "name")
	}
	typ := jsop.Get(node, "type")
	var suffix any = ""
	if js.Truthy(name) {
		suffix = jsop.Add(jsop.Add("<", name), ">")
	}
	_ = jsop.Add(typ, suffix)
}

// visit is the original's visit(): it calls the visitor with node if node passes the test, then walks node's children
// unless the visitor said otherwise. It returns the clean result of the visitor (toResult), or the result that ended
// the walk below.
func (w *walk) visit(node, index any, parents *Array, depth int) any {
	result := any(empty)
	var subresult any
	var offset any
	var grandparents *Array

	if !js.Truthy(w.test) || w.is.Call(node, index, orUndefined(at(parents, jsop.Add(parents.Len(), -1)))) {
		result = toResult(jsop.Call(w.visitor, Undefined{}, "visitor", node, parents))

		if js.Same(jsop.Get(result, "0"), EXIT) {
			return result
		}
	}

	if js.Has(node, "children") && js.Truthy(jsop.Get(node, "children")) {
		nodeAsParent := node

		if js.Truthy(jsop.Get(nodeAsParent, "children")) && !js.Same(jsop.Get(result, "0"), SKIP) {
			if js.Truthy(w.reverse) {
				offset = jsop.Add(jsop.Get(jsop.Get(nodeAsParent, "children"), "length"), w.step)
			} else {
				offset = jsop.Add(-1.0, w.step)
			}
			grandparents = concat(parents, nodeAsParent)

			for jsop.Greater(offset, -1.0) && jsop.Less(offset, jsop.Get(jsop.Get(nodeAsParent, "children"), "length")) {
				child := jsop.Get(jsop.Get(nodeAsParent, "children"), jsop.Key(offset))

				subresult = w.factory(child, offset, grandparents, depth+1)

				if js.Same(jsop.Get(subresult, "0"), EXIT) {
					return subresult
				}

				if js.TypeOf(jsop.Get(subresult, "1")) == "number" {
					offset = jsop.Get(subresult, "1")
				} else {
					offset = jsop.Add(offset, w.step)
				}
			}
		}
	}

	return result
}

// toResult turns a return value into a clean result: an array as it is, a number n as [CONTINUE, n], null and
// undefined as empty, anything else v as [v].
func toResult(value any) any {
	if jsvalue.IsArray(value) {
		return value
	}

	if js.TypeOf(value) == "number" {
		return jsvalue.NewArray(CONTINUE, value)
	}

	if jsvalue.IsNullish(value) {
		return empty
	}
	return jsvalue.NewArray(value)
}

// at is parents[i] for a number i: its element, or undefined (for -1, of an empty array).
func at(parents *Array, i any) any { return jsop.Get(parents, jsop.Key(i)) }

// orUndefined is v || undefined.
func orUndefined(v any) any {
	if js.Truthy(v) {
		return v
	}
	return Undefined{}
}

// concat is parents.concat(node): a new array of the elements of parents, then node, made in one allocation of the
// size it needs. node is never an array: an array has no children ('children' in [] is false), so it is never a
// parent.
func concat(parents *Array, node any) *Array {
	items := make([]any, parents.Len()+1)
	copy(items, parents.Items())
	items[len(items)-1] = node
	out := jsvalue.NewArray()
	*out.Ref() = items
	return out
}

// arg is the i-th argument of a call, undefined when it is missing.
func arg(args []any, i int) any {
	if i < len(args) {
		return args[i]
	}
	return Undefined{}
}
