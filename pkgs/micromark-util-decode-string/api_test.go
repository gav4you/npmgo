package micromarkutildecodestring

import (
	"errors"
	"testing"

	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// TestInvalidUTF8 checks that bytes that are not valid UTF-8 are kept, around and between what is decoded.
func TestInvalidUTF8(t *testing.T) {
	for in, want := range map[string]string{
		"a\xffb&amp;":     "a\xffb&",
		"\xff&#65;\xfe":   "\xffA\xfe",
		"\\\xff":          "\\\xff",
		"&\xffamp;":       "&\xffamp;",
		"\xed\xa0\x80\\!": "\xed\xa0\x80!",
	} {
		if got := DecodeString(in); got != want {
			t.Errorf("DecodeString(%+q) = %+q, want %+q", in, got, want)
		}
	}
}

// TestRangeError checks that the panic of a reference read as numeric with no digits (codes.numberSign assigned to
// "a", as the parity programs do) is a *RangeError that callers can name.
func TestRangeError(t *testing.T) {
	old := symbol.Codes.NumberSign
	symbol.Codes.NumberSign = micromarkutiltypes.Num('a')
	defer func() {
		symbol.Codes.NumberSign = old
		err, _ := recover().(error)
		var rangeError *RangeError
		if !errors.As(err, &rangeError) || rangeError.Message != "Invalid code point NaN" {
			t.Errorf("panicked with %v, want the RangeError Invalid code point NaN", err)
		}
	}()
	DecodeString("&amp;")
	t.Error("DecodeString returned")
}
