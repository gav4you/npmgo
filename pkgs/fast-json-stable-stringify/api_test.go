package fastjsonstablestringify

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

func TestGoValues(t *testing.T) {
	data := jsvalue.NewObject("b", []any{1, "x", nil}, "a", map[string]int{}, "c", jsvalue.NewDate(0))
	if got := Stringify(data, nil); got != `{"a":{},"b":[1,"x",null],"c":"1970-01-01T00:00:00.000Z"}` {
		t.Errorf("got %v", got)
	}
	reverse := func(a, b any) any {
		ka := a.(*jsvalue.Object).Get("key").(string)
		kb := b.(*jsvalue.Object).Get("key").(string)
		if ka < kb {
			return 1
		}
		return -1
	}
	if got := Stringify(jsvalue.NewObject("a", 1, "b", 2), reverse); got != `{"b":2,"a":1}` {
		t.Errorf("cmp: %v", got)
	}
	if got := Stringify(jsvalue.NewDate(-62198755200000), nil); got != `"-000001-01-01T00:00:00.000Z"` {
		t.Errorf("year -1: %v", got)
	}
}
