package nodebuf

import (
	"bytes"
	"math"
	"math/rand"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

// within runs f with a deadline of 2 seconds (it takes milliseconds), and fails the test at once when f does not
// return by then (a change that makes a loop endless).
func within(t *testing.T, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatalf("the test does not return within 2 s")
	}
}

func TestUnits(t *testing.T) {
	for _, c := range []struct {
		s     string
		units []uint16
	}{
		{"", []uint16{}},
		{"aé😀", []uint16{'a', 0xE9, 0xD83D, 0xDE00}},
		{"\xED\xA0\x80x", []uint16{0xD800, 'x'}},               // a lone high surrogate, as WTF-8
		{"\xED\xB0\x80", []uint16{0xDC00}},                     // a lone low surrogate
		{"\xED\xA0\x80\xED\xB0\x80", []uint16{0xD800, 0xDC00}}, // a pair split in WTF-8 reads as the pair's units
		{"\xFFa\xC3", []uint16{0xFFFD, 'a', 0xFFFD}},           // other invalid bytes are U+FFFD each
		{"\xED\xA0", []uint16{0xFFFD, 0xFFFD}},                 // a cut surrogate is two invalid bytes
	} {
		got := Units(c.s)
		if len(got) != len(c.units) {
			t.Errorf("Units(%q) = %x, want %x", c.s, got, c.units)
			continue
		}
		for i := range got {
			if got[i] != c.units[i] {
				t.Errorf("Units(%q) = %x, want %x", c.s, got, c.units)
				break
			}
		}
	}
	if got := FromUnits([]uint16{0xD83D, 0xDE00}); got != string(rune(0x1F600)) {
		t.Errorf("a surrogate pair is its character: %q", got)
	}
	// FromUnits joins pairs and writes lone surrogates as WTF-8; Units reads them back.
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 2000; i++ {
		u := make([]uint16, rng.Intn(8))
		for j := range u {
			switch rng.Intn(4) {
			case 0:
				u[j] = uint16(0xD800 + rng.Intn(0x800))
			case 1:
				u[j] = uint16(rng.Intn(0x80))
			default:
				u[j] = uint16(rng.Intn(0x10000))
			}
		}
		back := Units(FromUnits(u))
		if len(back) != len(u) {
			t.Fatalf("round trip of %x gave %x", u, back)
		}
		for j := range u {
			if back[j] != u[j] {
				t.Fatalf("round trip of %x gave %x", u, back)
			}
		}
	}
}

func TestGetEncodingOps(t *testing.T) {
	for name, want := range map[string]encoding{
		"utf8": encUTF8, "UTF8": encUTF8, "utf-8": encUTF8, "UTF-8": encUTF8, "ucs2": encUCS2, "Ucs-2": encUCS2,
		"utf16le": encUTF16LE, "UTF-16LE": encUTF16LE, "latin1": encLatin1, "BINARY": encLatin1, "ascii": encASCII,
		"AsCiI": encASCII, "base64": encBase64, "BASE64": encBase64, "base64url": encBase64URL, "hex": encHex, "HeX": encHex,
	} {
		if got, ok := getEncodingOps(name); !ok || got != want {
			t.Errorf("getEncodingOps(%q) = %v, %v", name, got, ok)
		}
	}
	for _, name := range []string{"", "utf", "utf16", "utf-16", "latin-1", "base-64", "hex ", "BİNARY", "Kex", "binary\x00"} {
		if _, ok := getEncodingOps(name); ok {
			t.Errorf("getEncodingOps(%q) found an encoding", name)
		}
	}
}

func TestFromStringOwnBuffer(t *testing.T) {
	b := FromString("abc", "latin1")
	if b.ByteOffset() != 0 || b.Buffer().ByteLength() != 3 || b.Kind() != jsvalue.Uint8Array {
		t.Errorf("FromString: offset %d, buffer %d", b.ByteOffset(), b.Buffer().ByteLength())
	}
	// a falsy encoding, or one that is no string, is utf8 (the @smithy ports never pass a falsy one)
	for _, enc := range []any{"", 0.0, false, nil, jsvalue.Undefined{}, 1.0, jsvalue.NewObject()} {
		if got := FromString("é", enc); got.Length() != 2 {
			t.Errorf("FromString with the encoding %#v: %d bytes", enc, got.Length())
		}
	}
	if e := FromString("", "utf8"); e.Length() != 0 {
		t.Errorf("empty string gave %d bytes", e.Length())
	}
	func() {
		defer func() {
			e, ok := recover().(*Error)
			if !ok || e.Code != "ERR_UNKNOWN_ENCODING" || e.Name != "TypeError" || e.Message != "Unknown encoding: x" {
				t.Errorf("unknown encoding: %#v", e)
			}
		}()
		FromString("", "x") // the encoding is checked before the string's length
	}()
}

func TestBase64DecodeLimit(t *testing.T) {
	units := Units("QUJDREVG")
	for limit := 0; limit <= 7; limit++ {
		got := base64Decode(units, limit)
		want := []byte("ABCDEF")[:min(limit, 6)]
		if !bytes.Equal(got, want) {
			t.Errorf("limit %d: %q, want %q", limit, got, want)
		}
	}
	// the slow path stops at the limit too
	if got := base64Decode(Units("Q U J D"), 2); !bytes.Equal(got, []byte("AB")) {
		t.Errorf("slow path with limit 2: %q", got)
	}
}

func TestDecodeUTF8(t *testing.T) {
	within(t, func() { decodeUTF8Fuzz(t) })
}

func decodeUTF8Fuzz(t *testing.T) {
	rng := rand.New(rand.NewSource(2))
	for i := 0; i < 20000; i++ {
		b := make([]byte, rng.Intn(10))
		for j := range b {
			b[j] = byte(rng.Intn(256))
		}
		out := DecodeUTF8(b)
		if !utf8.Valid(out) {
			t.Errorf("DecodeUTF8(%x) = %x is not valid UTF-8", b, out)
			return
		}
		if utf8.Valid(b) && !bytes.Equal(out, b) {
			t.Errorf("DecodeUTF8 of valid %x changed it to %x", b, out)
			return
		}
	}
}

func TestTextDecoderDecode(t *testing.T) {
	if got := TextDecoderDecode([]byte{0xEF, 0xBB, 0xBF, 0xEF, 0xBB, 0xBF}); got != string([]byte{0xEF, 0xBB, 0xBF}) {
		t.Errorf("one byte order mark is dropped: %q", got)
	}
	if got := TextDecoderDecode(jsvalue.NewArrayBuffer(nil)); got != "" {
		t.Errorf("an empty ArrayBuffer: %q", got)
	}
	for _, v := range []any{(*jsvalue.TypedArray)(nil), (*jsvalue.ArrayBuffer)(nil), (*jsvalue.DataView)(nil), nil, "x", 1.0,
		jsvalue.NewObject()} {
		func() {
			defer func() {
				if e, ok := recover().(*Error); !ok || e.Code != "ERR_INVALID_ARG_TYPE" {
					t.Errorf("TextDecoderDecode(%#v): %v", v, e)
				}
			}()
			TextDecoderDecode(v)
		}()
	}
}

func TestUint8View(t *testing.T) {
	buf := jsvalue.NewArrayBuffer([]byte{1, 2, 3, 4})
	n := 2.9
	v := Uint8View(buf, 1.5, &n)
	if v.ByteOffset() != 1 || v.Length() != 2 {
		t.Errorf("fractions are truncated: offset %d, length %d", v.ByteOffset(), v.Length())
	}
	inf, zero, fourAndAHalf := math.Inf(1), 0.0, 4.5
	for _, c := range []struct {
		off    float64
		length *float64
		msg    string
	}{
		{-1, nil, "Start offset -1 is outside the bounds of the buffer"},
		{5, nil, "Start offset 5 is outside the bounds of the buffer"},
		{math.Inf(-1), &inf, "Start offset -Infinity is outside the bounds of the buffer"},
		{0, &inf, "Invalid typed array length: Infinity"},
		{5.5, nil, "Start offset 5.5 is outside the bounds of the buffer"},
		{1e300, &zero, "Start offset 1e+300 is outside the bounds of the buffer"},
		{1, &fourAndAHalf, "Invalid typed array length: 4.5"},
	} {
		func() {
			defer func() {
				if e, ok := recover().(*jsvalue.RangeError); !ok || e.Message != c.msg {
					t.Errorf("Uint8View(%v): %v, want %q", c.off, e, c.msg)
				}
			}()
			Uint8View(buf, c.off, c.length)
		}()
	}
	// NaN is 0, as ToIndex takes it
	nan := math.NaN()
	if v := Uint8View(buf, nan, &nan); v.ByteOffset() != 0 || v.Length() != 0 {
		t.Errorf("NaN: offset %d, length %d", v.ByteOffset(), v.Length())
	}
	if v := Uint8View(buf, nan, nil); v.ByteOffset() != 0 || v.Length() != 4 {
		t.Errorf("a NaN offset and no length: offset %d, length %d", v.ByteOffset(), v.Length())
	}
	// FromArrayBuffer views the buffer's own bytes
	b := FromArrayBuffer(buf, 1.0, 2.0)
	buf.Bytes()[1] = 99
	if b.At(0) != 99.0 {
		t.Errorf("FromArrayBuffer does not share the bytes: %v", b.At(0))
	}
}

// What the views and the decoder take at their edges (Node v25.9.0): a view that starts at the buffer's end is empty,
// a length left out views the rest, a negative length is refused, and a TextDecoder reads an ArrayBuffer's bytes.
func TestViewEdges(t *testing.T) {
	buf := jsvalue.NewArrayBuffer([]byte{1, 2, 3, 4})
	if v := Uint8View(buf, 4, nil); v.ByteOffset() != 4 || v.Length() != 0 {
		t.Errorf("a view at the end: offset %d, length %d", v.ByteOffset(), v.Length())
	}
	minusOneAndAHalf, minusHalf := -1.5, -0.5
	func() {
		defer func() {
			if e, ok := recover().(*jsvalue.RangeError); !ok || e.Message != "Invalid typed array length: -1.5" {
				t.Errorf("a negative length is named as it was given: %v", e)
			}
		}()
		Uint8View(buf, 0, &minusOneAndAHalf)
	}()
	if v := Uint8View(buf, 1, &minusHalf); v.ByteOffset() != 1 || v.Length() != 0 {
		t.Errorf("the length -0.5 is 0: offset %d, length %d", v.ByteOffset(), v.Length())
	}
	for _, c := range []struct {
		offset, length any
		want           []byte
	}{
		{1.0, jsvalue.Undefined{}, []byte{2, 3, 4}},
		{4.0, jsvalue.Undefined{}, []byte{}},
		{jsvalue.Undefined{}, 2.0, []byte{1, 2}},
		{jsvalue.Undefined{}, jsvalue.Undefined{}, []byte{1, 2, 3, 4}},
		{1.0, -3.0, []byte{}},
		{"1", "2", []byte{2, 3}},
	} {
		v := FromArrayBuffer(buf, c.offset, c.length)
		if got := v.Buffer().Bytes()[v.ByteOffset() : v.ByteOffset()+v.ByteLength()]; !bytes.Equal(got, c.want) || v.Buffer() != buf {
			t.Errorf("FromArrayBuffer(%v, %v) = %v, want %v", c.offset, c.length, got, c.want)
		}
	}
	if got := TextDecoderDecode(jsvalue.NewArrayBuffer([]byte{0x61, 0xC3, 0xA9})); got != "aé" {
		t.Errorf("an ArrayBuffer's bytes: %q", got)
	}
	if got := TextDecoderDecode([]byte(nil)); got != "" {
		t.Errorf("a nil []byte is an empty Uint8Array: %q", got)
	}
	// bytes that are no UTF-8 and no surrogate's generalized UTF-8 are U+FFFD each, whatever follows ED
	for _, s := range []string{"\xED\xC0\x80", "\xED\xA0\xC0", "\xED\xBF\x7F"} {
		if got := Units(s); len(got) != 3 || got[0] != 0xFFFD || got[1] != 0xFFFD || (got[2] != 0xFFFD && got[2] != 0x7F) {
			t.Errorf("Units(%q) = %x", s, got)
		}
	}
}
