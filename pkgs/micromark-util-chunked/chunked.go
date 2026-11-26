// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-util-chunked 2.0.1 (dev/index.js, whose compiled form is
// index.js).

// Package micromarkutilchunked is a Go translation of the npm package micromark-util-chunked@2.0.1
// (https://github.com/micromark/micromark/tree/main/packages/micromark-util-chunked): splice and push for arrays that
// can be giant. The original copyright notice and MIT license are preserved in LICENSE.
//
// The original changes the array it is given, which every holder of that array sees, and push can return its second
// argument itself. So the arrays are pointers to slices here (*[]T): Splice changes *list, and Push returns list or
// items. For a JavaScript array of the model, an *Array of micromark-util-types, pass its Ref. Indices are ints, and
// JavaScript's Infinity and -Infinity are math.MaxInt and math.MinInt: the arithmetic is done on float64s, as on
// JavaScript's numbers, so the two are clamped as JavaScript clamps the infinities and nothing overflows.
//
// The package's "development" export condition (dev/index.js) reads constants.v8MaxSafeChunkSize from
// micromark-util-symbol when Splice runs; the default one (index.js) has 10000 inlined. Like dev/index.js, Splice
// reads symbol.Constants.V8MaxSafeChunkSize when it runs, so an assignment to it changes Splice, as it changes the
// development build (the parity test records both builds). The size decides how items are inserted: at once, or in
// chunks of that size. With a positive size that changes the result only when items is list itself and the insertion
// is chunked: each chunk is then read from the list as the earlier chunks left it, and when the list holds at least
// the size of a chunk once the removed items are gone, every chunk read is a full one and Splice never returns, as the
// original never does. With NaN nothing is inserted (the removal is still made). With a size of 0 or below Splice
// never returns either, unless there is nothing to insert. All of it is the original's behaviour too.
//
// list and items must not be nil: where the original throws a TypeError for null, a nil pointer is Go's nil
// dereference here (Push of an empty list returns items as it is, nil too). And a Go slice that shares list's storage
// without being list, such as (*list)[1:3], is not an array of its own, as every JavaScript array is: an insertion in
// chunks reads it after the removal and the earlier chunks have moved list's items under it. Copy it first.
package micromarkutilchunked

import (
	"math"
	"slices"

	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
)

// Splice is like `Array#splice`, but smarter for giant arrays.
//
// `Array#splice` takes all items to be inserted as individual argument which causes a stack overflow in V8 when
// trying to insert 100k items for instance.
//
// Otherwise, this does not return the removed items, and takes `items` as an array instead of rest parameters.
//
// start is the index to remove and insert at (negative counts from the end), and remove the number of items to
// remove; math.MaxInt and math.MinInt stand for Infinity and -Infinity.
func Splice[T any](list *[]T, start, remove int, items *[]T) {
	end := float64(len(*list))
	chunkStart := 0.0
	s, r := number(start), number(remove)

	// Make start between zero and `end` (included).
	if s < 0 {
		if -s > end {
			s = 0
		} else {
			s = end + s
		}
	} else if s > end {
		s = end
	}

	if !(r > 0) {
		r = 0
	}

	size := symbol.Constants.V8MaxSafeChunkSize

	// No need to chunk the items if there’s only a couple (10k) items.
	if float64(len(*items)) < size {
		parameters := slices.Clone(*items) // Array.from(items)
		splice(list, s, r, parameters)
	} else {
		// Delete `remove` items starting from `start`
		if r != 0 {
			splice(list, s, r, nil)
		}

		// Insert the items in chunks to not cause stack overflows.
		for chunkStart < float64(len(*items)) {
			parameters := slice(*items, chunkStart, chunkStart+size)
			splice(list, s, 0, parameters)

			chunkStart += size
			s += size
		}
	}
}

// Push appends `items` (an array) at the end of `list` (another array). When `list` was empty, returns `items`
// instead.
//
// This prevents a potentially expensive operation when `list` is empty, and adds items in batches to prevent V8 from
// hanging.
func Push[T any](list, items *[]T) *[]T {
	if len(*list) > 0 {
		Splice(list, len(*list), 0, items)
		return list
	}

	return items
}

// number is the JavaScript number an index stands for: math.MaxInt and math.MinInt are Infinity and -Infinity.
func number(i int) float64 {
	switch i {
	case math.MaxInt:
		return math.Inf(1)
	case math.MinInt:
		return math.Inf(-1)
	}
	return float64(i)
}

// index is the index Array.prototype.slice and splice take from the number x for an array of length n:
// ToIntegerOrInfinity(x), counted from the end when negative, then clamped to 0 through n.
func index(x float64, n int) int {
	if math.IsNaN(x) {
		return 0
	}
	x = math.Trunc(x)
	if x < 0 {
		return int(math.Max(float64(n)+x, 0))
	}
	return int(math.Min(x, float64(n)))
}

// splice is list.splice(start, deleteCount, ...items).
func splice[T any](list *[]T, start, deleteCount float64, items []T) {
	n := len(*list)
	from := index(start, n)
	count := 0
	if !math.IsNaN(deleteCount) {
		count = int(math.Min(math.Max(math.Trunc(deleteCount), 0), float64(n-from)))
	}
	*list = slices.Replace(*list, from, from+count, items...)
}

// slice is items.slice(start, end).
func slice[T any](items []T, start, end float64) []T {
	from, to := index(start, len(items)), index(end, len(items))
	if to < from {
		to = from
	}
	return slices.Clone(items[from:to])
}
