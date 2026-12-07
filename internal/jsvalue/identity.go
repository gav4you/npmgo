package jsvalue

import (
	"reflect"
	"unsafe"
)

// Identical reports whether a and b are one object: the identity that ===, Object.is and SameValueZero give a value
// that is no primitive, which internal/js's Same and the keys of a Map or a Set use too.
//   - A pointer, a map or a channel is the same object by its address.
//   - A Go slice is the same array by its first element's address and its length. Two empty slices at one address are
//     one array (two `[]any{}` are), since Go cannot tell them apart; an *Array has an identity of its own.
//   - A func is the same function by its function object. Each closure is a function of its own, as each JavaScript
//     function is, also when two closures come from one func literal, whose code they share. Go itself has one
//     function object for a func literal that captures no variable, however often it is evaluated, and makes a new
//     one each time a method value (x.M) is evaluated.
//   - Any other Go value, such as a struct or an array, is the same as another as Go's == compares them, so a copy of a
//     struct value is that value. A NaN in such a value is the same as a NaN in the other, though == tells a NaN from
//     itself: an object is the same as itself whatever it holds.
//
// A struct or an array that == cannot compare, because it holds a slice, a map or a func (in an interface field too,
// where == would panic), is compared part by part by these same rules, in fields that are not exported too. So it is
// the same as itself and as a copy of it, as a value that == compares is.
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
		if a == b {
			return true
		}
		// == has told them apart. That stands unless a holds a NaN, which == tells from itself, and b may then hold
		// one in the same place.
		if !holdsNaN(a) {
			return false
		}
	}
	return sameParts(addressable(ra), addressable(rb))
}

// holdsNaN reports whether v, a value that == can compare, holds a NaN: nothing else makes == tell a value from
// itself.
func holdsNaN(v any) bool { return v != v }

// sameParts compares two values of one type part by part, by the rules of Identical. Both are addressable, and so is
// each part of them that it comes to: that is what lets it read a func's closure and a field that is not exported.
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
		ex, ey := exported(x).Elem(), exported(y).Elem()
		return ex.Type() == ey.Type() && sameParts(addressable(ex), addressable(ey))
	case reflect.Struct:
		for i := 0; i < x.NumField(); i++ {
			// == does not compare a blank field, and a copy of a struct value need not copy one.
			if !sameParts(x.Field(i), y.Field(i)) && x.Type().Field(i).Name != "_" {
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
	case reflect.Float32, reflect.Float64:
		return sameFloat(x.Float(), y.Float())
	case reflect.Complex64, reflect.Complex128:
		cx, cy := x.Complex(), y.Complex()
		return sameFloat(real(cx), real(cy)) && sameFloat(imag(cx), imag(cy))
	}
	return x.Equal(y)
}

// sameFloat is == of two floats that are parts of a value, but that a NaN is the same as a NaN.
func sameFloat(x, y float64) bool { return x == y || (x != x && y != y) }

// funcObject is the function object of the func value v, which is addressable: its closure (reflect itself gives a
// func's code only, which the closures of one func literal share).
func funcObject(v reflect.Value) unsafe.Pointer {
	return *(*unsafe.Pointer)(v.Addr().UnsafePointer())
}

// exported is the addressable value v without the mark that reflect gives a field that is not exported, which would
// keep what an interface in such a field holds from being copied (see addressable).
func exported(v reflect.Value) reflect.Value {
	if v.CanInterface() {
		return v
	}
	return reflect.NewAt(v.Type(), v.Addr().UnsafePointer()).Elem()
}

// addressable is an addressable copy of v, which is what an interface holds and so is not addressable itself.
func addressable(v reflect.Value) reflect.Value {
	c := reflect.New(v.Type()).Elem()
	c.Set(v)
	return c
}
