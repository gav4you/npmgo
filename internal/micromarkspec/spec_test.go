package micromarkspec_test

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/gav4you/npmgo/internal/micromarkspec"
	classifycharacter "github.com/gav4you/npmgo/pkgs/micromark-util-classify-character"
	decodenumeric "github.com/gav4you/npmgo/pkgs/micromark-util-decode-numeric-character-reference"
	decodestring "github.com/gav4you/npmgo/pkgs/micromark-util-decode-string"
	normalizeidentifier "github.com/gav4you/npmgo/pkgs/micromark-util-normalize-identifier"
	sanitizeuri "github.com/gav4you/npmgo/pkgs/micromark-util-sanitize-uri"
)

// TestEveryProgram runs every program of the cases' "assigned" with all the ports at once. RunPrograms leaves out a
// program that calls a function it was not given, so each package's own test runs the programs of its functions and
// counts them; a program that called functions of two packages no test of which has both would be run by none of
// them, and would be recorded without being checked. Here no program is left out.
func TestEveryProgram(t *testing.T) {
	e, c := micromarkspec.Load(t)
	str := func(f func(string) string) micromarkspec.Func {
		return func(t *testing.T, args []json.RawMessage) micromarkspec.Outcome {
			s := micromarkspec.String(t, args[0])
			return micromarkspec.Call(func() any { return f(s) })
		}
	}
	ran := micromarkspec.RunPrograms(t, e, c, map[string]micromarkspec.Func{
		"normalizeIdentifier": str(normalizeidentifier.NormalizeIdentifier),
		"decodeString":        str(decodestring.DecodeString),
		"normalizeUri":        str(sanitizeuri.NormalizeUri),
		"sanitizeUri":         str(func(s string) string { return sanitizeuri.SanitizeUri(s, nil) }),
		"decodeNumericCharacterReference": func(t *testing.T, args []json.RawMessage) micromarkspec.Outcome {
			value, base := micromarkspec.String(t, args[0]), micromarkspec.Number(t, args[1])
			return micromarkspec.Call(func() any { return decodenumeric.DecodeNumericCharacterReference(value, base) })
		},
		"classifyCharacter": func(t *testing.T, args []json.RawMessage) micromarkspec.Outcome {
			code := micromarkspec.Code(t, args[0])
			return micromarkspec.Call(func() any {
				if group, ok := classifycharacter.ClassifyCharacter(code); ok {
					return group
				}
				return nil // undefined
			})
		},
	})
	if ran != len(c.Assigned) || ran == 0 {
		t.Errorf("ran %d of the %d programs", ran, len(c.Assigned))
	}
}

// TestNumber checks the reading of the cases' value specs.
func TestNumber(t *testing.T) {
	for raw, want := range map[string]float64{
		`65`:                              65,
		`-5`:                              -5,
		`0.5`:                             0.5,
		`4294967312`:                      4294967312,
		`{"$": "num", "v": "Infinity"}`:   math.Inf(1),
		`{"$": "num", "v": "-Infinity"}`:  math.Inf(-1),
		`{"$": "num", "v": "-0"}`:         math.Copysign(0, -1),
		`{"$": "num", "v": "1.5e300"}`:    1.5e300,
		`{"$": "num", "v": "4294967329"}`: 4294967329,
	} {
		if got := micromarkspec.Number(t, json.RawMessage(raw)); got != want || math.Signbit(got) != math.Signbit(want) {
			t.Errorf("Number(%s) = %v, want %v", raw, got, want)
		}
	}
	if got := micromarkspec.Number(t, json.RawMessage(`{"$": "num", "v": "NaN"}`)); !math.IsNaN(got) {
		t.Errorf("Number(NaN) = %v", got)
	}
	if got := micromarkspec.Code(t, json.RawMessage(`null`)); !got.IsNull() {
		t.Errorf("Code(null) = %v", got)
	}
	if got := micromarkspec.Code(t, json.RawMessage(`0`)); got.IsNull() || got.Value() != 0 {
		t.Errorf("Code(0) = %v", got)
	}
}
