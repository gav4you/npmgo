package querystringparser_test

import (
	"testing"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
	querystringparser "github.com/gav4you/npmgo/pkgs/smithy/querystring-parser"
)

// "__proto__" makes the result's prototype an array, which `in` and the reads then go through.
func TestPrototype(t *testing.T) {
	q := querystringparser.ParseQueryString("__proto__=a&__proto__=b&length=c&x=1")
	proto, ok := q.Proto().(*jsvalue.Array)
	if !ok || proto.Len() != 3 || proto.At(0) != querystringparser.ObjectPrototype || proto.At(2) != "b" {
		t.Fatalf("the prototype: %v", q.Proto())
	}
	if !js.Has(q, "push") || !js.Has(q, "2") || js.Has(q, "3") || !js.Has(q, "hasOwnProperty") {
		t.Errorf("`in` through the prototype array")
	}
	if m, ok := js.Get(q, "map").(*querystringparser.ArrayMethod); !ok || m.Name != "map" {
		t.Errorf("an Array.prototype method: %v", js.Get(q, "map"))
	}
	length := q.Own().Get("length").(*jsvalue.Array)
	if length.At(0) != 3.0 || length.At(1) != "c" {
		t.Errorf("length was read through the prototype: %v", length.Items())
	}
	if keys := q.Keys(); len(keys) != 2 || keys[0] != "length" {
		t.Errorf("own keys: %v", keys)
	}
	plain := querystringparser.ParseQueryString("?a")
	if plain.Proto() != querystringparser.ObjectPrototype || plain.Own().Get("a") != nil {
		t.Errorf("a plain query: %v", plain.Own().Keys())
	}
}

func TestMalformed(t *testing.T) {
	defer func() {
		if e, ok := recover().(*jsvalue.URIError); !ok || e.Message != "URI malformed" {
			t.Errorf("a malformed escape: %v", e)
		}
	}()
	querystringparser.ParseQueryString("a=%E0%A4%A")
}

// The stand-ins for JavaScript's built-in objects name themselves, and are functions or objects to typeof.
func TestStandIns(t *testing.T) {
	if querystringparser.ObjectPrototype.String() != "Object.prototype" {
		t.Errorf("Object.prototype's name: %q", querystringparser.ObjectPrototype.String())
	}
	q := querystringparser.ParseQueryString("__proto__=a")
	m, ok := js.Get(q, "push").(*querystringparser.ArrayMethod)
	if !ok || m.Name != "push" || jsvalue.TypeOf(m) != "function" || js.Get(q, "push") != any(m) {
		t.Errorf("Array.prototype.push: %#v", js.Get(q, "push"))
	}
}

// A nil pointer of a Go type is null: a pair's split that returns one is not iterable, as null is not.
func TestNilIterables(t *testing.T) {
	for _, v := range []any{(*jsvalue.Set)(nil), (*jsvalue.Map)(nil), (*jsvalue.TypedArray)(nil), (*jsvalue.Array)(nil), nil} {
		pair := jsvalue.NewObject("split", func(string) any { return v })
		list := jsvalue.NewObject("split", func(string) any { return jsvalue.NewArray(pair) })
		input := jsvalue.NewObject("replace", func(any, string) any { return list })
		func() {
			defer func() {
				want := "object null is not iterable (cannot read property Symbol(Symbol.iterator))"
				if e, _ := recover().(*jsvalue.TypeError); e == nil || e.Message != want {
					t.Errorf("a pair's split returning %T: %v, want %q", v, e, want)
				}
			}()
			querystringparser.ParseQueryString(input)
		}()
	}
}
