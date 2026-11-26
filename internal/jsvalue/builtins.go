package jsvalue

import (
	"encoding/binary"
	"math"
	"math/big"
	"reflect"
	"strconv"
	"unsafe"

	"github.com/gav4you/npmgo/internal/jsnum"
)

// The built-in objects below (Date, Map, Set, ArrayBuffer, DataView and the typed arrays) were added for the dequal
// port. Each is held by pointer, and two values are the same object only when they are the same pointer, as in
// JavaScript. None of them carries own properties besides what its constructor gives it (a JavaScript program can add
// some: m.foo = 1).
//
// Of the package's other operations, typeof, ToBoolean, the equalities and ToString know them ("[object Map]", a
// typed array's elements joined), except that a Date's string is not modelled (JavaScript's depends on the time zone;
// ToString gives "[object Object]"). JSONStringify and ObjectKeys do not model them.

// Date is a JavaScript Date object. Its time value is milliseconds since 1970-01-01T00:00:00Z: an integer from
// -8.64e15 to 8.64e15, or NaN for an invalid date.
type Date struct{ time float64 }

// NewDate is new Date(t) for a number t. The time value is TimeClip(t): NaN when t is NaN or infinite or more than
// 8.64e15 from 0, otherwise t without its fraction (rounded toward zero), with -0 made +0.
func NewDate(t float64) *Date {
	if math.IsNaN(t) || math.IsInf(t, 0) || math.Abs(t) > 8.64e15 {
		return &Date{time: math.NaN()}
	}
	t = math.Trunc(t)
	if t == 0 {
		t = 0 // +0, also for -0
	}
	return &Date{time: t}
}

// GetTime is date.getTime(): the time value.
func (d *Date) GetTime() float64 { return d.time }

// sameValueZero is SameValueZero(a, b), the equality of Map keys and Set values: like ===, but NaN equals NaN. An
// object is the same object by identity, as internal/js.Same has it: pointers, maps and channels by address, Go funcs
// by their function object (the closure), slices by their first element's address and their length.
func sameValueZero(a, b any) bool {
	if IsNumber(a) || IsNumber(b) {
		if !IsNumber(a) || !IsNumber(b) {
			return false
		}
		x, y := Float(a), Float(b)
		return x == y || (math.IsNaN(x) && math.IsNaN(y))
	}
	if IsNull(a) || IsNull(b) {
		return IsNull(a) && IsNull(b)
	}
	switch x := a.(type) {
	case string:
		y, ok := b.(string)
		return ok && x == y
	case bool:
		y, ok := b.(bool)
		return ok && x == y
	case Undefined:
		_, ok := b.(Undefined)
		return ok
	case *big.Int:
		y, ok := b.(*big.Int)
		return ok && x.Cmp(y) == 0
	case Symbol:
		y, ok := b.(Symbol)
		return ok && x == y
	}
	ra, rb := reflect.ValueOf(a), reflect.ValueOf(b)
	if ra.Type() != rb.Type() {
		return false
	}
	switch ra.Kind() {
	case reflect.Func:
		type eface struct{ typ, data unsafe.Pointer }
		return (*eface)(unsafe.Pointer(&a)).data == (*eface)(unsafe.Pointer(&b)).data
	case reflect.Slice:
		return ra.Pointer() == rb.Pointer() && ra.Len() == rb.Len()
	case reflect.Map, reflect.Pointer, reflect.Chan, reflect.UnsafePointer:
		return ra.Pointer() == rb.Pointer()
	}
	// A Go value outside the model (a struct, an array): the same when == says so. One that == cannot compare (it
	// holds a slice, a map or a func, be it in an interface field, where == would panic) is a key of its own.
	if ra.Comparable() && rb.Comparable() {
		return a == b
	}
	return false
}

// normalizeZero returns +0 for -0, as Map.prototype.set does to a key and Set.prototype.add to a value; any other value
// is returned as it is.
func normalizeZero(v any) any {
	if IsNumber(v) {
		if f := Float(v); f == 0 && math.Signbit(f) {
			return float64(0)
		}
	}
	return v
}

// Map is a JavaScript Map: its entries in insertion order, with keys compared by SameValueZero (NaN is one key, and a
// key of -0 is stored as +0).
type Map struct {
	keys, values []any
}

// NewMap is new Map([[k1, v1], [k2, v2], ...]), from alternating keys and values. A key given again keeps its first
// place and takes the later value. An odd last argument is a key whose value is undefined.
func NewMap(kv ...any) *Map {
	m := &Map{}
	for i := 0; i < len(kv); i += 2 {
		var v any = Undefined{}
		if i+1 < len(kv) {
			v = kv[i+1]
		}
		m.Set(kv[i], v)
	}
	return m
}

func (m *Map) find(key any) int {
	for i, k := range m.keys {
		if sameValueZero(k, key) {
			return i
		}
	}
	return -1
}

// Size is map.size.
func (m *Map) Size() int { return len(m.keys) }

// Get is map.get(key): the value, or undefined.
func (m *Map) Get(key any) any {
	if i := m.find(key); i >= 0 {
		return m.values[i]
	}
	return Undefined{}
}

// Has is map.has(key).
func (m *Map) Has(key any) bool { return m.find(key) >= 0 }

// Set is map.set(key, value): a new key goes last, a key already there keeps its place.
func (m *Map) Set(key, value any) *Map {
	if i := m.find(key); i >= 0 {
		m.values[i] = value
		return m
	}
	m.keys = append(m.keys, normalizeZero(key))
	m.values = append(m.values, value)
	return m
}

// Delete is map.delete(key).
func (m *Map) Delete(key any) bool {
	i := m.find(key)
	if i < 0 {
		return false
	}
	m.keys = append(m.keys[:i:i], m.keys[i+1:]...)
	m.values = append(m.values[:i:i], m.values[i+1:]...)
	return true
}

// Keys returns the keys in insertion order (a copy), as [...map.keys()].
func (m *Map) Keys() []any { return append([]any(nil), m.keys...) }

// Values returns the values in insertion order (a copy), as [...map.values()].
func (m *Map) Values() []any { return append([]any(nil), m.values...) }

// Set is a JavaScript Set: its values in insertion order, compared by SameValueZero (NaN is one value, and -0 is
// stored as +0).
type Set struct{ items []any }

// NewSet is new Set([a, b, c]): a value given again keeps its first place.
func NewSet(items ...any) *Set {
	s := &Set{}
	for _, v := range items {
		s.Add(v)
	}
	return s
}

func (s *Set) find(v any) int {
	for i, x := range s.items {
		if sameValueZero(x, v) {
			return i
		}
	}
	return -1
}

// Size is set.size.
func (s *Set) Size() int { return len(s.items) }

// Has is set.has(v).
func (s *Set) Has(v any) bool { return s.find(v) >= 0 }

// Add is set.add(v): a new value goes last.
func (s *Set) Add(v any) *Set {
	if s.find(v) < 0 {
		s.items = append(s.items, normalizeZero(v))
	}
	return s
}

// Delete is set.delete(v).
func (s *Set) Delete(v any) bool {
	i := s.find(v)
	if i < 0 {
		return false
	}
	s.items = append(s.items[:i:i], s.items[i+1:]...)
	return true
}

// Values returns the values in insertion order (a copy), as [...set.values()].
func (s *Set) Values() []any { return append([]any(nil), s.items...) }

// ArrayBuffer is a JavaScript ArrayBuffer of fixed length: a block of bytes, which TypedArray and DataView views read.
type ArrayBuffer struct{ data []byte }

// NewArrayBuffer returns an ArrayBuffer whose bytes are data: the slice itself, not a copy, so a change to data shows
// in the buffer and in its views. NewArrayBuffer(make([]byte, n)) is new ArrayBuffer(n).
func NewArrayBuffer(data []byte) *ArrayBuffer { return &ArrayBuffer{data: data} }

// ByteLength is buffer.byteLength.
func (b *ArrayBuffer) ByteLength() int { return len(b.data) }

// Bytes returns the buffer's bytes (not a copy).
func (b *ArrayBuffer) Bytes() []byte { return b.data }

// isIndex reports whether ToIndex(n) succeeds: n is an integer from 0 to 2^53-1. (A JavaScript offset or length past
// that is a RangeError before anything else is checked; only a 64-bit int can hold one.)
func isIndex(n int) bool { return n >= 0 && uint64(n) <= 1<<53-1 }

// indexString is how V8 prints an offset or a length in a RangeError's message: the JavaScript number, which for a
// Go int past 2^53 is the nearest double (9223372036854775807 prints as 9223372036854776000).
func indexString(n int) string { return jsnum.String(float64(n)) }

func startOffsetError(offset int) *RangeError {
	return &RangeError{Message: "Start offset " + indexString(offset) + " is outside the bounds of the buffer"}
}

// DataView is a JavaScript DataView: a window of bytes onto an ArrayBuffer.
type DataView struct {
	buffer             *ArrayBuffer
	byteOffset, length int
}

// NewDataView is new DataView(buffer, byteOffset, byteLength); without byteLength the view runs to the end of the
// buffer. It panics with V8's RangeError when the view does not fit in the buffer.
func NewDataView(buffer *ArrayBuffer, byteOffset int, byteLength ...int) *DataView {
	if byteOffset < 0 || byteOffset > buffer.ByteLength() {
		panic(startOffsetError(byteOffset))
	}
	n := buffer.ByteLength() - byteOffset
	if len(byteLength) > 0 {
		// offset + viewByteLength > bufferByteLength, without the sum: it can pass the range of an int.
		if byteLength[0] < 0 || byteLength[0] > n {
			panic(&RangeError{Message: "Invalid DataView length " + indexString(byteLength[0])})
		}
		n = byteLength[0]
	}
	return &DataView{buffer: buffer, byteOffset: byteOffset, length: n}
}

// Buffer is view.buffer.
func (v *DataView) Buffer() *ArrayBuffer { return v.buffer }

// ByteOffset is view.byteOffset.
func (v *DataView) ByteOffset() int { return v.byteOffset }

// ByteLength is view.byteLength.
func (v *DataView) ByteLength() int { return v.length }

// GetInt8 is view.getInt8(i) for 0 <= i < ByteLength; it panics with V8's RangeError for any other i.
func (v *DataView) GetInt8(i int) int8 {
	if i < 0 || i >= v.length {
		panic(&RangeError{Message: "Offset is outside the bounds of the DataView"})
	}
	return int8(v.buffer.data[v.byteOffset+i])
}

// TypedArrayKind is the constructor of a typed array.
type TypedArrayKind int

// The typed-array constructors of Node v25.
const (
	Int8Array TypedArrayKind = iota + 1
	Uint8Array
	Uint8ClampedArray
	Int16Array
	Uint16Array
	Int32Array
	Uint32Array
	Float16Array
	Float32Array
	Float64Array
	BigInt64Array
	BigUint64Array
)

var typedArrayKinds = [...]struct {
	name string
	size int
}{
	Int8Array: {"Int8Array", 1}, Uint8Array: {"Uint8Array", 1}, Uint8ClampedArray: {"Uint8ClampedArray", 1},
	Int16Array: {"Int16Array", 2}, Uint16Array: {"Uint16Array", 2}, Int32Array: {"Int32Array", 4},
	Uint32Array: {"Uint32Array", 4}, Float16Array: {"Float16Array", 2}, Float32Array: {"Float32Array", 4},
	Float64Array: {"Float64Array", 8}, BigInt64Array: {"BigInt64Array", 8}, BigUint64Array: {"BigUint64Array", 8},
}

func (k TypedArrayKind) valid() bool { return k >= Int8Array && k <= BigUint64Array }

// String is the constructor's name ("Float64Array").
func (k TypedArrayKind) String() string {
	if !k.valid() {
		return "TypedArrayKind(" + strconv.Itoa(int(k)) + ")"
	}
	return typedArrayKinds[k].name
}

// BytesPerElement is the constructor's BYTES_PER_ELEMENT.
func (k TypedArrayKind) BytesPerElement() int {
	if !k.valid() {
		panic("jsvalue: invalid TypedArrayKind " + strconv.Itoa(int(k)))
	}
	return typedArrayKinds[k].size
}

// TypedArray is a JavaScript typed array: a view of Length elements of one kind onto an ArrayBuffer, from ByteOffset.
// Elements are read in little-endian order, the order of the platforms Node runs on.
type TypedArray struct {
	kind               TypedArrayKind
	buffer             *ArrayBuffer
	byteOffset, length int
}

// NewTypedArray is new Kind(buffer, byteOffset, length) (new Float64Array(buffer, 8, 2)); without length the view runs
// to the end of the buffer. It panics with V8's RangeError when byteOffset is not a multiple of the element size or
// the view does not fit in the buffer, checked in the order of the ECMAScript specification.
func NewTypedArray(kind TypedArrayKind, buffer *ArrayBuffer, byteOffset int, length ...int) *TypedArray {
	size := kind.BytesPerElement()
	if !isIndex(byteOffset) {
		panic(startOffsetError(byteOffset))
	}
	if byteOffset%size != 0 {
		panic(&RangeError{Message: "start offset of " + kind.String() + " should be a multiple of " + strconv.Itoa(size)})
	}
	if len(length) > 0 && !isIndex(length[0]) {
		panic(&RangeError{Message: "Invalid typed array length: " + indexString(length[0])})
	}
	var n int
	if len(length) == 0 {
		if buffer.ByteLength()%size != 0 {
			panic(&RangeError{Message: "byte length of " + kind.String() + " should be a multiple of " + strconv.Itoa(size)})
		}
		if buffer.ByteLength()-byteOffset < 0 {
			panic(startOffsetError(byteOffset))
		}
		n = (buffer.ByteLength() - byteOffset) / size
	} else {
		n = length[0]
		// offset + newLength × elementSize > bufferByteLength, without the product and the sum: they can pass the
		// range of an int.
		if byteOffset > buffer.ByteLength() || n > (buffer.ByteLength()-byteOffset)/size {
			panic(&RangeError{Message: "Invalid typed array length: " + indexString(n)})
		}
	}
	return &TypedArray{kind: kind, buffer: buffer, byteOffset: byteOffset, length: n}
}

// Kind is the array's constructor.
func (a *TypedArray) Kind() TypedArrayKind { return a.kind }

// Buffer is array.buffer.
func (a *TypedArray) Buffer() *ArrayBuffer { return a.buffer }

// ByteOffset is array.byteOffset.
func (a *TypedArray) ByteOffset() int { return a.byteOffset }

// ByteLength is array.byteLength.
func (a *TypedArray) ByteLength() int { return a.length * a.kind.BytesPerElement() }

// Length is array.length.
func (a *TypedArray) Length() int { return a.length }

// At is array[i]: the element as a number (float64), or as a BigInt (*big.Int) for BigInt64Array and BigUint64Array;
// undefined when i is not an index of the array.
func (a *TypedArray) At(i int) any {
	if i < 0 || i >= a.length {
		return Undefined{}
	}
	size := a.kind.BytesPerElement()
	b := a.buffer.data[a.byteOffset+i*size:][:size]
	switch a.kind {
	case Int8Array:
		return float64(int8(b[0]))
	case Uint8Array, Uint8ClampedArray:
		return float64(b[0])
	case Int16Array:
		return float64(int16(binary.LittleEndian.Uint16(b)))
	case Uint16Array:
		return float64(binary.LittleEndian.Uint16(b))
	case Int32Array:
		return float64(int32(binary.LittleEndian.Uint32(b)))
	case Uint32Array:
		return float64(binary.LittleEndian.Uint32(b))
	case Float16Array:
		return float16(binary.LittleEndian.Uint16(b))
	case Float32Array:
		return float64(math.Float32frombits(binary.LittleEndian.Uint32(b)))
	case Float64Array:
		return math.Float64frombits(binary.LittleEndian.Uint64(b))
	case BigInt64Array:
		return big.NewInt(int64(binary.LittleEndian.Uint64(b)))
	default: // BigUint64Array
		return new(big.Int).SetUint64(binary.LittleEndian.Uint64(b))
	}
}

// join is %TypedArray%.prototype.join(sep): the elements' strings, as Array.prototype.join gives them.
func (a *TypedArray) join(sep string) string {
	items := make([]any, a.length)
	for i := range items {
		items[i] = a.At(i)
	}
	return joinArray(items, sep)
}

// float16 is the number an IEEE 754 binary16 value stands for (exact: every binary16 value is a float64 value).
func float16(h uint16) float64 {
	exp, frac := int(h>>10&0x1f), float64(h&0x3ff)
	var v float64
	switch exp {
	case 0:
		v = math.Ldexp(frac, -24) // zero and the subnormals
	case 0x1f:
		if frac == 0 {
			v = math.Inf(1)
		} else {
			v = math.NaN()
		}
	default:
		v = math.Ldexp(1024+frac, exp-25)
	}
	if h&0x8000 != 0 {
		v = -v
	}
	return v
}
