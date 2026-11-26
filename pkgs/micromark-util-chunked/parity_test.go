package micromarkutilchunked

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gav4you/npmgo/internal/micromarkspec"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
)

var (
	starts  = append(append([]int{math.MinInt}, rangeInts(-7, 15)...), math.MaxInt)
	removes = []int{math.MinInt, -1, 0, 1, 2, 3, 6, math.MaxInt}
)

func rangeInts(from, n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = from + i
	}
	return out
}

// loops is the oracle's loops: whether Splice(list, start, remove, list) never returns, which it does not run. It
// holds for the sizes of the cases, which are positive (see the oracle).
func loops(length, start, remove int, size float64) bool {
	if !(float64(length) >= size) {
		return false
	}
	s, r, end := number(start), number(remove), float64(length)
	if s < 0 {
		if -s > end {
			s = 0
		} else {
			s = end + s
		}
	} else if s > end {
		s = end
	}
	if !(r > 0) {
		r = 0
	}
	return end-math.Min(r, end-s) >= size
}

// grid runs the oracle's chunkedGrid with the current chunk size and returns its three parts as JSON values.
func grid(size float64) (g, aliased, pushes []any) {
	for l := 0; l <= 5; l++ {
		for k := 0; k <= 7; k++ {
			for _, s := range starts {
				for _, r := range removes {
					list, items := rangeInts(1, l), rangeInts(101, k)
					Splice(&list, s, r, &items)
					g = append(g, list)
				}
			}
		}
	}
	for l := 0; l <= 6; l++ {
		for _, s := range starts {
			for _, r := range removes {
				if loops(l, s, r, size) {
					aliased = append(aliased, "loops")
					continue
				}
				list := rangeInts(1, l)
				Splice(&list, s, r, &list)
				aliased = append(aliased, list)
			}
		}
	}
	for l := 0; l <= 3; l++ {
		for k := 0; k <= 3; k++ {
			list, items := rangeInts(1, l), rangeInts(101, k)
			out := Push(&list, &items)
			which := "other"
			if out == &list {
				which = "list"
			} else if out == &items {
				which = "items"
			}
			pushes = append(pushes, []any{which, *out})
		}
	}
	for l := 0; l <= 3; l++ {
		if loops(l, l, 0, size) {
			pushes = append(pushes, "loops")
			continue
		}
		list := rangeInts(1, l)
		out := Push(&list, &list)
		which := "other"
		if out == &list {
			which = "list"
		}
		pushes = append(pushes, []any{which, *out})
	}
	return g, aliased, pushes
}

// gridWithin is grid with a deadline. A port that goes on for ever in a call that the original returns from (one of
// which loops says that it returns) would never finish the grid: the test fails after ten seconds instead, and the
// call is left running.
func gridWithin(t *testing.T, size float64) (g, aliased, pushes []any) {
	t.Helper()
	done := make(chan [3][]any, 1)
	go func() {
		g, aliased, pushes := grid(size)
		done <- [3][]any{g, aliased, pushes}
	}()
	select {
	case parts := <-done:
		return parts[0], parts[1], parts[2]
	case <-time.After(10 * time.Second):
		t.Fatalf("with a chunk size of %v, a call that the original returns from has not returned after ten seconds", size)
		return nil, nil, nil
	}
}

func compare(t *testing.T, what string, got []any, want []json.RawMessage) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: %d results, want %d", what, len(got), len(want))
	}
	mismatches := 0
	for i := range got {
		if !micromarkspec.SameJSON(t, got[i], want[i]) {
			if mismatches++; mismatches <= 10 {
				t.Errorf("%s %d: %s, want %s", what, i, micromarkspec.JSON(got[i]), want[i])
			}
		}
	}
	if mismatches > 0 {
		t.Errorf("%s: %d mismatches", what, mismatches)
	}
}

func raws(t *testing.T, lists [][]int) []json.RawMessage {
	out := make([]json.RawMessage, len(lists))
	for i, l := range lists {
		b, err := json.Marshal(l)
		if err != nil {
			t.Fatal(err)
		}
		out[i] = b
	}
	return out
}

func digest(list []int) []any {
	parts := make([]string, len(list))
	for i, n := range list {
		parts[i] = strconv.Itoa(n)
	}
	sum := sha256.Sum256([]byte(strings.Join(parts, ",")))
	return []any{len(list), hex.EncodeToString(sum[:])}
}

// TestParity checks Splice and Push against the recording of parity/oracle_micromark_lists.cjs: the original module's
// exports; splice on every list of 0 to 5 items with items of 0 to 7 at every start and remove of the grid, and with
// the list itself as items; push of small lists and of a list onto itself; splice and push of 9,999 to 25,000 items;
// and the grid again with each of the cases' chunk sizes assigned to constants.v8MaxSafeChunkSize, as the development
// build answers.
func TestParity(t *testing.T) {
	e, c := micromarkspec.LoadLists(t)
	e.CheckVersion(t, "micromark-util-chunked", "2.0.1")
	want := [][2]string{{"push", "function"}, {"splice", "function"}}
	if got := e.Exports["micromark-util-chunked"]; !reflect.DeepEqual(got, want) {
		t.Errorf("the original exports %v, want %v (Push and Splice here)", got, want)
	}

	g, aliased, pushes := gridWithin(t, symbol.Constants.V8MaxSafeChunkSize)
	compare(t, "splice", g, raws(t, e.ChunkedGrid))
	compare(t, "splice of the list itself", aliased, e.ChunkedAliased)
	compare(t, "push", pushes, e.ChunkedPushes)

	pairs := [][2]int{{0, 0}, {1, 1}, {-2, 1}, {math.MaxInt, 0}, {2, math.MaxInt}}
	var large []any
	for _, l := range []int{0, 3, 20000} {
		for _, k := range []int{9999, 10000, 10001, 25000} {
			for _, p := range pairs {
				list, items := rangeInts(1, l), rangeInts(1000001, k)
				Splice(&list, p[0], p[1], &items)
				large = append(large, []any{l, k, recordedIndex(p[0]), recordedIndex(p[1]), digest(list)})
			}
			list, items := rangeInts(1, l), rangeInts(1000001, k)
			out := Push(&list, &items)
			which := "other"
			if out == &list {
				which = "list"
			} else if out == &items {
				which = "items"
			}
			large = append(large, []any{l, k, "push", which, digest(*out)})
		}
	}
	var wantLarge []json.RawMessage
	for _, entry := range e.ChunkedLarge {
		b, _ := json.Marshal(entry)
		wantLarge = append(wantLarge, b)
	}
	compare(t, "large", large, wantLarge)

	// The development build with each chunk size: the plain results but where the recording lists another.
	if len(e.ChunkSizes) != len(c.ChunkSizes) {
		t.Fatalf("%d chunk sizes recorded, %d in the cases", len(e.ChunkSizes), len(c.ChunkSizes))
	}
	for i, spec := range c.ChunkSizes {
		size := micromarkspec.Number(t, spec)
		wantGrid, wantAliased, wantPushes := raws(t, e.ChunkedGrid), append([]json.RawMessage(nil), e.ChunkedAliased...),
			append([]json.RawMessage(nil), e.ChunkedPushes...)
		for _, d := range e.DevelopmentChunked {
			var sizeIndex, at int
			var part string
			json.Unmarshal(d[0], &sizeIndex)
			json.Unmarshal(d[1], &part)
			json.Unmarshal(d[2], &at)
			if sizeIndex != i {
				continue
			}
			switch part {
			case "grid":
				wantGrid[at] = d[3]
			case "aliased":
				wantAliased[at] = d[3]
			case "pushes":
				wantPushes[at] = d[3]
			default:
				t.Fatalf("bad part %q", part)
			}
		}
		old := symbol.Constants.V8MaxSafeChunkSize
		symbol.Constants.V8MaxSafeChunkSize = size
		g, aliased, pushes := gridWithin(t, size)
		symbol.Constants.V8MaxSafeChunkSize = old
		what := "with a chunk size of " + strconv.FormatFloat(size, 'g', -1, 64) + ": "
		compare(t, what+"splice", g, wantGrid)
		compare(t, what+"splice of the list itself", aliased, wantAliased)
		compare(t, what+"push", pushes, wantPushes)
	}
}

// recordedIndex is the recording's form of an index: math.MaxInt and math.MinInt as "Infinity" and "-Infinity".
func recordedIndex(i int) any {
	switch i {
	case math.MaxInt:
		return "Infinity"
	case math.MinInt:
		return "-Infinity"
	}
	return i
}
