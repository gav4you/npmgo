package yallist

import (
	"testing"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsjson"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
	spec "github.com/gav4you/npmgo/internal/smallutils3spec"
)

func init() {
	// a list or a node is described as the oracle describes an instance of a class: its own properties, and its class
	spec.AddDescriber(func(st *spec.State, v any, inside map[any]bool, top bool) (any, bool) {
		var props *jsvalue.Object
		var cls string
		switch x := v.(type) {
		case *Yallist:
			props, cls = x.props, "Yallist"
		case *Node:
			props, cls = x.props, "Node"
		default:
			return nil, false
		}
		if inside[v] {
			return map[string]any{"$": "cycle"}, true
		}
		inside[v] = true
		out := []any{}
		for _, k := range props.Keys() {
			out = append(out, []any{k, st.DescribeIn(props.Get(k), inside, false)})
		}
		delete(inside, v)
		return map[string]any{"$": "obj", "props": out, "cls": cls}, true
	})
}

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	want := []any{[]any{"(module)", "function", 1.0, "Yallist"}, []any{"Node", "function", 4.0, "Node"},
		[]any{"create", "function", 1.0, "Yallist"}}
	if !spec.Same(want, e.Exports["yallist"]) {
		t.Errorf("recorded %s", e.Exports["yallist"])
	}
}

func method(v any, name string, args []any) (any, bool) {
	y, ok := v.(*Yallist)
	if !ok {
		return nil, false
	}
	a := func(i int) any { return spec.Arg(args, i) }
	switch name {
	case "push":
		return y.Push(args...), true
	case "unshift":
		return y.Unshift(args...), true
	case "pop":
		return y.Pop(), true
	case "shift":
		return y.Shift(), true
	case "toArray":
		return y.ToArray(), true
	case "toArrayReverse":
		return y.ToArrayReverse(), true
	case "get":
		return y.GetAt(a(0)), true
	case "getReverse":
		return y.GetReverse(a(0)), true
	case "forEach":
		y.ForEach(a(0), args[min(1, len(args)):]...)
		return jsvalue.Undefined{}, true
	case "forEachReverse":
		y.ForEachReverse(a(0), args[min(1, len(args)):]...)
		return jsvalue.Undefined{}, true
	case "map":
		return y.Map(a(0), args[min(1, len(args)):]...), true
	case "mapReverse":
		return y.MapReverse(a(0), args[min(1, len(args)):]...), true
	case "reduce":
		return y.Reduce(a(0), args[min(1, len(args)):]...), true
	case "reduceReverse":
		return y.ReduceReverse(a(0), args[min(1, len(args)):]...), true
	case "slice":
		return y.Slice(args...), true
	case "sliceReverse":
		return y.SliceReverse(args...), true
	case "splice":
		return y.Splice(a(0), a(1), args[min(2, len(args)):]...), true
	case "reverse":
		return y.Reverse(), true
	case "removeNode":
		return y.RemoveNode(a(0)), true
	case "unshiftNode":
		y.UnshiftNode(a(0))
		return jsvalue.Undefined{}, true
	case "pushNode":
		y.PushNode(a(0))
		return jsvalue.Undefined{}, true
	}
	return nil, false
}

// TestParityPrograms runs the recorded programs.
func TestParityPrograms(t *testing.T) {
	m := spec.Module{
		Call: func(fn string, args []any) (any, bool) {
			switch fn {
			case "create", "call":
				return New(args...), true
			case "node":
				return NewNode(spec.Arg(args, 0), spec.Arg(args, 1), spec.Arg(args, 2), spec.Arg(args, 3)), true
			}
			return nil, false
		},
		New: func(ctor string, args []any) (any, bool) {
			switch ctor {
			case "Yallist":
				return New(args...), true
			case "Node":
				return NewNode(spec.Arg(args, 0), spec.Arg(args, 1), spec.Arg(args, 2), spec.Arg(args, 3)), true
			}
			return nil, false
		},
		Method: method,
		Get:    func(v any, key string) any { return jsop.Get(v, key) },
		Set:    func(v any, key string, value any) { js.Set(v, key, value) },
		Keys:   func(v any) []string { return js.ForIn(v) },
		Iter:   func(v any) []any { return v.(*Yallist).Values() },
		JSON: func(v any) any {
			s, ok := jsjson.Stringify(v, nil, nil)
			if !ok {
				return jsvalue.Undefined{}
			}
			return s
		},
	}
	if spec.RunPrograms(t, "yallist", m, nil) == 0 {
		t.Fatal("no programs")
	}
}
