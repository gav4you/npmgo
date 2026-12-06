package jsvalue

import (
	"reflect"
	"unsafe"
)

// Identical reports whether a and b are one object: the identity that ===, Object.is and SameValueZero give a value
// that is no primitive, which internal/js's Same and the keys of a Map or a Set use too.
//   - A pointer, a map or a channel is the same object by its address.
//   - A Go slice is the same array by its first element's address and its length. Two empty slices are one array, since
//     Go cannot tell them apart; an *Array has an identity of its own.
//   - A func is the same function by its function object. Each closure is a function of its own, as each JavaScript
//     function is, also when two closures come from one func literal, whose code they share.
//   - Any other Go value, such as a struct or an array, is the same as another as Go's == compares them, so a copy of a
//     struct value is that value.
//
// A struct or an array that == cannot compare, because it holds a slice, a map or a func (in an interface field too,
// where == would panic), is compared part by part by these same rules. So it is the same as itself and as a copy of it,
// as a value that == compares is. A func inside such a value that is reached only through an interface field that is
// not exported is compared by its code, since its closure cannot be read there.
func Identical(a, b any) bool {
	ra, rb := reflect.ValueOf(a), reflect.ValueOf(b)
	if !ra.IsValid() || !rb.IsValid() {
		return !ra.IsValid() && !rb.IsValid()
	}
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
	if ra.Comparable() && rb.Comparable() {
		return a == b
	}
	return sameParts(addressable(ra), addressable(rb))
}

// sameParts compares two values of one type part by part, by the rules of Identical.
func sameParts(x, y reflect.Value) bool {
	switch x.Kind() {
	case reflect.Func:
		return funcObject(x) == funcObject(y)
	case reflect.Slice:
		return x.Pointer() == y.Pointer() && x.Len() == y.Len()
	case reflect.Map, reflect.Pointer, reflect.Chan, reflect.UnsafePointer:
		return x.Pointer() == y.Pointer()
	case reflect.Interface:
		if x.IsNil() || y.IsNil() {
			return x.IsNil() && y.IsNil()
		}
		ex, ey := x.Elem(), y.Elem()
		return ex.Type() == ey.Type() && sameParts(addressable(ex), addressable(ey))
	case reflect.Struct:
		for i := 0; i < x.NumField(); i++ {
			if !sameParts(x.Field(i), y.Field(i)) {
				return false
			}
		}
		return true
	case reflect.Array:
		for i := 0; i < x.Len(); i++ {
			if !sameParts(x.Index(i), y.Index(i)) {
				return false
			}
		}
		return true
	}
	return x.Equal(y)
}

// funcObject is the function object of a func value: its closure where the value can be read, or else its code.
func funcObject(v reflect.Value) uintptr {
	if v.IsNil() {
		return 0
	}
	if v.CanAddr() {
		return uintptr(*(*unsafe.Pointer)(unsafe.Pointer(v.UnsafeAddr())))
	}
	if v.CanInterface() {
		f := v.Interface()
		type eface struct{ typ, data unsafe.Pointer }
		return uintptr((*eface)(unsafe.Pointer(&f)).data)
	}
	return v.Pointer()
}

// addressable is v, or an addressable copy of it, so that the closures of the funcs it holds can be read.
func addressable(v reflect.Value) reflect.Value {
	if v.CanAddr() || !v.CanInterface() {
		return v
	}
	c := reflect.New(v.Type()).Elem()
	c.Set(v)
	return c
}
