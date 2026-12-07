package isglob

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

func TestGoValues(t *testing.T) {
	for _, c := range []struct {
		in      any
		options []any
		want    bool
	}{
		{"\xff*", nil, true},
		{"\xff", nil, false},
		{"a?", nil, false},
		{"a?", []any{jsvalue.NewObject("strict", false)}, true},
		{"a?", []any{map[string]any{"strict": false}}, false}, // a Go map has no properties to the model
		{[]byte("*"), nil, false},
	} {
		if got := IsGlob(c.in, c.options...); got != c.want {
			t.Errorf("IsGlob(%q, %v) = %v, want %v", c.in, c.options, got, c.want)
		}
	}
}
