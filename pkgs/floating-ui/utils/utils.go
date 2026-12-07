// Copyright (c) 2021-present Floating UI contributors. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from @floating-ui/utils 0.2.11 (dist/floating-ui.utils.umd.js, the same
// code as dist/floating-ui.utils.mjs and dist/floating-ui.utils.esm.js).

// Package utils is a Go translation of the npm package @floating-ui/utils@0.2.11
// (https://github.com/floating-ui/floating-ui/tree/master/packages/utils): Floating UI's helpers for placements,
// sides, axes, padding and rectangles. The original copyright notice and MIT license are preserved in LICENSE.
//
// The package's "." entry point has a require build (the UMD bundle, which CommonJS loads as a module) and an import
// build (dist/floating-ui.utils.mjs), the same code, which the parity tests run on the same calls. Its "./dom" entry
// point is pkgs/floating-ui/utils/dom.
//
// The exports are the original's: the arrays Sides, Alignments and Placements (module-level arrays a program can
// change, as getOppositeAxisPlacements' lists are, which it gives back themselves where it does not map them), and
// Math.min, Math.max, Math.round and Math.floor (Min, Max, Round, Floor). The functions take any value, as the
// originals do: a placement is split, sliced, searched and replaced as a string is (another value throws V8's
// TypeError, or panics with an Error that says it is not modelled where it has a method of that name of its own),
// rects and paddings are read and spread as JavaScript does, and the + of rectToClientRect is JavaScript's.
package utils

import (
	"math"
	"math/big"
	"strings"
	"unicode/utf16"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsnum"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// TypeError is JavaScript's TypeError, which the functions panic with where V8 throws one.
	TypeError = jsvalue.TypeError
	// Error is the *jsvalue.Error that the functions panic with for what they do not model.
	Error = jsvalue.Error
)

var (
	// Sides is sides.
	Sides = jsvalue.NewArray("top", "right", "bottom", "left")
	// Alignments is alignments.
	Alignments = jsvalue.NewArray("start", "end")
	// Placements is placements: each side, then the side with each alignment.
	Placements = func() *jsvalue.Array {
		acc := jsvalue.NewArray()
		for _, side := range Sides.Items() {
			s := side.(string)
			acc.Push(s, s+"-"+Alignments.At(0).(string), s+"-"+Alignments.At(1).(string))
		}
		return acc
	}()
)

// numbers are ToNumber of each value, all of them first, as Math.min and Math.max read their arguments.
func numbers(values []any) []float64 {
	out := make([]float64, len(values))
	for i, v := range values {
		out[i] = jsvalue.ToNumber(v)
	}
	return out
}

// Min is min, Math.min(...values): the least (NaN where one is NaN, -0 before +0; Infinity for none).
func Min(values ...any) float64 {
	result := math.Inf(1)
	for _, f := range numbers(values) {
		if math.IsNaN(f) {
			result = f
		} else if !math.IsNaN(result) && (f < result || (f == 0 && result == 0 && math.Signbit(f))) {
			result = f
		}
	}
	return result
}

// Max is max, Math.max(...values): the greatest (NaN where one is NaN, +0 before -0; -Infinity for none).
func Max(values ...any) float64 {
	result := math.Inf(-1)
	for _, f := range numbers(values) {
		if math.IsNaN(f) {
			result = f
		} else if !math.IsNaN(result) && (f > result || (f == 0 && result == 0 && !math.Signbit(f))) {
			result = f
		}
	}
	return result
}

// Round is round, Math.round(x).
func Round(x ...any) float64 { return jsnum.Round(jsvalue.ToNumber(arg(x, 0))) }

// Floor is floor, Math.floor(x).
func Floor(x ...any) float64 { return math.Floor(jsvalue.ToNumber(arg(x, 0))) }

func arg(args []any, i int) any {
	if i < len(args) {
		return args[i]
	}
	return jsvalue.Undefined{}
}

// CreateCoords is createCoords(v): {x: v, y: v}.
func CreateCoords(v any) *jsvalue.Object { return jsvalue.NewObject("x", v, "y", v) }

var oppositeSideMap = jsvalue.NewObject(
	"left", "right",
	"right", "left",
	"bottom", "top",
	"top", "bottom",
)

// Clamp is clamp(start, value, end): max(start, min(value, end)).
func Clamp(start, value, end any) float64 { return Max(start, Min(value, end)) }

// Evaluate is evaluate(value, param): value(param) for a function value, value itself otherwise.
func Evaluate(value, param any) any {
	if js.IsFunction(value) {
		return jsop.Call(value, jsvalue.Undefined{}, "value", param)
	}
	return value
}

// method panics as placement.name(...) does for a value that is no string (expr is the value's source text).
func method(v any, name, expr string) {
	if jsvalue.IsNullish(v) {
		panic(js.ReadError(v, name))
	}
	if js.IsFunction(jsop.Get(v, name)) {
		panic(&Error{Message: "@floating-ui/utils: a " + name + " method of the value's own is not modelled"})
	}
	panic(js.NotAFunction(expr + "." + name))
}

// split is placement.split('-').
func split(placement any) []string {
	s, ok := placement.(string)
	if !ok {
		method(placement, "split", "placement")
	}
	return strings.Split(s, "-")
}

// GetSide is getSide(placement): placement.split('-')[0].
func GetSide(placement any) string { return split(placement)[0] }

// GetAlignment is getAlignment(placement): placement.split('-')[1], or undefined.
func GetAlignment(placement any) any {
	if parts := split(placement); len(parts) > 1 {
		return parts[1]
	}
	return jsvalue.Undefined{}
}

// GetOppositeAxis is getOppositeAxis(axis).
func GetOppositeAxis(axis any) string {
	if js.Same(axis, "x") {
		return "y"
	}
	return "x"
}

// GetAxisLength is getAxisLength(axis).
func GetAxisLength(axis any) string {
	if js.Same(axis, "y") {
		return "height"
	}
	return "width"
}

// GetSideAxis is getSideAxis(placement): "y" for a placement whose first character is t or b, "x" otherwise.
func GetSideAxis(placement any) string {
	firstChar := jsop.Get(placement, "0")
	if js.Same(firstChar, "t") || js.Same(firstChar, "b") {
		return "y"
	}
	return "x"
}

// GetAlignmentAxis is getAlignmentAxis(placement).
func GetAlignmentAxis(placement any) string { return GetOppositeAxis(GetSideAxis(placement)) }

// GetAlignmentSides is getAlignmentSides(placement, rects, rtl = false).
func GetAlignmentSides(placement, rects any, rtl ...any) *jsvalue.Array {
	var r any = false
	if len(rtl) > 0 && !jsvalue.IsUndefined(rtl[0]) {
		r = rtl[0]
	}
	alignment := GetAlignment(placement)
	alignmentAxis := GetAlignmentAxis(placement)
	length := GetAxisLength(alignmentAxis)
	var mainAlignmentSide string
	if alignmentAxis == "x" {
		start := "start"
		if jsvalue.Truthy(r) {
			start = "end"
		}
		if js.Same(alignment, start) {
			mainAlignmentSide = "right"
		} else {
			mainAlignmentSide = "left"
		}
	} else if js.Same(alignment, "start") {
		mainAlignmentSide = "bottom"
	} else {
		mainAlignmentSide = "top"
	}
	if jsop.Greater(jsop.Get(jsop.Get(rects, "reference"), length), jsop.Get(jsop.Get(rects, "floating"), length)) {
		mainAlignmentSide = GetOppositePlacement(mainAlignmentSide)
	}
	return jsvalue.NewArray(mainAlignmentSide, GetOppositePlacement(mainAlignmentSide))
}

// GetExpandedPlacements is getExpandedPlacements(placement).
func GetExpandedPlacements(placement any) *jsvalue.Array {
	oppositePlacement := GetOppositePlacement(placement)
	return jsvalue.NewArray(GetOppositeAlignmentPlacement(placement), oppositePlacement,
		GetOppositeAlignmentPlacement(oppositePlacement))
}

// GetOppositeAlignmentPlacement is getOppositeAlignmentPlacement(placement): the first "start" replaced with "end",
// or, where there is none, the first "end" with "start".
func GetOppositeAlignmentPlacement(placement any) string {
	s, ok := placement.(string)
	if !ok {
		if jsvalue.IsArray(placement) {
			// Array.prototype.includes, then a replace an array does not have
			method(placement, "replace", "placement")
		}
		method(placement, "includes", "placement")
	}
	if strings.Contains(s, "start") {
		return strings.Replace(s, "start", "end", 1)
	}
	return strings.Replace(s, "end", "start", 1)
}

var (
	lrPlacement = jsvalue.NewArray("left", "right")
	rlPlacement = jsvalue.NewArray("right", "left")
	tbPlacement = jsvalue.NewArray("top", "bottom")
	btPlacement = jsvalue.NewArray("bottom", "top")
)

func getSideList(side string, isStart bool, rtl any) *jsvalue.Array {
	switch side {
	case "top", "bottom":
		if jsvalue.Truthy(rtl) {
			if isStart {
				return rlPlacement
			}
			return lrPlacement
		}
		if isStart {
			return lrPlacement
		}
		return rlPlacement
	case "left", "right":
		if isStart {
			return tbPlacement
		}
		return btPlacement
	default:
		return jsvalue.NewArray()
	}
}

// GetOppositeAxisPlacements is getOppositeAxisPlacements(placement, flipAlignment, direction, rtl): the module's own
// list for a placement without alignment, which it gives back itself.
func GetOppositeAxisPlacements(placement, flipAlignment, direction, rtl any) *jsvalue.Array {
	alignment := GetAlignment(placement)
	list := getSideList(GetSide(placement), js.Same(direction, "start"), rtl)
	if jsvalue.Truthy(alignment) {
		mapped := jsvalue.NewArray()
		for _, side := range list.Items() {
			mapped.Push(jsop.Add(jsop.Add(side, "-"), alignment))
		}
		list = mapped
		if jsvalue.Truthy(flipAlignment) {
			flipped := jsvalue.NewArray(list.Items()...)
			for _, p := range list.Items() {
				flipped.Push(GetOppositeAlignmentPlacement(p))
			}
			list = flipped
		}
	}
	return list
}

// objectPrototypeStrings are the strings of Object.prototype's properties, which oppositeSideMap[side] finds for those
// names (V8's source text of a built-in function, and Object.prototype's string for __proto__).
var objectPrototypeStrings = map[string]string{
	"constructor":          "function Object() { [native code] }",
	"__defineGetter__":     "function __defineGetter__() { [native code] }",
	"__defineSetter__":     "function __defineSetter__() { [native code] }",
	"hasOwnProperty":       "function hasOwnProperty() { [native code] }",
	"__lookupGetter__":     "function __lookupGetter__() { [native code] }",
	"__lookupSetter__":     "function __lookupSetter__() { [native code] }",
	"isPrototypeOf":        "function isPrototypeOf() { [native code] }",
	"propertyIsEnumerable": "function propertyIsEnumerable() { [native code] }",
	"toString":             "function toString() { [native code] }",
	"valueOf":              "function valueOf() { [native code] }",
	"__proto__":            "[object Object]",
	"toLocaleString":       "function toLocaleString() { [native code] }",
}

// GetOppositePlacement is getOppositePlacement(placement): oppositeSideMap[side] + placement.slice(side.length).
func GetOppositePlacement(placement any) string {
	side := GetSide(placement)
	var opposite string
	if v, ok := oppositeSideMap.Lookup(side); ok {
		opposite = jsvalue.ToString(v)
	} else if s, ok := objectPrototypeStrings[side]; ok {
		opposite = s
	} else {
		opposite = "undefined"
	}
	units := utf16.Encode([]rune(placement.(string)))
	return opposite + string(utf16.Decode(units[len(utf16.Encode([]rune(side))):]))
}

// ownKeys are the own enumerable string and symbol keys of a value that an object spread ({...value}) copies.
func spread(target *jsvalue.Object, value any) {
	switch x := value.(type) {
	case jsvalue.Undefined, nil, bool, jsvalue.Symbol:
		return
	case *big.Int:
		return
	case string:
		for i, u := range utf16.Encode([]rune(x)) {
			target.Set(jsvalue.ToString(float64(i)), string(utf16.Decode([]uint16{u})))
		}
		return
	case *jsvalue.Object:
		if x == nil {
			return
		}
		for _, k := range x.Keys() {
			target.Set(k, x.Get(k))
		}
		for _, s := range x.SymbolKeys() {
			target.SetSymbol(s, x.GetSymbol(s))
		}
		return
	case interface {
		OwnPropertyKeys() []string
		HasOwnProperty(key string) bool
		Get(key string) any
	}:
		for _, k := range x.OwnPropertyKeys() {
			if x.HasOwnProperty(k) {
				target.Set(k, x.Get(k))
			}
		}
		return
	}
	if jsvalue.IsNumber(value) || jsvalue.IsNull(value) {
		return
	}
	if jsvalue.IsArray(value) {
		for i, v := range jsvalue.Items(value) {
			target.Set(jsvalue.ToString(float64(i)), v)
		}
		return
	}
	switch x := value.(type) {
	case []byte:
		for i, b := range x {
			target.Set(jsvalue.ToString(float64(i)), float64(b))
		}
		return
	case interface{ Keys() []string }:
		for _, k := range x.Keys() {
			target.Set(k, jsop.Get(value, k))
		}
		return
	}
	if js.IsObject(value) && !js.IsFunction(value) {
		// a Map, a Set, a Date, a RegExp, an error: no own enumerable properties
		return
	}
	panic(&Error{Message: "@floating-ui/utils: a spread of a value of this kind is not modelled"})
}

// ExpandPaddingObject is expandPaddingObject(padding): {top: 0, right: 0, bottom: 0, left: 0, ...padding}.
func ExpandPaddingObject(padding any) *jsvalue.Object {
	out := jsvalue.NewObject("top", 0.0, "right", 0.0, "bottom", 0.0, "left", 0.0)
	spread(out, padding)
	return out
}

// GetPaddingObject is getPaddingObject(padding): the four sides of a number, ExpandPaddingObject of anything else.
func GetPaddingObject(padding any) *jsvalue.Object {
	if !jsvalue.IsNumber(padding) {
		return ExpandPaddingObject(padding)
	}
	return jsvalue.NewObject("top", padding, "right", padding, "bottom", padding, "left", padding)
}

// RectToClientRect is rectToClientRect(rect): {width, height, top: y, left: x, right: x + width, bottom: y + height, x,
// y}.
func RectToClientRect(rect any) *jsvalue.Object {
	if jsvalue.IsNullish(rect) {
		panic(js.TypeError("Cannot destructure property 'x' of 'rect' as it is " + jsvalue.ToString(rect) + "."))
	}
	x := jsop.Get(rect, "x")
	y := jsop.Get(rect, "y")
	width := jsop.Get(rect, "width")
	height := jsop.Get(rect, "height")
	return jsvalue.NewObject(
		"width", width,
		"height", height,
		"top", y,
		"left", x,
		"right", jsop.Add(x, width),
		"bottom", jsop.Add(y, height),
		"x", x,
		"y", y,
	)
}
