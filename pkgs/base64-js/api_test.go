package base64js

import (
	"bytes"
	"encoding/base64"
	"errors"
	"math/rand"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

// TestRoundTrip checks the port against Go's base64 on random bytes: for bytes, the original is standard base64.
func TestRoundTrip(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for n := 0; n < 300; n++ {
		b := make([]byte, n)
		r.Read(b)
		s := FromByteArray(b)
		if want := base64.StdEncoding.EncodeToString(b); s != want {
			t.Fatalf("FromByteArray(%d bytes) = %q, want %q", n, s, want)
		}
		if got := ToByteArray(s); !bytes.Equal(got, b) {
			t.Fatalf("ToByteArray(%q) = %v", s, got)
		}
		if ByteLength(s) != float64(n) {
			t.Fatalf("ByteLength(%q) = %v", s, ByteLength(s))
		}
		url := base64.URLEncoding.EncodeToString(b)
		if got := ToByteArray(url); !bytes.Equal(got, b) {
			t.Fatalf("URL-safe %q = %v", url, got)
		}
	}
}

func TestGoValues(t *testing.T) {
	if got := FromByteArray([]int{1024}); got != "undefinedA==" {
		t.Errorf("[]int{1024}: %q", got)
	}
	if got := FromByteArray([]any{int8(-1), uint16(300), 2.5}); got != "/ywC" {
		t.Errorf("mixed: %q", got)
	}
	if got := ToByteArray("\xff\xff\xff\xff"); !bytes.Equal(got, []byte{0, 0, 0}) {
		t.Errorf("invalid UTF-8: %v", got)
	}
}

func TestNotModelled(t *testing.T) {
	defer func() {
		r := recover()
		var e *Error
		if err, ok := r.(error); !ok || !errors.As(err, &e) {
			t.Fatalf("panicked with %v", r)
		}
	}()
	ToByteArray(jsvalue.NewObject("length", float64(1<<36), "indexOf", func() float64 { return -1 }))
}
