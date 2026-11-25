package micromarkutilcharacter

import (
	"encoding/json"
	"math"
	"os"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
	"unicode"

	"github.com/gav4you/npmgo/internal/jsnum"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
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
// check on the special values (null, NaN, the infinities, -0, fractions, numbers past 2^16, 2^32, 2^53 and 2^63).
func TestParity(t *testing.T) {
	var cases struct {
		Domain  [2]int
		Special []json.RawMessage
	}
	var expected struct {
		RecordedWith struct{ Node, Unicode string }
		Packages     map[string]string
		Character    struct {
			Exports []string
			Kinds   []string
			Ranges  map[string][][2]int
			Special []string
		}
	}
	load(t, casesPath, &cases)
	load(t, expectedPath, &expected)
	if v := expected.Packages["micromark-util-character"]; v != "2.1.1" {
		t.Errorf("the recording is of micromark-util-character %q, want 2.1.1", v)
	}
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

// TestParityAssignedCodes diffs what an assignment to micromark-util-symbol's codes does to the checks. The original's
// two builds differ here, and the recording has both: the development build (dev/index.js, which this package
// translates) reads the table when a check runs, and the default build (index.js) has the numbers inlined. Each
// program sets some codes, calls checks and puts the codes back. The port must answer as the development build
// does, and without the assignment as both builds do ("plain", which is also all the default build ever answers).
func TestParityAssignedCodes(t *testing.T) {
	var cases struct {
		Assigned []struct {
			Set   map[string]json.RawMessage
			Calls [][2]json.RawMessage
		}
	}
	var expected struct {
		Character struct {
			Plain    []string
			Assigned struct{ Default, Development []string }
		}
	}
	load(t, casesPath, &cases)
	load(t, expectedPath, &expected)
	e := expected.Character
	n := len(cases.Assigned)
	if n == 0 || len(e.Plain) != n || len(e.Assigned.Default) != n || len(e.Assigned.Development) != n {
		t.Fatalf("%d programs, recorded %d, %d and %d", n, len(e.Plain), len(e.Assigned.Default), len(e.Assigned.Development))
	}
	original := symbol.Codes
	defer func() { symbol.Codes = original }()
	calls, differ := 0, 0
	for i, p := range cases.Assigned {
		run := func() string {
			out := ""
			for _, c := range p.Calls {
				var name string
				if err := json.Unmarshal(c[0], &name); err != nil {
					t.Fatal(err)
				}
				out += bit(check(t, name)(codeOf(t, c[1])))
			}
			return out
		}
		if got := run(); got != e.Plain[i] {
			t.Errorf("program %d without the assignment: %s, want %s", i, got, e.Plain[i])
		}
		if e.Assigned.Default[i] != e.Plain[i] {
			t.Errorf("program %d: the default build answers %s after the assignment and %s without it", i, e.Assigned.Default[i], e.Plain[i])
		}
		for key, raw := range p.Set {
			setCode(t, key, codeOf(t, raw))
		}
		got := run()
		symbol.Codes = original
		if got != e.Assigned.Development[i] {
			t.Errorf("program %d with %v assigned: %s, want %s (the development build)", i, keys(p.Set), got, e.Assigned.Development[i])
		}
		calls += len(p.Calls)
		for j := 0; j < len(e.Plain[i]) && j < len(e.Assigned.Development[i]); j++ {
			if e.Assigned.Development[i][j] != e.Plain[i][j] {
				differ++
			}
		}
	}
	t.Logf("%d assignments, %d calls each made with and without them (%d answers change in the development build)", n, calls, differ)
}

// check is the Go translation of the export called name.
func check(t *testing.T, name string) func(Code) bool {
	t.Helper()
	for _, x := range exports {
		if x.name == name {
			return x.f
		}
	}
	t.Fatalf("no check %s", name)
	return nil
}

// setCode assigns to the field of symbol.Codes whose js tag is key (in JavaScript, codes[key] = code).
func setCode(t *testing.T, key string, code Code) {
	t.Helper()
	rv := reflect.ValueOf(&symbol.Codes).Elem()
	for i := 0; i < rv.NumField(); i++ {
		if rv.Type().Field(i).Tag.Get("js") == key {
			rv.Field(i).Set(reflect.ValueOf(code))
			return
		}
	}
	t.Fatalf("no code %s", key)
}

func keys(m map[string]json.RawMessage) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// TestUnicodeTables checks the two generated tables of data.go against a second source. They are generated from Node
// (V8's Unicode data) and TestParity diffs them against Node again; here they are compared with Go's own Unicode
// tables, which is possible when Go's tables are of the Unicode version the recording was made with (the test is
// skipped otherwise). /\p{P}|\p{S}/u matches the code units whose general category is a P or an S one (a surrogate
// code unit is its own code point, of category Cs), and /\s/ matches JavaScript's WhiteSpace and LineTerminator.
func TestUnicodeTables(t *testing.T) {
	var expected struct {
		RecordedWith struct{ Unicode string }
	}
	load(t, expectedPath, &expected)
	if !strings.HasPrefix(unicode.Version, expected.RecordedWith.Unicode+".") {
		t.Skipf("Go's Unicode tables are version %s, the recording's %s", unicode.Version, expected.RecordedWith.Unicode)
	}
	for u := 0; u <= 0xffff; u++ {
		r := rune(u)
		surrogate := u >= 0xd800 && u <= 0xdfff
		if got, want := test(unicodePunctuationClass, uint16(u)), !surrogate && (unicode.Is(unicode.P, r) || unicode.Is(unicode.S, r)); got != want {
			t.Errorf("unicodePunctuationClass has U+%04X: %v, Go's P and S categories: %v", u, got, want)
		}
		if got, want := test(unicodeWhitespaceClass, uint16(u)), !surrogate && jsnum.IsWhiteSpace(r); got != want {
			t.Errorf("unicodeWhitespaceClass has U+%04X: %v, JavaScript's white space by Go's tables: %v", u, got, want)
		}
	}
}

// TestClassesSorted checks what test relies on: the ranges of every class ascend and do not overlap.
func TestClassesSorted(t *testing.T) {
	for name, class := range map[string][]unitRange{
		"asciiAlpha": asciiAlphaClass, "asciiAlphanumeric": asciiAlphanumericClass, "asciiAtext": asciiAtextClass,
		"asciiDigit": asciiDigitClass, "asciiHexDigit": asciiHexDigitClass, "asciiPunctuation": asciiPunctuationClass,
		"unicodePunctuation": unicodePunctuationClass, "unicodeWhitespace": unicodeWhitespaceClass,
	} {
		for i, r := range class {
			if r.lo > r.hi || (i > 0 && class[i-1].hi >= r.lo) {
				t.Errorf("%s: range %d (%#x-%#x) is out of order", name, i, r.lo, r.hi)
			}
		}
	}
}
