package ansiregex

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/smallutilsspec"
)

// TestParityExports checks the recording of the module's exports, and the source of its RegExp.
func TestParityExports(t *testing.T) {
	_, e := smallutilsspec.Load(t)
	want := []any{[]any{"(module)", "function", 0.0, ""}}
	if !smallutilsspec.Same(want, e.Exports["ansi-regex"]) {
		t.Errorf("recorded %s", e.Exports["ansi-regex"])
	}
	if e.Sources.Ansi != Source {
		t.Errorf("source recorded %q", e.Sources.Ansi)
	}
}

// TestParity runs the recorded calls of ansiRegex: options of every kind, the RegExp described by its source and
// flags.
func TestParity(t *testing.T) {
	n := smallutilsspec.RunCalls(t, map[string]func(args []any) any{
		"ansiRegex": func(args []any) any {
			r := AnsiRegex(args...)
			return &jsvalue.RegExp{Source: r.Source(), Flags: r.Flags()}
		},
	}, nil)
	if n == 0 {
		t.Fatal("no cases")
	}
}

// TestParityPrograms runs the RegExp programs: exec and test with their lastIndex.
func TestParityPrograms(t *testing.T) {
	if smallutilsspec.RunRegex(t, "ansi", func(options any) *RegExp { return AnsiRegex(options) }) == 0 {
		t.Fatal("no cases")
	}
}

// TestParityMatches compares the matches of ansiRegex() in each of the ansi strings.
func TestParityMatches(t *testing.T) {
	c, e := smallutilsspec.Load(t)
	for i, s := range c.Ansi {
		if got := smallutilsspec.Matches(AnsiRegex(), s); got != e.Ansi[i] {
			t.Errorf("%q: got %s, want %s", s, got, e.Ansi[i])
		}
	}
}
