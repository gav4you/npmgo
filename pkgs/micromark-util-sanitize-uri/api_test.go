package micromarkutilsanitizeuri

import (
	"reflect"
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

// TestProtocols checks the protocol func. A *regexp.Regexp's MatchString, with the letters written in both cases and
// with Go's (?i): the two answer the same, because the protocol is given ASCII text only (NormalizeUri has
// percent-encoded every other character, so the long s of "httpſ:", which Go's (?i) folds with s and JavaScript's i
// flag without the u flag does not, reaches it as %C5%BF; the parity test records the same of the original). And a
// func that keeps state as a RegExp with the g flag keeps lastIndex (each call of test starts where the last match
// ended, and a failed one starts over), which SanitizeUri calls once per URL that has a protocol.
func TestProtocols(t *testing.T) {
	for name, href := range map[string]func(string) bool{
		"the letters in both cases": regexp.MustCompile(`^(?:[Hh][Tt][Tt][Pp][Ss]?|[Ii][Rr][Cc][Ss]?|[Mm][Aa][Ii][Ll][Tt][Oo]|[Xx][Mm][Pp][Pp])$`).MatchString,
		"(?i)":                      regexp.MustCompile(`(?i)^(?:https?|ircs?|mailto|xmpp)$`).MatchString,
	} {
		for in, want := range map[string]string{
			"http://a":            "http://a",
			"HTTPS://a":           "HTTPS://a",
			"javascript:alert(1)": "",
			"httpſ://a":           "", // the protocol is given "http%C5%BF"
			"mailto:a@b":          "mailto:a@b",
			"./javascript:x":      "./javascript:x",
			"a b:c":               "",
		} {
			if got := SanitizeUri(in, href); got != want {
				t.Errorf("SanitizeUri(%q) with %s = %q, want %q", in, name, got, want)
			}
		}
	}

	// What the protocol is given: the encoded value before its first colon, and nothing when a "/" comes first.
	var given []string
	record := func(s string) bool {
		given = append(given, s)
		return false
	}
	for _, in := range []string{"httpſ://a", "a&b:c", "é:x", "%41:x", "a/b:c"} {
		SanitizeUri(in, record)
	}
	if want := []string{"http%C5%BF", "a&amp;b", "%C3%A9", "%41"}; !reflect.DeepEqual(given, want) {
		t.Errorf("the protocol was given %q, want %q", given, want)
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
