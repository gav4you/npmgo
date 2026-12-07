package basex

import (
	"testing"

	spec "github.com/gav4you/npmgo/internal/smallutils3spec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	if want := []any{[]any{"(module)", "function", 1.0, "base"}}; !spec.Same(want, e.Exports["base-x"]) {
		t.Errorf("recorded %s", e.Exports["base-x"])
	}
}

// TestParityLogRatios checks that jsLog gives FACTOR and iFACTOR with the bits of V8's Math.log for every
// length an alphabet can have.
func TestParityLogRatios(t *testing.T) {
	_, e := spec.Load(t)
	var rec [][2]any
	spec.Identity(t, e, "Math.log ratios", &rec)
	if len(rec) != 256 {
		t.Fatalf("%d ratios recorded", len(rec))
	}
	for b, r := range rec {
		base := float64(b)
		got := []any{spec.Number(jsLog(base) / jsLog(256)), spec.Number(jsLog(256) / jsLog(base))}
		if !spec.Same(got, []byte(spec.JSON(r))) {
			t.Errorf("base %d: got %s, recorded %s", b, spec.JSON(got), spec.JSON(r))
		}
	}
}

// TestParityCalls runs the recorded calls.
func TestParityCalls(t *testing.T) {
	fns := map[string]func([]any) any{
		"baseX.make":         func(a []any) any { Base(spec.Arg(a, 0)); return "made" },
		"baseX.encode":       func(a []any) any { return Base(spec.Arg(a, 0)).Encode(spec.Arg(a, 1)) },
		"baseX.decode":       func(a []any) any { return Base(spec.Arg(a, 0)).Decode(spec.Arg(a, 1)) },
		"baseX.decodeUnsafe": func(a []any) any { return Base(spec.Arg(a, 0)).DecodeUnsafe(spec.Arg(a, 1)) },
	}
	if n := spec.RunCalls(t, fns, nil); n == 0 {
		t.Fatal("no calls")
	}
}

// TestParityLog checks jsLog against V8's Math.log on numbers of every range.
func TestParityLog(t *testing.T) {
	_, e := spec.Load(t)
	var rec [][2]any
	spec.Identity(t, e, "Math.log values", &rec)
	if len(rec) < 900 {
		t.Fatalf("%d values recorded", len(rec))
	}
	st := spec.NewState()
	for _, r := range rec {
		x := st.Build([]byte(spec.JSON(r[0]))).(float64)
		if got := spec.Number(jsLog(x)); !spec.Same(got, []byte(spec.JSON(r[1]))) {
			t.Errorf("log(%v): got %s, recorded %s", x, spec.JSON(got), spec.JSON(r[1]))
		}
	}
}
