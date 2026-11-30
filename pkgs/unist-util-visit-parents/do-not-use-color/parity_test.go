package donotusecolor

import (
	"testing"

	"github.com/gav4you/npmgo/internal/unistspec"
)

// TestParityColor checks Color against the original's color, of lib/color.node.js, on the cases' strings, and that
// color is the export's one export.
func TestParityColor(t *testing.T) {
	file, expected, err := unistspec.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(file.Colors) == 0 || len(file.Colors) != len(expected.Colors) {
		t.Fatalf("%d strings, %d recorded", len(file.Colors), len(expected.Colors))
	}
	for i, s := range file.Colors {
		if got := Color(s); got != expected.Colors[i] {
			t.Errorf("Color(%q) = %q, want %q", s, got, expected.Colors[i])
		}
	}
	exports := expected.Exports["unist-util-visit-parents/do-not-use-color"]
	if len(exports) != 1 || string(exports[0]) != `["color","function"]` {
		t.Errorf("recorded exports %s", exports)
	}
}
