package once

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

func TestGoFuncs(t *testing.T) {
	n := 0
	f := Once(func() any { n++; return n }).(*jsfunc.Func)
	if f.CallJS() != 1 || f.CallJS() != 1 || n != 1 || f.Get("called") != true {
		t.Errorf("once: %d", n)
	}
	var this any
	g := Once(jsfunc.New("g", 0, func(th any, args ...any) any { this = th; return nil })).(*jsfunc.Func)
	g.CallJS()
	if this != jsfunc.GlobalThis {
		t.Errorf("this %v: once.js is sloppy code", this)
	}
	s := Strict(func() {}).(*jsfunc.Func)
	s.CallJS()
	defer func() {
		if e, ok := recover().(*Error); !ok || e.Message != "Function wrapped with `once` shouldn't be called more than once" {
			t.Errorf("recovered %v", e)
		}
	}()
	s.CallJS(jsvalue.Undefined{})
}
