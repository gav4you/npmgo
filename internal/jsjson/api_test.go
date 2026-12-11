package jsjson

import (
	"strings"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

func nested(depth int, array bool) any {
	var v any = 1.0
	for i := 0; i < depth; i++ {
		if array {
			v = jsvalue.NewArray(v)
		} else {
			v = jsvalue.NewObject("a", v)
		}
	}
	return v
}

// TestMaxDepth checks the bound on nesting, which counts arrays and objects alike: MaxDepth of them are written (the
// arrays), and one more is V8's RangeError (two arrays around MaxDepth-1 objects).
func TestMaxDepth(t *testing.T) {
	s, ok := Stringify(nested(MaxDepth, true), jsvalue.Undefined{}, jsvalue.Undefined{})
	if !ok || strings.Count(s, "[") != MaxDepth {
		t.Errorf("%d arrays nested at MaxDepth", strings.Count(s, "["))
	}
	defer func() {
		if e, ok := recover().(*jsvalue.RangeError); !ok || e.Message != "Maximum call stack size exceeded" {
			t.Errorf("MaxDepth+1: %v", e)
		}
	}()
	Stringify(jsvalue.NewArray(jsvalue.NewArray(nested(MaxDepth-1, false))), jsvalue.Undefined{}, jsvalue.Undefined{})
	t.Error("no RangeError one past MaxDepth")
}

// TestGapOfGoNumbers checks the gap of a space that is a Go integer, and of numbers that only V8 takes for a gap (a
// number between 0 and 1 is a gap of no spaces: line breaks, and no indentation).
func TestGapOfGoNumbers(t *testing.T) {
	v := jsvalue.NewObject("a", jsvalue.NewArray(1.0))
	for _, c := range []struct {
		space any
		want  string
	}{
		{2, "{\n  \"a\": [\n    1\n  ]\n}"},
		{0.5, "{\n\"a\": [\n1\n]\n}"},
		{0, `{"a":[1]}`},
		{-1, `{"a":[1]}`},
	} {
		if got, _ := Stringify(v, jsvalue.Undefined{}, c.space); got != c.want {
			t.Errorf("space %v: %q", c.space, got)
		}
	}
}
