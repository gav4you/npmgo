package micromarkutilsymbol

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/gav4you/npmgo/internal/jsnum"
	"github.com/gav4you/npmgo/internal/jsvalue"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// TestParity diffs micromark-util-symbol 2.0.1, as parity/oracle_micromark.cjs records it, against the port: the
// module's exports, and for each of the four tables every key in key order with its value and the value's kind
// (number, string or null).
func TestParity(t *testing.T) {
	raw, err := os.ReadFile("../../parity/micromark/expected.json")
	if err != nil {
		t.Fatal(err)
	}
	var expected struct {
		Packages map[string]string
		Symbol   struct {
			Exports                         []string
			Codes, Constants, Types, Values [][2]json.RawMessage
		}
	}
	if err := json.Unmarshal(raw, &expected); err != nil {
		t.Fatal(err)
	}
	if v := expected.Packages["micromark-util-symbol"]; v != "2.0.1" {
		t.Errorf("the recording is of micromark-util-symbol %q, want 2.0.1", v)
	}
	e := expected.Symbol
	tables := []struct {
		name  string
		table any
		want  [][2]json.RawMessage
	}{
		{"codes", Codes, e.Codes},
		{"constants", Constants, e.Constants},
		{"types", Types, e.Types},
		{"values", Values, e.Values},
	}
	if len(e.Exports) != len(tables) {
		t.Fatalf("js exports %v", e.Exports)
	}
	checks := 0
	for i, tab := range tables {
		checks++
		if e.Exports[i] != tab.name {
			t.Errorf("export %d: js %s, go %s", i, e.Exports[i], tab.name)
		}
		got := encTable(t, tab.table)
		if len(got) != len(tab.want) {
			t.Errorf("%s: go has %d keys, js %d", tab.name, len(got), len(tab.want))
		}
		for j := 0; j < len(got) && j < len(tab.want); j++ {
			checks++
			want := canonical(t, tab.want[j][0]) + ":" + canonical(t, tab.want[j][1])
			if got[j] != want {
				t.Errorf("%s #%d: go %s, js %s", tab.name, j, got[j], want)
			}
		}
	}
	t.Logf("%d checks", checks)
}

// encTable renders a table's fields in order as "key":value, the key from the js tag and the value as JSON writes it.
func encTable(t *testing.T, table any) []string {
	rv := reflect.ValueOf(table)
	var out []string
	for i := 0; i < rv.NumField(); i++ {
		f := rv.Type().Field(i)
		key := f.Tag.Get("js")
		if key == "" {
			t.Fatalf("field %s has no js tag", f.Name)
		}
		if want := strings.ToUpper(key[:1]) + key[1:]; f.Name != want {
			t.Errorf("field %s should be named %s", f.Name, want)
		}
		var v string
		switch x := rv.Field(i).Interface().(type) {
		case micromarkutiltypes.Code:
			if x.IsNull() {
				v = "null"
			} else {
				v = jsnum.String(x.Value())
			}
		case float64:
			v = jsnum.String(x)
		case string:
			v = jsvalue.JSONQuote(x)
		default:
			t.Fatalf("field %s has type %T", f.Name, x)
		}
		out = append(out, jsvalue.JSONQuote(key)+":"+v)
	}
	return out
}

// canonical re-encodes a recorded JSON value as JSON.stringify writes it (the recording is JSON.stringify's output,
// so this only normalizes how encoding/json hands it over).
func canonical(t *testing.T, raw json.RawMessage) string {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatal(err)
	}
	switch x := v.(type) {
	case nil:
		return "null"
	case float64:
		return jsnum.String(x)
	case string:
		return jsvalue.JSONQuote(x)
	}
	t.Fatalf("unexpected recorded value %s", raw)
	return ""
}
