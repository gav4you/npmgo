package encodeurl

import "testing"

// TestInvalidUTF8 checks that each byte that is not part of valid UTF-8 is encoded as U+FFFD, as the original encodes
// a lone surrogate.
func TestInvalidUTF8(t *testing.T) {
	if got := EncodeUrl("/a\xffb\xed\xa0\x80"); got != "/a%EF%BF%BDb%EF%BF%BD%EF%BF%BD%EF%BF%BD" {
		t.Errorf("got %q", got)
	}
	if got := EncodeUrl(42); got != "42" {
		t.Errorf("number: %q", got)
	}
}
