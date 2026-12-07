package jestgettype

import (
	"math/big"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

func TestGoValues(t *testing.T) {
	for _, c := range []struct {
		in   any
		want string
	}{
		{int8(1), "number"},
		{[]string{"a"}, "array"},
		{[]byte{1}, "object"},
		{func() {}, "function"},
		{big.NewInt(1), "bigint"},
		{(*jsvalue.Object)(nil), "null"},
		{jsvalue.NewDate(0), "date"},
		{map[string]any{}, "object"},
	} {
		if got := GetType(c.in); got != c.want {
			t.Errorf("GetType(%#v) = %q, want %q", c.in, got, c.want)
		}
	}
	if IsPrimitive(func() {}) || !IsPrimitive(int8(1)) || IsPrimitive([]any{}) {
		t.Error("IsPrimitive")
	}
}
