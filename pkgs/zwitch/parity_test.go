package zwitch

import (
	"encoding/json"
	"testing"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/tomarkdownspec"
)

// TestParityExports checks the recording of the module's exports: zwitch, a function of two parameters.
func TestParityExports(t *testing.T) {
	_, e := tomarkdownspec.Load(t)
	want := []any{[]any{"zwitch", "function", []any{2.0, "zwitch"}}}
	if !tomarkdownspec.Same(want, e.Exports["zwitch"]) {
		t.Errorf("recorded %s", e.Exports["zwitch"])
	}
}

// scriptedHandler is a handler of a zwitch case: a function of the model that logs ["z", id, this, the arguments] and
// returns its script's value, or throws its error.
type scriptedHandler struct {
	id     string
	st     *tomarkdownspec.State
	ret    json.RawMessage
	throws *string
}

func (h *scriptedHandler) JSTypeOf() string { return "function" }

func (h *scriptedHandler) CallThis(this any, args ...any) any {
	described := []any{}
	for _, a := range args {
		described = append(described, h.st.Describe(a))
	}
	h.st.Log("z", h.id, h.st.Describe(this), described)
	if h.throws != nil {
		panic(&jsvalue.Error{Message: *h.throws})
	}
	return h.st.Build(h.ret)
}

// handlerOf builds a handler of a zwitch case: nil for null, a scripted function, or a value.
func handlerOf(c *tomarkdownspec.ZwitchCase, st *tomarkdownspec.State, raw json.RawMessage) any {
	if string(raw) == "null" {
		return nil
	}
	var spec map[string]json.RawMessage
	tomarkdownspec.Decode(raw, &spec)
	if value, ok := spec["value"]; ok {
		return st.Build(value)
	}
	var id string
	tomarkdownspec.Decode(spec["fn"], &id)
	scriptRaw, ok := c.Scripts[id]
	if !ok {
		tomarkdownspec.Fail(c.Name + ": no script " + id)
	}
	var s struct {
		Ret   json.RawMessage
		Throw *string
	}
	tomarkdownspec.Decode(scriptRaw, &s)
	return &scriptedHandler{id: id, st: st, ret: s.Ret, throws: s.Throw}
}

// handlersOf builds the handlers of a zwitch case: nil for null.
func handlersOf(c *tomarkdownspec.ZwitchCase, st *tomarkdownspec.State, raw json.RawMessage) map[string]any {
	if string(raw) == "null" {
		return nil
	}
	var specs map[string]json.RawMessage
	tomarkdownspec.Decode(raw, &specs)
	handlers := map[string]any{}
	for key, spec := range specs {
		handlers[key] = handlerOf(c, st, spec)
	}
	return handlers
}

// TestParity runs the cases of zwitch: values of every kind, this and parameters passed through, keys that strings,
// arrays and functions have of their own, handlers that are no functions, properties changed between calls.
func TestParity(t *testing.T) {
	c, e := tomarkdownspec.Load(t)
	for i := range c.Zwitch {
		kase := &c.Zwitch[i]
		got := run(kase)
		if want := tomarkdownspec.Record(e.Zwitch[i][1]); !tomarkdownspec.Same(got, want) {
			t.Errorf("%s:\n got %s\nwant %s", kase.Name, tomarkdownspec.JSON(got), want)
		}
	}
}

// typeOf is typeof v, of a handler or of the handlers.
func typeOf(v any) string { return js.TypeOf(v) }

func run(kase *tomarkdownspec.ZwitchCase) map[string]any {
	st := tomarkdownspec.NewState()
	for _, v := range kase.Vals {
		st.Build(v)
	}
	var options *Options[any]
	if string(kase.Options) != "null" {
		options = &Options[any]{}
		var spec map[string]json.RawMessage
		tomarkdownspec.Decode(kase.Options, &spec)
		for key, value := range spec {
			switch key {
			case "handlers":
				options.Handlers = handlersOf(kase, st, value)
			case "invalid":
				options.Invalid = handlerOf(kase, st, value)
			case "unknown":
				options.Unknown = handlerOf(kase, st, value)
			default:
				tomarkdownspec.Fail("unknown zwitch option " + key)
			}
		}
	}
	one := Zwitch(kase.Key, options)
	out := map[string]any{
		"props": []any{one.Get("length"), one.Get("name"), typeOf(one.Get("handlers")), typeOf(one.Get("invalid")),
			typeOf(one.Get("unknown"))},
	}
	calls := []any{}
	for _, call := range kase.Calls {
		if call.Set != nil {
			var property string
			tomarkdownspec.Decode(call.Set[0], &property)
			switch property {
			case "handlers":
				one.Handlers = handlersOf(kase, st, call.Set[1])
			case "invalid":
				one.Invalid = handlerOf(kase, st, call.Set[1])
			case "unknown":
				one.Unknown = handlerOf(kase, st, call.Set[1])
			default:
				tomarkdownspec.Fail("set " + property)
			}
			continue
		}
		record := map[string]any{}
		func() {
			defer func() {
				if r := recover(); r != nil {
					record["throw"] = tomarkdownspec.ErrorOf(r)
				}
			}()
			this := st.Build(call.This)
			args := []any{}
			for _, a := range call.Args {
				args = append(args, st.Build(a))
			}
			record["ret"] = st.Describe(one.CallThis(this, args...))
		}()
		calls = append(calls, record)
	}
	out["calls"] = calls
	out["log"] = st.Entries()
	return out
}
