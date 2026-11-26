package micromarkutilnormalizeidentifier

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/gav4you/npmgo/internal/micromarkspec"
)

// TestParity checks NormalizeIdentifier against the recording of parity/oracle_micromark_util.cjs: the original
// module's exports; normalizeIdentifier of the cases' strings, of 3,000 seeded pseudo-random ones and of every code
// point but the surrogates; and the cases' programs that assign to micromark-util-symbol's values (a string, or a
// replacement pattern, which the original's replace substitutes).
func TestParity(t *testing.T) {
	e, c := micromarkspec.Load(t)
	e.CheckVersion(t, "micromark-util-normalize-identifier", "2.0.1")
	want := [][2]string{{"normalizeIdentifier", "function"}}
	if got := e.Exports["micromark-util-normalize-identifier"]; !reflect.DeepEqual(got, want) {
		t.Errorf("the original exports %v, want %v (NormalizeIdentifier here)", got, want)
	}
	for _, p := range e.NormalizeIdentifier {
		if got := micromarkspec.Call(func() any { return NormalizeIdentifier(p.Input) }); !micromarkspec.Same(got, p.Outcome) {
			t.Errorf("NormalizeIdentifier(%q) = %v, want %v", p.Input, got, p.Outcome)
		}
	}

	// Every code point: the recording lists those whose result is not the character itself.
	changed := map[rune]string{}
	for _, entry := range e.NormalizeIdentifierCodePoints {
		var cp rune
		var s string
		if json.Unmarshal(entry[0], &cp) != nil || json.Unmarshal(entry[1], &s) != nil {
			t.Fatalf("bad entry %s", entry)
		}
		changed[cp] = s
	}
	if len(changed) < 1500 {
		t.Fatalf("%d code points recorded as changed", len(changed))
	}
	mismatches := 0
	for cp := rune(0); cp <= 0x10FFFF; cp++ {
		if cp >= 0xD800 && cp <= 0xDFFF {
			continue
		}
		want, ok := changed[cp]
		if !ok {
			want = string(cp)
		}
		if got := NormalizeIdentifier(string(cp)); got != want {
			if mismatches++; mismatches <= 20 {
				t.Errorf("NormalizeIdentifier(%U) = %+q, want %+q", cp, got, want)
			}
		}
	}
	if mismatches > 0 {
		t.Errorf("%d code points differ", mismatches)
	}

	ran := micromarkspec.RunPrograms(t, e, c, map[string]micromarkspec.Func{
		"normalizeIdentifier": func(t *testing.T, args []json.RawMessage) micromarkspec.Outcome {
			s := micromarkspec.String(t, args[0])
			return micromarkspec.Call(func() any { return NormalizeIdentifier(s) })
		},
	})
	if ran != 10 {
		t.Errorf("ran %d programs, want 10", ran)
	}
}
