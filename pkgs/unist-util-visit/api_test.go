package unistutilvisit

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

func panicOf(f func()) (p any) {
	defer func() { p = recover() }()
	f()
	return nil
}

// TestGoFuncs checks a visitor that is a Go func: it gets the node, its index (a float64) and its parent.
func TestGoFuncs(t *testing.T) {
	a, b := jsvalue.NewObject("type", "a"), jsvalue.NewObject("type", "b")
	tree := jsvalue.NewObject("type", "root", "children", jsvalue.NewArray(a, b, a))
	var got [][3]any
	Visit(tree, func(node, index, parent any) any {
		got = append(got, [3]any{node, index, parent})
		return nil
	})
	// The second a is at index 2, but indexOf finds it at 0, as in the original.
	if len(got) != 4 || got[0][1] != (Undefined{}) || got[0][2] != (Undefined{}) || got[2][1] != 1.0 ||
		got[3][0] != a || got[3][1] != 0.0 || got[3][2] != tree {
		t.Errorf("visited %v", got)
	}
	n := 0
	Visit(tree, "b", func(node any) int { n++; return 5 })
	if n != 1 {
		t.Errorf("%d visits of b", n)
	}
}

// TestClosures checks functions as children that are Go closures of one func literal: each is a function of its own,
// as each evaluation of a JavaScript function expression is, so each is found at its own index. (reflect compares the
// code the closures share; the parity cases' functions are values of their own and cannot tell.)
func TestClosures(t *testing.T) {
	children := jsvalue.NewArray()
	for i := 0; i < 3; i++ {
		children.Push(func() any { return i })
	}
	tree := jsvalue.NewObject("type", "root", "children", children)
	var indexes []any
	Visit(tree, func(node, index any) any {
		indexes = append(indexes, index)
		return nil
	})
	if len(indexes) != 4 || indexes[1] != 0.0 || indexes[2] != 1.0 || indexes[3] != 2.0 {
		t.Errorf("the indexes of three closures: %v", indexes)
	}
}

// TestBytes checks a []byte as children: a Uint8Array, so indexOf finds a number in it.
func TestBytes(t *testing.T) {
	tree := jsvalue.NewObject("type", "root", "children", []byte{4, 5, 4})
	var indexes []any
	p := panicOf(func() {
		Visit(tree, func(node, index any) any {
			indexes = append(indexes, index)
			return nil
		})
	})
	if _, ok := p.(*TypeError); !ok || len(indexes) != 2 || indexes[1] != 0.0 {
		t.Errorf("[]byte children: %v, indexes %v", p, indexes)
	}
}
