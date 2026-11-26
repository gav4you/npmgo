package micromarkutilencode

import "testing"

// TestInvalidUTF8 checks that bytes that are not valid UTF-8 are kept, and the four characters around them encoded.
func TestInvalidUTF8(t *testing.T) {
	for in, want := range map[string]string{
		"\xff&\xfe":      "\xff&amp;\xfe",
		"<\xed\xa0\x80>": "&lt;\xed\xa0\x80&gt;",
		"\xc3\"":         "\xc3&quot;",
	} {
		if got := Encode(in); got != want {
			t.Errorf("Encode(%+q) = %+q, want %+q", in, got, want)
		}
	}
}
