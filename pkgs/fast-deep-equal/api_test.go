package fastdeepequal

import (
	"testing"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// keyed is a host object that lists own keys and inherits constructor, valueOf and toString from Object.prototype,
// as a Proxy of a plain object gives them (the hosts of the parity cases have no valueOf, so that the original throws
// before it lists their keys).
type keyed struct {
	keys   []string
	values map[string]any
	asked  []string
}

func (h *keyed) Get(key string) any {
	if v, ok := h.values[key]; ok {
		return v
	}
	if js.ObjectPrototypeNames[key] {
		return js.Get(jsvalue.NewObject(), key)
	}
	return jsvalue.Undefined{}
}

func (h *keyed) OwnPropertyKeys() []string { return h.keys }

func (h *keyed) HasOwnProperty(key string) bool {
	h.asked = append(h.asked, key)
	_, ok := h.values[key]
	return ok
}

func host(kv ...any) *keyed {
	h := &keyed{values: map[string]any{}}
	for i := 0; i < len(kv); i += 2 {
		h.keys = append(h.keys, kv[i].(string))
		h.values[kv[i].(string)] = kv[i+1]
	}
	return h
}

// TestHostKeys compares host objects by their own keys: the count of keys, each key of a asked of b (from the last),
// then the values.
func TestHostKeys(t *testing.T) {
	for _, c := range []struct {
		name string
		a, b *keyed
		want bool
	}{
		{"the same keys and values", host("x", 1.0, "y", []any{1.0, 2.0}), host("y", []any{1.0, 2.0}, "x", 1.0), true},
		{"a value differs", host("x", 1.0, "y", 2.0), host("x", 1.0, "y", 3.0), false},
		{"a key differs", host("x", 1.0, "y", 2.0), host("x", 1.0, "z", 2.0), false},
		{"a key more", host("x", 1.0), host("x", 1.0, "y", 2.0), false},
		{"no keys", host(), host(), true},
	} {
		if got := Equal(c.a, c.b); got != c.want {
			t.Errorf("%s: got %v", c.name, got)
		}
	}
	// the keys of a are asked of b from the last to the first, and the first one that b lacks ends the comparison
	a, b := host("x", 1.0, "y", 2.0, "z", 3.0), host("x", 1.0, "q", 2.0, "z", 3.0)
	Equal(a, b)
	if got := b.asked; len(got) != 5 || got[3] != "z" || got[4] != "y" {
		t.Errorf("b was asked for %v, want its own three keys (as they are listed), then z and y", got)
	}
}

// TestGoKinds compares the values that only Go builds: errors of each kind, typed arrays of each kind, ArrayBuffers
// and DataViews.
func TestGoKinds(t *testing.T) {
	buffer := func(b ...byte) *jsvalue.ArrayBuffer { return jsvalue.NewArrayBuffer(b) }
	int8s := func(b ...byte) *jsvalue.TypedArray { return jsvalue.NewTypedArray(jsvalue.Int8Array, buffer(b...), 0) }
	for _, c := range []struct {
		name string
		a, b any
		want bool
	}{
		{"TypeErrors of one message", &jsvalue.TypeError{Message: "m"}, &jsvalue.TypeError{Message: "m"}, true},
		{"TypeErrors of two messages", &jsvalue.TypeError{Message: "m"}, &jsvalue.TypeError{Message: "n"}, false},
		{"RangeErrors of one message", &jsvalue.RangeError{Message: "m"}, &jsvalue.RangeError{Message: "m"}, true},
		{"a TypeError and a RangeError", &jsvalue.TypeError{Message: "m"}, &jsvalue.RangeError{Message: "m"}, false},
		{"a TypeError and an Error", &jsvalue.TypeError{Message: "m"}, &jsvalue.Error{Message: "m"}, false},
		{"Int8Arrays of the same elements", int8s(1, 2), int8s(1, 2), true},
		{"Int8Arrays of other elements", int8s(1, 2), int8s(1, 3), false},
		{"an Int8Array and a Uint8Array", int8s(1, 2), []byte{1, 2}, false},
		{"ArrayBuffers (no own keys)", buffer(1), buffer(2, 3), true},
		{"DataViews (no own keys)", jsvalue.NewDataView(buffer(1), 0), jsvalue.NewDataView(buffer(2, 3), 0), true},
		{"an ArrayBuffer and a DataView", buffer(1), jsvalue.NewDataView(buffer(1), 0), false},
	} {
		if got := Equal(c.a, c.b); got != c.want {
			t.Errorf("%s: got %v", c.name, got)
		}
	}
}
