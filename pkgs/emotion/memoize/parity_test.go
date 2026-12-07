package memoize

import (
	"testing"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	spec "github.com/gav4you/npmgo/internal/smallutils3spec"
)

// TestParityExports checks the recording of the module's exports and that its import build's default is the require
// build's, in the process of the cases and in the rows.
func TestParityExports(t *testing.T) {
	c, e := spec.Load(t)
	want := []any{[]any{"(module)", "object"}, []any{"default", "function", 1.0, "memoize"}, []any{"__esModule", true}}
	if !spec.Same(want, e.Exports["@emotion/memoize"]) {
		t.Errorf("recorded %s", e.Exports["@emotion/memoize"])
	}
	var same bool
	spec.Identity(t, e, "@emotion/memoize import default is require default", &same)
	if !same {
		t.Error("the import build's default is not the require build's")
	}
	for _, row := range []struct{ name, file string }{
		{"emotion default", "dist/emotion-memoize.cjs.js"}, {"emotion production", "dist/emotion-memoize.cjs.js"},
		{"emotion browser", "dist/emotion-memoize.cjs.js"}, {"emotion module", "dist/emotion-memoize.esm.js"},
	} {
		_, rec := spec.RowOf(t, c, e, row.name)
		var file string
		var importIsRequire bool
		spec.Decode(rec.Facts["memoize require file"], &file)
		spec.Decode(rec.Facts["memoize import default is require default"], &importIsRequire)
		if file != row.file || !importIsRequire {
			t.Errorf("%s: loads %s (import is require %v), want %s", row.name, file, importIsRequire, row.file)
		}
	}
}

var module = spec.Module{
	Call: func(fn string, args []any) (any, bool) {
		if fn == "memoize" {
			return Memoize(spec.Arg(args, 0)), true
		}
		return nil, false
	},
	Apply: func(f any, this any, args []any) any { return jsop.Call(f, this, "m", args...) },
	Get:   func(v any, key string) any { return jsop.Get(v, key) },
	Set:   func(v any, key string, value any) { js.Set(v, key, value) },
}

// TestParityPrograms runs the recorded programs: in the process of the cases (the development build) and in the rows
// that ran them (the production build, the browser condition, the module condition).
func TestParityPrograms(t *testing.T) {
	if spec.RunPrograms(t, "emotionMemoize", module, nil) == 0 {
		t.Fatal("no programs")
	}
	for _, row := range []string{"emotion default", "emotion production", "emotion browser", "emotion module"} {
		if spec.RunRowPrograms(t, row, "emotionMemoize", module, nil) == 0 {
			t.Fatal("no programs")
		}
	}
}
