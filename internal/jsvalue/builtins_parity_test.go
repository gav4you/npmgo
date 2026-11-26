package jsvalue_test

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"os"
	"strings"
	"testing"

	"github.com/gav4you/npmgo/internal/devlopspec"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// builtinsRecording is parity/jsvalue/builtins.json: what Node's own built-ins do (parity/oracle_jsbuiltins.cjs).
type builtinsRecording struct {
	Views struct {
		Kinds    []string              `json:"kinds"`
		Buffers  []int                 `json:"buffers"`
		Offsets  []int64               `json:"offsets"` // up to 2^53-1: past a 32-bit int
		Lengths  []*int64              `json:"lengths"`
		Outcomes []string              `json:"outcomes"`
		Results  map[string][][]string `json:"results"`
	} `json:"views"`
	GetInt8 []struct {
		Bytes []int                `json:"bytes"`
		Off   int                  `json:"off"`
		Len   *int                 `json:"len"`
		Calls [][2]json.RawMessage `json:"calls"`
	} `json:"getInt8"`
	Float16 struct {
		SHA256  string               `json:"sha256"`
		Samples [][2]json.RawMessage `json:"samples"`
	} `json:"float16"`
	Elements []struct {
		Kind    string   `json:"kind"`
		Bytes   []int    `json:"bytes"`
		Values  []string `json:"values"`
		Outside []string `json:"outside"`
	} `json:"elements"`
	Dates       [][2]string          `json:"dates"`
	Strings     [][2]json.RawMessage `json:"strings"`
	Collections struct {
		Shared   []json.RawMessage `json:"shared"`
		Keys     []json.RawMessage `json:"keys"`
		Programs []struct {
			Kind  string               `json:"kind"`
			Ops   [][4]json.RawMessage `json:"ops"`
			Order [][]float64          `json:"order"`
		} `json:"programs"`
	} `json:"collections"`
}

func loadBuiltins(t *testing.T) builtinsRecording {
	t.Helper()
	data, err := os.ReadFile("../../parity/jsvalue/builtins.json")
	if err != nil {
		t.Fatal(err)
	}
	var rec builtinsRecording
	if err := json.Unmarshal(data, &rec); err != nil {
		t.Fatal(err)
	}
	return rec
}

func kindNamed(t *testing.T, name string) jsvalue.TypedArrayKind {
	t.Helper()
	for k := jsvalue.Int8Array; k <= jsvalue.BigUint64Array; k++ {
		if k.String() == name {
			return k
		}
	}
	t.Fatalf("unknown typed-array kind %s", name)
	return 0
}

func byteSlice(list []int) []byte {
	out := make([]byte, len(list))
	for i, n := range list {
		out[i] = byte(n)
	}
	return out
}

// numberBits is the recording's form of a number: the hex of its float64 bits, or "NaN".
func numberBits(f float64) string {
	if math.IsNaN(f) {
		return "NaN"
	}
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], math.Float64bits(f))
	return hex.EncodeToString(b[:])
}

func numberFromBits(t *testing.T, s string) float64 {
	t.Helper()
	if s == "NaN" {
		return math.NaN()
	}
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != 8 {
		t.Fatalf("bad float64 bits %q", s)
	}
	return math.Float64frombits(binary.BigEndian.Uint64(b))
}

// rangeError runs f and returns "RangeError: message" if it panics with a *jsvalue.RangeError, "" if it returns.
func rangeError(f func()) (outcome string) {
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(*jsvalue.RangeError); ok {
				outcome = "RangeError: " + e.Message
				return
			}
			outcome = fmt.Sprintf("Go panic %T: %v", r, r)
		}
	}()
	f()
	return ""
}

// TestParityViews constructs every DataView and typed array of the recording's grid: the view, or V8's RangeError.
func TestParityViews(t *testing.T) {
	rec := loadBuiltins(t)
	v := rec.Views
	checks, mismatches, skipped := 0, 0, 0
	for _, kind := range v.Kinds {
		rows := v.Results[kind]
		if len(rows) != len(v.Buffers) {
			t.Fatalf("%s: %d rows for %d buffers", kind, len(rows), len(v.Buffers))
		}
		for bi, n := range v.Buffers {
			if len(rows[bi]) != len(v.Offsets) {
				t.Fatalf("%s, buffer %d: %d results for %d offsets", kind, n, len(rows[bi]), len(v.Offsets))
			}
			for oi, off64 := range v.Offsets {
				off := int(off64)
				indices := strings.Fields(rows[bi][oi])
				if len(indices) != len(v.Lengths) {
					t.Fatalf("%s, buffer %d, offset %d: %d results for %d lengths", kind, n, off, len(indices), len(v.Lengths))
				}
				for li, length := range v.Lengths {
					if int64(off) != off64 || (length != nil && int64(int(*length)) != *length) {
						skipped++ // an int of this platform cannot hold the number
						continue
					}
					var index int
					if _, err := fmt.Sscan(indices[li], &index); err != nil || index < 0 || index >= len(v.Outcomes) {
						t.Fatalf("bad outcome index %q", indices[li])
					}
					want := v.Outcomes[index]
					var args []int
					name := fmt.Sprintf("new %s(buffer of %d, %d", kind, n, off)
					if length != nil {
						args = []int{int(*length)}
						name += fmt.Sprintf(", %d", *length)
					}
					var got string
					if failed := rangeError(func() {
						buf := jsvalue.NewArrayBuffer(make([]byte, n))
						if kind == "DataView" {
							d := jsvalue.NewDataView(buf, off, args...)
							got = fmt.Sprintf("byteOffset=%d byteLength=%d", d.ByteOffset(), d.ByteLength())
						} else {
							a := jsvalue.NewTypedArray(kindNamed(t, kind), buf, off, args...)
							got = fmt.Sprintf("byteOffset=%d byteLength=%d length=%d", a.ByteOffset(), a.ByteLength(), a.Length())
						}
					}); failed != "" {
						got = failed
					}
					checks++
					if got != want {
						mismatches++
						if mismatches <= 20 {
							t.Errorf("%s): got %q, want %q", name, got, want)
						}
					}
				}
			}
		}
	}
	t.Logf("%d view constructions checked (%d distinct outcomes), %d mismatches; %d left out (numbers past an int here)",
		checks, len(v.Outcomes), mismatches, skipped)
}

// TestParityGetInt8 reads every byte of the recording's DataViews, and past both ends.
func TestParityGetInt8(t *testing.T) {
	rec := loadBuiltins(t)
	checks := 0
	for _, c := range rec.GetInt8 {
		var args []int
		if c.Len != nil {
			args = []int{*c.Len}
		}
		d := jsvalue.NewDataView(jsvalue.NewArrayBuffer(byteSlice(c.Bytes)), c.Off, args...)
		for _, call := range c.Calls {
			var i int
			if err := json.Unmarshal(call[0], &i); err != nil {
				t.Fatal(err)
			}
			var got string
			if failed := rangeError(func() { got = fmt.Sprint(d.GetInt8(i)) }); failed != "" {
				got = `"` + failed + `"`
			}
			checks++
			if got != string(call[1]) {
				t.Errorf("getInt8(%d) of %v from %d: got %s, want %s", i, c.Bytes, c.Off, got, call[1])
			}
		}
	}
	t.Logf("%d getInt8 calls checked", checks)
}

// TestParityFloat16 reads every binary16 bit pattern through a Float16Array.
func TestParityFloat16(t *testing.T) {
	rec := loadBuiltins(t)
	read := func(h int) float64 {
		return jsvalue.NewTypedArray(jsvalue.Float16Array, jsvalue.NewArrayBuffer([]byte{byte(h), byte(h >> 8)}), 0).At(0).(float64)
	}
	for _, s := range rec.Float16.Samples {
		var h int
		var want string
		if json.Unmarshal(s[0], &h) != nil || json.Unmarshal(s[1], &want) != nil {
			t.Fatalf("bad sample %s", s)
		}
		if got := numberBits(read(h)); got != want {
			t.Errorf("Float16Array of %#04x reads %s, want %s", h, got, want)
		}
	}
	sum := sha256.New()
	for h := 0; h < 1<<16; h++ {
		f := read(h)
		if math.IsNaN(f) {
			f = math.Float64frombits(0x7ff8000000000000)
		}
		var b [8]byte
		binary.BigEndian.PutUint64(b[:], math.Float64bits(f))
		sum.Write(b[:])
	}
	if got := hex.EncodeToString(sum.Sum(nil)); got != rec.Float16.SHA256 {
		t.Errorf("the 65,536 binary16 patterns hash to %s, want %s", got, rec.Float16.SHA256)
	}
	t.Logf("65536 binary16 patterns checked by hash, %d of them one by one", len(rec.Float16.Samples))
}

// TestParityElements reads the elements of a typed array of each kind, and outside it.
func TestParityElements(t *testing.T) {
	rec := loadBuiltins(t)
	checks := 0
	if len(rec.Elements) != 12 {
		t.Fatalf("%d kinds recorded, want 12", len(rec.Elements))
	}
	for _, e := range rec.Elements {
		a := jsvalue.NewTypedArray(kindNamed(t, e.Kind), jsvalue.NewArrayBuffer(byteSlice(e.Bytes)), 0)
		if a.Length() != len(e.Values) {
			t.Fatalf("%s: length %d, want %d", e.Kind, a.Length(), len(e.Values))
		}
		for i, want := range e.Values {
			var got string
			switch v := a.At(i).(type) {
			case float64:
				got = numberBits(v)
			case *big.Int:
				got = v.String()
			default:
				got = fmt.Sprintf("a %T", v)
			}
			checks++
			if got != want {
				t.Errorf("%s[%d] = %s, want %s", e.Kind, i, got, want)
			}
		}
		for j, i := range []int{-1, a.Length(), a.Length() + 5} {
			checks++
			if got := jsvalue.String(a.At(i)); got != e.Outside[j] {
				t.Errorf("%s[%d] = %s, want %s", e.Kind, i, got, e.Outside[j])
			}
		}
	}
	t.Logf("%d typed-array reads checked", checks)
}

// TestParityDates checks NewDate's TimeClip.
func TestParityDates(t *testing.T) {
	rec := loadBuiltins(t)
	for _, d := range rec.Dates {
		in := numberFromBits(t, d[0])
		if got := numberBits(jsvalue.NewDate(in).GetTime()); got != d[1] {
			t.Errorf("new Date(%v).getTime() has the bits %s, want %s", in, got, d[1])
		}
	}
	t.Logf("%d dates checked", len(rec.Dates))
}

// TestParityStrings checks String(value) of the built-in objects.
func TestParityStrings(t *testing.T) {
	rec := loadBuiltins(t)
	b := devlopspec.New()
	for _, s := range rec.Strings {
		var want string
		if err := json.Unmarshal(s[1], &want); err != nil {
			t.Fatal(err)
		}
		if got := jsvalue.String(b.Build(s[0])); got != want {
			t.Errorf("String(%s) = %q, want %q", s[0], got, want)
		}
	}
	t.Logf("%d strings checked", len(rec.Strings))
}

// TestParityCollections replays the recording's programs of Map and Set operations.
func TestParityCollections(t *testing.T) {
	rec := loadBuiltins(t)
	c := rec.Collections
	checks := 0
	for p, program := range c.Programs {
		b := devlopspec.New()
		for _, s := range c.Shared {
			b.Build(s)
		}
		keys := make([]any, len(c.Keys))
		for i, s := range c.Keys {
			keys[i] = b.Build(s)
		}
		// indexOf is the oracle's: the key spec a stored key is, by Object.is. (A function of the specs is told from
		// the others by what it returns, its id, not by the identity under test.)
		indexOf := func(v any) int {
			for i, k := range keys {
				if kf, ok := k.(func() string); ok {
					if vf, ok := v.(func() string); ok && kf() == vf() {
						return i
					}
				} else if _, isFunc := v.(func() string); !isFunc && jsvalue.ObjectIs(k, v) {
					return i
				}
			}
			return -1
		}
		m, s := jsvalue.NewMap(), jsvalue.NewSet()
		for i, op := range program.Ops {
			var name string
			var k, size int
			if json.Unmarshal(op[0], &name) != nil || json.Unmarshal(op[1], &k) != nil || json.Unmarshal(op[3], &size) != nil {
				t.Fatalf("bad operation %s", op)
			}
			var got string
			switch {
			case program.Kind == "map" && name == "set":
				m.Set(keys[k], float64(i))
				got = fmt.Sprint(i)
			case program.Kind == "map" && name == "get":
				got = "null" // undefined
				if v := m.Get(keys[k]); !jsvalue.IsUndefined(v) {
					got = fmt.Sprint(v)
				}
			case program.Kind == "map" && name == "has":
				got = fmt.Sprint(m.Has(keys[k]))
			case program.Kind == "map" && name == "delete":
				got = fmt.Sprint(m.Delete(keys[k]))
			case program.Kind == "set" && name == "add":
				s.Add(keys[k])
				got = "null"
			case program.Kind == "set" && name == "has":
				got = fmt.Sprint(s.Has(keys[k]))
			case program.Kind == "set" && name == "delete":
				got = fmt.Sprint(s.Delete(keys[k]))
			default:
				t.Fatalf("program %d: unknown operation %s on a %s", p, name, program.Kind)
			}
			gotSize := s.Size()
			if program.Kind == "map" {
				gotSize = m.Size()
			}
			checks++
			if got != string(op[2]) || gotSize != size {
				t.Fatalf("program %d, operation %d, %s(keys[%d]): got %s and size %d, want %s and size %d", p, i, name, k, got,
					gotSize, op[2], size)
			}
		}
		var order [][]float64
		if program.Kind == "map" {
			values := m.Values()
			for i, k := range m.Keys() {
				order = append(order, []float64{float64(indexOf(k)), values[i].(float64)})
			}
		} else {
			for _, v := range s.Values() {
				order = append(order, []float64{float64(indexOf(v))})
			}
		}
		checks++
		if fmt.Sprint(order) != fmt.Sprint(program.Order) {
			t.Errorf("program %d (%s): final order %v, want %v", p, program.Kind, order, program.Order)
		}
	}
	t.Logf("%d Map and Set operations and final orders checked in %d programs", checks, len(c.Programs))
}
