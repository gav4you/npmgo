package ansiregex

import (
	"errors"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

// TestNullOptions gives options that are null: a nil pointer of any type is null, and the original's destructuring
// of it throws V8's TypeError.
func TestNullOptions(t *testing.T) {
	for _, options := range []any{nil, (*jsvalue.Object)(nil), (*jsvalue.Error)(nil), (*jsvalue.TypeError)(nil), (*jsvalue.RangeError)(nil)} {
		func() {
			defer func() {
				r := recover()
				var e *TypeError
				if err, ok := r.(error); !ok || !errors.As(err, &e) || e.Message != "Cannot read properties of null (reading 'onlyFirst')" {
					t.Errorf("options %T: panicked with %#v", options, r)
				}
			}()
			AnsiRegex(options)
		}()
	}
}

func TestGoValues(t *testing.T) {
	if got := AnsiRegex(jsvalue.NewObject("onlyFirst", int8(1))).Flags(); got != "" {
		t.Errorf("onlyFirst 1: flags %q", got)
	}
	if got := AnsiRegex(Undefined{}, jsvalue.NewObject("onlyFirst", true)).Flags(); got != "g" {
		t.Errorf("a second argument: flags %q", got)
	}
	// a Go map has no properties to the model
	if got := AnsiRegex(map[string]any{"onlyFirst": true}).Flags(); got != "g" {
		t.Errorf("a Go map: flags %q", got)
	}
}
