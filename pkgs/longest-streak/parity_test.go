package longeststreak

import (
	"testing"

	"github.com/gav4you/npmgo/internal/tomarkdownspec"
)

// TestParityExports checks the recording of the module's exports: longestStreak, a function of two parameters.
func TestParityExports(t *testing.T) {
	_, e := tomarkdownspec.Load(t)
	want := []any{[]any{"longestStreak", "function", []any{2.0, "longestStreak"}}}
	if !tomarkdownspec.Same(want, e.Exports["longest-streak"]) {
		t.Errorf("recorded %s", e.Exports["longest-streak"])
	}
}

// TestParity runs the cases of longestStreak: streaks of one and more characters, astral characters, values and
// substrings of every kind (made strings as the original makes them, and the TypeErrors).
func TestParity(t *testing.T) {
	c, e := tomarkdownspec.Load(t)
	for i := range c.LongestStreak {
		kase := &c.LongestStreak[i]
		st := tomarkdownspec.NewState()
		out := map[string]any{}
		func() {
			defer func() {
				if r := recover(); r != nil {
					out["throw"] = tomarkdownspec.ErrorOf(r)
				}
			}()
			for _, v := range kase.Vals {
				st.Build(v)
			}
			args := []any{}
			for _, a := range kase.Args {
				args = append(args, st.Build(a))
			}
			out["ret"] = st.Describe(LongestStreak(args[0], args[1]))
		}()
		out["log"] = st.Entries()
		if want := tomarkdownspec.Record(e.LongestStreak[i][1]); !tomarkdownspec.Same(out, want) {
			t.Errorf("%s:\n got %s\nwant %s", kase.Name, tomarkdownspec.JSON(out), want)
		}
	}
}
