package basex

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// TestNotModelled checks that an alphabet with a charAt of its own panics with an Error that says so.
func TestNotModelled(t *testing.T) {
	defer func() {
		if e, ok := recover().(*Error); !ok || e.Message != "base-x: a charAt method of the alphabet's own is not modelled" {
			t.Errorf("got %v", e)
		}
	}()
	Base(jsvalue.NewObject("length", 2.0, "charAt", jsfunc.New("charAt", 1, nil)))
}

// TestCodec checks a codec of a Go caller: the bytes of a Go []any array.
func TestCodec(t *testing.T) {
	c := Base("01")
	if got := c.Encode([]any{1, 0.0, 2}); got != "10000000000000010" {
		t.Errorf("[1 0 2]: %q", got)
	}
	if got := c.Decode("10000000000000010"); len(got) != 3 || got[0] != 1 || got[1] != 0 || got[2] != 2 {
		t.Errorf("decode: %v", got)
	}
}
