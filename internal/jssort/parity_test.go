package jssort

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
	spec "github.com/gav4you/npmgo/internal/smallutils2spec"
)

// rng is the oracle's seeded generator (mulberry32).
func rng(seed uint32) func() float64 {
	a := seed
	return func() float64 {
		a += 0x6d2b79f5
		t := a
		t = (t ^ t>>15) * (t | 1)
		t ^= t + (t^t>>7)*(t|61)
		return float64(t^t>>14) / 4294967296
	}
}

// TestParity runs the recorded sorts: Array.prototype.sort of numbers with comparators of each kind (and with none, by
// their strings), as V8 calls them.
func TestParity(t *testing.T) {
	if spec.RunCalls(t, map[string]func(args []any) any{
		"sort": func(args []any) any {
			items := append([]any(nil), jsvalue.Items(spec.Arg(args, 0))...)
			var calls []any
			next := rng(7)
			kinds := map[string]func(a, b any) float64{
				"sub":  func(a, b any) float64 { return jsvalue.Float(a) - jsvalue.Float(b) },
				"rev":  func(a, b any) float64 { return jsvalue.Float(b) - jsvalue.Float(a) },
				"zero": func(a, b any) float64 { return 0 },
				"random": func(a, b any) float64 {
					return []float64{-1, 0, 1}[int(math.Floor(next()*3))]
				},
			}
			kind := spec.Arg(args, 1).(string)
			if kind == "default" {
				Sort(items, func(x, y any) float64 {
					a, b := jsvalue.ToString(x), jsvalue.ToString(y)
					switch {
					case jsop.Less(a, b):
						return -1
					case jsop.Less(b, a):
						return 1
					}
					return 0
				})
			} else {
				f := kinds[kind]
				Sort(items, func(a, b any) float64 {
					calls = append(calls, a, b)
					return f(a, b)
				})
			}
			if calls == nil {
				calls = []any{}
			}
			raw, _ := json.Marshal(calls)
			return []any{items, float64(len(calls) / 2), spec.Hash(string(raw))}
		},
	}, nil) == 0 {
		t.Fatal("no cases")
	}
}
