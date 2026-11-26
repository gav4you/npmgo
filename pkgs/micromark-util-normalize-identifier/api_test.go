package micromarkutilnormalizeidentifier

import "testing"

// TestInvalidUTF8 checks that bytes that are not valid UTF-8 are kept as they are, and the rest is normalized around
// them.
func TestInvalidUTF8(t *testing.T) {
	for in, want := range map[string]string{
		"a\xffb":       "A\xffB",
		"\xff":         "\xff",
		"ß\xff":        "SS\xff",
		" \xff ":       "\xff",
		"\xed\xa0\x80": "\xed\xa0\x80",
		"a \t\xff\nb":  "A \xff B",
	} {
		if got := NormalizeIdentifier(in); got != want {
			t.Errorf("NormalizeIdentifier(%+q) = %+q, want %+q", in, got, want)
		}
	}
}
