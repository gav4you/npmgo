package mdastutiltostring

import (
	"testing"

	"github.com/gav4you/npmgo/internal/mdastspec"
)

// TestParityVersions checks the recording is of mdast-util-to-string 4.0.0, made with Node v25.9.0.
func TestParityVersions(t *testing.T) {
	_, e := mdastspec.Load(t)
	if got := e.Packages["mdast-util-to-string"]; got != "4.0.0" {
		t.Errorf("recorded mdast-util-to-string %q", got)
	}
	if e.RecordedWith.Node != "v25.9.0" {
		t.Errorf("recorded with Node %s", e.RecordedWith.Node)
	}
}

// TestParity runs the cases of toString: what it returns or throws for nodes, lists and options of every kind, and
// every `in` check and read of the host objects among them, in order.
func TestParity(t *testing.T) {
	c, e := mdastspec.Load(t)
	if len(c.ToString) == 0 {
		t.Fatal("no cases")
	}
	for i := range c.ToString {
		vc := &c.ToString[i]
		got := mdastspec.RunValue(vc, func(args []any) any {
			if len(args) == 0 {
				return ToString(Undefined{})
			}
			return ToString(args[0], args[1:]...)
		})
		if want := e.ToString[i][1]; !mdastspec.Same(got, want) {
			t.Errorf("%s:\n got %s\nwant %s", vc.Name, mdastspec.JSON(got), want)
		}
	}
}
