package micromarkutilsubtokenize

import (
	"encoding/json"
	"reflect"
	"strconv"
	"testing"

	"github.com/gav4you/npmgo/internal/micromarkspec"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
)

// replay runs a recorded program on a new SpliceBuffer of ints and reports each call that differs.
func replay(t *testing.T, what string, p micromarkspec.SpliceBufferProgram) {
	t.Helper()
	var b *SpliceBuffer[int]
	var initial []int
	switch string(p.Initial) {
	case `"none"`, "null":
		b = NewSpliceBuffer[int](nil)
	default:
		if err := json.Unmarshal(p.Initial, &initial); err != nil {
			t.Fatalf("%s: bad initial %s", what, p.Initial)
		}
		if initial == nil {
			initial = []int{}
		}
		b = NewSpliceBuffer(initial)
	}
	for k, call := range p.Calls {
		var method string
		var args []json.RawMessage
		json.Unmarshal(call[0], &method)
		json.Unmarshal(call[1], &args)
		ints := func(raw json.RawMessage) []int {
			var l []int
			if err := json.Unmarshal(raw, &l); err != nil {
				t.Fatalf("%s: bad items %s", what, raw)
			}
			if l == nil {
				l = []int{}
			}
			return l
		}
		var got map[string]any
		returned := func(v any) { got = map[string]any{"r": v} }
		undefined := func() { got = map[string]any{"u": 1} }
		var given []int
		func() {
			defer func() {
				if r := recover(); r != nil {
					e, ok := r.(*RangeError)
					if !ok {
						panic(r)
					}
					got = map[string]any{"t": e.Message}
				}
			}()
			switch method {
			case "get":
				returned(b.Get(micromarkspec.Index(t, args[0])))
			case "length":
				returned(b.Len())
			case "shift", "pop":
				f := b.Shift
				if method == "pop" {
					f = b.Pop
				}
				if v, ok := f(); ok {
					returned(v)
				} else {
					undefined()
				}
			case "slice":
				returned(b.Slice(micromarkspec.Index(t, args[0])))
			case "sliceEnd":
				returned(b.Slice(micromarkspec.Index(t, args[0]), micromarkspec.Index(t, args[1])))
			case "splice":
				given = ints(args[2])
				returned(b.Splice(micromarkspec.Index(t, args[0]), micromarkspec.Index(t, args[1]), given))
			case "spliceNoItems":
				returned(b.Splice(micromarkspec.Index(t, args[0]), micromarkspec.Index(t, args[1]), nil))
			case "push":
				b.Push(micromarkspec.Index(t, args[0]))
				undefined()
			case "pushMany":
				given = ints(args[0])
				b.PushMany(given)
				undefined()
			case "unshift":
				b.Unshift(micromarkspec.Index(t, args[0]))
				undefined()
			case "unshiftMany":
				given = ints(args[0])
				b.UnshiftMany(given)
				undefined()
			case "setCursor":
				b.SetCursor(micromarkspec.Index(t, args[0]))
				undefined()
			default:
				t.Fatalf("%s: unknown method %q", what, method)
			}
		}()
		where := what + " call " + strconv.Itoa(k) + " " + method + string(call[1])
		if !micromarkspec.SameJSON(t, got, call[2]) {
			t.Errorf("%s: %s, want %s", where, micromarkspec.JSON(got), call[2])
		}
		// unshiftMany reverses the array it was given.
		if method == "unshiftMany" && !micromarkspec.SameJSON(t, given, call[5]) {
			t.Errorf("%s: the items are %v after the call, want %s", where, given, call[5])
		}
		if !micromarkspec.SameJSON(t, b.Left, call[3]) || !micromarkspec.SameJSON(t, b.Right, call[4]) {
			t.Errorf("%s: left %v right %v, want %s %s", where, b.Left, b.Right, call[3], call[4])
		}
	}
}

// TestParity checks SpliceBuffer against the recording of parity/oracle_micromark_lists.cjs: the original module's
// exports (subtokenize is translated with micromark), 160 seeded programs of every method, and the first 40 again with
// each of the cases' chunk sizes assigned to constants.v8MaxSafeChunkSize, as the development build answers.
func TestParity(t *testing.T) {
	e, c := micromarkspec.LoadLists(t)
	e.CheckVersion(t, "micromark-util-subtokenize", "2.1.0")
	want := [][2]string{{"SpliceBuffer", "function"}, {"subtokenize", "function"}}
	if got := e.Exports["micromark-util-subtokenize"]; !reflect.DeepEqual(got, want) {
		t.Errorf("the original exports %v, want %v (SpliceBuffer here; subtokenize comes with micromark)", got, want)
	}
	if len(e.SpliceBuffer) != 160 {
		t.Fatalf("%d programs recorded", len(e.SpliceBuffer))
	}
	for i, p := range e.SpliceBuffer {
		replay(t, "program "+strconv.Itoa(i), p)
	}

	for i, spec := range c.ChunkSizes {
		programs := append([]micromarkspec.SpliceBufferProgram(nil), e.SpliceBuffer[:40]...)
		for _, d := range e.DevelopmentSpliceBuffer {
			var sizeIndex, at int
			json.Unmarshal(d[0], &sizeIndex)
			json.Unmarshal(d[1], &at)
			if sizeIndex == i {
				var p micromarkspec.SpliceBufferProgram
				if err := json.Unmarshal(d[2], &p); err != nil {
					t.Fatal(err)
				}
				programs[at] = p
			}
		}
		size := micromarkspec.Number(t, spec)
		old := symbol.Constants.V8MaxSafeChunkSize
		symbol.Constants.V8MaxSafeChunkSize = size
		for k, p := range programs {
			replay(t, "chunk size "+strconv.FormatFloat(size, 'g', -1, 64)+" program "+strconv.Itoa(k), p)
		}
		symbol.Constants.V8MaxSafeChunkSize = old
	}
}
