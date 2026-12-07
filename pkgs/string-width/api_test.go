package stringwidth

import (
	"sync"
	"testing"
)

func TestGoValues(t *testing.T) {
	for _, c := range []struct {
		in   any
		want float64
	}{
		{"\xffa", 2},        // an invalid byte is U+FFFD, 1 wide, as a lone surrogate is
		{"\x1b[31m\xff", 1}, // stripped first
		{"\U0001F468\u200d\U0001F469\u200d\U0001F467", 2}, // one emoji sequence, two spaces
		{"\U0001F468\u200d\U0001F469", 5},                 // two emoji (2 + 2) and the joiner (1)
		{[]byte("abc"), 0},
		{"\u0300", 0},
	} {
		if got := StringWidth(c.in); got != c.want {
			t.Errorf("StringWidth(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

// TestConcurrent measures from several goroutines (run with -race): the emoji expression is compiled once.
func TestConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if StringWidth("a😀一") != 5 {
				t.Error("width")
			}
		}()
	}
	wg.Wait()
}
