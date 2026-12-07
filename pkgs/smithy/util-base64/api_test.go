package utilbase64_test

import (
	"bytes"
	"encoding/base64"
	"math/rand"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
	utilbase64 "github.com/gav4you/npmgo/pkgs/smithy/util-base64"
	"github.com/gav4you/npmgo/pkgs/smithy/util-base64/browser"
)

func bytesOf(a *jsvalue.TypedArray) []byte {
	return a.Buffer().Bytes()[a.ByteOffset() : a.ByteOffset()+a.ByteLength()]
}

// Both builds agree with encoding/base64 on bytes and on valid base64, whatever the length.
func TestRoundTrip(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	for i := 0; i < 3000; i++ {
		b := make([]byte, rng.Intn(40))
		rng.Read(b)
		want := base64.StdEncoding.EncodeToString(b)
		for name, to := range map[string]func(any) string{"node": utilbase64.ToBase64, "browser": browser.ToBase64} {
			if got := to(b); got != want {
				t.Fatalf("%s ToBase64(%x) = %q, want %q", name, b, got, want)
			}
		}
		for name, from := range map[string]func(any) *jsvalue.TypedArray{"node": utilbase64.FromBase64, "browser": browser.FromBase64} {
			if got := bytesOf(from(want)); !bytes.Equal(got, b) {
				t.Fatalf("%s FromBase64(%q) = %x, want %x", name, want, got, b)
			}
		}
	}
}

// A long string goes through Node's own-buffer path (4,096 units and more) the same way.
func TestLong(t *testing.T) {
	b := bytes.Repeat([]byte{1, 2, 3, 250}, 3000)
	s := base64.StdEncoding.EncodeToString(b)
	if got := bytesOf(utilbase64.FromBase64(s)); !bytes.Equal(got, b) {
		t.Errorf("a long string decodes to %d bytes", len(got))
	}
}

// The browser build reads any array-like value; the Node build takes views only.
func TestArrayLike(t *testing.T) {
	if got := browser.ToBase64([]any{1, 2, 3}); got != "AQID" {
		t.Errorf("browser ToBase64 of a Go slice: %q", got)
	}
	defer func() {
		if e, ok := recover().(*jsvalue.Error); !ok || e.Message != "@smithy/util-base64: toBase64 encoder function only accepts string | Uint8Array." {
			t.Errorf("Node ToBase64 of a Go slice: %v", e)
		}
	}()
	utilbase64.ToBase64([]any{1, 2, 3})
}
