package deepmerge

import (
	"sync"
	"testing"

	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsop"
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
		if entries.Load() != 0 {
			t.Errorf("%d entries after the panic", entries.Load())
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

// cloneFalseKeeps ends a test at once unless clone false keeps a target's value as it is. The tests that nest merges
// through the default merge function rely on it: with clones, each of n nested merges first copies what is left of
// its target (n*n/2 objects, 312 million for MaxDepth), which no test should be left to allocate.
func cloneFalseKeeps(t *testing.T) {
	t.Helper()
	kept := jsvalue.NewObject("b", 1.0)
	merged := Deepmerge(jsvalue.NewObject("a", kept), jsvalue.NewObject(), jsvalue.NewObject("clone", false))
	if jsop.Get(merged, "a") != any(kept) {
		t.Fatal("clone false: the target's value was copied")
	}
}

// TestDepthPerCall runs merges that are 20 deep while another goroutine is inside a merge that is 24,990 deep: the
// nesting of one call is no other call's. The deep merge is of each kind that the package counts from the call itself:
// the clones of a source's values, the default merge function of a key that the target has too, and the default
// arrayMerge.
func TestDepthPerCall(t *testing.T) {
	cloneFalseKeeps(t)
	objects := func(n int, leaf any) any {
		v := leaf
		for i := 0; i < n; i++ {
			v = jsvalue.NewObject("a", v)
		}
		return v
	}
	arrays := func(n int, leaf any) any {
		v := leaf
		for i := 0; i < n; i++ {
			v = []any{v}
		}
		return v
	}
	shallow := func() (failed any) {
		defer func() { failed = recover() }()
		Deepmerge(jsvalue.NewObject(), objects(20, 1.0), nil)
		Deepmerge(objects(20, 1.0), objects(20, 2.0), nil)
		Deepmerge([]any{}, arrays(20, 1.0), nil)
		return nil
	}
	for name, deep := range map[string]func(options *jsvalue.Object){
		"clones": func(o *jsvalue.Object) { Deepmerge(jsvalue.NewObject(), objects(24990, "leaf"), o) },
		"the default merge function": func(o *jsvalue.Object) {
			o.Set("clone", false)
			Deepmerge(objects(24990, 1.0), objects(24990, "leaf"), o)
		},
		"the default arrayMerge": func(o *jsvalue.Object) { Deepmerge([]any{}, arrays(24990, "leaf"), o) },
	} {
		reached, release, done := make(chan struct{}), make(chan struct{}), make(chan any, 1)
		go func() {
			defer func() { done <- recover() }()
			// the deep merge waits at its leaf, inside its 24,990 nested merges
			deep(jsvalue.NewObject("isMergeableObject", func(value any) any {
				if value == "leaf" {
					close(reached)
					<-release
					return false
				}
				_, isObject := value.(*jsvalue.Object)
				return isObject || jsvalue.IsArray(value)
			}))
		}()
		select {
		case <-reached:
		case r := <-done:
			t.Fatalf("%s: the deep merge ended before its leaf: %v", name, r)
		}
		if failed := shallow(); failed != nil {
			t.Errorf("%s: a merge 20 deep failed while another goroutine merged: %v", name, failed)
		}
		close(release)
		if r := <-done; r != nil {
			t.Errorf("%s: the deep merge failed: %v", name, r)
		}
		if entries.Load() != 0 {
			t.Errorf("%s: %d entries after the merges", name, entries.Load())
		}
	}
}

// TestMaxDepthThroughFunctions merges values that hold themselves through a merge function of the caller's that calls
// Deepmerge again: the package cannot count through it, and bounds the calls in flight instead.
func TestMaxDepthThroughFunctions(t *testing.T) {
	target, source := jsvalue.NewObject(), jsvalue.NewObject()
	target.Set("self", target)
	source.Set("self", source)
	calls := 0
	options := jsvalue.NewObject("clone", false)
	options.Set("customMerge", func(key any) any {
		return func(a, b, o any) any {
			calls++
			return Deepmerge(a, b, o)
		}
	})
	defer func() {
		if e, ok := recover().(*RangeError); !ok || e.Message != "Maximum call stack size exceeded" {
			t.Errorf("recovered %v", e)
		}
		if calls != MaxDepth {
			t.Errorf("%d calls of the merge function, want MaxDepth", calls)
		}
		if entries.Load() != 0 {
			t.Errorf("%d entries after the panic", entries.Load())
		}
	}()
	Deepmerge(target, source, options)
}

// TestFunctionTarget merges into a *jsfunc.Func: its name and length are its own but not enumerable, so a source's
// keys of those names are unsafe and skipped, as its own enumerable properties are not.
func TestFunctionTarget(t *testing.T) {
	target := jsfunc.New("f", 2, func(any, ...any) any { return nil })
	target.Set("own", 1.0)
	out := Deepmerge(target, jsvalue.NewObject("name", "x", "length", 9.0, "own", 2.0, "other", 3.0), nil).(*jsvalue.Object)
	if keys := out.Keys(); len(keys) != 2 || out.Get("own") != 2.0 || out.Get("other") != 3.0 {
		t.Errorf("got the keys %v", keys)
	}
}

// TestFunctionValues calls the original's functions that the options hold, as a program does: a custom arrayMerge
// that clones each element through options.cloneUnlessOtherwiseSpecified, and the default arrayMerge that a merge
// has left on the options.
func TestFunctionValues(t *testing.T) {
	element := jsvalue.NewObject("k", jsvalue.NewObject("deep", 1.0))
	options := jsvalue.NewObject("arrayMerge", func(target, source, options any) any {
		clone := jsop.Get(options, "cloneUnlessOtherwiseSpecified")
		out := jsvalue.NewArray()
		for _, item := range append(jsvalue.Items(target), jsvalue.Items(source)...) {
			out.Push(jsop.Call(clone, options, "options.cloneUnlessOtherwiseSpecified", item, options))
		}
		return out
	})
	out := jsvalue.Items(Deepmerge([]any{"t"}, []any{element}, options))
	if len(out) != 2 || out[0] != "t" {
		t.Fatalf("a custom arrayMerge: %v", out)
	}
	cloned, ok := out[1].(*jsvalue.Object)
	if !ok || cloned == element || cloned.Get("k") == element.Get("k") || cloned.Get("k").(*jsvalue.Object).Get("deep") != 1.0 {
		t.Errorf("the element was not cloned deeply: %v", out[1])
	}

	options = jsvalue.NewObject()
	Deepmerge(jsvalue.NewObject(), jsvalue.NewObject(), options)
	merged := jsvalue.Items(jsop.Call(options.Get("arrayMerge"), options, "options.arrayMerge", []any{1.0}, []any{element}, options))
	if len(merged) != 2 || merged[0] != 1.0 || merged[1] == any(element) || merged[1].(*jsvalue.Object).Get("k").(*jsvalue.Object).Get("deep") != 1.0 {
		t.Errorf("the default arrayMerge: %v", merged)
	}
	if entries.Load() != 0 {
		t.Errorf("%d entries after the calls", entries.Load())
	}
}

// TestMaxDepthBoundary checks that nesting of exactly MaxDepth merges is merged and one more is V8's RangeError, for
// each kind of nested merge: the clones of a source's values, the default merge function of a key, and the default
// arrayMerge.
func TestMaxDepthBoundary(t *testing.T) {
	cloneFalseKeeps(t)
	objects := func(n int, leaf any) any {
		v := leaf
		for i := 0; i < n; i++ {
			v = jsvalue.NewObject("a", v)
		}
		return v
	}
	arrays := func(n int) any {
		var v any = 1.0
		for i := 0; i < n; i++ {
			v = []any{v}
		}
		return v
	}
	for name, merge := range map[string]func(n int){
		"clones":                     func(n int) { Deepmerge(jsvalue.NewObject(), objects(n, 1.0), nil) },
		"the default merge function": func(n int) { Deepmerge(objects(n, 1.0), objects(n, 2.0), jsvalue.NewObject("clone", false)) },
		"the default arrayMerge":     func(n int) { Deepmerge([]any{}, arrays(n), nil) },
	} {
		failed := func(n int) (r any) {
			defer func() { r = recover() }()
			merge(n)
			return nil
		}
		if r := failed(MaxDepth); r != nil {
			t.Errorf("%s: MaxDepth nested merges failed: %v", name, r)
		}
		if e, ok := failed(MaxDepth + 1).(*RangeError); !ok || e.Message != "Maximum call stack size exceeded" {
			t.Errorf("%s: MaxDepth+1 nested merges: recovered %v", name, e)
		}
		if entries.Load() != 0 {
			t.Errorf("%s: %d entries after the merges", name, entries.Load())
		}
	}
}

// TestAllEntry checks that All leaves no entry behind, with and without an array.
func TestAllEntry(t *testing.T) {
	out := All([]any{jsvalue.NewObject("a", 1.0), jsvalue.NewObject("b", 2.0)}, nil).(*jsvalue.Object)
	if len(out.Keys()) != 2 || entries.Load() != 0 {
		t.Errorf("keys %v, %d entries", out.Keys(), entries.Load())
	}
	func() {
		defer func() { recover() }()
		All("no array", nil)
	}()
	if entries.Load() != 0 {
		t.Errorf("%d entries after the panic", entries.Load())
	}
}
