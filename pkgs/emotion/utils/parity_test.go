package utils

import (
	"testing"

	spec "github.com/gav4you/npmgo/internal/smallutils3spec"
)

// rows are the emotion rows of the cases, each with the file its require condition loads and the build that file is
// (isBrowser): the default build without a document is the edge-light one, with a document the browser one, and the
// "module" condition's build (dist/emotion-utils.esm.js, which Node loads as an ES module) is the default one.
var rows = []struct {
	name, file string
	isBrowser  bool
}{
	{"emotion default", "dist/emotion-utils.cjs.js", false},
	{"emotion document", "dist/emotion-utils.cjs.js", true},
	{"emotion production", "dist/emotion-utils.cjs.js", false},
	{"emotion browser", "dist/emotion-utils.browser.cjs.js", true},
	{"emotion edge-light", "dist/emotion-utils.edge-light.cjs.js", false},
	{"emotion worker", "dist/emotion-utils.edge-light.cjs.js", false},
	{"emotion workerd", "dist/emotion-utils.edge-light.cjs.js", false},
	{"emotion module", "dist/emotion-utils.esm.js", false},
}

// TestParityExports checks the recording of the module's exports in the process of the cases and in each row, the file
// each row loads, and that each import build is its require build.
func TestParityExports(t *testing.T) {
	c, e := spec.Load(t)
	want := []any{[]any{"(module)", "object"}, []any{"getRegisteredStyles", "function", 3.0, "getRegisteredStyles"},
		[]any{"insertStyles", "function", 3.0, "insertStyles"}, []any{"registerStyles", "function", 3.0, "registerStyles"},
		[]any{"__esModule", true}}
	if !spec.Same(want, e.Exports["@emotion/utils"]) {
		t.Errorf("recorded %s", e.Exports["@emotion/utils"])
	}
	var same bool
	spec.Identity(t, e, "@emotion/utils import is require", &same)
	if !same {
		t.Error("the import build is not the require build")
	}
	for _, r := range rows {
		_, rec := spec.RowOf(t, c, e, r.name)
		var file string
		var importIsRequire bool
		spec.Decode(rec.Facts["utils require file"], &file)
		spec.Decode(rec.Facts["utils import is require"], &importIsRequire)
		if file != r.file || !importIsRequire {
			t.Errorf("%s: loads %s (import is require %v), want %s", r.name, file, importIsRequire, r.file)
		}
	}
}

// TestParityCalls runs the recorded calls in each row, with the build of the row.
func TestParityCalls(t *testing.T) {
	for _, r := range rows {
		m := Load(r.isBrowser)
		fns := map[string]func([]any) any{
			"emotion.getRegisteredStyles": func(a []any) any {
				return m.GetRegisteredStyles(spec.Arg(a, 0), spec.Arg(a, 1), spec.Arg(a, 2))
			},
			"emotion.registerStyles": func(a []any) any {
				m.RegisterStyles(spec.Arg(a, 0), spec.Arg(a, 1), spec.Arg(a, 2))
				return spec.Arg(nil, 0)
			},
			"emotion.insertStyles": func(a []any) any { return m.InsertStyles(spec.Arg(a, 0), spec.Arg(a, 1), spec.Arg(a, 2)) },
		}
		if n := spec.RunRowCalls(t, r.name, fns, nil); n == 0 {
			t.Fatal("no calls")
		}
	}
}
