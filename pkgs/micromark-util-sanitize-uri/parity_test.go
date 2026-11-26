package micromarkutilsanitizeuri

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/gav4you/npmgo/internal/micromarkspec"
)

// TestParity checks NormalizeUri and SanitizeUri against the recording of parity/oracle_micromark_util.cjs: the
// original module's exports; normalizeUri and sanitizeUri of the cases' strings and of 3,000 seeded pseudo-random
// ones, sanitizeUri without a protocol and with a protocol whose test records its argument and answers true, or false
// (the result and the calls of test); null and undefined; and the cases' programs that assign to
// micromark-util-symbol's codes.
func TestParity(t *testing.T) {
	e, c := micromarkspec.Load(t)
	e.CheckVersion(t, "micromark-util-sanitize-uri", "2.0.1")
	want := [][2]string{{"normalizeUri", "function"}, {"sanitizeUri", "function"}}
	if got := e.Exports["micromark-util-sanitize-uri"]; !reflect.DeepEqual(got, want) {
		t.Errorf("the original exports %v, want %v (NormalizeUri and SanitizeUri here)", got, want)
	}

	type withProtocol struct {
		outcome micromarkspec.Outcome
		calls   []string
	}
	decode := func(raw json.RawMessage) withProtocol {
		var parts [2]json.RawMessage
		var w withProtocol
		if json.Unmarshal(raw, &parts) != nil || json.Unmarshal(parts[0], &w.outcome) != nil || json.Unmarshal(parts[1], &w.calls) != nil {
			t.Fatalf("bad entry %s", raw)
		}
		return w
	}
	for _, entry := range e.Uri {
		input := micromarkspec.String(t, entry[0])
		var normalized, sanitized micromarkspec.Outcome
		if json.Unmarshal(entry[1], &normalized) != nil || json.Unmarshal(entry[2], &sanitized) != nil {
			t.Fatalf("bad entry %s", entry)
		}
		if got := micromarkspec.Call(func() any { return NormalizeUri(input) }); !micromarkspec.Same(got, normalized) {
			t.Errorf("NormalizeUri(%q) = %v, want %v", input, got, normalized)
		}
		if got := micromarkspec.Call(func() any { return SanitizeUri(input, nil) }); !micromarkspec.Same(got, sanitized) {
			t.Errorf("SanitizeUri(%q, nil) = %v, want %v", input, got, sanitized)
		}
		for k, answer := range []bool{true, false} {
			want := decode(entry[3+k])
			var calls []string
			protocol := func(s string) bool {
				calls = append(calls, s)
				return answer
			}
			got := micromarkspec.Call(func() any { return SanitizeUri(input, protocol) })
			if !micromarkspec.Same(got, want.outcome) || len(calls) != len(want.calls) || (len(calls) > 0 && !reflect.DeepEqual(calls, want.calls)) {
				t.Errorf("SanitizeUri(%q) with a protocol answering %v = %v calling it with %q, want %v calling it with %q",
					input, answer, got, calls, want.outcome, want.calls)
			}
		}
	}
	if len(e.Uri) < 3000 {
		t.Errorf("%d strings recorded", len(e.Uri))
	}

	// sanitizeUri(null), sanitizeUri(undefined) and sanitizeUri(null, protocol): "" here, and the protocol is not called.
	if len(e.UriNullish) != 3 {
		t.Fatalf("%d nullish outcomes recorded", len(e.UriNullish))
	}
	for i, protocol := range []func(string) bool{nil, nil, func(string) bool { t.Error("the protocol was called"); return true }} {
		if got := micromarkspec.Call(func() any { return SanitizeUri("", protocol) }); !micromarkspec.Same(got, e.UriNullish[i]) {
			t.Errorf("nullish %d: %v, want %v", i, got, e.UriNullish[i])
		}
	}

	ran := micromarkspec.RunPrograms(t, e, c, map[string]micromarkspec.Func{
		"normalizeUri": func(t *testing.T, args []json.RawMessage) micromarkspec.Outcome {
			s := micromarkspec.String(t, args[0])
			return micromarkspec.Call(func() any { return NormalizeUri(s) })
		},
		"sanitizeUri": func(t *testing.T, args []json.RawMessage) micromarkspec.Outcome {
			s := micromarkspec.String(t, args[0])
			return micromarkspec.Call(func() any { return SanitizeUri(s, nil) })
		},
	})
	if ran != 3 {
		t.Errorf("ran %d programs, want 3", ran)
	}
}
