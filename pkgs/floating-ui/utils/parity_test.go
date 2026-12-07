package utils

import (
	"testing"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
	spec "github.com/gav4you/npmgo/internal/smallutils3spec"
)

// exports are the module's exports in the order of the UMD bundle (and of the import build's namespace), with their
// lengths (-1 for the arrays).
var exports = []struct {
	name   string
	length float64
}{{"alignments", -1}, {"clamp", 3}, {"createCoords", 1}, {"evaluate", 2}, {"expandPaddingObject", 1}, {"floor", 1},
	{"getAlignment", 1}, {"getAlignmentAxis", 1}, {"getAlignmentSides", 3}, {"getAxisLength", 1},
	{"getExpandedPlacements", 1}, {"getOppositeAlignmentPlacement", 1}, {"getOppositeAxis", 1},
	{"getOppositeAxisPlacements", 4}, {"getOppositePlacement", 1}, {"getPaddingObject", 1}, {"getSide", 1},
	{"getSideAxis", 1}, {"max", 2}, {"min", 2}, {"placements", -1}, {"rectToClientRect", 1}, {"round", 1}, {"sides", -1}}

// TestParityExports checks the recording of the module's exports (both builds), its arrays, and that min, max, round
// and floor are the functions of Math.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	want := []any{[]any{"(module)", "object"}}
	for _, x := range exports {
		if x.length < 0 {
			want = append(want, []any{x.name, "object"})
		} else {
			want = append(want, []any{x.name, "function", x.length, x.name})
		}
	}
	for _, k := range []string{"@floating-ui/utils", "@floating-ui/utils (import)"} {
		if !spec.Same(want, e.Exports[k]) {
			t.Errorf("%s: recorded %s", k, e.Exports[k])
		}
	}
	got := []any{[]any{"sides", Sides.Items(), Sides.Items()}, []any{"alignments", Alignments.Items(), Alignments.Items()},
		[]any{"placements", Placements.Items(), Placements.Items()}}
	var rec any
	spec.Identity(t, e, "@floating-ui/utils constants", &rec)
	if !spec.Same(got, []byte(spec.JSON(rec))) {
		t.Errorf("got %s, recorded %s", spec.JSON(got), spec.JSON(rec))
	}
	var math [][3]any
	spec.Identity(t, e, "@floating-ui/utils Math", &math)
	for _, m := range math {
		if m[1] != true || m[2] != true {
			t.Errorf("%v is not the function of Math", m[0])
		}
	}
}

// TestParityCalls runs the recorded calls.
func TestParityCalls(t *testing.T) {
	a := spec.Arg
	fns := map[string]func([]any) any{
		"fui.getSide":                       func(x []any) any { return GetSide(a(x, 0)) },
		"fui.getAlignment":                  func(x []any) any { return GetAlignment(a(x, 0)) },
		"fui.getSideAxis":                   func(x []any) any { return GetSideAxis(a(x, 0)) },
		"fui.getAlignmentAxis":              func(x []any) any { return GetAlignmentAxis(a(x, 0)) },
		"fui.getOppositePlacement":          func(x []any) any { return GetOppositePlacement(a(x, 0)) },
		"fui.getOppositeAlignmentPlacement": func(x []any) any { return GetOppositeAlignmentPlacement(a(x, 0)) },
		"fui.getExpandedPlacements":         func(x []any) any { return GetExpandedPlacements(a(x, 0)) },
		"fui.getOppositeAxis":               func(x []any) any { return GetOppositeAxis(a(x, 0)) },
		"fui.getAxisLength":                 func(x []any) any { return GetAxisLength(a(x, 0)) },
		"fui.getAlignmentSides": func(x []any) any {
			if len(x) > 2 {
				return GetAlignmentSides(x[0], x[1], x[2])
			}
			return GetAlignmentSides(a(x, 0), a(x, 1))
		},
		"fui.getOppositeAxisPlacements": func(x []any) any {
			return GetOppositeAxisPlacements(a(x, 0), a(x, 1), a(x, 2), a(x, 3))
		},
		"fui.round":               func(x []any) any { return Round(x...) },
		"fui.floor":               func(x []any) any { return Floor(x...) },
		"fui.min":                 func(x []any) any { return Min(x...) },
		"fui.max":                 func(x []any) any { return Max(x...) },
		"fui.clamp":               func(x []any) any { return Clamp(a(x, 0), a(x, 1), a(x, 2)) },
		"fui.createCoords":        func(x []any) any { return CreateCoords(a(x, 0)) },
		"fui.getPaddingObject":    func(x []any) any { return GetPaddingObject(a(x, 0)) },
		"fui.expandPaddingObject": func(x []any) any { return ExpandPaddingObject(a(x, 0)) },
		"fui.evaluate":            func(x []any) any { return Evaluate(a(x, 0), a(x, 1)) },
		"fui.rectToClientRect":    func(x []any) any { return RectToClientRect(a(x, 0)) },
	}
	if n := spec.RunCalls(t, fns, nil); n == 0 {
		t.Fatal("no calls")
	}
}

// TestParityPrograms runs the program that changes a list getOppositeAxisPlacements gives (the module's own) and
// restores it.
func TestParityPrograms(t *testing.T) {
	m := spec.Module{
		Call: func(fn string, args []any) (any, bool) {
			a := func(i int) any { return spec.Arg(args, i) }
			switch fn {
			case "getOppositeAxisPlacements":
				return GetOppositeAxisPlacements(a(0), a(1), a(2), a(3)), true
			case "sides":
				return Sides, true
			case "placements":
				return Placements, true
			case "alignments":
				return Alignments, true
			}
			return nil, false
		},
		Get: func(v any, key string) any { return jsop.Get(v, key) },
		Set: func(v any, key string, value any) {
			if arr, ok := v.(*jsvalue.Array); ok {
				if n, ok := jsvalue.ArrayIndex(key); ok && int(n) < arr.Len() {
					arr.SetAt(int(n), value)
					return
				}
			}
			js.Set(v, key, value)
		},
	}
	if spec.RunPrograms(t, "floatingUi", m, nil) == 0 {
		t.Fatal("no programs")
	}
}
