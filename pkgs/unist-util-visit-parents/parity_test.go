package unistutilvisitparents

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
	VisitParents: func(args ...any) {
		if len(args) == 0 {
			VisitParents(Undefined{})
			return
		}
		VisitParents(args[0], args[1:]...)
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

// TestParityVersions checks the recording is of unist-util-visit-parents 6.0.2, made with Node v25.9.0.
func TestParityVersions(t *testing.T) {
	_, expected := load(t)
	if got := expected.Packages["unist-util-visit-parents"]; got != "6.0.2" {
		t.Errorf("recorded unist-util-visit-parents %q", got)
	}
	if expected.RecordedWith.Node != "v25.9.0" {
		t.Errorf("recorded with Node %q", expected.RecordedWith.Node)
	}
}

// TestParityExports checks the original's exports are the package's: the three actions and visitParents.
func TestParityExports(t *testing.T) {
	_, expected := load(t)
	got := unistspec.Normalize([]any{
		[]any{"CONTINUE", jsvalue.TypeOf(CONTINUE), CONTINUE},
		[]any{"EXIT", jsvalue.TypeOf(EXIT), EXIT},
		[]any{"SKIP", jsvalue.TypeOf(SKIP), SKIP},
		[]any{"visitParents", jsvalue.TypeOf(VisitParents)},
	})
	want := unistspec.Normalize(expected.Exports["unist-util-visit-parents"])
	if d := unistspec.Diff("exports", got, want); d != "" {
		t.Error(d)
	}
}

// TestParityCases runs the cases of visitParents and compares each with the recording: the result or the error, every
// call of the case's scripted functions (the visitor's and the tests'), and its values after the walk.
func TestParityCases(t *testing.T) {
	file, expected := load(t)
	n := 0
	for i := range file.Cases {
		c := &file.Cases[i]
		if c.Op != "visitParents" {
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

// TestHostReads runs the recording's walks by visitParents over host objects (internal/js's Getter and Haser) and compares
// every `in` check and read they see, in order, with what Proxies see in Node.
func TestHostReads(t *testing.T) {
	_, expected := load(t)
	n := 0
	for i := range expected.Hosts {
		h := &expected.Hosts[i]
		if h.Fn != "visitParents" {
			continue
		}
		n++
		if log, _ := unistspec.RunHost(h, api); log != h.Log {
			t.Errorf("visitParents of the %s, test %s, reverse %v: %q, want %q", h.Node, h.Test, h.Reverse, log, h.Log)
		}
	}
	if n < 16 {
		t.Errorf("only %d runs", n)
	}
}
