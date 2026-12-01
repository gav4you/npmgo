package mdastutiltostring

import (
	"errors"
	"sync"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

func text(value any) *Object { return jsvalue.NewObject("type", "text", "value", value) }

// panicOf runs f and returns what it panicked with (nil when it returned).
func panicOf(f func()) (p any) {
	defer func() { p = recover() }()
	f()
	return nil
}

// chain returns a chain of n nodes, each the only child of the one before, the last a text node.
func chain(n int) any {
	var node any = text("a")
	for i := 1; i < n; i++ {
		node = jsvalue.NewObject("type", "x", "children", jsvalue.NewArray(node))
	}
	return node
}

// nest returns a text node inside n arrays.
func nest(n int) any {
	var v any = text("a")
	for i := 0; i < n; i++ {
		v = jsvalue.NewArray(v)
	}
	return v
}

// TestMaxDepth checks the recursion bound: a chain of MaxDepth nodes (MaxDepth nested calls) is the deepest ToString
// returns from, as is a text node in MaxDepth-1 arrays; one more panics with V8's RangeError, as does a node that
// holds itself.
func TestMaxDepth(t *testing.T) {
	if got := ToString(chain(MaxDepth)); got != "a" {
		t.Errorf("a chain of MaxDepth nodes: %v", got)
	}
	if got := ToString(nest(MaxDepth - 1)); got != "a" {
		t.Errorf("a node in MaxDepth-1 arrays: %v", got)
	}
	for name, v := range map[string]any{"chain": chain(MaxDepth + 1), "arrays": nest(MaxDepth)} {
		var r *RangeError
		if err, _ := panicOf(func() { ToString(v) }).(error); !errors.As(err, &r) ||
			r.Message != "Maximum call stack size exceeded" {
			t.Errorf("%s past MaxDepth: %v", name, err)
		}
	}
	self := jsvalue.NewObject("type", "x")
	self.Set("children", jsvalue.NewArray(self))
	if _, ok := panicOf(func() { ToString(self) }).(*RangeError); !ok {
		t.Error("a node that holds itself")
	}
}

// TestGoValues checks values of Go types the model accepts: a Go slice is an array (as a list and as children), a
// value is returned as it is (a Go number type too), and a typed array is a list of numbers.
func TestGoValues(t *testing.T) {
	if got := ToString([]any{text("a"), text("b")}); got != "ab" {
		t.Errorf("a Go slice: %v", got)
	}
	if got := ToString(jsvalue.NewObject("children", []any{text("c"), []any{text("d")}})); got != "cd" {
		t.Errorf("Go slices as children: %v", got)
	}
	if got := ToString(jsvalue.NewObject("value", int64(5))); got != int64(5) {
		t.Errorf("a Go int64 value: %#v", got)
	}
	if got := ToString([]any{jsvalue.NewObject("value", int64(5)), jsvalue.NewObject("value", 1.5)}); got != "51.5" {
		t.Errorf("numbers joined: %#v", got)
	}
	if got := ToString(jsvalue.NewObject("children", []byte{1, 2})); got != "" {
		t.Errorf("children of bytes: %#v", got)
	}
	if got := ToString((*jsvalue.Object)(nil)); got != "" {
		t.Errorf("a nil *Object: %#v", got)
	}
}

// TestOptions checks the options: a missing or falsy one is none, and each field counts only as a boolean.
func TestOptions(t *testing.T) {
	image := jsvalue.NewObject("type", "image", "alt", "an image")
	html := jsvalue.NewObject("type", "html", "value", "<b>")
	both := jsvalue.NewArray(image, html)
	for _, c := range []struct {
		options []any
		want    string
	}{
		{nil, "an image<b>"},
		{[]any{nil}, "an image<b>"},
		{[]any{Undefined{}}, "an image<b>"},
		{[]any{jsvalue.NewObject("includeImageAlt", false)}, "<b>"},
		{[]any{jsvalue.NewObject("includeHtml", false)}, "an image"},
		{[]any{jsvalue.NewObject("includeImageAlt", 0, "includeHtml", "")}, "an image<b>"},
		{[]any{jsvalue.NewObject("includeImageAlt", false), "ignored"}, "<b>"},
	} {
		if got := ToString(both, c.options...); got != c.want {
			t.Errorf("options %v: %v, want %q", c.options, got, c.want)
		}
	}
}

// TestConcurrent runs ToString from several goroutines at once on one tree (run it with -race).
func TestConcurrent(t *testing.T) {
	tree := jsvalue.NewObject("type", "root", "children", jsvalue.NewArray(
		jsvalue.NewObject("type", "paragraph", "children", jsvalue.NewArray(text("a"), text("b"))),
		jsvalue.NewObject("type", "image", "alt", "c"),
	))
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				if got := ToString(tree); got != "abc" {
					t.Errorf("got %v", got)
					return
				}
			}
		}()
	}
	wg.Wait()
}
