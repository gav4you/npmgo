package unistutilvisitparents

import (
	"strings"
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

// notAFunction has a CallThis method but no JSTypeOf that reports "function": an object, to typeof and so to the walk.
type notAFunction struct{ called *bool }

func (n notAFunction) CallThis(this any, args ...any) any {
	*n.called = true
	return nil
}

// TestFunctionValues checks that a visitor of a Go type that is no func must say that it is a function (JSTypeOf): a
// value with CallThis alone is an object, and the walk throws the TypeError of a visitor that is no function.
func TestFunctionValues(t *testing.T) {
	called := false
	p := panicOf(func() { VisitParents(jsvalue.NewObject("type", "a"), "a", notAFunction{&called}) })
	if e, ok := p.(*TypeError); !ok || e.Message != "visitor is not a function" || called {
		t.Errorf("a visitor with CallThis and no JSTypeOf: %v, called %v", p, called)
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
	// As a children's length, a []byte is what a Uint8Array is (a recorded case): its bytes joined, "2", which
	// compares as the number 2.
	x, y := jsvalue.NewObject("type", "x"), jsvalue.NewObject("type", "y")
	tree = jsvalue.NewObject("type", "root", "children", jsvalue.NewObject("length", []byte{2}, "0", x, "1", y))
	seen = nil
	VisitParents(tree, func(node any) any { seen = append(seen, node); return nil })
	if len(seen) != 3 || seen[1] != x || seen[2] != y {
		t.Errorf("a []byte length: saw %v", seen)
	}
	// As a child, a []byte is an object without a type and without children (a recorded case has a Uint8Array there):
	// the visitor sees it when there is no test, and the walk goes on.
	tree = jsvalue.NewObject("type", "root", "children", jsvalue.NewArray([]byte{1}, x))
	visits := 0
	VisitParents(tree, func(node any) any { visits++; return nil })
	VisitParents(tree, "x", func(node any) any { visits += 10; return nil })
	if visits != 13 {
		t.Errorf("a []byte child: %d", visits)
	}
}

// readHost is a host object (internal/js's Getter and Haser) whose type, tagName and name are "x" and whose children
// are empty, and which records each `in` check (has:key) and each read (get:key); with typeOf "function" it is a
// function.
type readHost struct {
	typeOf string
	log    []string
}

func (h *readHost) Get(key string) any {
	h.log = append(h.log, "get:"+key)
	switch key {
	case "type", "tagName", "name":
		return "x"
	case "children":
		return jsvalue.NewArray()
	}
	return Undefined{}
}

func (h *readHost) Has(key string) bool {
	h.log = append(h.log, "has:"+key)
	return key == "type" || key == "tagName" || key == "name" || key == "children"
}

func (h *readHost) JSTypeOf() string { return h.typeOf }

// TestReads checks the `in` checks and the reads the walk makes of a host node, which getters cannot see (`in`) and the
// parity cases cannot build (a function with properties): what Node v25.9.0 does to a Proxy over an object and over a
// function, each with a type, tagName and name "x" and empty children, walked with and without the test "x" (probed).
// A function reads as {} to the naming of the visit, and is no node to a test, which checks typeof before `in`.
func TestReads(t *testing.T) {
	const walk = "has:children get:children get:children get:children"
	for _, c := range []struct {
		typeOf string
		test   any
		want   string
		visits int
	}{
		{"object", Undefined{}, "get:type get:tagName get:tagName get:type " + walk, 1},
		{"object", "x", "get:type get:tagName get:tagName get:type has:type get:type " + walk, 1},
		{"function", Undefined{}, walk, 1},
		{"function", "x", walk, 0},
	} {
		h := &readHost{typeOf: c.typeOf}
		visits := 0
		visitor := func(node any) any { visits++; return nil }
		if jsvalue.IsUndefined(c.test) {
			VisitParents(h, visitor)
		} else {
			VisitParents(h, c.test, visitor)
		}
		if got := strings.Join(h.log, " "); got != c.want || visits != c.visits {
			t.Errorf("%s host, test %v: %s, want %s; %d visits", c.typeOf, c.test, got, c.want, visits)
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
