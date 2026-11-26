package micromarkutildecodestring

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/gav4you/npmgo/internal/micromarkspec"
	characterentities "github.com/gav4you/npmgo/pkgs/character-entities"
	decodenumeric "github.com/gav4you/npmgo/pkgs/micromark-util-decode-numeric-character-reference"
)

// TestParity checks DecodeString against the recording of parity/oracle_micromark_util.cjs: the original module's
// exports; decodeString of the cases' strings, of 3,000 seeded pseudo-random ones, of "&name;" for every name of
// character-entities and of a backslash before every ASCII character; the cases' programs that change
// character-entities' table; and those that assign to micromark-util-symbol's tables.
func TestParity(t *testing.T) {
	e, c := micromarkspec.Load(t)
	e.CheckVersion(t, "micromark-util-decode-string", "2.0.1")
	e.CheckVersion(t, "character-entities", "2.0.2")
	e.CheckVersion(t, "decode-named-character-reference", "1.3.0")
	want := [][2]string{{"decodeString", "function"}}
	if got := e.Exports["micromark-util-decode-string"]; !reflect.DeepEqual(got, want) {
		t.Errorf("the original exports %v, want %v (DecodeString here)", got, want)
	}
	for _, p := range e.DecodeString {
		if got := micromarkspec.Call(func() any { return DecodeString(p.Input) }); !micromarkspec.Same(got, p.Outcome) {
			t.Errorf("DecodeString(%q) = %v, want %v", p.Input, got, p.Outcome)
		}
	}

	if e.DecodeStringNames.Count != len(characterentities.Names) || len(e.DecodeStringNames.Exceptions) != 0 {
		t.Errorf("recorded %d names with exceptions %q, want %d and none", e.DecodeStringNames.Count,
			e.DecodeStringNames.Exceptions, len(characterentities.Names))
	}
	for _, name := range characterentities.Names {
		if got, want := DecodeString("&"+name+";"), characterentities.CharacterEntities[name]; got != want {
			t.Errorf("DecodeString(&%s;) = %+q, want %+q", name, got, want)
		}
	}

	if len(e.DecodeStringEscapes) != 128 {
		t.Fatalf("%d escapes recorded", len(e.DecodeStringEscapes))
	}
	for u, want := range e.DecodeStringEscapes {
		if got := DecodeString("\\" + string(rune(u))); got != want {
			t.Errorf("DecodeString(%+q) = %+q, want %+q", "\\"+string(rune(u)), got, want)
		}
	}

	if len(e.EntityPrograms) != len(c.EntityPrograms) {
		t.Fatalf("%d entity programs recorded, %d in the cases", len(e.EntityPrograms), len(c.EntityPrograms))
	}
	for i, p := range c.EntityPrograms {
		got := func() []micromarkspec.Outcome {
			table := characterentities.CharacterEntities
			type saved struct {
				had   bool
				value string
			}
			old := map[string]saved{}
			for k := range p.Set {
				v, had := table[k]
				old[k] = saved{had, v}
			}
			for _, k := range p.Delete {
				v, had := table[k]
				old[k] = saved{had, v}
			}
			defer func() {
				for k, s := range old {
					if s.had {
						table[k] = s.value
					} else {
						delete(table, k)
					}
				}
			}()
			for k, v := range p.Set {
				table[k] = v
			}
			for _, k := range p.Delete {
				delete(table, k)
			}
			var out []micromarkspec.Outcome
			for _, s := range p.Calls {
				out = append(out, micromarkspec.Call(func() any { return DecodeString(s) }))
			}
			return out
		}()
		if !reflect.DeepEqual(len(got), len(e.EntityPrograms[i])) {
			t.Fatalf("entity program %d: %d outcomes, want %d", i, len(got), len(e.EntityPrograms[i]))
		}
		for k := range got {
			if !micromarkspec.Same(got[k], e.EntityPrograms[i][k]) {
				t.Errorf("entity program %d: DecodeString(%q) = %v, want %v", i, p.Calls[k], got[k], e.EntityPrograms[i][k])
			}
		}
	}
	if len(characterentities.CharacterEntities) != len(characterentities.Names) {
		t.Errorf("the entity programs left %d entries, want %d", len(characterentities.CharacterEntities), len(characterentities.Names))
	}

	ran := micromarkspec.RunPrograms(t, e, c, map[string]micromarkspec.Func{
		"decodeString": func(t *testing.T, args []json.RawMessage) micromarkspec.Outcome {
			s := micromarkspec.String(t, args[0])
			return micromarkspec.Call(func() any { return DecodeString(s) })
		},
		"decodeNumericCharacterReference": func(t *testing.T, args []json.RawMessage) micromarkspec.Outcome {
			value, base := micromarkspec.String(t, args[0]), micromarkspec.Number(t, args[1])
			return micromarkspec.Call(func() any { return decodenumeric.DecodeNumericCharacterReference(value, base) })
		},
	})
	if ran != 16 {
		t.Errorf("ran %d programs, want 16", ran)
	}
}
