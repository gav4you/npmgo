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

// texts is a host object that is a list of length text nodes, the i-th of the value i, and records the keys read from
// it (internal/js's Getter and Haser).
type texts struct {
	length int
	keys   []string
}

func (h *texts) Has(string) bool { return false }

func (h *texts) Get(key string) any {
	h.keys = append(h.keys, key)
	if key == "length" {
		return float64(h.length)
	}
	return text(key)
}

// TestMaxLength checks the bound of a list's elements. The loop of MaxLength elements takes too long for a test, so
// the bound is checked through the serializer with a small one: a list of as many elements as the bound is
// serialized; a list of one more panics with V8's RangeError, after the element past the bound has been read and
// before the length is read again (the original's assignment throws once its right side is evaluated); and each list
// has the bound to itself.
func TestMaxLength(t *testing.T) {
	if MaxLength != 134217728 {
		t.Errorf("MaxLength is %d", MaxLength)
	}
	const bound = 5
	full := &texts{length: bound}
	if got := one(jsvalue.NewObject("children", full), true, true, 1, bound); got != "01234" {
		t.Errorf("a list of %d elements: %v", bound, got)
	}
	over := &texts{length: bound + 1}
	var r *RangeError
	if err, _ := panicOf(func() { one(jsvalue.NewObject("children", over), true, true, 1, bound) }).(error); !errors.As(err, &r) ||
		r.Message != "Invalid array length" {
		t.Errorf("a list of %d elements: %v", bound+1, err)
	}
	want := []string{"length", "0", "length", "1", "length", "2", "length", "3", "length", "4", "length", "5"}
	if len(over.keys) != len(want) {
		t.Fatalf("read %v", over.keys)
	}
	for i, key := range want {
		if over.keys[i] != key {
			t.Fatalf("read %v, want %v", over.keys, want)
		}
	}
	// A list in a list: each has its own array of results.
	inner := func() any { return jsvalue.NewArray(text("a"), text("b"), text("c"), text("d"), text("e")) }
	nested := jsvalue.NewArray(inner(), inner(), inner(), inner(), inner())
	if got := one(nested, true, true, 1, bound); got != "abcdeabcdeabcdeabcdeabcde" {
		t.Errorf("nested lists: %v", got)
	}
	// The bound holds for a list in a list too (it is passed down).
	within := jsvalue.NewArray(jsvalue.NewObject("children", jsvalue.NewArray(inner(), text("f"), text("g"), text("h"), text("i"), text("j"))))
	if _, ok := panicOf(func() { one(within, true, true, 1, bound) }).(*RangeError); !ok {
		t.Error("a list past the bound in a list")
	}
	// Elements without text are counted too.
	empty := jsvalue.NewArray(5, nil, text(""), Undefined{}, "x", text("z"))
	if _, ok := panicOf(func() { one(empty, true, true, 1, bound) }).(*RangeError); !ok {
		t.Error("a list of elements without text past the bound")
	}
	if got := one(empty, true, true, 1, bound+1); got != "z" {
		t.Errorf("a list of elements without text: %v", got)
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
