// Copyright (c) Isaac Z. Schlueter and Contributors. ISC License (see LICENSE).
// Translated to Go by the npmgo contributors from yallist 4.0.0 (yallist.js and iterator.js).

// Package yallist is a Go translation of the npm package yallist@4.0.0 (https://github.com/isaacs/yallist): a doubly
// linked list. The original copyright notice and ISC license are preserved in LICENSE.
//
// The package has one build (yallist.js, which adds iterator.js's Symbol.iterator), which every export condition
// loads. Its module is the constructor Yallist (New here, which is also Yallist.create, and which works with and
// without new), with Yallist.Node (NewNode).
//
// A *Yallist and a *Node are JavaScript objects of those classes: their own properties (a list's tail, head and length,
// a node's list, value, prev and next, and any a program adds) are held in order and are read and assigned as
// JavaScript reads and assigns them (Get, Set, Keys), so that a list whose nodes or length a program changes behaves
// as the original does with them: the methods read each property where the original reads it, and work on any values
// they find there (a length that is a string, a next that is a plain object), with JavaScript's operators and V8's
// TypeErrors. The prototype's methods are Go methods of *Yallist; called with another this (by .call), they have no Go
// form. A list that a program makes cyclic makes the methods that walk it run for ever, as in the original.
package yallist

import (
	"math"
	"math/big"
	"strconv"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// TypeError is JavaScript's TypeError, which the methods panic with where V8 throws one.
	TypeError = jsvalue.TypeError
	// RangeError is JavaScript's RangeError (toArray of a length that is no array length).
	RangeError = jsvalue.RangeError
	// Error is JavaScript's Error ("removing node which does not belong to this list"), and the *jsvalue.Error the
	// methods panic with for what they do not model.
	Error = jsvalue.Error
)

// Yallist is an instance of Yallist.
type Yallist struct{ props *jsvalue.Object }

// Node is an instance of Yallist.Node.
type Node struct{ props *jsvalue.Object }

// Get reads property key: an own property, or undefined (the prototype's methods are Go methods).
func (y *Yallist) Get(key string) any { return y.props.Get(key) }

// Set assigns property key.
func (y *Yallist) Set(key string, value any) { y.props.Put(key, value) }

// Has is the `in` operator for an own property.
func (y *Yallist) Has(key string) bool { return y.props.Has(key) }

// Keys lists the own enumerable keys (Object.keys).
func (y *Yallist) Keys() []string { return y.props.Keys() }

// JSConstructorName is the class's name.
func (y *Yallist) JSConstructorName() string { return "Yallist" }

// Get reads property key: an own property, or undefined.
func (n *Node) Get(key string) any { return n.props.Get(key) }

// Set assigns property key.
func (n *Node) Set(key string, value any) { n.props.Put(key, value) }

// Has is the `in` operator for an own property.
func (n *Node) Has(key string) bool { return n.props.Has(key) }

// Keys lists the own enumerable keys (Object.keys).
func (n *Node) Keys() []string { return n.props.Keys() }

// JSConstructorName is the class's name.
func (n *Node) JSConstructorName() string { return "Node" }

// get is v[key].
func get(v any, key string) any { return jsop.Get(v, key) }

// set is the assignment v[key] = value of strict code.
func set(v any, key string, value any) {
	switch x := v.(type) {
	case *Yallist:
		if x != nil {
			x.Set(key, value)
			return
		}
	case *Node:
		if x != nil {
			x.Set(key, value)
			return
		}
	case *jsvalue.Object:
		if x != nil {
			x.Put(key, value)
			return
		}
	case interface{ Set(string, any) }:
		if !jsvalue.IsNull(v) {
			x.Set(key, value)
			return
		}
	}
	if jsvalue.IsNullish(v) {
		panic(js.SetError(v, key))
	}
	if js.IsObject(v) {
		panic(&Error{Message: "yallist: an assignment to a value of this kind is not modelled"})
	}
	panic(js.TypeError("Cannot create property '" + key + "' on " + js.TypeOf(v) + " '" + js.Describe(v) + "'"))
}

// numeric is ToNumeric(v) of a primitive or an object (by its string form): a float64, or a *big.Int.
func numeric(v any) any {
	if b, ok := v.(*big.Int); ok && b != nil {
		return b
	}
	return jsvalue.ToNumber(v)
}

// inc is v + 1 of ++ (a BigInt stays one).
func inc(v any) any {
	switch n := numeric(v).(type) {
	case *big.Int:
		return new(big.Int).Add(n, big.NewInt(1))
	default:
		return n.(float64) + 1
	}
}

// dec is v - 1 of --.
func dec(v any) any {
	switch n := numeric(v).(type) {
	case *big.Int:
		return new(big.Int).Sub(n, big.NewInt(1))
	default:
		return n.(float64) - 1
	}
}

// sub is a - b of a value and a number (a BigInt throws V8's TypeError).
func sub(a any, b float64) any {
	switch n := numeric(a).(type) {
	case *big.Int:
		panic(js.TypeError("Cannot mix BigInt and other types, use explicit conversions"))
	default:
		return n.(float64) - b
	}
}

// isNull is v === null.
func isNull(v any) bool { return js.Same(v, nil) }

// call is fn.call(this, args...) where the original calls a function by its call: V8's TypeError for a value with no
// call (expr is the value's source text).
func call(fn any, expr string, this any, args ...any) any {
	if js.IsFunction(fn) {
		return jsop.Call(fn, this, expr, args...)
	}
	if jsvalue.IsNullish(fn) {
		panic(js.ReadError(fn, "call"))
	}
	if js.IsFunction(get(fn, "call")) {
		panic(&Error{Message: "yallist: a call method of an object's own is not modelled"})
	}
	panic(js.NotAFunction(expr + ".call"))
}

// New is the module, Yallist(...args) and new Yallist(...args) (and Yallist.create): a list of the items of list where
// it has a forEach function (an array, a Map's or a Set's values, a typed array, a list, or an object's own forEach,
// called with a function that pushes its first argument), or of the arguments otherwise.
func New(args ...any) *Yallist {
	self := &Yallist{props: jsvalue.NewObject()}

	self.Set("tail", nil)
	self.Set("head", nil)
	self.Set("length", 0.0)

	var list any = jsvalue.Undefined{}
	if len(args) > 0 {
		list = args[0]
	}
	if jsvalue.Truthy(list) && hasForEach(list) {
		forEach(list, func(item any) { self.Push(item) })
	} else if len(args) > 0 {
		for _, a := range args {
			self.Push(a)
		}
	}

	return self
}

// hasForEach is typeof list.forEach === 'function'.
func hasForEach(list any) bool {
	switch list.(type) {
	case *Yallist, *jsvalue.Map, *jsvalue.Set, []byte, *jsvalue.TypedArray:
		return true
	}
	if jsvalue.IsArray(list) {
		return true
	}
	return js.IsFunction(get(list, "forEach"))
}

// forEach is list.forEach(function (item) { ... }).
func forEach(list any, f func(item any)) {
	switch l := list.(type) {
	case *Yallist:
		l.ForEach(jsfuncOf(func(args ...any) any { f(arg(args, 0)); return jsvalue.Undefined{} }))
		return
	case *jsvalue.Map:
		for _, v := range l.Values() {
			f(v)
		}
		return
	case *jsvalue.Set:
		for _, v := range l.Values() {
			f(v)
		}
		return
	case []byte, *jsvalue.TypedArray:
		n := int(jsvalue.ToNumber(get(list, "length")))
		for i := 0; i < n; i++ {
			f(get(list, strconv.Itoa(i)))
		}
		return
	}
	if jsvalue.IsArray(list) {
		for _, v := range jsvalue.Items(list) {
			f(v)
		}
		return
	}
	jsop.Call(get(list, "forEach"), list, "list.forEach",
		jsfuncOf(func(args ...any) any { f(arg(args, 0)); return jsvalue.Undefined{} }))
}

// jsfuncOf is a function value (of length 1, as function (item) { ... } is) whose body is f.
func jsfuncOf(f func(args ...any) any) *jsfunc.Func {
	return jsfunc.New("", 1, func(_ any, args ...any) any { return f(args...) })
}

func arg(args []any, i int) any {
	if i < len(args) {
		return args[i]
	}
	return jsvalue.Undefined{}
}

// NewNode is Yallist.Node(value, prev, next, list) and new Yallist.Node(...): a node of list between prev and next,
// which it links to it (where they are truthy).
func NewNode(value, prev, next, list any) *Node {
	this := &Node{props: jsvalue.NewObject()}

	this.Set("list", list)
	this.Set("value", value)

	if jsvalue.Truthy(prev) {
		set(prev, "next", this)
		this.Set("prev", prev)
	} else {
		this.Set("prev", nil)
	}

	if jsvalue.Truthy(next) {
		set(next, "prev", this)
		this.Set("next", next)
	} else {
		this.Set("next", nil)
	}
	return this
}

// RemoveNode is removeNode(node): it unlinks node, which must be a node of this list, and gives the node after it.
func (y *Yallist) RemoveNode(node any) any {
	if !js.Same(get(node, "list"), y) {
		panic(&Error{Message: "removing node which does not belong to this list"})
	}

	next := get(node, "next")
	prev := get(node, "prev")

	if jsvalue.Truthy(next) {
		set(next, "prev", prev)
	}

	if jsvalue.Truthy(prev) {
		set(prev, "next", next)
	}

	if js.Same(node, y.Get("head")) {
		y.Set("head", next)
	}
	if js.Same(node, y.Get("tail")) {
		y.Set("tail", prev)
	}

	list := get(node, "list")
	set(list, "length", dec(get(list, "length")))
	set(node, "next", nil)
	set(node, "prev", nil)
	set(node, "list", nil)

	return next
}

// removeFrom is node.list.removeNode(node).
func removeFrom(list, node any) {
	if l, ok := list.(*Yallist); ok && l != nil {
		l.RemoveNode(node)
		return
	}
	if jsvalue.IsNullish(list) {
		panic(js.ReadError(list, "removeNode"))
	}
	m := get(list, "removeNode")
	if !js.IsFunction(m) {
		panic(js.NotAFunction("node.list.removeNode"))
	}
	jsop.Call(m, list, "node.list.removeNode", node)
}

// UnshiftNode is unshiftNode(node): it moves node (from its list) to the head of this one.
func (y *Yallist) UnshiftNode(node any) {
	if js.Same(node, y.Get("head")) {
		return
	}

	if jsvalue.Truthy(get(node, "list")) {
		removeFrom(get(node, "list"), node)
	}

	head := y.Get("head")
	set(node, "list", y)
	set(node, "next", head)
	if jsvalue.Truthy(head) {
		set(head, "prev", node)
	}

	y.Set("head", node)
	if !jsvalue.Truthy(y.Get("tail")) {
		y.Set("tail", node)
	}
	y.Set("length", inc(y.Get("length")))
}

// PushNode is pushNode(node): it moves node (from its list) to the tail of this one.
func (y *Yallist) PushNode(node any) {
	if js.Same(node, y.Get("tail")) {
		return
	}

	if jsvalue.Truthy(get(node, "list")) {
		removeFrom(get(node, "list"), node)
	}

	tail := y.Get("tail")
	set(node, "list", y)
	set(node, "prev", tail)
	if jsvalue.Truthy(tail) {
		set(tail, "next", node)
	}

	y.Set("tail", node)
	if !jsvalue.Truthy(y.Get("head")) {
		y.Set("head", node)
	}
	y.Set("length", inc(y.Get("length")))
}

// Push is push(...items): it adds each item at the tail, and gives the length.
func (y *Yallist) Push(items ...any) any {
	for _, item := range items {
		push(y, item)
	}
	return y.Get("length")
}

// Unshift is unshift(...items): it adds each item at the head, and gives the length.
func (y *Yallist) Unshift(items ...any) any {
	for _, item := range items {
		unshift(y, item)
	}
	return y.Get("length")
}

// Pop is pop(): the tail's value, removed, or undefined.
func (y *Yallist) Pop() any {
	if !jsvalue.Truthy(y.Get("tail")) {
		return jsvalue.Undefined{}
	}

	res := get(y.Get("tail"), "value")
	y.Set("tail", get(y.Get("tail"), "prev"))
	if jsvalue.Truthy(y.Get("tail")) {
		set(y.Get("tail"), "next", nil)
	} else {
		y.Set("head", nil)
	}
	y.Set("length", dec(y.Get("length")))
	return res
}

// Shift is shift(): the head's value, removed, or undefined.
func (y *Yallist) Shift() any {
	if !jsvalue.Truthy(y.Get("head")) {
		return jsvalue.Undefined{}
	}

	res := get(y.Get("head"), "value")
	y.Set("head", get(y.Get("head"), "next"))
	if jsvalue.Truthy(y.Get("head")) {
		set(y.Get("head"), "prev", nil)
	} else {
		y.Set("tail", nil)
	}
	y.Set("length", dec(y.Get("length")))
	return res
}

// thisp is thisp || this.
func (y *Yallist) thisp(thisp []any) any {
	if len(thisp) > 0 && jsvalue.Truthy(thisp[0]) {
		return thisp[0]
	}
	return y
}

// ForEach is forEach(fn, thisp): fn.call(thisp || this, value, index, this) for each value from the head.
func (y *Yallist) ForEach(fn any, thisp ...any) {
	this := y.thisp(thisp)
	walker := y.Get("head")
	for i := 0.0; !isNull(walker); i++ {
		call(fn, "fn", this, get(walker, "value"), i, y)
		walker = get(walker, "next")
	}
}

// ForEachReverse is forEachReverse(fn, thisp): from the tail, with the indices from length - 1 down.
func (y *Yallist) ForEachReverse(fn any, thisp ...any) {
	this := y.thisp(thisp)
	walker := y.Get("tail")
	for i := sub(y.Get("length"), 1); !isNull(walker); i = dec(i) {
		call(fn, "fn", this, get(walker, "value"), i, y)
		walker = get(walker, "prev")
	}
}

// GetAt is get(n) of the prototype (Get reads a property): the value of the n-th node from the head, or undefined.
func (y *Yallist) GetAt(n any) any {
	i := 0.0
	walker := y.Get("head")
	for ; !isNull(walker) && jsop.Less(i, n); i++ {
		// abort out of the list early if we hit a cycle
		walker = get(walker, "next")
	}
	if js.Same(i, n) && !isNull(walker) {
		return get(walker, "value")
	}
	return jsvalue.Undefined{}
}

// GetReverse is getReverse(n): the value of the n-th node from the tail, or undefined.
func (y *Yallist) GetReverse(n any) any {
	i := 0.0
	walker := y.Get("tail")
	for ; !isNull(walker) && jsop.Less(i, n); i++ {
		// abort out of the list early if we hit a cycle
		walker = get(walker, "prev")
	}
	if js.Same(i, n) && !isNull(walker) {
		return get(walker, "value")
	}
	return jsvalue.Undefined{}
}

// Map is map(fn, thisp): a new list of fn.call(thisp || this, value, this) of each value from the head.
func (y *Yallist) Map(fn any, thisp ...any) *Yallist {
	this := y.thisp(thisp)
	res := New()
	for walker := y.Get("head"); !isNull(walker); {
		res.Push(call(fn, "fn", this, get(walker, "value"), y))
		walker = get(walker, "next")
	}
	return res
}

// MapReverse is mapReverse(fn, thisp): Map from the tail.
func (y *Yallist) MapReverse(fn any, thisp ...any) *Yallist {
	this := y.thisp(thisp)
	res := New()
	for walker := y.Get("tail"); !isNull(walker); {
		res.Push(call(fn, "fn", this, get(walker, "value"), y))
		walker = get(walker, "prev")
	}
	return res
}

// Reduce is reduce(fn, initial): fn(acc, value, index) over the values from the head, from initial where it is given,
// and from the head's value otherwise (TypeError for an empty list).
func (y *Yallist) Reduce(fn any, initial ...any) any {
	var acc any
	walker := y.Get("head")
	if len(initial) > 0 {
		acc = initial[0]
	} else if jsvalue.Truthy(y.Get("head")) {
		walker = get(y.Get("head"), "next")
		acc = get(y.Get("head"), "value")
	} else {
		panic(&TypeError{Message: "Reduce of empty list with no initial value"})
	}

	for i := 0.0; !isNull(walker); i++ {
		acc = jsop.Call(fn, jsvalue.Undefined{}, "fn", acc, get(walker, "value"), i)
		walker = get(walker, "next")
	}

	return acc
}

// ReduceReverse is reduceReverse(fn, initial): Reduce from the tail, with the indices from length - 1 down.
func (y *Yallist) ReduceReverse(fn any, initial ...any) any {
	var acc any
	walker := y.Get("tail")
	if len(initial) > 0 {
		acc = initial[0]
	} else if jsvalue.Truthy(y.Get("tail")) {
		walker = get(y.Get("tail"), "prev")
		acc = get(y.Get("tail"), "value")
	} else {
		panic(&TypeError{Message: "Reduce of empty list with no initial value"})
	}

	for i := sub(y.Get("length"), 1); !isNull(walker); i = dec(i) {
		acc = jsop.Call(fn, jsvalue.Undefined{}, "fn", acc, get(walker, "value"), i)
		walker = get(walker, "prev")
	}

	return acc
}

// newArray is new Array(length): an array of that many undefined elements for a number length that is an array
// length (V8's RangeError for another number), and the array [length] for any other value.
func newArray(length any) []any {
	if jsvalue.IsNumber(length) {
		f := jsvalue.Float(length)
		if f < 0 || f > math.MaxUint32 || f != math.Trunc(f) {
			panic(&RangeError{Message: "Invalid array length"})
		}
		out := make([]any, int(f))
		for i := range out {
			out[i] = jsvalue.Undefined{}
		}
		return out
	}
	return []any{length}
}

// toArrayFrom is the loop of toArray and toArrayReverse: arr[i] = walker.value for each node from start by step.
func toArrayFrom(length, start any, step string) *jsvalue.Array {
	arr := newArray(length)
	walker := start
	for i := 0; !isNull(walker); i++ {
		if i < len(arr) {
			arr[i] = get(walker, "value")
		} else {
			arr = append(arr, get(walker, "value"))
		}
		walker = get(walker, step)
	}
	return jsvalue.NewArray(arr...)
}

// ToArray is toArray(): the values from the head, in an array of the list's length.
func (y *Yallist) ToArray() *jsvalue.Array {
	return toArrayFrom(y.Get("length"), y.Get("head"), "next")
}

// ToArrayReverse is toArrayReverse(): the values from the tail.
func (y *Yallist) ToArrayReverse() *jsvalue.Array {
	return toArrayFrom(y.Get("length"), y.Get("tail"), "prev")
}

// bounds is the prelude of slice and sliceReverse: to = to || length (plus length when below 0), from = from || 0
// (plus length when below 0), and whether the slice is empty; then from is at least 0 and to at most length.
func (y *Yallist) bounds(args []any) (from, to any, empty bool) {
	from, to = arg(args, 0), arg(args, 1)
	if !jsvalue.Truthy(to) {
		to = y.Get("length")
	}
	if jsop.Less(to, 0.0) {
		to = jsop.Add(to, y.Get("length"))
	}
	if !jsvalue.Truthy(from) {
		from = 0.0
	}
	if jsop.Less(from, 0.0) {
		from = jsop.Add(from, y.Get("length"))
	}
	if jsop.Less(to, from) || jsop.Less(to, 0.0) {
		return from, to, true
	}
	if jsop.Less(from, 0.0) {
		from = 0.0
	}
	if jsop.Greater(to, y.Get("length")) {
		to = y.Get("length")
	}
	return from, to, false
}

// Slice is slice(from, to): a new list of the values from index from to before to.
func (y *Yallist) Slice(args ...any) *Yallist {
	from, to, empty := y.bounds(args)
	ret := New()
	if empty {
		return ret
	}
	i := 0.0
	walker := y.Get("head")
	for ; !isNull(walker) && jsop.Less(i, from); i++ {
		walker = get(walker, "next")
	}
	for ; !isNull(walker) && jsop.Less(i, to); i, walker = i+1, get(walker, "next") {
		ret.Push(get(walker, "value"))
	}
	return ret
}

// SliceReverse is sliceReverse(from, to): Slice's values from the tail.
func (y *Yallist) SliceReverse(args ...any) *Yallist {
	from, to, empty := y.bounds(args)
	ret := New()
	if empty {
		return ret
	}
	i := y.Get("length")
	walker := y.Get("tail")
	for ; !isNull(walker) && jsop.Greater(i, to); i = dec(i) {
		walker = get(walker, "prev")
	}
	for ; !isNull(walker) && jsop.Greater(i, from); i, walker = dec(i), get(walker, "prev") {
		ret.Push(get(walker, "value"))
	}
	return ret
}

// Splice is splice(start, deleteCount, ...nodes): it removes deleteCount values from start, inserts the values of
// nodes there, and gives the removed values.
func (y *Yallist) Splice(start, deleteCount any, nodes ...any) *jsvalue.Array {
	if jsop.Greater(start, y.Get("length")) {
		start = sub(y.Get("length"), 1)
	}
	if jsop.Less(start, 0.0) {
		start = jsop.Add(y.Get("length"), start)
	}

	i := 0.0
	walker := y.Get("head")
	for ; !isNull(walker) && jsop.Less(i, start); i++ {
		walker = get(walker, "next")
	}

	ret := jsvalue.NewArray()
	for i := 0.0; jsvalue.Truthy(walker) && jsop.Less(i, deleteCount); i++ {
		ret.Push(get(walker, "value"))
		walker = y.RemoveNode(walker)
	}
	if isNull(walker) {
		walker = y.Get("tail")
	}

	if !js.Same(walker, y.Get("head")) && !js.Same(walker, y.Get("tail")) {
		walker = get(walker, "prev")
	}

	for _, node := range nodes {
		walker = insert(y, walker, node)
	}
	return ret
}

// Reverse is reverse(): it reverses the list in place, and gives it.
func (y *Yallist) Reverse() *Yallist {
	head := y.Get("head")
	tail := y.Get("tail")
	for walker := head; !isNull(walker); walker = get(walker, "prev") {
		p := get(walker, "prev")
		set(walker, "prev", get(walker, "next"))
		set(walker, "next", p)
	}
	y.Set("head", tail)
	y.Set("tail", head)
	return y
}

// Values is [...list], the values that the list's iterator (Symbol.iterator, a generator) gives: each node's from the
// head while the node is truthy.
func (y *Yallist) Values() []any {
	out := []any{}
	for walker := y.Get("head"); jsvalue.Truthy(walker); walker = get(walker, "next") {
		out = append(out, get(walker, "value"))
	}
	return out
}

func insert(self *Yallist, node, value any) *Node {
	var inserted *Node
	if js.Same(node, self.Get("head")) {
		inserted = NewNode(value, nil, node, self)
	} else {
		inserted = NewNode(value, node, get(node, "next"), self)
	}

	if isNull(inserted.Get("next")) {
		self.Set("tail", inserted)
	}
	if isNull(inserted.Get("prev")) {
		self.Set("head", inserted)
	}

	self.Set("length", inc(self.Get("length")))

	return inserted
}

func push(self *Yallist, item any) {
	self.Set("tail", NewNode(item, self.Get("tail"), nil, self))
	if !jsvalue.Truthy(self.Get("head")) {
		self.Set("head", self.Get("tail"))
	}
	self.Set("length", inc(self.Get("length")))
}

func unshift(self *Yallist, item any) {
	self.Set("head", NewNode(item, nil, self.Get("head"), self))
	if !jsvalue.Truthy(self.Get("tail")) {
		self.Set("tail", self.Get("head"))
	}
	self.Set("length", inc(self.Get("length")))
}
