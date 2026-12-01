package unistutilstringifyposition

import (
	"math"
	"sync"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

// TestGoValues checks values of Go types the model accepts: any Go number type is a number, a Go slice an array, and
// a nil *Object or *Array null.
func TestGoValues(t *testing.T) {
	for _, c := range []struct {
		value any
		want  string
	}{
		{jsvalue.NewObject("line", 2, "column", int64(3)), "2:3"},
		{jsvalue.NewObject("line", uint8(4), "column", float32(1.5)), "4:1.5"},
		{jsvalue.NewObject("line", 0, "column", -0.0), "1:1"},
		{jsvalue.NewObject("line", math.NaN(), "column", math.Inf(-1)), "1:-Infinity"},
		{jsvalue.NewObject("line", 1e21, "column", 5e-7), "1e+21:5e-7"},
		{jsvalue.NewObject("start", jsvalue.NewObject("line", 2), "end", nil), "2:1-1:1"},
		{jsvalue.NewObject("type", "x", "position", jsvalue.NewObject("start", jsvalue.NewObject("column", 9))), "1:9-1:1"},
		{[]any{1, 2}, ""},
		{(*jsvalue.Object)(nil), ""},
		{(*jsvalue.Array)(nil), ""},
		{func() {}, ""},
		{Undefined{}, ""},
		{nil, ""},
	} {
		if got := StringifyPosition(c.value); got != c.want {
			t.Errorf("StringifyPosition(%#v) = %q, want %q", c.value, got, c.want)
		}
	}
}

// TestInherited checks that the `in` operator counts the properties every object inherits: none of the six names is
// one, so an object of other properties is nothing.
func TestInherited(t *testing.T) {
	if got := StringifyPosition(jsvalue.NewObject("toString", 1, "constructor", 2)); got != "" {
		t.Errorf("an object of inherited names: %q", got)
	}
}

// TestConcurrent runs StringifyPosition from several goroutines at once (run it with -race).
func TestConcurrent(t *testing.T) {
	node := jsvalue.NewObject("type", "x", "position", jsvalue.NewObject(
		"start", jsvalue.NewObject("line", 1, "column", 2),
		"end", jsvalue.NewObject("line", 3, "column", 4)))
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				if got := StringifyPosition(node); got != "1:2-3:4" {
					t.Errorf("got %q", got)
					return
				}
			}
		}()
	}
	wg.Wait()
}
