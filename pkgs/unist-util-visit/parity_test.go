package unistutilvisit

import (
	"encoding/json"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/unistspec"
	unistutilis "github.com/gav4you/npmgo/pkgs/unist-util-is"
)

// api is the package as the parity cases call it (with unist-util-is's convert, which checks are made with).
var api = unistspec.API{
	Convert: func(args ...any) any {
		if len(args) == 0 {
			return unistutilis.Convert(Undefined{})
		}
		return unistutilis.Convert(args[0])
	},
	Visit: func(args ...any) {
		if len(args) == 0 {
			Visit(Undefined{})
			return
		}
		Visit(args[0], args[1:]...)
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

// TestParityVersions checks the recording is of unist-util-visit 5.1.0, made with Node v25.9.0.
func TestParityVersions(t *testing.T) {
	_, expected := load(t)
	if got := expected.Packages["unist-util-visit"]; got != "5.1.0" {
		t.Errorf("recorded unist-util-visit %q", got)
	}
	if expected.RecordedWith.Node != "v25.9.0" {
		t.Errorf("recorded with Node %q", expected.RecordedWith.Node)
	}
}

// TestParityExports checks the original's exports are the package's: the three actions and visit.
func TestParityExports(t *testing.T) {
	_, expected := load(t)
	got := unistspec.Normalize([]any{
		[]any{"CONTINUE", jsvalue.TypeOf(CONTINUE), CONTINUE},
		[]any{"EXIT", jsvalue.TypeOf(EXIT), EXIT},
		[]any{"SKIP", jsvalue.TypeOf(SKIP), SKIP},
		[]any{"visit", jsvalue.TypeOf(Visit)},
	})
	want := unistspec.Normalize(expected.Exports["unist-util-visit"])
	if d := unistspec.Diff("exports", got, want); d != "" {
		t.Error(d)
	}
}

// TestParityCases runs the cases of visit and compares each with the recording: the result or the error, every call
// of the case's scripted functions (the visitor's and the tests'), and its values after the walk.
func TestParityCases(t *testing.T) {
	file, expected := load(t)
	n := 0
	for i := range file.Cases {
		c := &file.Cases[i]
		if c.Op != "visit" {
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
	if n < 500 {
		t.Errorf("only %d cases", n)
	}
}

// TestHostReads runs the recording's walks by visit over host objects (internal/js's Getter and Haser) and compares
// every `in` check and read they see, in order, with what Proxies see in Node.
func TestHostReads(t *testing.T) {
	_, expected := load(t)
	n := 0
	for i := range expected.Hosts {
		h := &expected.Hosts[i]
		if h.Fn != "visit" {
			continue
		}
		n++
		if log, _ := unistspec.RunHost(h, api); log != h.Log {
			t.Errorf("visit of the %s, test %s, reverse %v: %q, want %q", h.Node, h.Test, h.Reverse, log, h.Log)
		}
	}
	if n < 16 {
		t.Errorf("only %d runs", n)
	}
}
