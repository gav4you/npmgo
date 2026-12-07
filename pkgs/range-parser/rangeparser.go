// Copyright (c) 2012-2014 TJ Holowaychuk <tj@vision-media.ca>. Copyright (c) 2015-2016 Douglas Christopher Wilson
// <doug@somethingdoug.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from range-parser 1.2.1 (index.js).

// Package rangeparser is a Go translation of the npm package range-parser@1.2.1
// (https://github.com/jshttp/range-parser): it parses an HTTP Range header against a resource's size. The original
// copyright notice and MIT license are preserved in LICENSE.
//
// The package has one build (index.js), which every export condition loads.
//
// The original returns -2 for a header with no "=", -1 for one with no satisfiable range, or an array of ranges with
// a property type (the unit before the "="): here a float64 -2 or -1, or a *Ranges. Values are JavaScript values in
// npmgo's model (see internal/js): size is converted by JavaScript's arithmetic (size - end, size - 1), and
// options.combine is read through internal/jsop.
package rangeparser

import (
	"math"
	"math/big"
	"sort"
	"strings"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsnum"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// TypeError is JavaScript's TypeError, which RangeParser panics with for a str that is no string.
type TypeError = jsvalue.TypeError

// Range is a range {start, end}: the first and the last byte position, inclusive.
type Range struct {
	Start, End float64
}

// Ranges is the original's array of ranges with its type property.
type Ranges struct {
	Type   string
	Ranges []Range
}

// sub is size - n for a number n: JavaScript's subtraction, with V8's TypeErrors for a BigInt or a symbol size.
func sub(size any, n float64) float64 {
	if _, isBigInt := size.(*big.Int); isBigInt {
		panic(js.TypeError("Cannot mix BigInt and other types, use explicit conversions"))
	}
	return jsvalue.ToNumber(size) - n
}

// RangeParser is the module, rangeParser(size, str, options): the ranges of the Range header str for a resource of
// size bytes, ends past the resource cut to its last byte, unsatisfiable ones dropped; -2 for a header with no "=",
// -1 when no range is left. With options.combine, overlapping and adjacent ranges are combined (in the order of the
// first of each). It panics with a TypeError for a str that is no string.
func RangeParser(size any, str any, options any) any {
	s, ok := str.(string)
	if !ok {
		panic(&TypeError{Message: "argument str must be a string"})
	}

	index := strings.IndexByte(s, '=')

	if index == -1 {
		return -2.0
	}

	// split the range string
	arr := strings.Split(s[index+1:], ",")
	ranges := &Ranges{Type: s[:index], Ranges: []Range{}}

	// parse all ranges
	for i := 0; i < len(arr); i++ {
		rng := strings.Split(arr[i], "-")
		start := jsnum.ParseIntRadix(rng[0], 10)
		end := math.NaN() // parseInt(undefined, 10)
		if len(rng) > 1 {
			end = jsnum.ParseIntRadix(rng[1], 10)
		}

		if math.IsNaN(start) {
			// -nnn
			start = sub(size, end)
			end = sub(size, 1)
		} else if math.IsNaN(end) {
			// nnn-
			end = sub(size, 1)
		}

		// limit last-byte-pos to current length
		if end > sub(size, 1) {
			end = sub(size, 1)
		}

		// invalid or unsatisifiable
		if math.IsNaN(start) || math.IsNaN(end) || start > end || start < 0 {
			continue
		}

		// add range
		ranges.Ranges = append(ranges.Ranges, Range{Start: start, End: end})
	}

	if len(ranges.Ranges) < 1 {
		// unsatisifiable
		return -1.0
	}

	if jsvalue.Truthy(options) && jsvalue.Truthy(jsop.Get(options, "combine")) {
		return combineRanges(ranges)
	}
	return ranges
}

type indexedRange struct {
	start, end, index float64
}

// combineRanges combines overlapping and adjacent ranges. Both of its sorts are stable (Array.prototype.sort) and
// their comparators (a.start - b.start, a.index - b.index) are of finite numbers, so any stable sort orders as V8's.
func combineRanges(ranges *Ranges) *Ranges {
	ordered := make([]*indexedRange, len(ranges.Ranges))
	for i, r := range ranges.Ranges {
		ordered[i] = &indexedRange{start: r.Start, end: r.End, index: float64(i)}
	}
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].start-ordered[j].start < 0 })

	j := 0
	for i := 1; i < len(ordered); i++ {
		rng := ordered[i]
		current := ordered[j]

		if rng.start > current.end+1 {
			// next range
			j++
			ordered[j] = rng
		} else if rng.end > current.end {
			// extend range
			current.end = rng.end
			current.index = math.Min(current.index, rng.index)
		}
	}

	// trim ordered array
	ordered = ordered[:j+1]

	// generate combined range
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].index-ordered[j].index < 0 })
	combined := &Ranges{Type: ranges.Type, Ranges: make([]Range, len(ordered))}
	for i, r := range ordered {
		combined.Ranges[i] = Range{Start: r.start, End: r.end}
	}

	return combined
}
