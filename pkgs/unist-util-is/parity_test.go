package unistutilis

import (
	"encoding/json"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/unistspec"
)

// api is the package as the parity cases call it.
var api = unistspec.API{
	Is: func(args ...any) bool {
		if len(args) == 0 {
			return Is(Undefined{})
		}
		return Is(args[0], args[1:]...)
	},
	Convert: func(args ...any) any {
		if len(args) == 0 {
			return Convert(Undefined{})
		}
		return Convert(args[0])
	},
}

func load(t *testing.T) (*unistspec.File, *unistspec.Expected) {
	t.Helper()
	file, expected, err := unistspec.Load()
	if err != nil {
		t.Fatal(err)
	}
	return file, expected
}

// TestParityVersions checks the recording is of unist-util-is 6.0.1, made with Node v25.9.0.
func TestParityVersions(t *testing.T) {
	_, expected := load(t)
	if got := expected.Packages["unist-util-is"]; got != "6.0.1" {
		t.Errorf("recorded unist-util-is %q", got)
	}
	if expected.RecordedWith.Node != "v25.9.0" {
		t.Errorf("recorded with Node %q", expected.RecordedWith.Node)
	}
}

// TestParityExports checks the original's exports are the package's: is and convert, two functions.
func TestParityExports(t *testing.T) {
	_, expected := load(t)
	got := unistspec.Normalize([]any{
		[]any{"convert", jsvalue.TypeOf(Convert)},
		[]any{"is", jsvalue.TypeOf(Is)},
	})
	want := unistspec.Normalize(expected.Exports["unist-util-is"])
	if d := unistspec.Diff("exports", got, want); d != "" {
		t.Error(d)
	}
}

// TestParityCases runs the cases of is, convert and the identity of convert's checks, and compares each with the
// recording: the result or the error, every call of the case's scripted functions, and its values after the call.
func TestParityCases(t *testing.T) {
	file, expected := load(t)
	n := 0
	for i := range file.Cases {
		c := &file.Cases[i]
		switch c.Op {
		case "is", "convert", "same":
		default:
			continue
		}
		n++
		got := unistspec.Normalize(unistspec.Run(c, api))
		var want any
		if err := json.Unmarshal(expected.Cases[i], &want); err != nil {
			t.Fatal(err)
		}
		if d := unistspec.Diff("", got, want); d != "" {
			t.Errorf("%s: %s", c.Name, d)
		}
	}
	if n < 1000 {
		t.Errorf("only %d cases", n)
	}
}
