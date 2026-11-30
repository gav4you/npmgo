// Copyright (c) 2015 Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from unist-util-visit 5.1.0 (lib/index.js).

// Package unistutilvisit is a Go translation of the npm package unist-util-visit@5.1.0
// (https://github.com/syntax-tree/unist-util-visit): it walks a tree, depth-first in preorder, and calls a visitor
// with each node that passes a test, the node's index in its parent and the parent. The original copyright notice and
// MIT license are preserved in LICENSE.
//
// It is unist-util-visit-parents's walk (see that package, also for the values it takes and MaxDepth), with a visitor
// that gets the node's parent and index instead of all its ancestors.
//
// The package has one build (lib/index.js), which every export condition loads.
package unistutilvisit

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
	unistutilvisitparents "github.com/gav4you/npmgo/pkgs/unist-util-visit-parents"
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
	// TypeError is JavaScript's TypeError, which Visit panics with where V8 throws one.
	TypeError = jsvalue.TypeError
	// RangeError is JavaScript's RangeError: V8's "Maximum call stack size exceeded" (see MaxDepth).
	RangeError = jsvalue.RangeError
	// ThisCaller is a function value that receives this.
	ThisCaller = jsop.ThisCaller
)

const (
	// CONTINUE continues traversing as normal.
	CONTINUE = unistutilvisitparents.CONTINUE
	// EXIT stops traversing immediately.
	EXIT = unistutilvisitparents.EXIT
	// SKIP does not traverse this node's children.
	SKIP = unistutilvisitparents.SKIP
)

// MaxDepth is unist-util-visit-parents's: the depth of the tree at which Visit panics with a *RangeError, V8's
// "Maximum call stack size exceeded" (Node v25.9.0 walks a chain of 6,269 nodes at most on its main thread).
const MaxDepth = unistutilvisitparents.MaxDepth

// Visit visits nodes.
//
// This algorithm performs depth-first tree traversal in preorder (NLR) or if reverse is given, in reverse preorder
// (NRL).
//
// args are, in order, the original's testOrVisitor, visitorOrReverse and maybeReverse; a missing one is undefined.
// When the first is a function and the second is not, the test is left out: the first is the visitor and the second
// reverse. Otherwise they are the test, the visitor and reverse.
//
// The visitor is called as visitor(node, index, parent): parent is the node's parent (the last of its ancestors), or
// undefined for the root, and index is parent.children.indexOf(node), read when the visitor is called: the first
// index at which the node is in its parent's children (-1 when it is not there any more), as a float64, or undefined
// for the root. It returns what unist-util-visit-parents's visitor returns (see VisitParents there).
func Visit(tree any, args ...any) {
	testOrVisitor, visitorOrReverse, maybeReverse := arg(args, 0), arg(args, 1), arg(args, 2)
	var reverse, test, visitor any = Undefined{}, Undefined{}, Undefined{}

	if js.IsFunction(testOrVisitor) && !js.IsFunction(visitorOrReverse) {
		test = Undefined{}
		visitor = testOrVisitor
		reverse = visitorOrReverse
	} else {
		test = testOrVisitor
		visitor = visitorOrReverse
		reverse = maybeReverse
	}

	overload := func(node, parents any) any {
		parent := jsop.Get(parents, jsop.Key(jsop.Add(jsop.Get(parents, "length"), -1.0)))
		var index any = Undefined{}
		if js.Truthy(parent) {
			index = jsop.IndexOf(jsop.Get(parent, "children"), "parent.children.indexOf", node)
		}
		return jsop.Call(visitor, Undefined{}, "visitor", node, index, parent)
	}

	unistutilvisitparents.VisitParents(tree, test, overload, reverse)
}

// arg is the i-th argument of a call, undefined when it is missing.
func arg(args []any, i int) any {
	if i < len(args) {
		return args[i]
	}
	return Undefined{}
}
