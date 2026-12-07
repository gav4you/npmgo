package utilutf8_test

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
	utilutf8 "github.com/gav4you/npmgo/pkgs/smithy/util-utf8"
	"github.com/gav4you/npmgo/pkgs/smithy/util-utf8/browser"
)

// A []byte is a Uint8Array over its own bytes: ToUint8Array views them, so a change shows through.
func TestBytesShareMemory(t *testing.T) {
	for _, f := range []func(any) *jsvalue.TypedArray{utilutf8.ToUint8Array, browser.ToUint8Array} {
		b := []byte("abc")
		v := f(b)
		b[1] = 'X'
		if v.At(1) != float64('X') || v.Length() != 3 {
			t.Errorf("ToUint8Array does not view the []byte")
		}
	}
}

// Both builds decode a lone surrogate as U+FFFD and give back strings unchanged.
func TestBuilds(t *testing.T) {
	lone := "a\xED\xA0\x80"
	for name, f := range map[string]func(any) *jsvalue.TypedArray{"node": utilutf8.FromUtf8, "browser": browser.FromUtf8} {
		v := f(lone)
		if v.Length() != 4 || v.At(1) != float64(0xEF) {
			t.Errorf("%s: FromUtf8 of a lone surrogate: %d bytes", name, v.Length())
		}
	}
	if utilutf8.ToUtf8(lone) != lone || browser.ToUtf8(lone) != lone {
		t.Errorf("ToUtf8 of a string returns it")
	}
	bom := []byte{0xEF, 0xBB, 0xBF, 'a'}
	if utilutf8.ToUtf8(bom) != "\xEF\xBB\xBFa" || browser.ToUtf8(bom) != "a" {
		t.Errorf("only the browser build drops a byte order mark")
	}
}

func TestFromUtf8Panics(t *testing.T) {
	defer func() {
		if e, ok := recover().(*jsvalue.TypeError); !ok || e.Message != `The "input" argument must be of type string. Received type number (5)` {
			t.Errorf("FromUtf8(5): %v", e)
		}
	}()
	utilutf8.FromUtf8(5)
}
