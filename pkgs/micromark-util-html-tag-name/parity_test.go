package micromarkutilhtmltagname

import (
	"reflect"
	"testing"

	"github.com/gav4you/npmgo/internal/micromarkspec"
)

// TestParity checks the two lists against the recording of parity/oracle_micromark_util.cjs: the original module's
// exports, and every name of each list, in order.
func TestParity(t *testing.T) {
	e, _ := micromarkspec.Load(t)
	e.CheckVersion(t, "micromark-util-html-tag-name", "2.0.1")
	want := [][2]string{{"htmlBlockNames", "object"}, {"htmlRawNames", "object"}}
	if got := e.Exports["micromark-util-html-tag-name"]; !reflect.DeepEqual(got, want) {
		t.Errorf("the original exports %v, want %v (HtmlBlockNames and HtmlRawNames here)", got, want)
	}
	if !reflect.DeepEqual(HtmlBlockNames, e.HtmlBlockNames) {
		t.Errorf("HtmlBlockNames = %q,\nwant %q", HtmlBlockNames, e.HtmlBlockNames)
	}
	if !reflect.DeepEqual(HtmlRawNames, e.HtmlRawNames) {
		t.Errorf("HtmlRawNames = %q, want %q", HtmlRawNames, e.HtmlRawNames)
	}
	if len(e.HtmlBlockNames) != 62 || len(e.HtmlRawNames) != 4 {
		t.Errorf("recorded %d block names and %d raw names, want 62 and 4", len(e.HtmlBlockNames), len(e.HtmlRawNames))
	}
}
