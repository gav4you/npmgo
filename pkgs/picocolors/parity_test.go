package picocolors

import (
	"encoding/json"
	"testing"

	"github.com/gav4you/npmgo/internal/smallutilsspec"
)

// TestParityExports checks the recording of the module's exports (as loaded in the oracle's process of the cases: a
// Linux process without colour).
func TestParityExports(t *testing.T) {
	_, e := smallutilsspec.Load(t)
	want := []any{[]any{"(module)", "object"}, []any{"isColorSupported", "boolean"}}
	for _, n := range Names[1:] {
		want = append(want, []any{n, "function", 1.0, "String"})
	}
	want = append(want, []any{"createColors", "function", 0.0, "createColors"})
	if !smallutilsspec.Same(want, e.Exports["picocolors"]) {
		t.Errorf("recorded %s", e.Exports["picocolors"])
	}
}

// colorsRecord is the oracle's colorsRecord: isColorSupported, the keys, and what each formatter gives for each input.
func colorsRecord(c *Colors, keys []string, st *smallutilsspec.State, inputs []json.RawMessage) map[string]any {
	values := []any{}
	for _, in := range inputs {
		values = append(values, st.Build(in))
	}
	outputs := []any{}
	for _, name := range Names[1:] {
		f := c.Get(name).(Formatter)
		results := []any{}
		for _, v := range values {
			func() {
				defer func() {
					if r := recover(); r != nil {
						results = append(results, map[string]any{"throw": smallutilsspec.ErrorOf(r, nil)})
					}
				}()
				results = append(results, f(v))
			}()
		}
		outputs = append(outputs, []any{name, results})
	}
	return map[string]any{"isColorSupported": st.Describe(c.IsColorSupported), "keys": keys, "outputs": outputs}
}

// TestParityEnv loads the module under each environment row: isColorSupported, its keys and every formatter over
// the inputs.
func TestParityEnv(t *testing.T) {
	c, e := smallutilsspec.Load(t)
	keys := append(append([]string{}, Names...), "createColors")
	for i, row := range c.Env {
		m := Load(Env{Argv: row.Argv, Env: row.Env, Platform: row.Platform, StdoutTTY: row.StdoutTTY})
		got := colorsRecord(m.Colors, keys, smallutilsspec.NewState(), c.PicoInputs)
		var rec map[string]json.RawMessage
		smallutilsspec.Decode(smallutilsspec.Record(e.Env[i][1]), &rec)
		for _, k := range []string{"isColorSupported", "keys", "outputs"} {
			if !smallutilsspec.Same(got[k], rec[k]) {
				t.Errorf("%s: %s:\n got %s\nwant %s", row.Name, k, smallutilsspec.JSON(got[k]), rec[k])
			}
		}
		if string(rec["createColors"]) != `"function"` {
			t.Errorf("%s: createColors recorded %s", row.Name, rec["createColors"])
		}
	}
}

// TestParityCreateColors runs createColors with each case's arguments, in the oracle's process of the cases (whose
// isColorSupported is false).
func TestParityCreateColors(t *testing.T) {
	c, e := smallutilsspec.Load(t)
	m := Load(Env{Argv: []string{"node", "/app/index.js"}, Env: map[string]string{}, Platform: "linux"})
	for i, kase := range c.PicoCreate {
		st := smallutilsspec.NewState()
		args := []any{}
		for _, a := range kase.Args {
			args = append(args, st.Build(a))
		}
		got := colorsRecord(m.CreateColors(args...), Names, st, c.PicoInputs)
		if want := smallutilsspec.Record(e.PicoCreate[i][1]); !smallutilsspec.Same(got, want) {
			t.Errorf("%s:\n got %s\nwant %s", kase.Name, smallutilsspec.JSON(got), want)
		}
	}
}
