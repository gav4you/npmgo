package uint8arrayextras

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
	spec "github.com/gav4you/npmgo/internal/smallutils3spec"
)

// TestParityExports checks the recording of the module's exports (an ES module: its require is its import).
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	want := []any{[]any{"(module)", "object"}}
	for _, f := range []struct {
		name   string
		length float64
	}{{"areUint8ArraysEqual", 2}, {"assertUint8Array", 1}, {"assertUint8ArrayOrArrayBuffer", 1}, {"base64ToString", 1},
		{"base64ToUint8Array", 1}, {"compareUint8Arrays", 2}, {"concatUint8Arrays", 2}, {"getUintBE", 1},
		{"hexToUint8Array", 1}, {"includes", 2}, {"indexOf", 2}, {"isUint8Array", 1}, {"stringToBase64", 1},
		{"stringToUint8Array", 1}, {"toUint8Array", 1}, {"uint8ArrayToBase64", 1}, {"uint8ArrayToHex", 1},
		{"uint8ArrayToString", 1}} {
		want = append(want, []any{f.name, "function", f.length, f.name})
	}
	for _, k := range []string{"uint8array-extras", "uint8array-extras (import)"} {
		if !spec.Same(want, e.Exports[k]) {
			t.Errorf("%s: recorded %s", k, e.Exports[k])
		}
	}
}

// own describes atob's DOMException as the oracle describes an error: its name and message.
func own(r any) []any {
	if d, ok := r.(*DOMException); ok {
		return []any{d.Name, d.Message}
	}
	return nil
}

// TestParityCalls runs the recorded calls.
func TestParityCalls(t *testing.T) {
	one := func(f func(any) any) func([]any) any { return func(a []any) any { return f(spec.Arg(a, 0)) } }
	opt := func(f func(any, ...any) string) func([]any) any {
		return func(a []any) any {
			if len(a) > 1 {
				return f(a[0], a[1])
			}
			return f(spec.Arg(a, 0))
		}
	}
	fns := map[string]func([]any) any{
		"u8x.isUint8Array":                  one(func(v any) any { return IsUint8Array(v) }),
		"u8x.assertUint8Array":              one(func(v any) any { AssertUint8Array(v); return jsvalue.Undefined{} }),
		"u8x.assertUint8ArrayOrArrayBuffer": one(func(v any) any { AssertUint8ArrayOrArrayBuffer(v); return jsvalue.Undefined{} }),
		"u8x.toUint8Array":                  one(ToUint8Array),
		"u8x.concatUint8Arrays": func(a []any) any {
			if len(a) > 1 {
				return ConcatUint8Arrays(a[0], a[1])
			}
			return ConcatUint8Arrays(spec.Arg(a, 0))
		},
		"u8x.areUint8ArraysEqual": func(a []any) any { return AreUint8ArraysEqual(spec.Arg(a, 0), spec.Arg(a, 1)) },
		"u8x.compareUint8Arrays":  func(a []any) any { return CompareUint8Arrays(spec.Arg(a, 0), spec.Arg(a, 1)) },
		"u8x.uint8ArrayToString": func(a []any) any {
			if len(a) > 1 {
				return Uint8ArrayToString(a[0], a[1])
			}
			return Uint8ArrayToString(spec.Arg(a, 0))
		},
		"u8x.stringToUint8Array": one(func(v any) any { return StringToUint8Array(v) }),
		"u8x.uint8ArrayToBase64": opt(Uint8ArrayToBase64),
		"u8x.base64ToUint8Array": one(func(v any) any { return Base64ToUint8Array(v) }),
		"u8x.stringToBase64":     opt(StringToBase64),
		"u8x.base64ToString":     one(func(v any) any { return Base64ToString(v) }),
		"u8x.uint8ArrayToHex":    one(func(v any) any { return Uint8ArrayToHex(v) }),
		"u8x.hexToUint8Array":    one(func(v any) any { return HexToUint8Array(v) }),
		"u8x.getUintBE":          one(GetUintBE),
		"u8x.indexOf":            func(a []any) any { return IndexOf(spec.Arg(a, 0), spec.Arg(a, 1)) },
		"u8x.includes":           func(a []any) any { return Includes(spec.Arg(a, 0), spec.Arg(a, 1)) },
		// new TextDecoder(label).encoding, for the table of labels
		"TextDecoder.encoding": one(func(v any) any { return encodingOf(jsvalue.ToString(v)) }),
	}
	if n := spec.RunCalls(t, fns, own); n == 0 {
		t.Fatal("no calls")
	}
}
