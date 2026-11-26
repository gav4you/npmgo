//go:build !npmgo_development

package devlop

import (
	"reflect"
	"testing"
)

// TestDispatchDefault checks that without the npmgo_development tag the exported functions are the default build's.
func TestDispatchDefault(t *testing.T) {
	if Development {
		t.Fatal("Development is true without the npmgo_development tag")
	}
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("the default build panicked: %v", r)
		}
	}()
	Ok(false)
	Ok(0, "message")
	Equal(1, 2)
	Unreachable("message")
	var warned []string
	saved := ConsoleError
	ConsoleError = func(text string) { warned = append(warned, text) }
	defer func() { ConsoleError = saved }()
	f := func(a, b int) int { return a + b }
	d := Deprecate(f, "f is old", "F")
	if reflect.ValueOf(d).Pointer() != reflect.ValueOf(f).Pointer() || d(1, 2) != 3 || len(warned) != 0 {
		t.Fatalf("Deprecate did not return the function itself (warned %q)", warned)
	}
}
