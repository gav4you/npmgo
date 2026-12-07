package jsfunc

import (
	"testing"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

func TestFunc(t *testing.T) {
	var gotThis any
	f := New("named", 2, func(this any, args ...any) any {
		gotThis = this
		return len(args)
	})
	if js.TypeOf(f) != "function" || !js.IsFunction(f) {
		t.Fatal("not a function")
	}
	if r := jsop.Call(f, "self", "f", 1, 2, 3); r != 3 || gotThis != "self" {
		t.Errorf("CallThis: %v, this %v", r, gotThis)
	}
	if r, _ := jsvalue.Call(f, 1); r != 1 || !jsvalue.IsUndefined(gotThis) {
		t.Errorf("CallJS: %v, this %v", r, gotThis)
	}
	if js.Get(f, "name") != "named" || js.Get(f, "length") != 2.0 {
		t.Errorf("name %v length %v", js.Get(f, "name"), js.Get(f, "length"))
	}
	f.Set("name", "other")
	f.Set("length", 9)
	if js.Get(f, "name") != "named" || len(f.Keys()) != 0 {
		t.Error("name and length are not writable own enumerable properties")
	}
	js.Set(f, "p", 1)
	if js.Get(f, "p") != 1 || !f.HasOwnProperty("p") || !f.Has("p") || f.Keys()[0] != "p" {
		t.Error("own property")
	}
	if !f.HasOwnProperty("name") || f.HasOwnProperty("apply") || !f.Has("apply") || !f.Has("toString") || f.Has("nope") {
		t.Error("Has and HasOwnProperty")
	}
	if js.Get(f, "toString") != js.Get(jsvalue.NewObject(), "toString") {
		t.Error("toString is not Object.prototype's value")
	}
	apply := js.Get(f, "apply")
	if apply != js.Get(New("", 0, nil), "apply") || !js.IsFunction(apply) {
		t.Error("apply is not one function value")
	}
	if !jsvalue.IsUndefined(js.Get(f, "nope")) {
		t.Error("an absent property is not undefined")
	}
	func() {
		defer func() {
			if _, ok := recover().(*jsvalue.Error); !ok {
				t.Error("Function.prototype.apply is called")
			}
		}()
		jsop.Call(apply, f, "f.apply")
	}()
	if SloppyThis(jsvalue.Undefined{}) != GlobalThis || SloppyThis(nil) != GlobalThis || SloppyThis(5) != 5 {
		t.Error("SloppyThis")
	}
}
