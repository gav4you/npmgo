package naturalcompare

import (
	"testing"
	"time"

	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/micromarkspec"
	spec "github.com/gav4you/npmgo/internal/smallutils3spec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	if want := []any{[]any{"(module)", "function", 2.0, "naturalCompare"}}; !spec.Same(want, e.Exports["natural-compare"]) {
		t.Errorf("recorded %s", e.Exports["natural-compare"])
	}
}

// TestParityCalls runs the recorded calls; naturalCompare.alphabet sets String.alphabet (Alphabet) for its call.
func TestParityCalls(t *testing.T) {
	fns := map[string]func([]any) any{
		"naturalCompare": func(a []any) any { return NaturalCompare(spec.Arg(a, 0), spec.Arg(a, 1)) },
		"naturalCompare.alphabet": func(a []any) any {
			Alphabet = spec.Arg(a, 0)
			defer func() { Alphabet = jsvalue.Undefined{} }()
			return NaturalCompare(spec.Arg(a, 1), spec.Arg(a, 2))
		},
	}
	// A change that makes a call loop for ever (natural-compare loops on codes that stay equal) fails the test rather
	// than hanging the binary: the calls run in a goroutine, which the test leaves running past a minute.
	done := make(chan int, 1)
	go func() { done <- spec.RunCalls(t, fns, nil) }()
	select {
	case n := <-done:
		if n == 0 {
			t.Fatal("no calls")
		}
	case <-time.After(time.Minute):
		t.Fatal("the calls did not return within a minute")
	}
}

// TestNeverReturns checks that the cases the original never returns from (an alphabet of a string by which the end of
// a string reads as its first character, a falsy alphabet other than undefined and NaN) never return.
func TestNeverReturns(t *testing.T) {
	micromarkspec.NeverReturns(t, spec.HangCalls(t, map[string]func([]any) any{
		"naturalCompare.alphabet": func(a []any) any {
			Alphabet = spec.Arg(a, 0)
			return NaturalCompare(spec.Arg(a, 1), spec.Arg(a, 2))
		},
	}))
}
