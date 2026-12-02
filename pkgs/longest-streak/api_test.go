package longeststreak

import (
	"errors"
	"math/big"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/micromarkspec"
)

func TestGoValues(t *testing.T) {
	for _, c := range []struct {
		value, substring any
		want             float64
	}{
		{"`a``b```", "`", 3},
		{5, "5", 1},
		{int8(55), "5", 2},
		{[]any{"a", "a"}, "a", 1},
		{[]byte{1, 1}, "1", 1},
		{nil, "l", 2},
		{(*jsvalue.Object)(nil), "l", 2},
		{big.NewInt(77), "7", 2},
		{"\xff\xffa", "�", 2},
		{"a😀😀", "😀", 2},
	} {
		if got := LongestStreak(c.value, c.substring); got != c.want {
			t.Errorf("LongestStreak(%#v, %#v) = %v, want %v", c.value, c.substring, got, c.want)
		}
	}
}

func TestErrors(t *testing.T) {
	for _, c := range []struct {
		value, substring any
		message          string
	}{
		{"a", 1, "Expected substring"},
		{"a", jsvalue.NewSymbol("s"), "Cannot convert a Symbol value to a string"},
		{"a", Undefined{}, "Expected substring"},
	} {
		func() {
			defer func() {
				r := recover()
				var typeError *TypeError
				if err, ok := r.(error); !ok || !errors.As(err, &typeError) || typeError.Message != c.message {
					t.Errorf("LongestStreak(%#v, %#v) panicked with %v, want %q", c.value, c.substring, r, c.message)
				}
			}()
			LongestStreak(c.value, c.substring)
		}()
	}
}

// TestNeverReturns checks that an empty substring, which the original finds at the same index for ever, never returns
// (each call in a child process).
func TestNeverReturns(t *testing.T) {
	micromarkspec.NeverReturns(t, map[string]func(){
		"empty substring":           func() { LongestStreak("abc", "") },
		"empty value and substring": func() { LongestStreak("", "") },
	})
}
