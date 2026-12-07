package deepmerge

import (
	"sync"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

// TestGoValues merges Go values: []any arrays and Go funcs as the options' functions.
func TestGoValues(t *testing.T) {
	out := Deepmerge(jsvalue.NewObject("a", []any{1}), jsvalue.NewObject("a", []any{2}, "b", 3), nil).(*jsvalue.Object)
	if a := jsvalue.Items(out.Get("a")); len(a) != 2 || a[0] != 1 || a[1] != 2 || out.Get("b") != 3 {
		t.Errorf("got %v", jsvalue.Items(out.Get("a")))
	}
	options := jsvalue.NewObject("arrayMerge", func(target, source, options any) any { return "custom" })
	out = Deepmerge(jsvalue.NewObject("a", []any{1}), jsvalue.NewObject("a", []any{2}), options).(*jsvalue.Object)
	if out.Get("a") != "custom" {
		t.Errorf("arrayMerge: %v", out.Get("a"))
	}
	if !options.Has("isMergeableObject") || !options.Has("cloneUnlessOtherwiseSpecified") {
		t.Error("the options are not assigned to")
	}
}

// TestMaxDepth checks the RangeError of a source that holds itself.
func TestMaxDepth(t *testing.T) {
	self := jsvalue.NewObject()
	self.Set("self", self)
	defer func() {
		if e, ok := recover().(*RangeError); !ok || e.Message != "Maximum call stack size exceeded" {
			t.Errorf("recovered %v", e)
		}
		if depth.Load() != 0 {
			t.Errorf("depth %d after the panic", depth.Load())
		}
	}()
	Deepmerge(jsvalue.NewObject(), self, nil)
}

// TestConcurrent merges on several goroutines at once (run with -race).
func TestConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				out := All([]any{jsvalue.NewObject("a", jsvalue.NewObject("x", i)), jsvalue.NewObject("a", jsvalue.NewObject("y", j))}, nil)
				a := out.(*jsvalue.Object).Get("a").(*jsvalue.Object)
				if a.Get("x") != i || a.Get("y") != j {
					t.Errorf("got %v %v", a.Get("x"), a.Get("y"))
					return
				}
			}
		}(i)
	}
	wg.Wait()
}
