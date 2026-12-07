package nullthrows

import (
	"errors"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

func TestGoValues(t *testing.T) {
	if got := Nullthrows(int8(0)); got != int8(0) {
		t.Errorf("got %v", got)
	}
	for _, c := range []struct {
		x       any
		message []any
		want    string
	}{
		{nil, nil, "Got unexpected null"},
		{(*jsvalue.Object)(nil), nil, "Got unexpected null"},
		{Undefined{}, []any{Undefined{}}, "Got unexpected undefined"},
		{nil, []any{int64(5), "ignored"}, "5"},
	} {
		func() {
			defer func() {
				r := recover()
				var e *Error
				if err, ok := r.(error); !ok || !errors.As(err, &e) || e.Message != c.want || e.FramesToPop != 1 || e.Error() != c.want {
					t.Errorf("Nullthrows(%v, %v) panicked with %#v", c.x, c.message, r)
				}
			}()
			Nullthrows(c.x, c.message...)
		}()
	}
}
