package jsonschema

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsglobal"
	"github.com/gav4you/npmgo/internal/jsloop"
	"github.com/gav4you/npmgo/internal/jspromise"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// counting is a host object that counts the reads of its properties.
type counting struct{ reads map[string]int }

func (h counting) Get(key string) any {
	h.reads[key]++
	if key == "constructor" {
		return jsglobal.Get("Uint8Array")
	}
	return jsvalue.Undefined{}
}

// TestInstanceOf checks instanceof for the values that only Go builds (the case language has no promise outside a
// program, no TypeError and no typed array of every kind): a value is an instance by its kind, and instanceof reads no
// property of it.
func TestInstanceOf(t *testing.T) {
	q := jsloop.NewVirtual(0)
	h := counting{reads: map[string]int{}}
	for _, c := range []struct {
		value any
		ctor  string
		want  bool
	}{
		{jspromise.Resolve(q, 1.0), "Promise", true},
		{jsvalue.NewObject("constructor", jsglobal.Get("Promise")), "Promise", false},
		{&jsvalue.TypeError{Message: "t"}, "TypeError", true},
		{&jsvalue.TypeError{Message: "t"}, "Error", true},
		{&jsvalue.TypeError{Message: "t"}, "RangeError", false},
		{&jsvalue.Error{Message: "e"}, "TypeError", false},
		{&jsvalue.RangeError{Message: "r"}, "RangeError", true},
		{jsvalue.NewTypedArray(jsvalue.Int16Array, jsvalue.NewArrayBuffer([]byte{1, 0}), 0), "Int16Array", true},
		{jsvalue.NewTypedArray(jsvalue.Int16Array, jsvalue.NewArrayBuffer([]byte{1, 0}), 0), "Uint8Array", false},
		{jsvalue.NewTypedArray(jsvalue.Uint8Array, jsvalue.NewArrayBuffer([]byte{1, 0}), 1), "Uint8Array", true},
		{[]byte{1}, "Uint8Array", true},
		{[]byte{1}, "Int8Array", false},
		{jsvalue.NewDataView(jsvalue.NewArrayBuffer([]byte{1}), 0), "DataView", true},
		{jsvalue.NewArrayBuffer([]byte{1}), "DataView", false},
		{jsvalue.NewArrayBuffer([]byte{1}), "ArrayBuffer", true},
		{jsvalue.NewObject("constructor", jsglobal.Get("Uint8Array")), "Uint8Array", false},
		{h, "Uint8Array", false},
		{"s", "String", false},
		{jsvalue.NewSymbol("s"), "Symbol", false},
	} {
		if got := instanceOf(c.value, jsglobal.Get(c.ctor)); got != c.want {
			t.Errorf("%T instanceof %s: %v", c.value, c.ctor, got)
		}
	}
	if len(h.reads) != 0 {
		t.Errorf("instanceof read %v of the host", h.reads)
	}
}
