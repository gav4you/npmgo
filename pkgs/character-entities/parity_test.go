package characterentities

import (
	"encoding/json"
	"os"
	"testing"
)

const expectedPath = "../../parity/entities/expected.json"

type recording struct {
	Exports           map[string][][2]string `json:"exports"`
	CharacterEntities [][2]string            `json:"characterEntities"`
}

func load(t *testing.T) recording {
	t.Helper()
	data, err := os.ReadFile(expectedPath)
	if err != nil {
		t.Fatal(err)
	}
	var rec recording
	if err := json.Unmarshal(data, &rec); err != nil {
		t.Fatal(err)
	}
	return rec
}

// TestParityExports checks that the module exports one object, characterEntities (CharacterEntities here).
func TestParityExports(t *testing.T) {
	rec := load(t)
	got := rec.Exports["character-entities"]
	if len(got) != 1 || got[0] != [2]string{"characterEntities", "object"} {
		t.Fatalf("exports %v, want [[characterEntities object]]", got)
	}
}

// TestParityTable checks every name, in key order, and its characters against the original object.
func TestParityTable(t *testing.T) {
	rec := load(t)
	if len(rec.CharacterEntities) != 2125 {
		t.Fatalf("recorded %d names, want 2125", len(rec.CharacterEntities))
	}
	if len(Names) != len(rec.CharacterEntities) || len(CharacterEntities) != len(rec.CharacterEntities) {
		t.Fatalf("%d names and %d map entries, want %d", len(Names), len(CharacterEntities), len(rec.CharacterEntities))
	}
	mismatches := 0
	for i, kv := range rec.CharacterEntities {
		if Names[i] != kv[0] {
			mismatches++
			t.Errorf("Names[%d] = %q, want %q", i, Names[i], kv[0])
		}
		if v, ok := CharacterEntities[kv[0]]; !ok || v != kv[1] {
			mismatches++
			t.Errorf("CharacterEntities[%q] = %q, %v, want %q", kv[0], v, ok, kv[1])
		}
	}
	t.Logf("%d names and values checked, %d mismatches", 2*len(rec.CharacterEntities), mismatches)
}
