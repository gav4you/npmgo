package eventemitter3

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
	spec "github.com/gav4you/npmgo/internal/smallutils2spec"
)

func init() {
	spec.AddDescriber(func(st *spec.State, v any, inside map[any]bool, top bool) (any, bool) {
		switch x := v.(type) {
		case *EventEmitter:
			props := []any{}
			syms := []any{}
			keys, values := x.Events()
			for i, k := range keys {
				d := st.DescribeIn(values[i], inside, false)
				if s, ok := k.(jsvalue.Symbol); ok {
					syms = append(syms, []any{st.DescribeIn(s, inside, false), d})
				} else {
					props = append(props, []any{k, d})
				}
			}
			events := map[string]any{"$": "obj", "props": props}
			if len(syms) > 0 {
				events["syms"] = syms
			}
			return map[string]any{"$": "obj", "props": []any{[]any{"_events", events},
				[]any{"_eventsCount", float64(x.EventsCount())}}}, true
		case *EE:
			return map[string]any{"$": "obj", "props": []any{[]any{"fn", st.DescribeIn(x.Fn, inside, false)},
				[]any{"context", st.DescribeIn(x.Context, inside, false)}, []any{"once", x.Once}}}, true
		case []*EE:
			items := []any{}
			for _, ee := range x {
				items = append(items, st.DescribeIn(ee, inside, false))
			}
			return map[string]any{"$": "arr", "items": items}, true
		}
		return nil, false
	})
}

// TestParityExports checks the recording of the module's exports and its prototype.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	want := []any{[]any{"(module)", "function", 0.0, "EventEmitter"}, []any{"prefixed", "boolean"},
		[]any{"EventEmitter", "function", 0.0, "EventEmitter"}}
	if !spec.Same(want, e.Exports["eventemitter3"]) {
		t.Errorf("recorded %s", e.Exports["eventemitter3"])
	}
	want = []any{[]any{"(module)", "object"}, []any{"EventEmitter", "function", 0.0, "EventEmitter"},
		[]any{"default", "function", 0.0, "EventEmitter"}}
	if !spec.Same(want, e.Exports["eventemitter3 (import)"]) {
		t.Errorf("recorded %s", e.Exports["eventemitter3 (import)"])
	}
	want = []any{[]any{"constructor", "function", 0.0, "EventEmitter"}, []any{"eventNames", "function", 0.0, "eventNames"},
		[]any{"listeners", "function", 1.0, "listeners"}, []any{"listenerCount", "function", 1.0, "listenerCount"},
		[]any{"emit", "function", 6.0, "emit"}, []any{"on", "function", 3.0, "on"}, []any{"once", "function", 3.0, "once"},
		[]any{"removeListener", "function", 4.0, "removeListener"},
		[]any{"removeAllListeners", "function", 1.0, "removeAllListeners"},
		[]any{"off", "function", 4.0, "removeListener"}, []any{"addListener", "function", 3.0, "on"}}
	if !spec.Same(want, e.Exports["eventemitter3.prototype"]) {
		t.Errorf("recorded %s", e.Exports["eventemitter3.prototype"])
	}
	for _, id := range []string{"eventemitter3 import default is its require", "eventemitter3 import EventEmitter is its require",
		"eventemitter3.EventEmitter is itself", "eventemitter3.prototype.off is removeListener",
		"eventemitter3.prototype.addListener is on"} {
		if !e.Identities[id] {
			t.Errorf("recorded: not %s", id)
		}
	}
}

// TestParityPrograms runs the recorded programs.
func TestParityPrograms(t *testing.T) {
	m := spec.Module{
		New: func(ctor string, args []any) (any, bool) {
			if ctor == "EventEmitter" {
				return New(), true
			}
			return nil, false
		},
		Method: func(v any, name string, args []any) (any, bool) {
			e := v.(*EventEmitter)
			a := func(i int) any { return spec.Arg(args, i) }
			rest := func(i int) []any {
				if i < len(args) {
					return args[i:]
				}
				return nil
			}
			switch name {
			case "eventNames":
				return e.EventNames(), true
			case "listeners":
				return e.Listeners(a(0)), true
			case "listenerCount":
				return e.ListenerCount(a(0)), true
			case "emit":
				return e.Emit(a(0), rest(1)...), true
			case "on":
				return e.On(a(0), a(1), rest(2)...), true
			case "addListener":
				return e.AddListener(a(0), a(1), rest(2)...), true
			case "once":
				return e.Once(a(0), a(1), rest(2)...), true
			case "removeListener":
				return e.RemoveListener(a(0), rest(1)...), true
			case "off":
				return e.Off(a(0), rest(1)...), true
			case "removeAllListeners":
				return e.RemoveAllListeners(args...), true
			}
			return nil, false
		},
	}
	if spec.RunPrograms(t, "eventemitter3", m, nil) == 0 {
		t.Fatal("no programs")
	}
}
