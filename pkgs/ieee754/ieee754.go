// Copyright 2008 Fair Oaks Labs, Inc. BSD-3-Clause License (see LICENSE). ieee754. Feross Aboukhadijeh
// <https://feross.org/opensource>.
// Translated to Go by the npmgo contributors from ieee754 1.2.1 (index.js).

// Package ieee754 is a Go translation of the npm package ieee754@1.2.1 (https://github.com/feross/ieee754): it reads
// and writes IEEE 754 floating-point numbers of any size from and to a byte buffer. The original copyright notice and
// BSD-3-Clause license are preserved in LICENSE.
//
// The package has one build (index.js), which every export condition loads.
//
// Values are JavaScript values in npmgo's model (see internal/js), and every operator is JavaScript's: + adds numbers or
// joins strings (internal/jsop's Add), *, -, / and the comparisons convert their operands to numbers, &, |, << and >>
// to 32-bit integers (the shift count taken modulo 32), each with V8's TypeError for a symbol or a BigInt, as the
// original's operators do on whatever it is given. The buffer is read with internal/jsop (buffer[offset + i]: an
// array's, a typed array's or an object's property; a []byte is a Uint8Array) and written as JavaScript assigns: a
// []byte stores the value converted to a byte, and ignores an index past its end; a *jsvalue.Array stores the value
// (at most MaxGap past its end; JavaScript leaves holes before it, here undefined elements), a []any within its length,
// a *jsvalue.Object and a host object with a Set any key. Another assignment is not modelled (an *Error says so). The
// loops run as long as the original's would: with a byte count in the billions they do not end.
package ieee754

import (
	"math"
	"math/big"
	"strconv"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsnum"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// TypeError is JavaScript's TypeError, which Read and Write panic with for an operand that is a symbol or a BigInt.
	TypeError = jsvalue.TypeError
	// Error is the *jsvalue.Error that Write panics with for an assignment the model cannot make.
	Error = jsvalue.Error
)

// MaxGap is the greatest number of elements that an assignment past the end of a *jsvalue.Array adds before the one it
// assigns.
const MaxGap = 1 << 16

// prim is ToPrimitive(v): an object's string form (the model's), a primitive itself, any Go number a float64.
func prim(v any) any {
	switch v.(type) {
	case jsvalue.Undefined, bool, string, jsvalue.Symbol, *big.Int, float64:
		return v
	}
	if jsvalue.IsNull(v) {
		return nil
	}
	if jsvalue.IsNumber(v) {
		return jsvalue.Float(v)
	}
	return jsvalue.ToString(v)
}

// numeric is ToNumeric(ToPrimitive(v)), for an operation whose other operand is a number: a symbol throws V8's
// TypeError; a BigInt reports isBigInt (the operation then throws, once both operands are converted).
func numeric(v any) (f float64, isBigInt bool) {
	switch x := prim(v).(type) {
	case jsvalue.Symbol:
		panic(js.TypeError("Cannot convert a Symbol value to a number"))
	case *big.Int:
		return 0, true
	default:
		return jsvalue.ToNumber(x), false
	}
}

func mixError() *TypeError {
	return js.TypeError("Cannot mix BigInt and other types, use explicit conversions")
}

// operands is ToNumeric of both operands of a binary operator, left first.
func operands(a, b any) (float64, float64) {
	x, xb := numeric(a)
	y, yb := numeric(b)
	if xb || yb {
		panic(mixError())
	}
	return x, y
}

func mul(a, b any) float64 { x, y := operands(a, b); return x * y }
func sub(a, b any) float64 { x, y := operands(a, b); return x - y }
func div(a, b any) float64 { x, y := operands(a, b); return x / y }

// toInt32 is ToInt32 of a number.
func toInt32(f float64) int32 {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0
	}
	return int32(uint32(int64(math.Mod(math.Trunc(f), 1<<32))))
}

func and(a, b any) float64 { x, y := operands(a, b); return float64(toInt32(x) & toInt32(y)) }
func or(a, b any) float64  { x, y := operands(a, b); return float64(toInt32(x) | toInt32(y)) }
func shl(a, b any) float64 {
	x, y := operands(a, b)
	return float64(toInt32(x) << (uint32(toInt32(y)) & 31))
}
func shr(a, b any) float64 {
	x, y := operands(a, b)
	return float64(toInt32(x) >> (uint32(toInt32(y)) & 31))
}

// neg is -v.
func neg(v any) float64 {
	x, isBigInt := numeric(v)
	if isBigInt {
		panic(&Error{Message: "ieee754: the negation of a BigInt is not modelled"})
	}
	return -x
}

// gt is a > b, and ge a >= b, for a number b.
func gt(a any, b float64) bool { x, _ := operands(a, b); return x > b }
func ge(a any, b float64) bool { x, _ := operands(a, b); return x >= b }

// key is ToPropertyKey(v) for a number or a string.
func key(v any) string {
	if f, ok := v.(float64); ok {
		return jsnum.String(f)
	}
	return jsvalue.ToString(v)
}

// get is buffer[k].
func get(buffer any, k any) any { return jsop.Get(buffer, key(k)) }

// canonicalNumeric reports whether s is a CanonicalNumericIndexString (which a typed array takes as an index, valid or
// not, and never as a property name).
func canonicalNumeric(s string) bool {
	return s == "-0" || jsnum.String(jsvalue.StringToNumber(s)) == s
}

// toUint8 is ToUint8 of a number.
func toUint8(f float64) byte { return byte(uint32(toInt32(f))) }

// set is buffer[k] = v for a number v.
func set(buffer any, k any, v float64) {
	name := key(k)
	switch b := buffer.(type) {
	case []byte:
		if n, ok := jsvalue.ArrayIndex(name); ok {
			if n < uint64(len(b)) {
				b[n] = toUint8(v)
			}
			return
		}
		if canonicalNumeric(name) {
			return
		}
	case *jsvalue.Array:
		if n, ok := jsvalue.ArrayIndex(name); ok && n <= uint64(b.Len())+MaxGap {
			b.SetAt(int(n), v)
			return
		}
	case []any:
		if n, ok := jsvalue.ArrayIndex(name); ok && n < uint64(len(b)) {
			b[n] = v
			return
		}
	case *jsvalue.Object:
		b.Put(name, v)
		return
	case interface{ Set(string, any) }:
		if !jsvalue.IsNull(buffer) {
			b.Set(name, v)
			return
		}
	}
	if jsvalue.IsNullish(buffer) {
		panic(js.SetError(buffer, name))
	}
	panic(&Error{Message: "ieee754: an assignment of " + strconv.Quote(name) + " to a buffer of this kind is not modelled"})
}

// sign is (s ? -1 : 1).
func sign(s any) float64 {
	if jsvalue.Truthy(s) {
		return -1
	}
	return 1
}

// Read is the original's read(buffer, offset, isLE, mLen, nBytes): the number whose IEEE 754 form of nBytes bytes, with
// a mantissa of mLen bits, starts at buffer[offset] (little-endian when isLE is truthy).
func Read(buffer, offset, isLE, mLen, nBytes any) any {
	var e, m any
	var eLen any = sub(sub(mul(nBytes, 8), mLen), 1)
	eMax := shl(1.0, eLen) - 1
	eBias := shr(eMax, 1.0)
	var nBits any = -7.0
	var i any = 0.0
	if jsvalue.Truthy(isLE) {
		i = sub(nBytes, 1.0)
	}
	var d any = 1.0
	if jsvalue.Truthy(isLE) {
		d = -1.0
	}
	var s any = get(buffer, jsop.Add(offset, i))

	i = jsop.Add(i, d)

	e = and(s, shl(1.0, neg(nBits))-1)
	s = shr(s, neg(nBits))
	nBits = jsop.Add(nBits, eLen)
	for ; gt(nBits, 0); e, i, nBits = jsop.Add(mul(e, 256.0), get(buffer, jsop.Add(offset, i))), jsop.Add(i, d), sub(nBits, 8.0) {
	}

	m = and(e, shl(1.0, neg(nBits))-1)
	e = shr(e, neg(nBits))
	nBits = jsop.Add(nBits, mLen)
	for ; gt(nBits, 0); m, i, nBits = jsop.Add(mul(m, 256.0), get(buffer, jsop.Add(offset, i))), jsop.Add(i, d), sub(nBits, 8.0) {
	}

	if e == 0.0 {
		e = 1 - eBias
	} else if e == eMax {
		if jsvalue.Truthy(m) {
			return math.NaN()
		}
		return sign(s) * math.Inf(1)
	} else {
		m = jsop.Add(m, math.Pow(2, jsvalue.ToNumber(mLen)))
		e = sub(e, eBias)
	}
	return mul(sign(s)*mustNumber(m), math.Pow(2, sub(e, mLen)))
}

// mustNumber is ToNumeric(m) for the left operand of *.
func mustNumber(m any) float64 {
	x, isBigInt := numeric(m)
	if isBigInt {
		panic(mixError())
	}
	return x
}

// Write is the original's write(buffer, value, offset, isLE, mLen, nBytes): value's IEEE 754 form of nBytes bytes,
// with a mantissa of mLen bits, written from buffer[offset] (little-endian when isLE is truthy).
func Write(buffer, value, offset, isLE, mLen, nBytes any) {
	var e, m, c float64
	var eLen any = sub(sub(mul(nBytes, 8), mLen), 1)
	eMax := shl(1.0, eLen) - 1
	eBias := shr(eMax, 1.0)
	rt := 0.0
	if jsvalue.IsNumber(mLen) && jsvalue.Float(mLen) == 23 {
		rt = math.Pow(2, -24) - math.Pow(2, -77)
	}
	var i any = sub(nBytes, 1.0)
	if jsvalue.Truthy(isLE) {
		i = 0.0
	}
	var d any = -1.0
	if jsvalue.Truthy(isLE) {
		d = 1.0
	}
	s := 0.0
	if jsop.Less(value, 0.0) || (jsvalue.IsNumber(value) && jsvalue.Float(value) == 0 && 1/jsvalue.Float(value) < 0) {
		s = 1
	}

	v := math.Abs(jsvalue.ToNumber(value))

	if math.IsNaN(v) || v == math.Inf(1) {
		m = 0
		if math.IsNaN(v) {
			m = 1
		}
		e = eMax
	} else {
		e = math.Floor(math.Log(v) / math.Ln2)
		c = math.Pow(2, -e)
		if v*c < 1 {
			e--
			c *= 2
		}
		if e+eBias >= 1 {
			v += rt / c
		} else {
			v += rt * math.Pow(2, 1-eBias)
		}
		if v*c >= 2 {
			e++
			c /= 2
		}

		if e+eBias >= eMax {
			m = 0
			e = eMax
		} else if e+eBias >= 1 {
			m = (v*c - 1) * math.Pow(2, jsvalue.ToNumber(mLen))
			e = e + eBias
		} else {
			m = v * math.Pow(2, eBias-1) * math.Pow(2, jsvalue.ToNumber(mLen))
			e = 0
		}
	}

	var mBits any = mLen
	for ; ge(mBits, 8); i, m, mBits = jsop.Add(i, d), m/256, sub(mBits, 8.0) {
		set(buffer, jsop.Add(offset, i), and(m, 0xff))
	}

	e = or(shl(e, mBits), m)
	eLen = jsop.Add(eLen, mBits)
	for ; gt(eLen, 0); i, e, eLen = jsop.Add(i, d), e/256, sub(eLen, 8.0) {
		set(buffer, jsop.Add(offset, i), and(e, 0xff))
	}

	k := sub(jsop.Add(offset, i), d)
	set(buffer, k, or(get(buffer, k), s*128))
}
