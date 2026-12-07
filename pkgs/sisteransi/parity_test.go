package sisteransi

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
	spec "github.com/gav4you/npmgo/internal/smallutils3spec"
)

// TestParityExports checks the recording of the module's exports and of its strings.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	want := []any{[]any{"(module)", "object"}, []any{"cursor", "object"}, []any{"scroll", "object"}, []any{"erase", "object"},
		[]any{"beep", "string"}}
	if !spec.Same(want, e.Exports["sisteransi"]) {
		t.Errorf("recorded %s", e.Exports["sisteransi"])
	}
	got := map[string]any{
		"beep": Beep,
		"cursor": []any{[]any{"left", Cursor.Left}, []any{"hide", Cursor.Hide}, []any{"show", Cursor.Show},
			[]any{"save", Cursor.Save}, []any{"restore", Cursor.Restore}},
		"erase": []any{[]any{"screen", Erase.Screen}, []any{"line", Erase.Line}, []any{"lineEnd", Erase.LineEnd},
			[]any{"lineStart", Erase.LineStart}},
		"keys": []any{
			[]any{"to", "move", "up", "down", "forward", "backward", "nextLine", "prevLine", "left", "hide", "show", "save", "restore"},
			[]any{"up", "down"},
			[]any{"screen", "up", "down", "line", "lineEnd", "lineStart", "lines"},
		},
	}
	var rec any
	spec.Identity(t, e, "sisteransi strings", &rec)
	if !spec.Same(got, mustJSON(rec)) {
		t.Errorf("got %s, recorded %s", spec.JSON(got), spec.JSON(rec))
	}
}

func mustJSON(v any) []byte { return []byte(spec.JSON(v)) }

// TestParityCalls runs the recorded calls.
func TestParityCalls(t *testing.T) {
	counted := func(f func(...any) string) func([]any) any {
		return func(args []any) any { return f(args...) }
	}
	fns := map[string]func([]any) any{
		"cursor.to":       func(a []any) any { return Cursor.To(spec.Arg(a, 0), spec.Arg(a, 1)) },
		"cursor.move":     func(a []any) any { return Cursor.Move(spec.Arg(a, 0), spec.Arg(a, 1)) },
		"cursor.up":       counted(Cursor.Up),
		"cursor.down":     counted(Cursor.Down),
		"cursor.forward":  counted(Cursor.Forward),
		"cursor.backward": counted(Cursor.Backward),
		"cursor.nextLine": counted(Cursor.NextLine),
		"cursor.prevLine": counted(Cursor.PrevLine),
		"scroll.up":       counted(Scroll.Up),
		"scroll.down":     counted(Scroll.Down),
		"erase.up":        counted(Erase.Up),
		"erase.down":      counted(Erase.Down),
		"erase.lines":     func(a []any) any { return Erase.Lines(spec.Arg(a, 0)) },
		"erase.lines detached": func(a []any) any {
			return Lines(jsvalue.Undefined{}, spec.Arg(a, 0))
		},
	}
	if n := spec.RunCalls(t, fns, nil); n == 0 {
		t.Fatal("no calls")
	}
}
