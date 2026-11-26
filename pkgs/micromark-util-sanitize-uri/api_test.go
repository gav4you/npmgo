package micromarkutilsanitizeuri

import (
	"regexp"
	"testing"
)

// TestInvalidUTF8 checks strings no JavaScript string can be: each byte that is not part of valid UTF-8 is one unit,
// U+FFFD, encoded as %EF%BF%BD (a surrogate written in UTF-8, three such bytes, gives three).
func TestInvalidUTF8(t *testing.T) {
	for in, want := range map[string]string{
		"a\xffb":       "a%EF%BF%BDb",
		"\xff":         "%EF%BF%BD",
		"ß\xff":        "%C3%9F%EF%BF%BD",
		"\xed\xa0\x80": "%EF%BF%BD%EF%BF%BD%EF%BF%BD",
		"%\xffab":      "%25%EF%BF%BDab",
		"%a\xff":       "%25a%EF%BF%BD",
		"😀\xff😀":       "%F0%9F%98%80%EF%BF%BD%F0%9F%98%80",
	} {
		if got := NormalizeUri(in); got != want {
			t.Errorf("NormalizeUri(%+q) = %q, want %q", in, got, want)
		}
	}
}

// TestProtocols checks the protocol func: a *regexp.Regexp's MatchString, and a func that keeps state as a RegExp with
// the g flag keeps lastIndex (each call of test starts where the last match ended, and a failed one starts over), which
// SanitizeUri calls once per URL that has a protocol.
func TestProtocols(t *testing.T) {
	href := regexp.MustCompile(`^(?:[Hh][Tt][Tt][Pp][Ss]?|[Ii][Rr][Cc][Ss]?|[Mm][Aa][Ii][Ll][Tt][Oo]|[Xx][Mm][Pp][Pp])$`).MatchString
	for in, want := range map[string]string{
		"http://a":            "http://a",
		"HTTPS://a":           "HTTPS://a",
		"javascript:alert(1)": "",
		"httpſ://a":           "", // JavaScript's /^https?$/i does not fold ſ with s
		"mailto:a@b":          "mailto:a@b",
		"./javascript:x":      "./javascript:x",
		"a b:c":               "",
	} {
		if got := SanitizeUri(in, href); got != want {
			t.Errorf("SanitizeUri(%q, href) = %q, want %q", in, got, want)
		}
	}

	// /a/g.test(s) from lastIndex: "a" then "a" again from index 1 of "a" fails (and resets), then succeeds.
	lastIndex, calls := 0, 0
	global := func(s string) bool {
		calls++
		for i := lastIndex; i < len(s); i++ {
			if s[i] == 'a' {
				lastIndex = i + 1
				return true
			}
		}
		lastIndex = 0
		return false
	}
	var got []string
	for range 3 {
		got = append(got, SanitizeUri("a:x", global))
	}
	if want := []string{"a:x", "", "a:x"}; calls != 3 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Errorf("a stateful protocol: %q after %d calls, want %q after 3", got, calls, want)
	}

	if got := SanitizeUri("javascript:x", nil); got != "javascript:x" {
		t.Errorf("SanitizeUri with no protocol = %q", got)
	}
}
