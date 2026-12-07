package punycode

import "testing"

func TestGoValues(t *testing.T) {
	if got := Ucs2Encode(Ucs2Decode("a😀")); got != "a😀" {
		t.Errorf("round trip: %q", got)
	}
	if got := Ucs2Encode([]float64{0xD83D, 0xDE00}); got != "😀" {
		t.Errorf("a pair of surrogates: %q", got)
	}
	if got := Ucs2Encode([]float64{0xD83D}); got != "\uFFFD" {
		t.Errorf("a lone surrogate: %q", got)
	}
	if got := Ucs2Decode("a\xffb"); len(got) != 3 || got[1] != 0xFFFD {
		t.Errorf("invalid UTF-8: %v", got)
	}
	if got := ToASCII("bücher.de"); got != "xn--bcher-kva.de" || ToUnicode(got) != "bücher.de" {
		t.Errorf("toASCII %q", got)
	}
}
