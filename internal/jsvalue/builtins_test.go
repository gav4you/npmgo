package jsvalue

import (
	"math"
	"math/big"
	"strconv"
	"strings"
	"testing"
)

// TestNewDate checks TimeClip against values from Node v25.9.0: new Date(t).getTime().
func TestNewDate(t *testing.T) {
	for _, c := range []struct{ in, want float64 }{
		{0, 0}, {math.Copysign(0, -1), 0}, {1.7, 1}, {-1.7, -1}, {8.64e15, 8.64e15}, {-8.64e15, -8.64e15},
		{8.64e15 + 1, math.NaN()}, {math.Inf(1), math.NaN()}, {math.NaN(), math.NaN()},
	} {
		got := NewDate(c.in).GetTime()
		if !(got == c.want && (got != 0 || !math.Signbit(got))) && !(math.IsNaN(got) && math.IsNaN(c.want)) {
			t.Errorf("NewDate(%v).GetTime() = %v, want %v", c.in, got, c.want)
		}
	}
}

// TestMapSet checks SameValueZero keys, -0 stored as +0 and insertion order.
func TestMapSet(t *testing.T) {
	obj := &Object{}
	f := func() {}
	m := NewMap(math.NaN(), "nan", math.Copysign(0, -1), "zero", obj, "obj", f, "f", 1, "one", "1", "string")
	if m.Size() != 6 || m.Get(math.NaN()) != "nan" || m.Get(0) != "zero" || m.Get(obj) != "obj" || m.Get(f) != "f" ||
		m.Get(1.0) != "one" || m.Get("1") != "string" || m.Get(&Object{}) != (Undefined{}) {
		t.Fatalf("lookups: %v", m.Keys())
	}
	if k := m.Keys()[1].(float64); k != 0 || math.Signbit(k) {
		t.Errorf("-0 key stored as %v", k)
	}
	m.Set(1, "uno")
	if m.Keys()[4] != 1 || m.Values()[4] != "uno" {
		t.Errorf("a key set again moved: %v %v", m.Keys(), m.Values())
	}
	if !m.Delete(obj) || m.Delete(obj) || m.Has(obj) || m.Size() != 5 {
		t.Errorf("delete")
	}
	if NewMap("odd").Get("odd") != (Undefined{}) || !NewMap("odd").Has("odd") {
		t.Errorf("an odd last argument is a key whose value is undefined")
	}
	s := NewSet(1, math.NaN(), math.Copysign(0, -1), 1, big.NewInt(5))
	if s.Size() != 4 || !s.Has(math.NaN()) || !s.Has(0) || !s.Has(big.NewInt(5)) || s.Has("1") {
		t.Fatalf("set: %v", s.Values())
	}
	if v := s.Values()[2].(float64); math.Signbit(v) {
		t.Errorf("-0 stored as -0")
	}
	if !s.Delete(1) || s.Delete(1) || s.Size() != 3 || !math.IsNaN(s.Values()[0].(float64)) {
		t.Errorf("set delete: %v", s.Values())
	}
	two := func() {}
	if NewSet(f).Has(two) || !NewSet(f).Has(f) {
		t.Errorf("functions are told apart by their function object")
	}
	// Go values outside the model: a struct that == compares is a key by its value, and one that holds a slice (in an
	// interface field, where == would panic) is a key by its parts (Identical): the same slice is the same key, another
	// slice with the same elements another key. (A panic here fails the test: == panics on such a value.)
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("structs as keys: panic %v", r)
		}
	}()
	type holder struct{ v any }
	slice := []int{1}
	if NewSet(holder{1}, holder{1}).Size() != 1 || NewSet(holder{[]int{1}}, holder{[]int{1}}).Size() != 2 ||
		NewMap(holder{[]int{1}}, "x").Has(holder{[]int{1}}) || !NewMap(holder{slice}, "x").Has(holder{slice}) ||
		NewSet(holder{slice}, holder{slice}).Size() != 1 {
		t.Errorf("structs as keys")
	}
}

// TestTypedArrayElements reads each kind against values from Node v25.9.0.
func TestTypedArrayElements(t *testing.T) {
	buf := NewArrayBuffer([]byte{0x00, 0x3c, 0x00, 0x80, 0x01, 0x7c, 0x01, 0x00, 0xff, 0xfb, 0x00, 0x7c, 0xff, 0x03, 0xff, 0xff})
	f16 := NewTypedArray(Float16Array, buf, 0)
	// Node prints 1, -0, NaN, 5.960464477539063e-8, -65504, Infinity, 0.00006097555160522461, NaN.
	want := []float64{1, math.Copysign(0, -1), math.NaN(), math.Ldexp(1, -24), -65504, math.Inf(1), math.Ldexp(1023, -24),
		math.NaN()}
	for i, w := range want {
		got := f16.At(i).(float64)
		if !(got == w && math.Signbit(got) == math.Signbit(w)) && !(math.IsNaN(got) && math.IsNaN(w)) {
			t.Errorf("Float16Array[%d] = %v, want %v", i, got, w)
		}
	}
	if f16.At(8) != (Undefined{}) || f16.At(-1) != (Undefined{}) || f16.Length() != 8 || f16.ByteLength() != 16 {
		t.Errorf("bounds")
	}
	b := NewArrayBuffer([]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff})
	for _, c := range []struct {
		kind TypedArrayKind
		want any
	}{
		{Int8Array, -1.0}, {Uint8Array, 255.0}, {Uint8ClampedArray, 255.0}, {Int16Array, -1.0}, {Uint16Array, 65535.0},
		{Int32Array, -1.0}, {Uint32Array, 4294967295.0}, {BigInt64Array, big.NewInt(-1)},
		{BigUint64Array, new(big.Int).SetUint64(math.MaxUint64)},
	} {
		got := NewTypedArray(c.kind, b, 0).At(0)
		if bg, ok := got.(*big.Int); ok {
			if bg.Cmp(c.want.(*big.Int)) != 0 {
				t.Errorf("%v[0] = %v", c.kind, got)
			}
		} else if got != c.want {
			t.Errorf("%v[0] = %v, want %v", c.kind, got, c.want)
		}
	}
	if v := NewTypedArray(Float32Array, NewArrayBuffer([]byte{0, 0, 0xc0, 0x3f}), 0).At(0); v != 1.5 {
		t.Errorf("Float32Array: %v", v)
	}
	if NewTypedArray(Float64Array, NewArrayBuffer(make([]byte, 24)), 8, 2).Length() != 2 {
		t.Errorf("offset view")
	}
}

// TestViewRangeErrors checks the RangeErrors of the view constructors against V8's messages (Node v25.9.0).
func TestViewRangeErrors(t *testing.T) {
	buf := func(n int) *ArrayBuffer { return NewArrayBuffer(make([]byte, n)) }
	for _, c := range []struct {
		name string
		f    func()
		want string
	}{
		{"new DataView(b(4), 5)", func() { NewDataView(buf(4), 5) }, "Start offset 5 is outside the bounds of the buffer"},
		{"new DataView(b(4), -1)", func() { NewDataView(buf(4), -1) }, "Start offset -1 is outside the bounds of the buffer"},
		{"new DataView(b(4), 1, 4)", func() { NewDataView(buf(4), 1, 4) }, "Invalid DataView length 4"},
		{"new DataView(b(4), 1, -1)", func() { NewDataView(buf(4), 1, -1) }, "Invalid DataView length -1"},
		{"new DataView(b(4), 5, -1)", func() { NewDataView(buf(4), 5, -1) }, "Start offset 5 is outside the bounds of the buffer"},
		{"new Int16Array(b(4), 1)", func() { NewTypedArray(Int16Array, buf(4), 1) }, "start offset of Int16Array should be a multiple of 2"},
		{"new Int16Array(b(3))", func() { NewTypedArray(Int16Array, buf(3), 0) }, "byte length of Int16Array should be a multiple of 2"},
		{"new Int16Array(b(3), 2, 1)", func() { NewTypedArray(Int16Array, buf(3), 2, 1) }, "Invalid typed array length: 1"},
		{"new Int16Array(b(5), 2)", func() { NewTypedArray(Int16Array, buf(5), 2) }, "byte length of Int16Array should be a multiple of 2"},
		{"new Int8Array(b(4), 5)", func() { NewTypedArray(Int8Array, buf(4), 5) }, "Start offset 5 is outside the bounds of the buffer"},
		{"new Int8Array(b(4), -1)", func() { NewTypedArray(Int8Array, buf(4), -1) }, "Start offset -1 is outside the bounds of the buffer"},
		{"new Int8Array(b(4), 1, 4)", func() { NewTypedArray(Int8Array, buf(4), 1, 4) }, "Invalid typed array length: 4"},
		{"new Int8Array(b(4), 1, -1)", func() { NewTypedArray(Int8Array, buf(4), 1, -1) }, "Invalid typed array length: -1"},
		{"new Int16Array(b(4), -2)", func() { NewTypedArray(Int16Array, buf(4), -2) }, "Start offset -2 is outside the bounds of the buffer"},
		{"new Int16Array(b(4), 6)", func() { NewTypedArray(Int16Array, buf(4), 6) }, "Start offset 6 is outside the bounds of the buffer"},
		{"new Int16Array(b(4), 6, 0)", func() { NewTypedArray(Int16Array, buf(4), 6, 0) }, "Invalid typed array length: 0"},
		{"new Int16Array(b(4), 1, -1)", func() { NewTypedArray(Int16Array, buf(4), 1, -1) }, "start offset of Int16Array should be a multiple of 2"},
		{"new DataView(b(4)).getInt8(4)", func() { NewDataView(buf(4), 0).GetInt8(4) }, "Offset is outside the bounds of the DataView"},
		{"new DataView(b(4)).getInt8(-1)", func() { NewDataView(buf(4), 0).GetInt8(-1) }, "Offset is outside the bounds of the DataView"},
	} {
		func() {
			defer func() {
				e, ok := recover().(*RangeError)
				if !ok || e.Message != c.want {
					t.Errorf("%s: panicked with %v, want RangeError %q", c.name, e, c.want)
				}
			}()
			c.f()
		}()
	}
	if v := NewDataView(buf(4), 4); v.ByteLength() != 0 {
		t.Errorf("an empty view at the end")
	}
	if a := NewTypedArray(Float64Array, buf(8), 8); a.Length() != 0 {
		t.Errorf("an empty typed array at the end")
	}
}

// TestViewLengthsThatWrap checks the largest length an int holds: offset + length × size passes the range of an int
// (and, for a 64-bit int, the length is past 2^53-1 too), which must be a RangeError and not a view.
func TestViewLengthsThatWrap(t *testing.T) {
	buf := NewArrayBuffer(make([]byte, 8))
	for name, f := range map[string]func(){
		"Int16Array":   func() { NewTypedArray(Int16Array, buf, 0, math.MaxInt) },
		"Float64Array": func() { NewTypedArray(Float64Array, buf, 8, math.MaxInt/8+1) },
		"Int8Array":    func() { NewTypedArray(Int8Array, buf, 1, math.MaxInt) },
		"DataView":     func() { NewDataView(buf, 2, math.MaxInt) },
	} {
		func() {
			defer func() {
				r := recover()
				if r == nil {
					t.Errorf("%s of the largest length: a view, want a RangeError", name)
				} else if e, ok := r.(*RangeError); !ok || !strings.HasPrefix(e.Message, "Invalid ") {
					t.Errorf("%s of the largest length: panicked with %v, want a RangeError for the length", name, r)
				}
			}()
			f()
		}()
	}
}

// TestViewNumbersPastTheIndexRange checks offsets and lengths that only a 64-bit int can hold: past 2^53-1, where
// JavaScript's ToIndex fails before any other check, and so large that offset + length × size passes the range of an
// int. The messages are V8's for the JavaScript number each int is (Node v25.9.0: new Int16Array(b, 2**63) and so on).
func TestViewNumbersPastTheIndexRange(t *testing.T) {
	if strconv.IntSize < 64 {
		t.Skip("needs 64-bit ints")
	}
	var one int64 = 1 // shifted at run time: the constants below do not fit a 32-bit int
	buf := func(n int) *ArrayBuffer { return NewArrayBuffer(make([]byte, n)) }
	for _, c := range []struct {
		name string
		f    func()
		want string
	}{
		{"new Int16Array(b(8), 0, 2**62)", func() { NewTypedArray(Int16Array, buf(8), 0, int(one<<62)) }, "Invalid typed array length: 4611686018427388000"},
		{"new Int32Array(b(8), 0, 2**61)", func() { NewTypedArray(Int32Array, buf(8), 0, int(one<<61)) }, "Invalid typed array length: 2305843009213694000"},
		{"new Float64Array(b(8), 8, 2**60)", func() { NewTypedArray(Float64Array, buf(8), 8, int(one<<60)) }, "Invalid typed array length: 1152921504606847000"},
		{"new Int8Array(b(8), 1, 2**63)", func() { NewTypedArray(Int8Array, buf(8), 1, math.MaxInt) }, "Invalid typed array length: 9223372036854776000"},
		{"new Int16Array(b(8), 0, -(2**63))", func() { NewTypedArray(Int16Array, buf(8), 0, math.MinInt) }, "Invalid typed array length: -9223372036854776000"},
		{"new DataView(b(8), 2, 2**63)", func() { NewDataView(buf(8), 2, math.MaxInt) }, "Invalid DataView length 9223372036854776000"},
		{"new DataView(b(8), 8, 2**63)", func() { NewDataView(buf(8), 8, math.MaxInt) }, "Invalid DataView length 9223372036854776000"},
		{"new DataView(b(8), 2**63)", func() { NewDataView(buf(8), math.MaxInt) }, "Start offset 9223372036854776000 is outside the bounds of the buffer"},
		{"new DataView(b(8), -(2**63), 1)", func() { NewDataView(buf(8), math.MinInt, 1) }, "Start offset -9223372036854776000 is outside the bounds of the buffer"},
		{"new Int16Array(b(8), 2**63)", func() { NewTypedArray(Int16Array, buf(8), math.MaxInt) }, "Start offset 9223372036854776000 is outside the bounds of the buffer"},
		{"new Int16Array(b(3), 2**53+2)", func() { NewTypedArray(Int16Array, buf(3), int(one<<53+2)) }, "Start offset 9007199254740994 is outside the bounds of the buffer"},
		{"new Int16Array(b(8), 2**53-1)", func() { NewTypedArray(Int16Array, buf(8), int(one<<53-1)) }, "start offset of Int16Array should be a multiple of 2"},
		{"new Int16Array(b(8), -(2**63))", func() { NewTypedArray(Int16Array, buf(8), math.MinInt) }, "Start offset -9223372036854776000 is outside the bounds of the buffer"},
	} {
		func() {
			defer func() {
				r := recover()
				if e, ok := r.(*RangeError); !ok || e.Message != c.want {
					t.Errorf("%s: panicked with %v, want RangeError %q", c.name, r, c.want)
				}
			}()
			c.f()
		}()
	}
}
