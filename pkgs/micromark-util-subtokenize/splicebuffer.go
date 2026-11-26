// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-util-subtokenize 2.1.0 (dev/lib/splice-buffer.js, whose
// compiled form is lib/splice-buffer.js).

// Package micromarkutilsubtokenize is a Go translation of the npm package micromark-util-subtokenize@2.1.0
// (https://github.com/micromark/micromark/tree/main/packages/micromark-util-subtokenize). The original copyright
// notice and MIT license are preserved in LICENSE.
//
// The package exports subtokenize, which tokenizes the content of tokens with a real tokenizer, and SpliceBuffer, the
// buffer it splices events in ("Hidden API exposed for testing"). SpliceBuffer is translated so far; subtokenize is
// translated with micromark, whose tokenizer it needs.
//
// The package's "development" export condition (dev/) reads constants.v8MaxSafeChunkSize from micromark-util-symbol
// when it pushes many items; the default one has 10000 inlined. Like dev/, the port reads
// symbol.Constants.V8MaxSafeChunkSize when it runs, so an assignment to it changes the port as it changes the
// development build (the parity test records both builds). A positive size only splits a push of an array into
// chunks, which changes no result. With NaN such a push adds nothing: the items of PushMany, UnshiftMany and Splice are
// not added, and a move of the cursor loses the items it moves (Push and Unshift still add their one item). With a
// size of 0 or below such a push never returns, unless the array is empty. All of it is the original's behaviour too.
package micromarkutilsubtokenize

import (
	"math"
	"slices"
	"strconv"

	"github.com/gav4you/npmgo/internal/jsvalue"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
)

// RangeError is JavaScript's RangeError, which SpliceBuffer's Get panics with where the original throws one.
type RangeError = jsvalue.RangeError

// SpliceBuffer is a buffer that splices efficiently near a cursor: Left holds the items before it, in order, and
// Right the items after it, in reverse order, so that a change at the cursor is a push or a pop.
//
// Indices are ints, and the original's Number.POSITIVE_INFINITY is math.MaxInt (math.MinInt is -Infinity): the
// arithmetic is done on float64s, as on JavaScript's numbers, so they are clamped as JavaScript clamps the infinities.
// The original also takes fractions and NaN, which an int cannot hold.
//
// From 0 through Len the methods do what their names say. Outside that range Get panics, and SetCursor, Slice and
// Splice follow the original's arithmetic on the two halves, which is not the clamping of Array.prototype's methods
// that the original's descriptions promise: a negative index counts back from the cursor, not from the end of the
// buffer, and an index past the end by less than the length of Right falls inside Right (see each of the three). The
// two infinities do reach the two ends.
//
// The items given to PushMany, UnshiftMany and Splice must not be the buffer's own Left or Right. The original then
// reads the array as its move of the cursor leaves it (pushMany(buffer.left) appends the whole buffer to itself, and a
// push in chunks of an array onto itself never returns); the port has a Go slice of the storage as it was before the
// move, and UnshiftMany reverses it in place, items of the buffer included.
type SpliceBuffer[T any] struct {
	// Left is the array of items before the cursor.
	Left []T
	// Right is the array of items after the cursor, last item first.
	Right []T
}

// NewSpliceBuffer is new SpliceBuffer(initial): a buffer of a copy of initial (nil for none), with the cursor at the
// end.
func NewSpliceBuffer[T any](initial []T) *SpliceBuffer[T] {
	b := &SpliceBuffer[T]{Left: []T{}, Right: []T{}}
	if initial != nil {
		b.Left = slices.Clone(initial)
	}
	return b
}

// Get returns the item at index, and panics with JavaScript's RangeError ("Cannot access index `5` in a splice
// buffer of size `3`") for an index outside the buffer.
func (b *SpliceBuffer[T]) Get(index int) T {
	i, size := number(index), float64(len(b.Left)+len(b.Right))
	if i < 0 || i >= size {
		panic(&RangeError{Message: "Cannot access index `" + numberString(i) + "` in a splice buffer of size `" +
			strconv.Itoa(len(b.Left)+len(b.Right)) + "`"})
	}
	if index < len(b.Left) {
		return b.Left[index]
	}
	return b.Right[len(b.Right)-index+len(b.Left)-1]
}

// Len is the buffer's length.
func (b *SpliceBuffer[T]) Len() int { return len(b.Left) + len(b.Right) }

// Shift removes the first item and returns it, with ok false and the zero T for an empty buffer (where the original
// returns undefined). It moves the cursor to the start.
func (b *SpliceBuffer[T]) Shift() (item T, ok bool) {
	b.SetCursor(0)
	return pop(&b.Right)
}

// Slice returns the items from start up to, not including, end, in order, as a new slice; without end (the
// original's null or undefined), up to the end of the buffer.
//
// That is for 0 <= start <= end <= Len. Outside it the original reads start and end as Array.prototype.slice reads
// them for whichever half they fall in, and so does the port: a negative start or end counts back from the cursor;
// an end past the length by k, with k less than len(Right), ends the slice k items after the cursor; and a start past
// the length still gives items of Right (Slice(8) of 1,2,3 | 4,5,6,7 is 5,6,7). math.MaxInt as end is the end of the
// buffer.
func (b *SpliceBuffer[T]) Slice(start int, end ...int) []T {
	s, stop := number(start), math.Inf(1)
	if len(end) > 0 {
		stop = number(end[0])
	}
	left, right := float64(len(b.Left)), float64(len(b.Right))
	if stop < left {
		return slice(b.Left, s, stop)
	}
	if s > left {
		out := slice(b.Right, right-stop+left, right-s+left)
		slices.Reverse(out)
		return out
	}
	tail := slice(b.Right, right-stop+left, math.Inf(1))
	slices.Reverse(tail)
	return append(slice(b.Left, s, math.Inf(1)), tail...)
}

// Splice moves the cursor to start, removes deleteCount items after it and inserts items there (nil for none, as the
// original's null or undefined; the original's undefined deleteCount is 0). It returns the items removed, in order, as
// a new slice, and leaves the cursor after the inserted items.
//
// The original says that it mimics Array.prototype.splice. Outside the buffer it does not, and nor does the port:
// start moves the cursor as SetCursor does (a negative start counts back from the cursor), and with r items after the
// cursor a deleteCount from r+1 to 2r-1 removes deleteCount-r items, not r (2r or more, and math.MaxInt, remove them
// all; a negative one removes none).
func (b *SpliceBuffer[T]) Splice(start, deleteCount int, items []T) []T {
	count := number(deleteCount) // deleteCount || 0: an int is never NaN, and 0 is 0
	b.setCursor(math.Trunc(number(start)))
	removed := splice(&b.Right, float64(len(b.Right))-count, math.Inf(1))
	if items != nil {
		chunkedPush(&b.Left, items)
	}
	slices.Reverse(removed)
	return removed
}

// Pop removes the last item and returns it, with ok false and the zero T for an empty buffer (where the original
// returns undefined). It moves the cursor to the end.
func (b *SpliceBuffer[T]) Pop() (item T, ok bool) {
	b.setCursor(math.Inf(1))
	return pop(&b.Left)
}

// Push appends item, moving the cursor to the end.
func (b *SpliceBuffer[T]) Push(item T) {
	b.setCursor(math.Inf(1))
	b.Left = append(b.Left, item)
}

// PushMany appends items, moving the cursor to the end.
func (b *SpliceBuffer[T]) PushMany(items []T) {
	b.setCursor(math.Inf(1))
	chunkedPush(&b.Left, items)
}

// Unshift inserts item at the start, moving the cursor there.
func (b *SpliceBuffer[T]) Unshift(item T) {
	b.setCursor(0)
	b.Right = append(b.Right, item)
}

// UnshiftMany inserts items at the start, moving the cursor there. Like the original (items.reverse()), it reverses
// items in place: the caller's slice holds them in reverse order afterwards.
func (b *SpliceBuffer[T]) UnshiftMany(items []T) {
	b.setCursor(0)
	slices.Reverse(items)
	chunkedPush(&b.Right, items)
}

// SetCursor moves the cursor to n, moving items between Left and Right.
//
// The original's description says that a negative n ends at the start and an n past the length at the end. Its code
// does otherwise, and so does the port: a negative n counts back from the cursor (-1 moves the last item of Left
// over; -len(Left) or below moves them all, to the start), and an n past the length by k moves only k items of Right
// over (all of them once k is len(Right)). math.MinInt and math.MaxInt are the start and the end.
func (b *SpliceBuffer[T]) SetCursor(n int) { b.setCursor(number(n)) }

func (b *SpliceBuffer[T]) setCursor(n float64) {
	left, right := float64(len(b.Left)), float64(len(b.Right))
	if n == left || (n > left && right == 0) || (n < 0 && left == 0) {
		return
	}
	if n < left {
		removed := splice(&b.Left, n, math.Inf(1))
		slices.Reverse(removed)
		chunkedPush(&b.Right, removed)
	} else {
		removed := splice(&b.Right, left+right-n, math.Inf(1))
		slices.Reverse(removed)
		chunkedPush(&b.Left, removed)
	}
}

// chunkedPush is the original's chunkedPush(list, right): list.push(...right), in chunks of
// constants.v8MaxSafeChunkSize items when right has that many.
func chunkedPush[T any](list *[]T, right []T) {
	chunkStart := 0.0
	size := symbol.Constants.V8MaxSafeChunkSize
	if float64(len(right)) < size {
		*list = append(*list, right...)
	} else {
		for chunkStart < float64(len(right)) {
			*list = append(*list, slice(right, chunkStart, chunkStart+size)...)
			chunkStart += size
		}
	}
}

// pop is list.pop().
func pop[T any](list *[]T) (item T, ok bool) {
	n := len(*list)
	if n == 0 {
		return item, false
	}
	item = (*list)[n-1]
	*list = (*list)[:n-1]
	return item, true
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

// numberString is the JavaScript string of the number x.
func numberString(x float64) string {
	switch {
	case math.IsInf(x, 1):
		return "Infinity"
	case math.IsInf(x, -1):
		return "-Infinity"
	}
	return strconv.FormatFloat(x, 'f', -1, 64)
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

// slice is list.slice(start, end): a new array.
func slice[T any](list []T, start, end float64) []T {
	from, to := index(start, len(list)), index(end, len(list))
	if to < from {
		to = from
	}
	return slices.Clone(list[from:to])
}

// splice is list.splice(start, Infinity): it removes the items from start on and returns them as a new array.
func splice[T any](list *[]T, start, _ float64) []T {
	from := index(start, len(*list))
	removed := slices.Clone((*list)[from:])
	*list = (*list)[:from]
	return removed
}
