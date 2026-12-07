package dom

import (
	"testing"

	spec "github.com/gav4you/npmgo/internal/smallutils3spec"
)

// TestParityExports checks the recording of the module's exports (both builds).
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	want := []any{[]any{"(module)", "object"}}
	for _, n := range []string{"getComputedStyle", "getContainingBlock", "getDocumentElement", "getFrameElement",
		"getNearestOverflowAncestor", "getNodeName", "getNodeScroll", "getOverflowAncestors", "getParentNode", "getWindow",
		"isContainingBlock", "isElement", "isHTMLElement", "isLastTraversableNode", "isNode", "isOverflowElement",
		"isShadowRoot", "isTableElement", "isTopLayer", "isWebKit"} {
		length := 1.0
		switch n {
		case "getOverflowAncestors":
			length = 3
		case "isWebKit":
			length = 0
		}
		want = append(want, []any{n, "function", length, n})
	}
	for _, k := range []string{"@floating-ui/utils/dom", "@floating-ui/utils/dom (import)"} {
		if !spec.Same(want, e.Exports[k]) {
			t.Errorf("%s: recorded %s", k, e.Exports[k])
		}
	}
}

// own describes the ReferenceError of the global window.
func own(r any) []any {
	if e, ok := r.(*ReferenceError); ok {
		return []any{"ReferenceError", e.Message}
	}
	return nil
}

// TestParityCalls runs the recorded calls.
func TestParityCalls(t *testing.T) {
	a := spec.Arg
	fns := map[string]func([]any) any{
		"fuidom.getNodeName":                func(x []any) any { return GetNodeName(a(x, 0)) },
		"fuidom.getWindow":                  func(x []any) any { return GetWindow(a(x, 0)) },
		"fuidom.getDocumentElement":         func(x []any) any { return GetDocumentElement(a(x, 0)) },
		"fuidom.isNode":                     func(x []any) any { return IsNode(a(x, 0)) },
		"fuidom.isElement":                  func(x []any) any { return IsElement(a(x, 0)) },
		"fuidom.isHTMLElement":              func(x []any) any { return IsHTMLElement(a(x, 0)) },
		"fuidom.isShadowRoot":               func(x []any) any { return IsShadowRoot(a(x, 0)) },
		"fuidom.isTableElement":             func(x []any) any { return IsTableElement(a(x, 0)) },
		"fuidom.isTopLayer":                 func(x []any) any { return IsTopLayer(a(x, 0)) },
		"fuidom.getContainingBlock":         func(x []any) any { return GetContainingBlock(a(x, 0)) },
		"fuidom.isWebKit":                   func(x []any) any { return IsWebKit() },
		"fuidom.isLastTraversableNode":      func(x []any) any { return IsLastTraversableNode(a(x, 0)) },
		"fuidom.getNodeScroll":              func(x []any) any { return GetNodeScroll(a(x, 0)) },
		"fuidom.getParentNode":              func(x []any) any { return GetParentNode(a(x, 0)) },
		"fuidom.getNearestOverflowAncestor": func(x []any) any { return GetNearestOverflowAncestor(a(x, 0)) },
		"fuidom.getFrameElement":            func(x []any) any { return GetFrameElement(a(x, 0)) },
		"fuidom.getComputedStyle":           func(x []any) any { return GetComputedStyle(a(x, 0)) },
		"fuidom.isOverflowElement":          func(x []any) any { return IsOverflowElement(a(x, 0)) },
		"fuidom.isContainingBlock":          func(x []any) any { return IsContainingBlock(a(x, 0)) },
		"fuidom.getOverflowAncestors": func(x []any) any {
			if len(x) > 1 {
				return GetOverflowAncestors(x[0], x[1:]...)
			}
			return GetOverflowAncestors(a(x, 0))
		},
	}
	if n := spec.RunCalls(t, fns, own); n == 0 {
		t.Fatal("no calls")
	}
}
