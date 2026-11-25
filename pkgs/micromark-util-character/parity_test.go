package micromarkutilcharacter

import (
	"encoding/json"
	"math"
	"os"
	"strconv"
	"testing"

	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

const (
	casesPath    = "../../parity/micromark/cases.json"
	expectedPath = "../../parity/micromark/expected.json"
)

// exports are the module's exports in the order of its namespace object (Object.keys), with their Go translations.
var exports = []struct {
	name string
	f    func(Code) bool
}{
	{"asciiAlpha", AsciiAlpha},
	{"asciiAlphanumeric", AsciiAlphanumeric},
	{"asciiAtext", AsciiAtext},
	{"asciiControl", AsciiControl},
	{"asciiDigit", AsciiDigit},
	{"asciiHexDigit", AsciiHexDigit},
	{"asciiPunctuation", AsciiPunctuation},
	{"markdownLineEnding", MarkdownLineEnding},
	{"markdownLineEndingOrSpace", MarkdownLineEndingOrSpace},
	{"markdownSpace", MarkdownSpace},
	{"unicodePunctuation", UnicodePunctuation},
	{"unicodeWhitespace", UnicodeWhitespace},
}

// TestParity diffs micromark-util-character 2.1.1, as parity/oracle_micromark.cjs records it under both its export
// conditions, against the port: the export list, every check on every integer of the cases' domain (as ranges, which
// covers every code unit, the negative virtual codes and the wrap of String.fromCharCode above 0xFFFF), and every
// check on the special values (null, NaN, the infinities, -0, fractions, numbers past 2^16, 2^32 and 2^53).
func TestParity(t *testing.T) {
	var cases struct {
		Domain  [2]int
		Special []json.RawMessage
	}
	var expected struct {
		RecordedWith struct{ Node, Unicode string }
		Character    struct {
			Exports []string
			Kinds   []string
			Ranges  map[string][][2]int
			Special []string
		}
	}
	load(t, casesPath, &cases)
	load(t, expectedPath, &expected)
	e := expected.Character
	checks := 0

	if len(e.Exports) != len(exports) {
		t.Fatalf("js exports %v, go has %d", e.Exports, len(exports))
	}
	for i, x := range exports {
		checks++
		if e.Exports[i] != x.name || e.Kinds[i] != "function" {
			t.Errorf("export %d: js %s (%s), go %s", i, e.Exports[i], e.Kinds[i], x.name)
		}
	}

	lo, hi := cases.Domain[0], cases.Domain[1]
	for _, x := range exports {
		var got [][2]int
		start, in := 0, false
		for i := lo; i <= hi; i++ {
			yes := i < hi && x.f(micromarkutiltypes.Num(float64(i)))
			if yes && !in {
				start, in = i, true
			}
			if !yes && in {
				got = append(got, [2]int{start, i - 1})
				in = false
			}
		}
		checks += hi - lo
		want := e.Ranges[x.name]
		if len(got) != len(want) {
			t.Errorf("%s: %d ranges, want %d", x.name, len(got), len(want))
		}
		for i := 0; i < len(got) && i < len(want); i++ {
			if got[i] != want[i] {
				t.Errorf("%s: range %d is %v, want %v", x.name, i, got[i], want[i])
				break
			}
		}
	}

	if len(e.Special) != len(cases.Special) {
		t.Fatalf("%d special results for %d special values", len(e.Special), len(cases.Special))
	}
	for i, raw := range cases.Special {
		code := codeOf(t, raw)
		got := ""
		for _, x := range exports {
			got += bit(x.f(code))
			checks++
		}
		if got != e.Special[i] {
			t.Errorf("special %s: %s, want %s", raw, got, e.Special[i])
		}
	}
	t.Logf("%d checks (recorded with Node %s, Unicode %s)", checks, expected.RecordedWith.Node, expected.RecordedWith.Unicode)
}

func load(t *testing.T, path string, v any) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatal(err)
	}
}

func bit(b bool) string {
	if b {
		return "1"
	}
	return "0"
}

// codeOf reads a value of the value-spec language as a Code: null, a JSON number or {"$":"num","v":...}.
func codeOf(t *testing.T, raw json.RawMessage) Code {
	t.Helper()
	if string(raw) == "null" {
		return micromarkutiltypes.Null
	}
	var f float64
	if json.Unmarshal(raw, &f) == nil {
		return micromarkutiltypes.Num(f)
	}
	var m map[string]string
	if err := json.Unmarshal(raw, &m); err != nil || m["$"] != "num" {
		t.Fatalf("not a number spec: %s", raw)
	}
	switch m["v"] {
	case "NaN":
		return micromarkutiltypes.Num(math.NaN())
	case "Infinity":
		return micromarkutiltypes.Num(math.Inf(1))
	case "-Infinity":
		return micromarkutiltypes.Num(math.Inf(-1))
	case "-0":
		return micromarkutiltypes.Num(math.Copysign(0, -1))
	}
	v, err := strconv.ParseFloat(m["v"], 64)
	if err != nil {
		t.Fatal(err)
	}
	return micromarkutiltypes.Num(v)
}
