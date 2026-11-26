package micromarkutilclassifycharacter

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/gav4you/npmgo/internal/micromarkspec"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

func classify(code Code) micromarkspec.Outcome {
	return micromarkspec.Call(func() any {
		if group, ok := ClassifyCharacter(code); ok {
			return group
		}
		return nil // undefined
	})
}

// TestParity checks ClassifyCharacter against the recording of parity/oracle_micromark_util.cjs: the original
// module's exports; classifyCharacter of every integer from -131,072 to 0x11FFFF (as ranges of whitespace and of
// punctuation) and of the cases' special values; and the cases' programs that assign to micromark-util-symbol's codes
// and constants.
func TestParity(t *testing.T) {
	e, c := micromarkspec.Load(t)
	e.CheckVersion(t, "micromark-util-classify-character", "2.0.1")
	e.CheckVersion(t, "micromark-util-character", "2.1.1")
	want := [][2]string{{"classifyCharacter", "function"}}
	if got := e.Exports["micromark-util-classify-character"]; !reflect.DeepEqual(got, want) {
		t.Errorf("the original exports %v, want %v (ClassifyCharacter here)", got, want)
	}

	lo, hi := e.Classify.Domain[0], e.Classify.Domain[1]
	if lo != c.Classify.Domain[0] || hi != c.Classify.Domain[1] || lo > -131072 || hi < 0x110000 {
		t.Fatalf("domain %d to %d", lo, hi)
	}
	mismatches, w, p := 0, 0, 0
	for x := lo; x < hi; x++ {
		for w < len(e.Classify.Whitespace) && e.Classify.Whitespace[w][1] < x {
			w++
		}
		for p < len(e.Classify.Punctuation) && e.Classify.Punctuation[p][1] < x {
			p++
		}
		var want any // undefined
		if w < len(e.Classify.Whitespace) && e.Classify.Whitespace[w][0] <= x {
			want = 1.0
		}
		if p < len(e.Classify.Punctuation) && e.Classify.Punctuation[p][0] <= x {
			if want != nil {
				t.Fatalf("the recording has %d as whitespace and punctuation", x)
			}
			want = 2.0
		}
		if got := classify(micromarkutiltypes.Num(float64(x))); !micromarkspec.Same(got, micromarkspec.Outcome{R: want}) {
			if mismatches++; mismatches <= 20 {
				t.Errorf("ClassifyCharacter(%d) = %v, want %v", x, got, want)
			}
		}
	}
	if mismatches > 0 {
		t.Errorf("%d mismatches", mismatches)
	}

	if len(e.Classify.Special) != len(c.Classify.Special) {
		t.Fatalf("%d special outcomes recorded, %d special values", len(e.Classify.Special), len(c.Classify.Special))
	}
	for i, spec := range c.Classify.Special {
		if got := classify(micromarkspec.Code(t, spec)); !micromarkspec.Same(got, e.Classify.Special[i]) {
			t.Errorf("ClassifyCharacter(%s) = %v, want %v", spec, got, e.Classify.Special[i])
		}
	}

	ran := micromarkspec.RunPrograms(t, e, c, map[string]micromarkspec.Func{
		"classifyCharacter": func(t *testing.T, args []json.RawMessage) micromarkspec.Outcome {
			return classify(micromarkspec.Code(t, args[0]))
		},
	})
	if ran != 3 {
		t.Errorf("ran %d programs, want 3", ran)
	}
}
