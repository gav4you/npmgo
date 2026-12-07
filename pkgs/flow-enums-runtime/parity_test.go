package flowenumsruntime

import (
	"testing"

	"github.com/gav4you/npmgo/internal/smallutilsspec"
)

// TestParityExports checks the recording of the module's exports: Enum, with Mirrored (not enumerable: the export
// list has the module only).
func TestParityExports(t *testing.T) {
	_, e := smallutilsspec.Load(t)
	want := []any{[]any{"(module)", "function", 1.0, "Enum"}, []any{"Mirrored", "function", 1.0, "EnumMirrored"}}
	if !smallutilsspec.Same(want, e.Exports["flow-enums-runtime"]) {
		t.Errorf("recorded %s", e.Exports["flow-enums-runtime"])
	}
}

// TestParity runs the enum programs: an enum made of members, then its prototype's methods called on it, its own
// property names and the reads of its properties.
func TestParity(t *testing.T) {
	c, e := smallutilsspec.Load(t)
	for i := range c.Enums {
		kase := &c.Enums[i]
		st := smallutilsspec.NewState()
		out := map[string]any{}
		var en *Enum
		func() {
			defer func() {
				if r := recover(); r != nil {
					out["throw"] = smallutilsspec.ErrorOf(r, nil)
				}
			}()
			for _, v := range kase.Vals {
				st.Build(v)
			}
			members := st.Build(kase.Members)
			if kase.Mirrored {
				en = Mirrored(members)
			} else {
				en = New(members)
			}
		}()
		if en != nil {
			ops := []any{}
			for _, op := range kase.Ops {
				var name string
				smallutilsspec.Decode(op[0], &name)
				rec := map[string]any{}
				func() {
					defer func() {
						if r := recover(); r != nil {
							rec["throw"] = smallutilsspec.ErrorOf(r, nil)
						}
					}()
					switch name {
					case "names":
						rec["ret"] = en.OwnPropertyNames()
					case "members":
						list := []any{}
						for _, v := range en.Members() {
							list = append(list, st.Describe(v))
						}
						rec["ret"] = list
					case "isValid":
						rec["ret"] = st.Describe(en.IsValid(st.Build(op[1])))
					case "cast":
						rec["ret"] = st.Describe(en.Cast(st.Build(op[1])))
					case "getName":
						rec["ret"] = st.Describe(en.GetName(st.Build(op[1])))
					case "get":
						rec["ret"] = st.Describe(en.Get(st.Build(op[1])))
					default:
						smallutilsspec.Fail("unknown op " + name)
					}
				}()
				ops = append(ops, rec)
			}
			out["ops"] = ops
		}
		out["log"] = st.Entries()
		if want := smallutilsspec.Record(e.Enums[i][1]); !smallutilsspec.Same(out, want) {
			t.Errorf("%s:\n got %s\nwant %s", kase.Name, smallutilsspec.JSON(out), want)
		}
	}
}
