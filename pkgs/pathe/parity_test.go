package pathe

import (
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"testing"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
	spec "github.com/gav4you/npmgo/internal/smallutils2spec"
	"github.com/gav4you/npmgo/pkgs/pathe/internal/zeptomatch"
	"github.com/gav4you/npmgo/pkgs/pathe/utils"
)

func init() {
	spec.AddDescriber(func(st *spec.State, v any, inside map[any]bool, top bool) (any, bool) {
		if p, ok := v.(*Path); ok {
			props := []any{}
			for _, k := range p.Keys() {
				props = append(props, []any{k, st.DescribeIn(p.Get(k), inside, false)})
			}
			return map[string]any{"$": "obj", "props": props}, true
		}
		return nil, false
	})
}

// own describes the SyntaxError of the RegExp constructor.
func own(r any) []any {
	var se *zeptomatch.SyntaxError
	if err, ok := r.(error); ok && errors.As(err, &se) {
		return []any{"SyntaxError", se.Message}
	}
	return nil
}

// proxyGet is the oracle's read of a Proxy's property: a function is "the export <name>" when it is the module's
// function of that name, "a function" otherwise; Object.prototype (which _platforms.__proto__ gives) is an object with
// no own keys.
func proxyGet(p *Path, name string) any {
	v := p.Get(name)
	if v == js.Get(jsvalue.NewObject(), "__proto__") {
		return jsvalue.NewObject()
	}
	if js.IsFunction(v) {
		if f := Func(name); f != nil && f == v {
			return "the export " + name
		}
		return "a function"
	}
	return v
}

var fns = map[string]func(args []any) any{
	"pathe.basename":         func(a []any) any { return Basename(arg(a, 0), arg(a, 1)) },
	"pathe.dirname":          func(a []any) any { return Dirname(arg(a, 0)) },
	"pathe.extname":          func(a []any) any { return Extname(arg(a, 0)) },
	"pathe.format":           func(a []any) any { return Format(arg(a, 0)) },
	"pathe.isAbsolute":       func(a []any) any { return IsAbsolute(arg(a, 0)) },
	"pathe.join":             func(a []any) any { return Join(a...) },
	"pathe.matchesGlob":      func(a []any) any { return MatchesGlob(arg(a, 0), arg(a, 1)) },
	"pathe.normalize":        func(a []any) any { return Normalize(arg(a, 0)) },
	"pathe.normalizeString":  func(a []any) any { return NormalizeString(arg(a, 0), arg(a, 1)) },
	"pathe.parse":            func(a []any) any { return Parse(arg(a, 0)) },
	"pathe.relative":         func(a []any) any { return Relative(arg(a, 0), arg(a, 1)) },
	"pathe.resolve":          func(a []any) any { return Resolve(a...) },
	"pathe.toNamespacedPath": func(a []any) any { return ToNamespacedPath(arg(a, 0)) },
	"pathe.matchesGlobEach": func(a []any) any {
		out := []any{}
		for _, p := range jsvalue.Items(arg(a, 0)) {
			func() {
				defer func() {
					if r := recover(); r != nil {
						out = append(out, jsvalue.NewObject("throw", jsvalue.NewArray(spec.ErrorOf(r, own)...)))
					}
				}()
				out = append(out, MatchesGlob(p, arg(a, 1)))
			}()
		}
		return out
	},
	"pathe.posix.get":                 func(a []any) any { return proxyGet(Posix, arg(a, 0).(string)) },
	"pathe.win32.get":                 func(a []any) any { return proxyGet(Win32, arg(a, 0).(string)) },
	"pathe.default.get":               func(a []any) any { return proxyGet(Default, arg(a, 0).(string)) },
	"pathe.utils.filename":            func(a []any) any { return utils.Filename(arg(a, 0)) },
	"pathe.utils.normalizeAliases":    func(a []any) any { return utils.NormalizeAliases(arg(a, 0)) },
	"pathe.utils.resolveAlias":        func(a []any) any { return utils.ResolveAlias(arg(a, 0), arg(a, 1)) },
	"pathe.utils.reverseResolveAlias": func(a []any) any { return utils.ReverseResolveAlias(arg(a, 0), arg(a, 1)) },
}

type row struct {
	Delimiter []string
	Exports   []json.RawMessage
	Cjs       []*string
	Esm       []*string
}

// TestParity runs the pathe calls in each recorded process state (platform and working directory), against the
// require build's records, and checks that the import build's differ only by the name of a variable in a TypeError.
func TestParity(t *testing.T) {
	c, e := spec.Load(t)
	saved := Cwd
	defer func() { Cwd = saved }()
	n := 0
	for i, env := range c.PatheEnv {
		var r row
		spec.Decode(spec.Record(e.Pathe[i][1]), &r)
		if d := DelimiterFor(env.Platform); r.Delimiter[0] != d || r.Delimiter[1] != d {
			t.Errorf("%s: delimiter %q, recorded %q", env.Name, d, r.Delimiter)
		}
		cwd := env.Cwd
		Cwd = func() string { return cwd }
		zeptomatch.Reset()
		for k := range c.Calls {
			kase := &c.Calls[k]
			run, ok := fns[kase.Fn]
			if !ok {
				if strings.HasPrefix(kase.Fn, "pathe") {
					t.Fatalf("no function %s", kase.Fn)
				}
				continue
			}
			n++
			got := spec.RunCall(kase, run, own)
			want := json.RawMessage(*r.Cjs[k])
			if !spec.Same(got, want) {
				t.Errorf("%s %s:\n got %s\nwant %s", env.Name, kase.Name, spec.JSON(got), want)
			}
			if esm := strings.ReplaceAll(*r.Cjs[k], "_path$1.startsWith", "_path.startsWith"); esm != *r.Esm[k] {
				t.Errorf("%s %s: the import build's record differs otherwise:\n%s\n%s", env.Name, kase.Name, *r.Cjs[k], *r.Esm[k])
			}
		}
	}
	if n == 0 {
		t.Fatal("no cases")
	}
}

// TestParityExports checks the recorded exports of both builds of both entry points.
func TestParityExports(t *testing.T) {
	c, e := spec.Load(t)
	for i, env := range c.PatheEnv {
		var r row
		spec.Decode(spec.Record(e.Pathe[i][1]), &r)
		entries := map[string][]any{}
		var names []string
		for _, f := range funcs {
			if f.name == "sep" {
				entries[f.name] = []any{f.name, "string"}
			} else {
				entries[f.name] = []any{f.name, "function", float64(jsvalue.Float(js.Get(f.fn, "length"))), f.name}
			}
			names = append(names, f.name)
		}
		for _, k := range []string{"default", "delimiter", "posix", "win32"} {
			entries[k] = []any{k, "object"}
			names = append(names, k)
		}
		entries["delimiter"] = []any{"delimiter", "string"}
		cjs := []any{[]any{"(module)", "object"}}
		for _, k := range names {
			cjs = append(cjs, entries[k])
		}
		cjs = append(cjs, []any{"__esModule", true})
		sorted := append([]string(nil), names...)
		sort.Strings(sorted)
		esm := []any{[]any{"(module)", "object"}}
		for _, k := range sorted {
			esm = append(esm, entries[k])
		}
		utilsWant := []any{[]any{"(module)", "object"}, []any{"filename", "function", 1.0, "filename"},
			[]any{"normalizeAliases", "function", 1.0, "normalizeAliases"},
			[]any{"resolveAlias", "function", 2.0, "resolveAlias"},
			[]any{"reverseResolveAlias", "function", 2.0, "reverseResolveAlias"}}
		for j, want := range []any{cjs, utilsWant, esm, utilsWant} {
			if !spec.Same(want, r.Exports[j]) {
				t.Errorf("%s: exports %d recorded %s", env.Name, j, r.Exports[j])
			}
		}
	}
}
