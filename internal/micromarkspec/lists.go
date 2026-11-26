package micromarkspec

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"reflect"
	"testing"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// Lists is parity/micromark-lists/expected.json, the recording of parity/oracle_micromark_lists.cjs.
type Lists struct {
	Packages     map[string]string
	RecordedWith struct{ Node string }
	Exports      map[string][][2]string

	ChunkedGrid    [][]int
	ChunkedAliased []json.RawMessage // a list, or "loops"
	ChunkedPushes  []json.RawMessage // ["list" | "items", list], or "loops"
	ChunkedLarge   [][]json.RawMessage

	SpliceBuffer []SpliceBufferProgram

	ResolveAll []struct {
		Log    [][]json.RawMessage
		Result json.RawMessage
	}

	CombineExtensions     []json.RawMessage
	CombineHtmlExtensions []json.RawMessage

	ChunkSizes              []json.RawMessage
	DevelopmentChunked      [][]json.RawMessage // [size index, part, index, value]
	DevelopmentSpliceBuffer [][]json.RawMessage // [size index, program index, program]
}

// SpliceBufferProgram is one recorded program of SpliceBuffer calls.
type SpliceBufferProgram struct {
	Initial json.RawMessage      // "none", null, or the initial array
	Calls   [][6]json.RawMessage // method, arguments, result, left, right, and unshiftMany's array after the call
}

// ListsCases is parity/micromark-lists/cases.json.
type ListsCases struct {
	ChunkSizes []json.RawMessage
	ResolveAll []struct {
		Constructs []json.RawMessage
		Resolvers  map[string]string
		Events     int
	}
	CombineExtensions     [][]json.RawMessage
	CombineHtmlExtensions [][]json.RawMessage
}

// LoadLists reads the recording and the cases, from a test of a package in pkgs/.
func LoadLists(t *testing.T) (*Lists, *ListsCases) {
	t.Helper()
	var e Lists
	var c ListsCases
	for path, v := range map[string]any{"../../parity/micromark-lists/expected.json": &e, "../../parity/micromark-lists/cases.json": &c} {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, v); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
	}
	if e.RecordedWith.Node != "v25.9.0" {
		t.Fatalf("recorded with Node %s, want v25.9.0", e.RecordedWith.Node)
	}
	return &e, &c
}

// CheckVersion fails unless the recording is of package name at version.
func (e *Lists) CheckVersion(t *testing.T, name, version string) {
	t.Helper()
	if got := e.Packages[name]; got != version {
		t.Fatalf("the recording is of %s %q, want %s", name, got, version)
	}
}

// Index is the int an index of the recording stands for: a number, or "Infinity" and "-Infinity" for math.MaxInt
// and math.MinInt.
func Index(t *testing.T, raw json.RawMessage) int {
	t.Helper()
	var s string
	if json.Unmarshal(raw, &s) == nil {
		switch s {
		case "Infinity":
			return math.MaxInt
		case "-Infinity":
			return math.MinInt
		}
		t.Fatalf("bad index %s", raw)
	}
	var n int
	if err := json.Unmarshal(raw, &n); err != nil {
		t.Fatalf("bad index %s", raw)
	}
	return n
}

// Builder builds Go values from the value specs of parity/micromark-lists/cases.json (see its comment), as the
// oracle's builder builds JavaScript values: one value per id, and Describe gives the recording's description of a
// value of a result.
type Builder struct {
	t    *testing.T
	byID map[string]any
	ids  []struct {
		value any
		desc  map[string]any
	}
}

// NewBuilder returns a builder with no values yet.
func NewBuilder(t *testing.T) *Builder { return &Builder{t: t, byID: map[string]any{}} }

// Build returns the value of spec.
func (b *Builder) Build(raw json.RawMessage) any {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		b.t.Fatalf("bad spec %s", raw)
	}
	if _, ok := v.(map[string]any); !ok {
		return v // a string, a float64, a bool or nil
	}
	var parts struct {
		Kind  string               `json:"$"`
		ID    *string              `json:"id"`
		Add   *string              `json:"add"`
		V     json.RawMessage      `json:"v"`
		Props [][2]json.RawMessage `json:"props"`
		Items []json.RawMessage    `json:"items"`
	}
	if err := json.Unmarshal(raw, &parts); err != nil {
		b.t.Fatalf("bad spec %s", raw)
	}
	switch parts.Kind {
	case "undef":
		return jsvalue.Undefined{}
	case "code":
		if string(parts.V) == "null" {
			return micromarkutiltypes.Null
		}
		var n float64
		json.Unmarshal(parts.V, &n)
		return micromarkutiltypes.Num(n)
	}
	key := ""
	if parts.ID != nil {
		key = parts.Kind + ":" + *parts.ID
		if existing, ok := b.byID[key]; ok {
			return existing
		}
	}
	var out any
	switch parts.Kind {
	case "obj":
		o := micromarkutiltypes.NewObject()
		for _, p := range parts.Props {
			var k string
			json.Unmarshal(p[0], &k)
			o.Set(k, b.Build(p[1])) // an own property, as Object.defineProperty makes it
		}
		out = o
	case "arr":
		a := micromarkutiltypes.NewArray()
		for _, item := range parts.Items {
			a.Push(b.Build(item))
		}
		out = a
	case "con":
		c := &micromarkutiltypes.Construct{}
		if parts.Add != nil {
			c.Add = *parts.Add
		}
		out = c
	case "fn":
		id := *parts.ID
		out = func() string { return id } // captures id: each is a function of its own
	default:
		b.t.Fatalf("unknown spec %s", raw)
	}
	if parts.ID != nil {
		b.byID[key] = out
		b.ids = append(b.ids, struct {
			value any
			desc  map[string]any
		}{out, map[string]any{parts.Kind: *parts.ID}})
	}
	return out
}

// Describe is the recording's description of v: {"undef": 1} for undefined, the description of each element of an
// array, {"keys": [[key, description], ...]} for an object without an id, {kind: id} for a value with an id, and the
// value itself otherwise.
func (b *Builder) Describe(v any) any {
	for _, id := range b.ids {
		if js.Same(id.value, v) {
			return id.desc
		}
	}
	switch x := v.(type) {
	case jsvalue.Undefined:
		return map[string]any{"undef": 1.0}
	case nil:
		return nil
	case string, bool, float64:
		return x
	case micromarkutiltypes.Code:
		if x.IsNull() {
			return nil
		}
		return x.Value()
	case *micromarkutiltypes.Object:
		if x == nil {
			return nil
		}
		keys := []any{}
		for _, k := range x.Keys() {
			keys = append(keys, []any{k, b.Describe(x.Get(k))})
		}
		return map[string]any{"keys": keys}
	}
	if jsvalue.IsArray(v) {
		out := []any{}
		for _, item := range jsvalue.Items(v) {
			out = append(out, b.Describe(item))
		}
		return out
	}
	b.t.Fatalf("cannot describe a %T", v)
	return nil
}

// SameJSON reports whether got (a value of Go's JSON model: nil, bool, float64, string, []any, map[string]any) is the
// JSON want.
func SameJSON(t *testing.T, got any, want json.RawMessage) bool {
	t.Helper()
	var w any
	if err := json.Unmarshal(want, &w); err != nil {
		t.Fatalf("bad JSON %s", want)
	}
	return reflect.DeepEqual(normalize(got), w)
}

// normalize turns ints into float64s, as JSON decodes numbers.
func normalize(v any) any {
	switch x := v.(type) {
	case int:
		return float64(x)
	case []any:
		out := make([]any, len(x))
		for i := range x {
			out[i] = normalize(x[i])
		}
		return out
	case map[string]any:
		out := map[string]any{}
		for k, w := range x {
			out[k] = normalize(w)
		}
		return out
	case []int:
		out := make([]any, len(x))
		for i := range x {
			out[i] = float64(x[i])
		}
		return out
	}
	return v
}

// JSON is the compact JSON of a value, for messages.
func JSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(b)
}
