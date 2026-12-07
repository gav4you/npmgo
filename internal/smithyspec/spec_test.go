package smithyspec_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/gav4you/npmgo/internal/smithyspec"
	"github.com/gav4you/npmgo/pkgs/smithy/types"
)

// TestAll runs every case against the ports (the per-package parity tests run their own).
func TestAll(t *testing.T) {
	f, e, err := smithyspec.Load()
	if err != nil {
		t.Fatal(err)
	}
	api := smithyspec.Ports()
	bad := 0
	byPrefix := map[string]int{}
	for i := range f.Cases {
		c := &f.Cases[i]
		got := smithyspec.RunWithin(t, c, api)
		if !smithyspec.Same(got, e.Cases[i].Trace) {
			bad++
			byPrefix[strings.SplitN(c.Name, " ", 2)[0]]++
			if bad <= 40 {
				t.Errorf("%s:\n got  %s\n want %s", c.Name, got, e.Cases[i].Trace)
			}
		}
	}
	t.Logf("%d cases, %d mismatches %v", len(f.Cases), bad, byPrefix)
}

// TestExports checks the recorded exports of each module against the ports: every function has a Go counterpart the
// cases call, types' enums are types.Enums(), and SMITHY_CONTEXT_KEY is the constant.
func TestExports(t *testing.T) {
	_, e, err := smithyspec.Load()
	if err != nil {
		t.Fatal(err)
	}
	if e.RecordedWith["node"] != "v25.9.0" {
		t.Errorf("recorded with %v", e.RecordedWith)
	}
	api := smithyspec.Ports()
	enums := map[string]types.Enum{}
	for _, en := range types.Enums() {
		enums[en.Name] = en
	}
	if len(e.Exports) != 12 {
		t.Errorf("%d modules recorded", len(e.Exports))
	}
	for mod, list := range e.Exports {
		for _, raw := range list {
			var entry []json.RawMessage
			json.Unmarshal(raw, &entry)
			var name, typ string
			json.Unmarshal(entry[0], &name)
			json.Unmarshal(entry[1], &typ)
			switch typ {
			case "function":
				key := mod + "/" + name
				if api.Funcs[key] == nil && api.Classes[key] == nil {
					t.Errorf("no Go counterpart of %s", key)
				}
			case "string":
				var v string
				json.Unmarshal(entry[2], &v)
				if mod != "types" || name != "SMITHY_CONTEXT_KEY" || v != types.SMITHY_CONTEXT_KEY {
					t.Errorf("%s.%s = %q", mod, name, v)
				}
			case "object":
				en, ok := enums[name]
				if mod != "types" || !ok {
					t.Errorf("unexpected object export %s.%s", mod, name)
					continue
				}
				var pairs [][2]any
				json.Unmarshal(entry[2], &pairs)
				if len(pairs) != len(en.Keys) {
					t.Errorf("%s: %v, Go %v %v", name, pairs, en.Keys, en.Values)
					continue
				}
				for i, p := range pairs {
					if p[0] != en.Keys[i] || p[1] != en.Values[i] {
						t.Errorf("%s[%d]: %v, Go %s = %v", name, i, p, en.Keys[i], en.Values[i])
					}
				}
				delete(enums, name)
			default:
				t.Errorf("unexpected export %s.%s of type %s", mod, name, typ)
			}
		}
	}
	if len(enums) != 0 {
		t.Errorf("enums not recorded: %v", enums)
	}
}
