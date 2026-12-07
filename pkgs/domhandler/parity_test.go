package domhandler

import (
	"testing"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
	spec "github.com/gav4you/npmgo/internal/smallutils3spec"
)

func init() {
	// a node or a handler is described by its own properties and its class
	spec.AddDescriber(func(st *spec.State, v any, inside map[any]bool, top bool) (any, bool) {
		var props *jsvalue.Object
		var cls string
		switch x := v.(type) {
		case *Node:
			props, cls = x.props, x.class
		case *DomHandler:
			props, cls = x.props, "DomHandler"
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

// own describes a value that handleCallback throws as the oracle describes a thrown value that is no error.
func own(r any) []any {
	if t, ok := r.(*Thrown); ok {
		return []any{"(thrown)", spec.NewState().Describe(t.Value)}
	}
	return nil
}

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	want := []any{[]any{"(module)", "object"}, []any{"DomHandler", "function", 3.0, "DomHandler"},
		[]any{"Node", "function", 0.0, "Node"}, []any{"DataNode", "function", 1.0, "DataNode"},
		[]any{"Text", "function", 0.0, "Text"}, []any{"Comment", "function", 0.0, "Comment"},
		[]any{"ProcessingInstruction", "function", 2.0, "ProcessingInstruction"},
		[]any{"NodeWithChildren", "function", 1.0, "NodeWithChildren"}, []any{"CDATA", "function", 0.0, "CDATA"},
		[]any{"Document", "function", 0.0, "Document"}, []any{"Element", "function", 4.0, "Element"},
		[]any{"isTag", "function", 1.0, "isTag"}, []any{"isCDATA", "function", 1.0, "isCDATA"},
		[]any{"isText", "function", 1.0, "isText"}, []any{"isComment", "function", 1.0, "isComment"},
		[]any{"isDirective", "function", 1.0, "isDirective"}, []any{"isDocument", "function", 1.0, "isDocument"},
		[]any{"hasChildren", "function", 1.0, "hasChildren"}, []any{"cloneNode", "function", 2.0, "cloneNode"},
		[]any{"default", "function", 3.0, "DomHandler"}, []any{"__esModule", true}}
	if !spec.Same(want, e.Exports["domhandler"]) {
		t.Errorf("recorded %s", e.Exports["domhandler"])
	}
}

// TestParityCalls runs the calls of each build's cloneNode.
func TestParityCalls(t *testing.T) {
	fns := map[string]func([]any) any{
		"domhandler.cloneNode":       func(a []any) any { return CloneNode(spec.Arg(a, 0), a[min(1, len(a)):]...) },
		"domhandler.cloneNodeImport": func(a []any) any { return CloneNodeImport(spec.Arg(a, 0), a[min(1, len(a)):]...) },
	}
	if n := spec.RunCalls(t, fns, own); n == 0 {
		t.Fatal("no calls")
	}
}

func handlerMethod(h *DomHandler, name string, args []any) (any, bool) {
	a := func(i int) any { return spec.Arg(args, i) }
	switch name {
	case "onparserinit":
		h.OnParserInit(a(0))
	case "onreset":
		h.OnReset()
	case "onend":
		h.OnEnd()
	case "onerror":
		h.OnError(a(0))
	case "onclosetag":
		h.OnCloseTag()
	case "onopentag":
		h.OnOpenTag(a(0), a(1))
	case "ontext":
		h.OnText(a(0))
	case "oncomment":
		h.OnComment(a(0))
	case "oncommentend":
		h.OnCommentEnd()
	case "oncdatastart":
		h.OnCDATAStart()
	case "oncdataend":
		h.OnCDATAEnd()
	case "onprocessinginstruction":
		h.OnProcessingInstruction(a(0), a(1))
	default:
		return nil, false
	}
	return jsvalue.Undefined{}, true
}

// TestParityPrograms runs the recorded programs (each the same in both builds).
func TestParityPrograms(t *testing.T) {
	a := spec.Arg
	m := spec.Module{
		Call: func(fn string, args []any) (any, bool) {
			switch fn {
			case "isTag":
				return IsTag(a(args, 0)), true
			case "isCDATA":
				return IsCDATA(a(args, 0)), true
			case "isText":
				return IsText(a(args, 0)), true
			case "isComment":
				return IsComment(a(args, 0)), true
			case "isDirective":
				return IsDirective(a(args, 0)), true
			case "isDocument":
				return IsDocument(a(args, 0)), true
			case "hasChildren":
				return HasChildren(a(args, 0)), true
			case "cloneNode":
				return CloneNode(a(args, 0), args[min(1, len(args)):]...), true
			}
			return nil, false
		},
		New: func(ctor string, args []any) (any, bool) {
			switch ctor {
			case "DomHandler":
				return NewDomHandler(args...), true
			case "Node":
				return NewNode(), true
			case "DataNode":
				return NewDataNode(a(args, 0)), true
			case "Text":
				return NewText(a(args, 0)), true
			case "Comment":
				return NewComment(a(args, 0)), true
			case "ProcessingInstruction":
				return NewProcessingInstruction(a(args, 0), a(args, 1)), true
			case "NodeWithChildren":
				return NewNodeWithChildren(a(args, 0)), true
			case "CDATA":
				return NewCDATA(a(args, 0)), true
			case "Document":
				return NewDocument(a(args, 0)), true
			case "Element":
				return NewElement(a(args, 0), a(args, 1), args[min(2, len(args)):]...), true
			}
			return nil, false
		},
		Method: func(v any, name string, args []any) (any, bool) {
			if h, ok := v.(*DomHandler); ok {
				return handlerMethod(h, name, args)
			}
			f := jsop.Get(v, name)
			if !js.IsFunction(f) {
				return nil, false
			}
			return jsop.Call(f, v, name, args...), true
		},
		Get:  func(v any, key string) any { return jsop.Get(v, key) },
		Set:  func(v any, key string, value any) { set(v, key, value) },
		Keys: func(v any) []string { return objectKeys(v) },
	}
	if spec.RunPrograms(t, "domhandler", m, own) == 0 {
		t.Fatal("no programs")
	}
}
