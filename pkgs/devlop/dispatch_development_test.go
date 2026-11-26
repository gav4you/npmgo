//go:build npmgo_development

package devlop

import (
	"reflect"
	"testing"

	"github.com/gav4you/npmgo/internal/modstate"
)

// TestDispatchDevelopment checks that with the npmgo_development tag the exported functions are the development
// build's.
func TestDispatchDevelopment(t *testing.T) {
	if !Development {
		t.Fatal("Development is false with the npmgo_development tag")
	}
	panics := func(name string, f func()) {
		t.Helper()
		defer func() {
			if _, ok := recover().(*AssertionError); !ok {
				t.Errorf("%s did not panic with an *AssertionError", name)
			}
		}()
		f()
	}
	panics("Ok", func() { Ok(false) })
	panics("Equal", func() { Equal(1, 2) })
	panics("Unreachable", func() { Unreachable() })
	Ok(true)
	Equal([]any{1}, []any{1})
	modstate.Reset()
	var warned []string
	saved := ConsoleError
	ConsoleError = func(text string) { warned = append(warned, text) }
	defer func() { ConsoleError = saved }()
	f := func(a, b int) int { return a + b }
	d := Deprecate(f, "f is old", "F")
	if reflect.ValueOf(d).Pointer() == reflect.ValueOf(f).Pointer() || d(1, 2) != 3 || d(3, 4) != 7 || len(warned) != 1 {
		t.Fatalf("Deprecate did not return a wrapper that warns once (warned %q)", warned)
	}
}
