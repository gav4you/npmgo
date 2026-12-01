package unistutilstringifyposition

import (
	"testing"

	"github.com/gav4you/npmgo/internal/mdastspec"
)

// TestParityVersions checks the recording is of unist-util-stringify-position 4.0.0, made with Node v25.9.0.
func TestParityVersions(t *testing.T) {
	_, e := mdastspec.Load(t)
	if got := e.Packages["unist-util-stringify-position"]; got != "4.0.0" {
		t.Errorf("recorded unist-util-stringify-position %q", got)
	}
	if e.RecordedWith.Node != "v25.9.0" {
		t.Errorf("recorded with Node %s", e.RecordedWith.Node)
	}
}

// TestParity runs the cases of stringifyPosition: what it returns or throws for values of every kind, and every `in`
// check and read of the host objects among them, in order.
func TestParity(t *testing.T) {
	c, e := mdastspec.Load(t)
	if len(c.Positions) == 0 {
		t.Fatal("no cases")
	}
	for i := range c.Positions {
		vc := &c.Positions[i]
		got := mdastspec.RunValue(vc, func(args []any) any {
			if len(args) == 0 {
				return StringifyPosition(Undefined{})
			}
			return StringifyPosition(args[0])
		})
		if want := e.Positions[i][1]; !mdastspec.Same(got, want) {
			t.Errorf("%s:\n got %s\nwant %s", vc.Name, mdastspec.JSON(got), want)
		}
	}
}
