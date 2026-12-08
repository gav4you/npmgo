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

// TestCustomCharCodeAt reads codes from an object's own charCodeAt: the key "length" of revLookup is the array's
// length, 123 (one past 'z').
func TestCustomCharCodeAt(t *testing.T) {
	b64 := jsvalue.NewObject("length", 4.0, "indexOf", func(any) float64 { return -1 },
		"charCodeAt", func(any) string { return "length" })
	if got := ToByteArray(b64); !bytes.Equal(got, []byte{239, 190, 251}) {
		t.Errorf("got %v", got)
	}
	b64 = jsvalue.NewObject("length", 4.0, "indexOf", func(any) float64 { return -1 },
		"charCodeAt", func(i float64) float64 { return 66 + i }) // "BCDE"
	if got, want := ToByteArray(b64), []byte{0x04, 0x20, 0xc4}; !bytes.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// TestLengths gives lengths that are no numbers and indices that are no integers, which JavaScript's operators take
// as they are: a string length is concatenated with the placeholders ("8" + 0 is "80"), and the RangeError names the
// length before it is made an integer.
func TestLengths(t *testing.T) {
	b64 := jsvalue.NewObject("length", "8", "indexOf", func(any) float64 { return -1 })
	if got := ByteLength(b64); got != 60 {
		t.Errorf("ByteLength of a string length: %v", got)
	}
	b64 = jsvalue.NewObject("length", 4.0, "indexOf", func(any) float64 { return -6.5 })
	defer func() {
		r := recover()
		var e *RangeError
		if err, ok := r.(error); !ok || !errors.As(err, &e) || e.Message != "Invalid typed array length: -6.5" {
			t.Fatalf("panicked with %v", r)
		}
	}()
	ToByteArray(b64)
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

// TestWritesPastTheEnd gives an index of the first placeholder that is no integer, from an own indexOf: 4.5 makes
// 3.5 placeholders and a byteLength of 2.5, so the array has 2 bytes, while the loop, whose bound is 0.5, takes one
// turn and writes 3. The third write is past the end and does nothing, as a write past the end of a typed array does.
func TestWritesPastTheEnd(t *testing.T) {
	b64 := jsvalue.NewObject("length", 16.0, "indexOf", func(any) float64 { return 4.5 },
		"charCodeAt", func(i float64) float64 { return 65 + i }) // "ABCD": 0, 1, 2, 3
	if got := ByteLength(b64); got != 2.5 {
		t.Errorf("ByteLength = %v, want 2.5", got)
	}
	if got, want := ToByteArray(b64), []byte{0x00, 0x10}; !bytes.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	// 8.5: 3.5 placeholders, 5.5 bytes (5), two turns (6 writes)
	b64.Set("indexOf", func(any) float64 { return 8.5 })
	if got, want := ToByteArray(b64), []byte{0x00, 0x10, 0x83, 0x10, 0x51}; !bytes.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// TestCodesThatAreNoNumbers gives codes that an own charCodeAt returns and a string's never is: revLookup is read
// with each as a property key. A symbol is no key of it; a boolean's string is none either; an array's string and a
// string that spell an index are that index.
func TestCodesThatAreNoNumbers(t *testing.T) {
	for _, c := range []struct {
		code any
		want []byte
	}{
		{jsvalue.NewSymbol("c"), []byte{0, 0, 0}},
		{true, []byte{0, 0, 0}},
		{nil, []byte{0, 0, 0}},
		{jsvalue.NewArray(66.0), []byte{0x04, 0x10, 0x41}}, // "66" is B, 1
		{"66", []byte{0x04, 0x10, 0x41}},
		{jsvalue.NewArray(66.0, 67.0), []byte{0, 0, 0}}, // "66,67"
		{jsvalue.NewObject(), []byte{0, 0, 0}},          // "[object Object]"
	} {
		b64 := jsvalue.NewObject("length", 4.0, "indexOf", func(any) float64 { return -1 },
			"charCodeAt", func(any) any { return c.code })
		if got := ToByteArray(b64); !bytes.Equal(got, c.want) {
			t.Errorf("codes %v: got %v, want %v", c.code, got, c.want)
		}
	}
}
