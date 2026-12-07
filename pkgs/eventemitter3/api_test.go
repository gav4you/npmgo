package eventemitter3

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

func TestGoListeners(t *testing.T) {
	e := New()
	var got []any
	f := func(args ...any) { got = append(got, args...) }
	e.On("x", f).Once("x", func(a any) { got = append(got, "once", a) })
	if !e.Emit("x", 1, 2) || e.Emit("y") {
		t.Error("Emit's result")
	}
	e.Emit("x", 3)
	if len(got) != 5 || got[2] != "once" || got[3] != 1 || got[4] != 3 {
		t.Errorf("calls %v", got)
	}
	keys, values := e.Events()
	if len(keys) != 1 || keys[0] != "x" || e.EventsCount() != 1 {
		t.Errorf("events %v %v", keys, values)
	}
	if ee, ok := values[0].(*EE); !ok || ee.Context != e || ee.Once {
		t.Errorf("listener %+v", values[0])
	}
	s := jsvalue.NewSymbol("s")
	e.On(s, f)
	if names := e.EventNames(); len(names) != 2 || names[1] != s {
		t.Errorf("names %v", names)
	}
	e.RemoveAllListeners()
	if e.EventsCount() != 0 || len(e.EventNames()) != 0 || e.ListenerCount("x") != 0 {
		t.Error("RemoveAllListeners")
	}
}
