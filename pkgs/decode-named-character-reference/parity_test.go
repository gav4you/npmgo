package decodenamedcharacterreference

import (
	"encoding/json"
	"os"
	"testing"

	characterentities "github.com/gav4you/npmgo/pkgs/character-entities"
)

const (
	casesPath    = "../../parity/entities/cases.json"
	expectedPath = "../../parity/entities/expected.json"
)

type step struct {
	Op    string `json:"op"`
	Name  string `json:"name"`
	Value string `json:"value"`
}

type cases struct {
	Extra   []string `json:"extra"`
	Program struct {
		Steps  []step   `json:"steps"`
		Decode []string `json:"decode"`
	} `json:"program"`
}

type recording struct {
	Exports           map[string][][2]string `json:"exports"`
	CharacterEntities [][2]string            `json:"characterEntities"`
	DecodeNames       []json.RawMessage      `json:"decodeNames"`
	DecodeExtra       [][2]json.RawMessage   `json:"decodeExtra"`
	Program           [][2]json.RawMessage   `json:"program"`
}

func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatal(err)
	}
}

// result decodes a recorded result: a string, or false.
func result(t *testing.T, raw json.RawMessage) (string, bool) {
	t.Helper()
	if string(raw) == "false" {
		return "", false
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatalf("recorded result %s is neither a string nor false", raw)
	}
	return s, true
}

func str(t *testing.T, raw json.RawMessage) string {
	t.Helper()
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatal(err)
	}
	return s
}

func check(t *testing.T, input string, want json.RawMessage) bool {
	t.Helper()
	wantValue, wantOK := result(t, want)
	gotValue, gotOK := DecodeNamedCharacterReference(input)
	if gotValue != wantValue || gotOK != wantOK {
		t.Errorf("DecodeNamedCharacterReference(%q) = %q, %v, want %q, %v", input, gotValue, gotOK, wantValue, wantOK)
		return false
	}
	return true
}

// TestParityExports checks that the module exports one function, decodeNamedCharacterReference.
func TestParityExports(t *testing.T) {
	var rec recording
	readJSON(t, expectedPath, &rec)
	got := rec.Exports["decode-named-character-reference"]
	if len(got) != 1 || got[0] != [2]string{"decodeNamedCharacterReference", "function"} {
		t.Fatalf("exports %v, want [[decodeNamedCharacterReference function]]", got)
	}
}

// TestParityDecode decodes every name of characterEntities and the cases' extra strings.
func TestParityDecode(t *testing.T) {
	var c cases
	var rec recording
	readJSON(t, casesPath, &c)
	readJSON(t, expectedPath, &rec)
	if len(rec.DecodeNames) != len(rec.CharacterEntities) || len(rec.DecodeNames) != 2125 {
		t.Fatalf("recorded %d results for %d names", len(rec.DecodeNames), len(rec.CharacterEntities))
	}
	if len(rec.DecodeExtra) != len(c.Extra) {
		t.Fatalf("recorded %d extra results for %d cases", len(rec.DecodeExtra), len(c.Extra))
	}
	checks, mismatches := 0, 0
	for i, kv := range rec.CharacterEntities {
		checks++
		if !check(t, kv[0], rec.DecodeNames[i]) {
			mismatches++
		}
	}
	for i, pair := range rec.DecodeExtra {
		input := str(t, pair[0])
		if input != c.Extra[i] {
			t.Fatalf("extra case %d is %q in the recording and %q in the cases", i, input, c.Extra[i])
		}
		checks++
		if !check(t, input, pair[1]) {
			mismatches++
		}
	}
	t.Logf("%d decodes checked, %d mismatches", checks, mismatches)
}

// TestParityProgram changes CharacterEntities as the cases' program changes the object, decodes, and puts the map
// back.
func TestParityProgram(t *testing.T) {
	var c cases
	var rec recording
	readJSON(t, casesPath, &c)
	readJSON(t, expectedPath, &rec)
	type saved struct {
		value string
		ok    bool
	}
	m := characterentities.CharacterEntities
	restore := map[string]saved{}
	for _, s := range c.Program.Steps {
		if _, done := restore[s.Name]; !done {
			v, ok := m[s.Name]
			restore[s.Name] = saved{v, ok}
		}
		switch s.Op {
		case "set", "define": // a Go map has no prototype, so assigning __proto__ is defining it
			m[s.Name] = s.Value
		case "delete":
			delete(m, s.Name)
		default:
			t.Fatalf("unknown op %q", s.Op)
		}
	}
	defer func() {
		for name, s := range restore {
			if s.ok {
				m[name] = s.value
			} else {
				delete(m, name)
			}
		}
	}()
	if len(rec.Program) != len(c.Program.Decode) {
		t.Fatalf("recorded %d results for %d decodes", len(rec.Program), len(c.Program.Decode))
	}
	mismatches := 0
	for i, pair := range rec.Program {
		input := str(t, pair[0])
		if input != c.Program.Decode[i] {
			t.Fatalf("program decode %d is %q in the recording and %q in the cases", i, input, c.Program.Decode[i])
		}
		if !check(t, input, pair[1]) {
			mismatches++
		}
	}
	t.Logf("%d decodes after the program checked, %d mismatches", len(rec.Program), mismatches)
}
