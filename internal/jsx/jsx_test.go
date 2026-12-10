package jsx

import (
	"math/big"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

func panicMessage(f func()) (msg string) {
	defer func() {
		switch e := recover().(type) {
		case *jsvalue.TypeError:
			msg = "TypeError: " + e.Message
		case *jsvalue.RangeError:
			msg = "RangeError: " + e.Message
		case nil:
			msg = ""
		default:
			panic(e)
		}
	}()
	f()
	return ""
}

func TestSetStrict(t *testing.T) {
	for _, c := range []struct {
		v   any
		msg string
	}{
		{5.0, "TypeError: Cannot create property 'k' on number '5'"},
		{"abc", "TypeError: Cannot create property 'k' on string 'abc'"},
		{true, "TypeError: Cannot create property 'k' on boolean 'true'"},
		{jsvalue.NewSymbol("q"), "TypeError: Cannot create property 'k' on symbol 'Symbol(q)'"},
		{big.NewInt(10), "TypeError: Cannot create property 'k' on bigint '10'"},
		{nil, "TypeError: Cannot set properties of null (setting 'k')"},
		{jsvalue.Undefined{}, "TypeError: Cannot set properties of undefined (setting 'k')"},
		{(*big.Int)(nil), "TypeError: Cannot set properties of null (setting 'k')"},
	} {
		if got := panicMessage(func() { Set(c.v, "k", 1) }); got != c.msg {
			t.Errorf("Set(%#v): %q, want %q", c.v, got, c.msg)
		}
	}
	o := jsvalue.NewObject()
	Set(o, "k", 1.0)
	Set(o, "__proto__", jsvalue.NewObject())
	if o.Get("k") != 1.0 || o.Has("__proto__") {
		t.Errorf("Set on an object: %v", o.Keys())
	}
}

func TestArithmetic(t *testing.T) {
	if got := Sub(big.NewInt(5), big.NewInt(2)); got.(*big.Int).Int64() != 3 {
		t.Errorf("5n - 2n = %v", got)
	}
	if got := Sub("4", 1.5); got != 2.5 {
		t.Errorf(`"4" - 1.5 = %v`, got)
	}
	mix := "TypeError: Cannot mix BigInt and other types, use explicit conversions"
	for _, f := range []func(){func() { Sub(big.NewInt(1), 1.0) }, func() { Sub(1.0, big.NewInt(1)) },
		func() { ShiftLeft(big.NewInt(1), 1.0) }, func() { ShiftLeft(1.0, big.NewInt(1)) }} {
		if got := panicMessage(f); got != mix {
			t.Errorf("mixed BigInt: %q", got)
		}
	}
	if got := ShiftLeft(255.0, 24.0); got != -16777216 {
		t.Errorf("255 << 24 = %d", got)
	}
	if got := ShiftLeft(1.0, 33.0); got != 2 {
		t.Errorf("1 << 33 = %d (the count is taken modulo 32)", got)
	}
	if got := ShiftLeft("x", 1.0); got != 0 {
		t.Errorf(`"x" << 1 = %d`, got)
	}
}

func TestConstructors(t *testing.T) {
	// lengths past the model's limit are refused, with V8's error for memory it cannot allocate, before anything is
	// allocated
	for _, c := range []struct {
		f   func()
		msg string
	}{
		{func() { NewUint8Array(float64(1 << 32)) }, "RangeError: Array buffer allocation failed"},
		{func() { NewUint8Array(float64(1<<53 - 1)) }, "RangeError: Array buffer allocation failed"},
		{func() { NewUint8Array(float64(1 << 53)) }, "RangeError: Invalid typed array length: 9007199254740992"},
		{func() { NewArrayBuffer(float64(1 << 32)) }, "RangeError: Array buffer allocation failed"},
		{func() { NewArrayBuffer(float64(1 << 53)) }, "RangeError: Invalid array buffer length"},
		{func() { NewUint8Array(-1.0) }, "RangeError: Invalid typed array length: -1"},
		{func() { NewUint8Array(jsvalue.NewObject("length", float64(1<<32))) }, "RangeError: Array buffer allocation failed"},
		{func() { NewArrayBuffer(float64(1 << 40)) }, "RangeError: Array buffer allocation failed"},
		{func() { NewArrayBuffer(-1.0) }, "RangeError: Invalid array buffer length"},
		{func() { NewUint8Array(jsvalue.NewSymbol("s")) }, "TypeError: Cannot convert a Symbol value to a number"},
	} {
		if got := panicMessage(c.f); got != c.msg {
			t.Errorf("%q, want %q", got, c.msg)
		}
	}
	a := NewUint8Array([]any{1.0, 256.0, -1.0, "3", 1.5})
	want := []byte{1, 0, 255, 3, 1}
	for i, w := range want {
		if a.At(i) != float64(w) {
			t.Errorf("element %d = %v, want %d", i, a.At(i), w)
		}
	}
	if got := NewUint8Array(func(a, b any) {}); got.Length() != 2 {
		t.Errorf("a function of two parameters gives %d elements", got.Length())
	}
	// a length left out views the rest of the buffer; one given is taken, with ToNumber
	four := jsvalue.NewArrayBuffer(make([]byte, 4))
	if v := Uint8ArrayOf(four, 1.0, Undefined); v.ByteOffset() != 1 || v.Length() != 3 {
		t.Errorf("no length: offset %d, length %d", v.ByteOffset(), v.Length())
	}
	if v := Uint8ArrayOf(four, "1", "2"); v.ByteOffset() != 1 || v.Length() != 2 || v.Buffer() != four {
		t.Errorf("a length: offset %d, length %d", v.ByteOffset(), v.Length())
	}
	dv := jsvalue.NewDataView(jsvalue.NewArrayBuffer(make([]byte, 2)), 1)
	SetUint8(dv, 0.0, 300.0)
	if dv.Buffer().Bytes()[1] != 44 {
		t.Errorf("setUint8 wrote %v", dv.Buffer().Bytes())
	}
	if got := panicMessage(func() { SetUint8(dv, 1.0, 0.0) }); got != "RangeError: Offset is outside the bounds of the DataView" {
		t.Errorf("setUint8 past the end: %q", got)
	}
}

func TestGetBytes(t *testing.T) {
	b := []byte{1, 2, 3}
	buf := Get(b, "buffer").(*jsvalue.ArrayBuffer)
	buf.Bytes()[0] = 9
	if b[0] != 9 || Get(b, "byteLength") != 3.0 || Get(b, "byteOffset") != 0.0 || Get(b, "length") != 3.0 {
		t.Errorf("a []byte is a Uint8Array over its own bytes")
	}
	if Get("a\xED\xA0\x80", "length") != 2.0 || Get("a\xED\xA0\x80", "1") != "\xED\xA0\x80" {
		t.Errorf("strings are read in UTF-16 units")
	}
	if !IsView(b) || IsView(buf) || !IsView(jsvalue.NewDataView(buf, 0)) || IsView((*jsvalue.TypedArray)(nil)) {
		t.Errorf("IsView")
	}
}

func TestForEachMutation(t *testing.T) {
	a := jsvalue.NewArray(1.0, 2.0, 3.0)
	var seen []any
	ForEach(a, "a.forEach", func(v, _, _ any) {
		seen = append(seen, v)
		if len(seen) == 1 {
			a.Push(4.0) // not visited: the length is read once
			a.Pop()
			a.Pop() // 3 is gone before it is reached
		}
	})
	if len(seen) != 2 || seen[0] != 1.0 || seen[1] != 2.0 {
		t.Errorf("forEach visited %v", seen)
	}
	if got := panicMessage(func() { ForEach("abc", "x.forEach", func(_, _, _ any) {}) }); got != "TypeError: x.forEach is not a function" {
		t.Errorf("forEach of a string: %q", got)
	}
}

func TestOwnEnumerable(t *testing.T) {
	keys, values, _, _ := OwnEnumerable("a\xED\xA0\x80")
	if len(keys) != 2 || keys[1] != "1" || values[1] != "\xED\xA0\x80" {
		t.Errorf("a string's characters: %v %v", keys, values)
	}
	keys, _, _, _ = OwnEnumerable([]any{1, 2})
	if len(keys) != 2 {
		t.Errorf("a slice's indices: %v", keys)
	}
	if keys, _, _, _ := OwnEnumerable(nil); keys != nil {
		t.Errorf("null has none: %v", keys)
	}
	o := Spread(jsvalue.NewObject("__proto__", 1.0))
	if !o.Has("__proto__") {
		t.Errorf("the spread defines __proto__ as an own property")
	}
}

// counting is a host object that counts its reads.
type counting struct{ reads int }

func (c *counting) Get(name string) any { c.reads++; return name }
func (c *counting) Keys() []string      { return []string{"b", "a"} }

// Object.keys reads no value; the spread reads each once.
func TestOwnKeys(t *testing.T) {
	c := &counting{}
	if keys := OwnKeys(c); len(keys) != 2 || keys[0] != "b" || c.reads != 0 {
		t.Errorf("OwnKeys of a host object: %v, %d reads", keys, c.reads)
	}
	if o := Spread(c); o.Get("a") != "a" || c.reads != 2 {
		t.Errorf("Spread of a host object: %d reads", c.reads)
	}
	for _, v := range []any{"a\xED\xA0\x80", []any{1, 2}, []byte{1, 2}, jsvalue.NewObject("x", 1, "y", 2)} {
		if keys := OwnKeys(v); len(keys) != 2 {
			t.Errorf("OwnKeys(%v) = %v", v, keys)
		}
	}
	for _, v := range []any{nil, jsvalue.Undefined{}, 5.0, true, (*jsvalue.Object)(nil), (*counting)(nil)} {
		if keys := OwnKeys(v); len(keys) != 0 {
			t.Errorf("OwnKeys(%#v) = %v", v, keys)
		}
	}
}

// The lengths and indices at 2^53-1, the last ToIndex takes, and the order of setUint8's checks: the index first,
// then the value, then the bounds (Node v25.9.0).
func TestIndexLimits(t *testing.T) {
	dv := jsvalue.NewDataView(jsvalue.NewArrayBuffer(make([]byte, 2)), 0)
	sym := jsvalue.NewSymbol("s")
	for _, c := range []struct {
		f   func()
		msg string
	}{
		{func() { NewArrayBuffer(float64(1<<53 - 1)) }, "RangeError: Array buffer allocation failed"},
		{func() { SetUint8(dv, -1.0, sym) }, "RangeError: Offset is outside the bounds of the DataView"},
		{func() { SetUint8(dv, -1.0, 0.0) }, "RangeError: Offset is outside the bounds of the DataView"},
		{func() { SetUint8(dv, float64(1<<53), sym) }, "RangeError: Offset is outside the bounds of the DataView"},
		{func() { SetUint8(dv, float64(1<<53-1), sym) }, "TypeError: Cannot convert a Symbol value to a number"},
		{func() { SetUint8(dv, float64(1<<53-1), 0.0) }, "RangeError: Offset is outside the bounds of the DataView"},
		{func() { SetUint8(dv, 5.0, sym) }, "TypeError: Cannot convert a Symbol value to a number"},
	} {
		if got := panicMessage(c.f); got != c.msg {
			t.Errorf("%q, want %q", got, c.msg)
		}
	}
	SetUint8(dv, -0.5, 7.0) // -0.5 is the index 0
	if dv.Buffer().Bytes()[0] != 7 {
		t.Errorf("setUint8(-0.5, 7) wrote %v", dv.Buffer().Bytes())
	}
}

// forEach gives its callback the value, the index or key, and the collection, whoever's forEach it is; an array that
// grows while it is walked is walked to the length it had.
func TestForEachArguments(t *testing.T) {
	type call struct{ v, k, c any }
	var calls []call
	record := func(v, k, c any) { calls = append(calls, call{v, k, c}) }
	ta := jsvalue.NewTypedArray(jsvalue.Uint8Array, jsvalue.NewArrayBuffer([]byte{5, 6, 7}), 0)
	ForEach(ta, "x.forEach", record)
	if len(calls) != 3 || calls[0] != (call{5.0, 0.0, ta}) || calls[1] != (call{6.0, 1.0, ta}) || calls[2] != (call{7.0, 2.0, ta}) {
		t.Errorf("a typed array's forEach: %v", calls)
	}
	calls = nil
	host := jsvalue.NewObject()
	host.Set("forEach", func(args ...any) any {
		cb := args[0].(func(...any) any)
		cb("v", "k", host)
		cb("w")
		return nil
	})
	ForEach(host, "x.forEach", record)
	if len(calls) != 2 || calls[0] != (call{"v", "k", host}) || calls[1] != (call{"w", Undefined, Undefined}) {
		t.Errorf("an object's own forEach: %v", calls)
	}
	calls = nil
	a := jsvalue.NewArray(1.0, 2.0, 3.0)
	ForEach(a, "a.forEach", func(v, k, c any) {
		record(v, k, c)
		if len(calls) == 1 {
			a.Push(4.0)
		}
	})
	if len(calls) != 3 || calls[2] != (call{3.0, 2.0, a}) {
		t.Errorf("an array that grows: %v", calls)
	}
}

// A nil pointer of a Go type is null: its properties cannot be read, it has no forEach, and it has no keys.
func TestNilPointers(t *testing.T) {
	for _, c := range []struct {
		f   func()
		msg string
	}{
		{func() { Get((*jsvalue.DataView)(nil), "buffer") }, "TypeError: Cannot read properties of null (reading 'buffer')"},
		{func() { Get((*jsvalue.ArrayBuffer)(nil), "byteLength") }, "TypeError: Cannot read properties of null (reading 'byteLength')"},
		{func() { Get((*jsvalue.TypedArray)(nil), "buffer") }, "TypeError: Cannot read properties of null (reading 'buffer')"},
		{func() { ForEach((*jsvalue.Array)(nil), "x.forEach", nil) }, "TypeError: Cannot read properties of null (reading 'forEach')"},
		{func() { ForEach((*jsvalue.Set)(nil), "x.forEach", nil) }, "TypeError: Cannot read properties of null (reading 'forEach')"},
		{func() { ForEach((*jsvalue.Map)(nil), "x.forEach", nil) }, "TypeError: Cannot read properties of null (reading 'forEach')"},
		{func() { ForEach((*jsvalue.TypedArray)(nil), "x.forEach", nil) }, "TypeError: Cannot read properties of null (reading 'forEach')"},
	} {
		if got := panicMessage(c.f); got != c.msg {
			t.Errorf("%q, want %q", got, c.msg)
		}
	}
	for _, v := range []any{(*jsvalue.Object)(nil), (*jsvalue.TypedArray)(nil), (*counting)(nil), []byte(nil)} {
		if keys, values, syms, symValues := OwnEnumerable(v); len(keys)+len(values)+len(syms)+len(symValues) != 0 {
			t.Errorf("OwnEnumerable(%#v) = %v", v, keys)
		}
	}
}
