package unistutilvisitparents

import (
	"fmt"
	"sync"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

func panicOf(f func()) (p any) {
	defer func() { p = recover() }()
	f()
	return nil
}

// chain returns n nodes, each the only child of the one before.
func chain(n int) *Object {
	node := jsvalue.NewObject("type", "k", "children", jsvalue.NewArray())
	for i := 1; i < n; i++ {
		node = jsvalue.NewObject("type", "k", "children", jsvalue.NewArray(node))
	}
	return node
}

// TestMaxDepth checks the recursion bound: a chain of MaxDepth nodes (the last has MaxDepth-1 ancestors) is walked;
// in one more, the visit of the last panics with V8's RangeError before the visitor sees it.
func TestMaxDepth(t *testing.T) {
	calls := 0
	VisitParents(chain(MaxDepth), func(node, parents any) any { calls++; return nil })
	if calls != MaxDepth {
		t.Errorf("%d calls in a chain of MaxDepth", calls)
	}
	calls = 0
	p := panicOf(func() { VisitParents(chain(MaxDepth+1), func(node, parents any) any { calls++; return nil }) })
	if r, ok := p.(*RangeError); !ok || r.Message != "Maximum call stack size exceeded" || calls != MaxDepth {
		t.Errorf("a chain past MaxDepth: %v after %d calls", p, calls)
	}
}

// TestGoFuncs checks a visitor and a test that are Go funcs: jsvalue.Call gives each the arguments it declares.
func TestGoFuncs(t *testing.T) {
	tree := jsvalue.NewObject("type", "root", "children", jsvalue.NewArray(
		jsvalue.NewObject("type", "a"), jsvalue.NewObject("type", "b"), jsvalue.NewObject("type", "a")))
	var types []any
	var depths []int
	VisitParents(tree, func(node any) bool { return node.(*Object).Get("type") != "b" },
		func(node any, parents *Array) any {
			types = append(types, node.(*Object).Get("type"))
			depths = append(depths, parents.Len())
			return nil
		}, true)
	if len(types) != 3 || types[0] != "root" || types[1] != "a" || depths[0] != 0 || depths[1] != 1 {
		t.Errorf("visited %v at depths %v", types, depths)
	}
	// A visitor's index may be any Go number type; SKIP and EXIT work in Go slices too.
	types = nil
	VisitParents(tree, func(node any) any {
		types = append(types, node.(*Object).Get("type"))
		if len(types) == 2 {
			return []any{CONTINUE, int8(2)}
		}
		return nil
	})
	if len(types) != 3 || types[2] != "a" {
		t.Errorf("an int8 index: visited %v", types)
	}
	types = nil
	VisitParents(tree, func(node any) any {
		types = append(types, node.(*Object).Get("type"))
		return []bool{len(types) < 2}
	})
	if len(types) != 2 {
		t.Errorf("[]bool{false} exits: visited %v", types)
	}
}

// TestBytes checks a []byte as children: a Uint8Array, whose elements are numbers, which the walk cannot look in.
func TestBytes(t *testing.T) {
	tree := jsvalue.NewObject("type", "root", "children", []byte{4, 5})
	var seen []any
	p := panicOf(func() { VisitParents(tree, func(node any) any { seen = append(seen, node); return nil }) })
	if e, ok := p.(*TypeError); !ok || e.Message != "Cannot use 'in' operator to search for 'children' in 4" ||
		len(seen) != 2 || seen[1] != 4.0 {
		t.Errorf("[]byte children: %v, saw %v", p, seen)
	}
}

// readHost is a host object (internal/js's Getter and Haser) with a type, a tagName, a name and empty children, which
// records each read of them; with typeOf "function" it is a function.
type readHost struct {
	typeOf string
	reads  []string
}

func (h *readHost) Get(key string) any {
	switch key {
	case "type", "tagName", "name":
		h.reads = append(h.reads, key)
		return "x"
	case "children":
		h.reads = append(h.reads, key)
		return jsvalue.NewArray()
	}
	return Undefined{}
}

func (h *readHost) Has(key string) bool {
	return key == "type" || key == "tagName" || key == "name" || key == "children"
}

func (h *readHost) JSTypeOf() string { return h.typeOf }

// TestReads checks the reads of a host node, which the parity cases check for objects (their logged objects) but
// cannot for a function: the reads Node v25.9.0 makes of an object and of a function with getters for type, tagName,
// name and children (probed). A function is no object to the naming of the visit, which reads it as {}.
func TestReads(t *testing.T) {
	for _, c := range []struct {
		typeOf string
		want   string
	}{
		{"object", "[type tagName tagName type children children children]"},
		{"function", "[children children children]"},
	} {
		h := &readHost{typeOf: c.typeOf}
		visits := 0
		VisitParents(h, func(node any) any { visits++; return nil })
		if got := fmt.Sprint(h.reads); got != c.want || visits != 1 {
			t.Errorf("%s host: read %s, want %s; %d visits", c.typeOf, got, c.want, visits)
		}
	}
}

// TestConcurrent walks trees in parallel (run with -race): the walk shares nothing between calls.
func TestConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			n := 0
			VisitParents(chain(200), "k", func(node, parents any) any { n++; return nil })
			if n != 200 {
				t.Errorf("%d visits", n)
			}
		}()
	}
	wg.Wait()
}
