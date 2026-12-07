package utils

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

func notModelled(t *testing.T, f func()) {
	t.Helper()
	defer func() {
		if _, ok := recover().(*Error); !ok {
			t.Error("no Error")
		}
	}()
	f()
}

// TestNotModelled checks the panics for what the port does not model: a split of the class names of their own, a push
// onto a Go slice, an assignment to a registered cache that is an array.
func TestNotModelled(t *testing.T) {
	reg := jsvalue.NewObject("a", "x")
	notModelled(t, func() {
		GetRegisteredStyles(reg, jsvalue.NewArray(), jsvalue.NewObject("split", jsfunc.New("split", 1, nil)))
	})
	notModelled(t, func() { GetRegisteredStyles(reg, []any{}, "a") })
	cache := jsvalue.NewObject("key", "css", "registered", jsvalue.NewArray())
	notModelled(t, func() { RegisterStyles(cache, jsvalue.NewObject("name", "n", "styles", "s"), false) })
}

// TestBuilds checks the module of this process (no document), which gives the styles for server rendering, and the
// browser build, which does not.
func TestBuilds(t *testing.T) {
	insert := jsfunc.New("insert", 4, func(any, ...any) any { return "css;" })
	cache := jsvalue.NewObject("key", "css", "registered", jsvalue.NewObject(), "inserted", jsvalue.NewObject(),
		"sheet", nil, "insert", insert)
	if got := InsertStyles(cache, jsvalue.NewObject("name", "n", "styles", "s"), true); got != "css;" {
		t.Errorf("Default %v", got)
	}
	if got := Browser.InsertStyles(cache, jsvalue.NewObject("name", "m", "styles", "s"), true); got != (jsvalue.Undefined{}) {
		t.Errorf("Browser %v", got)
	}
	if got := EdgeLight.GetRegisteredStyles(jsvalue.NewObject(), jsvalue.NewArray(), "a b"); got != "a b " {
		t.Errorf("EdgeLight %q", got)
	}
}
