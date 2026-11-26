package micromarkutildecodenumericcharacterreference

import (
	"encoding/json"
	"reflect"
	"strconv"
	"testing"

	"github.com/gav4you/npmgo/internal/micromarkspec"
)

func decode(t *testing.T, args []json.RawMessage) micromarkspec.Outcome {
	value, base := micromarkspec.String(t, args[0]), micromarkspec.Number(t, args[1])
	return micromarkspec.Call(func() any { return DecodeNumericCharacterReference(value, base) })
}

// TestParity checks DecodeNumericCharacterReference against the recording of parity/oracle_micromark_util.cjs: the
// original module's exports; every integer from 0 to just above U+10FFFF written in base 10 and in base 16; the
// cases' values and bases; and the cases' programs that assign to micromark-util-symbol's codes and values.
func TestParity(t *testing.T) {
	e, c := micromarkspec.Load(t)
	e.CheckVersion(t, "micromark-util-decode-numeric-character-reference", "2.0.2")
	want := [][2]string{{"decodeNumericCharacterReference", "function"}}
	if got := e.Exports["micromark-util-decode-numeric-character-reference"]; !reflect.DeepEqual(got, want) {
		t.Errorf("the original exports %v, want %v (DecodeNumericCharacterReference here)", got, want)
	}

	for _, entry := range e.DecodeNumeric {
		var want micromarkspec.Outcome
		if err := json.Unmarshal(entry[2], &want); err != nil {
			t.Fatal(err)
		}
		if got := decode(t, entry[:2]); !micromarkspec.Same(got, want) {
			t.Errorf("DecodeNumericCharacterReference(%s, %s) = %v, want %v", entry[0], entry[1], got, want)
		}
	}

	sweep := e.DecodeNumericSweep
	if sweep.Max <= 0x10FFFF {
		t.Fatalf("the sweep ends at %d", sweep.Max)
	}
	for _, s := range []struct {
		base   int
		ranges [][2]int
	}{{10, sweep.Ten}, {16, sweep.Sixty}} {
		mismatches, r := 0, 0
		for code := 0; code <= sweep.Max; code++ {
			for r < len(s.ranges) && s.ranges[r][1] < code {
				r++
			}
			replaced := r < len(s.ranges) && s.ranges[r][0] <= code
			want := "�"
			if !replaced {
				if code > 0x10FFFF {
					t.Fatalf("the recording does not replace %d", code)
				}
				want = string(rune(code))
			}
			if got := DecodeNumericCharacterReference(strconv.FormatInt(int64(code), s.base), float64(s.base)); got != want {
				if mismatches++; mismatches <= 20 {
					t.Errorf("base %d: %d gives %+q, want %+q", s.base, code, got, want)
				}
			}
		}
		if mismatches > 0 {
			t.Errorf("base %d: %d mismatches", s.base, mismatches)
		}
	}

	ran := micromarkspec.RunPrograms(t, e, c, map[string]micromarkspec.Func{"decodeNumericCharacterReference": decode})
	if ran != 15 {
		t.Errorf("ran %d programs, want 15", ran)
	}
}
