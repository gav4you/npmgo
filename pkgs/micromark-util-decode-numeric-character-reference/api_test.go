package micromarkutildecodenumericcharacterreference

import (
	"errors"
	"testing"
)

// TestRangeError checks that the panic for a value with no digit of base is a *RangeError that callers can name.
func TestRangeError(t *testing.T) {
	for _, c := range []struct {
		value string
		base  float64
	}{{"", 10}, {"x41", 16}, {"41", 37}, {"\xff", 10}} {
		func() {
			defer func() {
				err, _ := recover().(error)
				var rangeError *RangeError
				if !errors.As(err, &rangeError) || rangeError.Message != "Invalid code point NaN" {
					t.Errorf("DecodeNumericCharacterReference(%q, %v) panicked with %v, want the RangeError Invalid code point NaN",
						c.value, c.base, err)
				}
			}()
			DecodeNumericCharacterReference(c.value, c.base)
			t.Errorf("DecodeNumericCharacterReference(%q, %v) returned", c.value, c.base)
		}()
	}
}
