// Package jsop holds JavaScript operators over npmgo's model of JavaScript values (internal/jsvalue, internal/js) that
// the ports of the unist utilities need: the + operator, the relational comparisons < and >, property reads and for-in
// that also know the typed arrays, a.indexOf(b), and calls of a function with a this.
//
// Values follow internal/jsvalue's model (see internal/js). An object converts to a primitive by its string form, as
// internal/js converts objects: an object's own valueOf, and a Date's preference for its time value, are not modelled.
// The string form is jsvalue's, but for a []byte, which is a Uint8Array here (its bytes joined with commas), and for an
// array that holds itself, which JavaScript joins to a string (see toString).
//
// Written for the unist-util-is, unist-util-visit-parents and unist-util-visit ports (MIT, Copyright (c) 2026 npmgo
// contributors).
package jsop

import (
	"math"
	"math/big"
	"reflect"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// init reads, once, each property that an object inherits from Object.prototype. internal/js makes the function value
// it gives for one (a *Builtin) when the name is first read, in a map that it does not lock. With all of them made here,
// before any goroutine can read one, js.Get only reads that map afterwards, and the ports can check and walk in
// parallel: a props test whose key is such a name (toString, constructor) reads it of every node.
func init() {
	object := jsvalue.NewObject()
	for name := range js.ObjectPrototypeNames {
		js.Get(object, name)
	}
}

// ThisCaller is a function value that receives this: a call f.call(this, ...args) gives it this. A Go func cannot
// receive one; Call calls it without. A value of a Go type that is no func is a function to typeof, and so to the ports,
// only when it has a JSTypeOf method that reports "function" (jsvalue's TypeOfer): CallThis alone does not make it one.
type ThisCaller interface {
	CallThis(this any, args ...any) any
}

// Call calls fn with this and args, as fn.call(this, ...args) does: a ThisCaller gets this, any other function (a Go
// func, a jsvalue.Caller) is called without it, by jsvalue.Call (a missing argument is undefined). expr is the callee's
// source text, for V8's TypeError when fn is not a function ("visitor is not a function").
func Call(fn, this any, expr string, args ...any) any {
	if !js.IsFunction(fn) {
		panic(js.NotAFunction(expr))
	}
	if t, ok := fn.(ThisCaller); ok && !jsvalue.IsNull(fn) {
		return t.CallThis(this, args...)
	}
	return js.Call(fn, expr, args...)
}

// Get is v[key]: internal/js's property read, with the typed arrays added (a []byte is a Uint8Array): their length and
// their elements by index. Their other properties read as undefined.
func Get(v any, key string) any {
	switch x := v.(type) {
	case *jsvalue.TypedArray:
		if x == nil {
			panic(js.ReadError(nil, key))
		}
		if key == "length" {
			return float64(x.Length())
		}
		if n, ok := jsvalue.ArrayIndex(key); ok && n < uint64(x.Length()) {
			return x.At(int(n))
		}
		return jsvalue.Undefined{}
	case []byte:
		if key == "length" {
			return float64(len(x))
		}
		if n, ok := jsvalue.ArrayIndex(key); ok && n < uint64(len(x)) {
			return float64(x[n])
		}
		return jsvalue.Undefined{}
	}
	return js.Get(v, key)
}

// ForIn lists the keys a for-in loop over v visits: internal/js's, with the indices of a typed array (a []byte is a
// Uint8Array) added.
func ForIn(v any) []string {
	switch x := v.(type) {
	case *jsvalue.TypedArray:
		if x == nil {
			return nil
		}
		return indices(x.Length())
	case []byte:
		return indices(len(x))
	}
	return js.ForIn(v)
}

func indices(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = strconv.Itoa(i)
	}
	return out
}

// Key is ToPropertyKey(v) for a number or a string: the number's string form ("1.5", "1e+21"; -0 is "0"), or the
// string itself.
func Key(v any) string { return jsvalue.ToString(v) }

// IndexOf is the method call recv.indexOf(search), with V8's TypeErrors: Array.prototype.indexOf on an array and
// %TypedArray%.prototype.indexOf on a typed array (strict equality: NaN is never found), String.prototype.indexOf on a
// string (search's string form, in UTF-16 code units), and an object's own indexOf function (called with recv as
// this). Any other value has no indexOf. expr is the callee's source text ("parent.children.indexOf").
//
// Strict equality is internal/js's Same, in which a function is its function object: two Go closures of one func
// literal are two functions, as two evaluations of a JavaScript function expression are (jsvalue.StrictEquals compares
// the code they share, and would find the first of them for each).
func IndexOf(recv any, expr string, search any) any {
	if jsvalue.IsNullish(recv) {
		panic(js.ReadError(recv, "indexOf"))
	}
	switch x := recv.(type) {
	case string:
		return float64(indexOf16(x, toString(search)))
	case *jsvalue.TypedArray:
		for i := 0; i < x.Length(); i++ {
			if js.Same(x.At(i), search) {
				return float64(i)
			}
		}
		return float64(-1)
	case []byte:
		for i, b := range x {
			if js.Same(float64(b), search) {
				return float64(i)
			}
		}
		return float64(-1)
	}
	if jsvalue.IsArray(recv) {
		for i, it := range jsvalue.Items(recv) {
			if js.Same(it, search) {
				return float64(i)
			}
		}
		return float64(-1)
	}
	method := Get(recv, "indexOf")
	if !js.IsFunction(method) {
		panic(js.NotAFunction(expr))
	}
	return Call(method, recv, expr, search)
}

// indexOf16 is s.indexOf(search) in UTF-16 code units.
func indexOf16(s, search string) int {
	i := strings.Index(s, search)
	if i < 0 {
		return -1
	}
	return jsvalue.Len16(s[:i])
}

// toPrimitive is ToPrimitive(v) for the modelled values: a primitive (undefined, null, a boolean, a number, a string, a
// symbol, a BigInt) as it is, any Go number type as a float64, and an object (a function too) as its string form.
func toPrimitive(v any) any {
	switch x := v.(type) {
	case jsvalue.Undefined, bool, string, jsvalue.Symbol, float64:
		return v
	case *big.Int:
		if x != nil {
			return v
		}
	}
	if jsvalue.IsNull(v) {
		return nil
	}
	if jsvalue.IsNumber(v) {
		return jsvalue.Float(v)
	}
	return toString(v)
}

// toString is ToString(v), "" + v: jsvalue.ToString, with what that leaves out for an object.
//
// A []byte is a Uint8Array, whose string is its bytes joined with commas (jsvalue, which knows a *TypedArray, gives
// "[object Object]" for the Go slice), also as an element of an array.
//
// An array is joined here, as Array.prototype.join joins it (null and undefined as ""), with JavaScript's check for an
// array that is being joined already: an array that holds itself gives "" where it meets itself ([1, itself, 2] is
// "1,,2"). jsvalue's join has no such check, and such an array would never return from it (a stack overflow, which a
// Go program does not survive).
func toString(v any) string { return joined(v, nil) }

// arrayID tells an array from the others while it is joined: an *Array by its address, a Go slice by its first
// element's address and its length, as internal/js's Same tells arrays apart.
type arrayID struct {
	pointer uintptr
	length  int
}

// joined is toString with the arrays that are being joined.
func joined(v any, joining []arrayID) string {
	if b, ok := v.([]byte); ok {
		parts := make([]string, len(b))
		for i, x := range b {
			parts[i] = strconv.Itoa(int(x))
		}
		return strings.Join(parts, ",")
	}
	if !jsvalue.IsArray(v) {
		return jsvalue.ToString(v)
	}
	rv := reflect.ValueOf(v)
	id := arrayID{rv.Pointer(), -1}
	if rv.Kind() == reflect.Slice {
		id.length = rv.Len()
	}
	for _, other := range joining {
		if other == id {
			return ""
		}
	}
	joining = append(joining, id)
	var out strings.Builder
	for i, item := range jsvalue.Items(v) {
		if i > 0 {
			out.WriteByte(',')
		}
		if !jsvalue.IsNullish(item) {
			out.WriteString(joined(item, joining))
		}
	}
	return out.String()
}

// toNumeric is ToNumeric of a primitive: a float64, or a *big.Int for a BigInt; a symbol throws V8's TypeError.
func toNumeric(p any) any {
	switch x := p.(type) {
	case *big.Int:
		return x
	case jsvalue.Symbol:
		panic(js.TypeError("Cannot convert a Symbol value to a number"))
	}
	return jsvalue.ToNumber(p)
}

// Add is a + b: the concatenation of the operands' strings when either primitive is a string (a symbol then throws
// V8's TypeError), otherwise their numeric sum (a BigInt and a number together throw V8's TypeError).
func Add(a, b any) any {
	lprim, rprim := toPrimitive(a), toPrimitive(b)
	_, ls := lprim.(string)
	_, rs := rprim.(string)
	if ls || rs {
		lstr := jsvalue.ToString(lprim)
		return lstr + jsvalue.ToString(rprim)
	}
	lnum, rnum := toNumeric(lprim), toNumeric(rprim)
	lb, lbig := lnum.(*big.Int)
	rb, rbig := rnum.(*big.Int)
	if lbig != rbig {
		panic(js.TypeError("Cannot mix BigInt and other types, use explicit conversions"))
	}
	if lbig {
		return new(big.Int).Add(lb, rb)
	}
	return lnum.(float64) + rnum.(float64)
}

// Less is a < b, as V8 answers it (see rightOfBigInt).
func Less(a, b any) bool {
	r, defined := lessThan(a, rightOfBigInt(a, b), true)
	return defined && r
}

// Greater is a > b, as V8 answers it (see rightOfBigInt).
func Greater(a, b any) bool {
	r, defined := lessThan(rightOfBigInt(a, b), a, false)
	return defined && r
}

// rightOfBigInt is the right operand b of a < b or a > b, as V8 compares it. Where the left operand is a BigInt and the
// right one an object, V8 leaves the specification: it converts the object to a number at once (its primitive value, a
// string in this model, read as a number), where the specification compares the BigInt with that string as a BigInt
// and has no answer when the string spells none. So 0n < [1.5] is true, though 0n < "1.5" is false, and
// 9007199254740993n > ["9007199254740993"] is true, the string's number being 9007199254740992. An object on the left
// of a BigInt is compared as the specification says: [1.5] > 0n is false. (Node v25.9.0, the same in its interpreter and
// in optimised code.)
func rightOfBigInt(a, b any) any {
	if x, isBigInt := a.(*big.Int); isBigInt && x != nil && js.IsObject(b) {
		return toNumeric(toPrimitive(b))
	}
	return b
}

// lessThan is IsLessThan(x, y, LeftFirst): whether x < y, and false for defined when the answer is undefined (a NaN, or a
// string that is no BigInt compared with a BigInt).
func lessThan(x, y any, leftFirst bool) (result, defined bool) {
	var px, py any
	if leftFirst {
		px = toPrimitive(x)
		py = toPrimitive(y)
	} else {
		py = toPrimitive(y)
		px = toPrimitive(x)
	}
	sx, xs := px.(string)
	sy, ys := py.(string)
	if xs && ys {
		return lessUTF16(sx, sy), true
	}
	if bx, ok := px.(*big.Int); ok && ys {
		by, ok := stringToBigInt(sy)
		if !ok {
			return false, false
		}
		return bx.Cmp(by) < 0, true
	}
	if by, ok := py.(*big.Int); ok && xs {
		bx, ok := stringToBigInt(sx)
		if !ok {
			return false, false
		}
		return bx.Cmp(by) < 0, true
	}
	nx, ny := toNumeric(px), toNumeric(py)
	bx, xbig := nx.(*big.Int)
	by, ybig := ny.(*big.Int)
	switch {
	case xbig && ybig:
		return bx.Cmp(by) < 0, true
	case xbig:
		f := ny.(float64)
		if math.IsNaN(f) {
			return false, false
		}
		return compareBigFloat(bx, f) < 0, true
	case ybig:
		f := nx.(float64)
		if math.IsNaN(f) {
			return false, false
		}
		return compareBigFloat(by, f) > 0, true
	}
	fx, fy := nx.(float64), ny.(float64)
	if math.IsNaN(fx) || math.IsNaN(fy) {
		return false, false
	}
	return fx < fy, true
}

// compareBigFloat compares a BigInt with a number that is not NaN: -1, 0 or 1 as b is less than, equal to or greater
// than f.
func compareBigFloat(b *big.Int, f float64) int {
	if math.IsInf(f, 1) {
		return -1
	}
	if math.IsInf(f, -1) {
		return 1
	}
	return new(big.Float).SetInt(b).Cmp(big.NewFloat(f))
}

// lessUTF16 compares two strings as JavaScript does: by their UTF-16 code units.
func lessUTF16(a, b string) bool {
	ua, ub := utf16.Encode([]rune(a)), utf16.Encode([]rune(b))
	for i := 0; i < len(ua) && i < len(ub); i++ {
		if ua[i] != ub[i] {
			return ua[i] < ub[i]
		}
	}
	return len(ua) < len(ub)
}

// stringToBigInt is StringToBigInt(s): the BigInt a string spells (decimal digits with an optional sign, or 0x, 0o or
// 0b digits without one, white space around them allowed; "" is 0n), and false when it spells none. big.Int's
// SetString checks the digits of the base, and takes no underscores in a base it is given; it would take a sign after
// the prefix, which JavaScript does not.
func stringToBigInt(s string) (*big.Int, bool) {
	t := jsvalue.Trim(s)
	if t == "" {
		return new(big.Int), true
	}
	base := 10
	if len(t) > 2 && t[0] == '0' {
		switch t[1] {
		case 'x', 'X':
			base = 16
		case 'o', 'O':
			base = 8
		case 'b', 'B':
			base = 2
		}
		if base != 10 {
			t = t[2:]
			if strings.ContainsAny(t, "+-") {
				return nil, false
			}
		}
	}
	return new(big.Int).SetString(t, base)
}
