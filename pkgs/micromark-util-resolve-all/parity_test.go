package micromarkutilresolveall

import (
	"encoding/json"
	"reflect"
	"strconv"
	"testing"

	"github.com/gav4you/npmgo/internal/micromarkspec"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

type (
	event   = micromarkutiltypes.Event
	context = micromarkutiltypes.TokenizeContext
)

// TestParity checks ResolveAll against the recording of parity/oracle_micromark_lists.cjs: the original module's
// exports, and the cases' lists of constructs, whose resolvers record each call (which resolver, the array of events
// it was given and its length, and the context) and then add an event to the array and return it, return a new array,
// replace the events, or return undefined.
func TestParity(t *testing.T) {
	e, c := micromarkspec.LoadLists(t)
	e.CheckVersion(t, "micromark-util-resolve-all", "2.0.1")
	want := [][2]string{{"resolveAll", "function"}}
	if got := e.Exports["micromark-util-resolve-all"]; !reflect.DeepEqual(got, want) {
		t.Errorf("the original exports %v, want %v (ResolveAll here)", got, want)
	}
	if len(e.ResolveAll) != len(c.ResolveAll) {
		t.Fatalf("%d cases recorded, %d in the cases", len(e.ResolveAll), len(c.ResolveAll))
	}
	for i, cs := range c.ResolveAll {
		labels := map[*[]*event]string{}
		var log []any
		ctx := micromarkutiltypes.NewTokenizeContext()
		ctx.Events = &[]*event{}
		events := &[]*event{}
		for n := 0; n < cs.Events; n++ {
			*events = append(*events, &event{Kind: "enter", Token: &micromarkutiltypes.Token{Type: "e" + strconv.Itoa(n)}, Context: ctx})
		}
		labels[events] = "initial"
		resolvers := map[string]micromarkutiltypes.Resolver{}
		for id, behaviour := range cs.Resolvers {
			calls := 0
			resolvers[id] = func(list *[]*event, got *context) *[]*event {
				calls++
				if list == nil {
					log = append(log, []any{id, nil, nil, got == ctx})
				} else {
					label, ok := labels[list]
					if !ok {
						label = "unknown"
					}
					log = append(log, []any{id, label, len(*list), got == ctx})
				}
				marker := &event{Kind: "exit", Token: &micromarkutiltypes.Token{Type: id + strconv.Itoa(calls)}, Context: got}
				switch behaviour {
				case "same":
					*list = append(*list, marker)
					return list
				case "new":
					out := append(append([]*event{}, *list...), marker)
					labels[&out] = id + "#" + strconv.Itoa(calls)
					return &out
				case "replace":
					out := []*event{marker}
					labels[&out] = id + "#" + strconv.Itoa(calls)
					return &out
				case "undefined":
					return nil
				}
				t.Fatalf("bad behaviour %q", behaviour)
				return nil
			}
		}
		var constructs []*micromarkutiltypes.Construct
		for _, raw := range cs.Constructs {
			if string(raw) == "null" {
				constructs = append(constructs, nil)
				continue
			}
			var spec map[string]*string
			if err := json.Unmarshal(raw, &spec); err != nil {
				t.Fatalf("bad construct %s", raw)
			}
			cons := &micromarkutiltypes.Construct{}
			if r, ok := spec["r"]; ok && r != nil {
				cons.ResolveAll = resolvers[*r]
			}
			constructs = append(constructs, cons)
		}

		var result map[string]any
		func() {
			defer func() {
				if r := recover(); r != nil {
					e, ok := r.(*TypeError)
					if !ok {
						panic(r)
					}
					result = map[string]any{"t": []any{"TypeError", e.Message}}
				}
			}()
			out := ResolveAll(constructs, events, ctx)
			if out == nil {
				result = map[string]any{"r": nil}
				return
			}
			label, ok := labels[out]
			if !ok {
				label = "unknown"
			}
			list := []any{}
			for _, ev := range *out {
				list = append(list, ev.Kind+":"+ev.Token.Type)
			}
			result = map[string]any{"r": []any{label, list}}
		}()

		wantLog, _ := json.Marshal(e.ResolveAll[i].Log)
		if log == nil {
			log = []any{}
		}
		if !micromarkspec.SameJSON(t, log, wantLog) {
			t.Errorf("case %d: calls %s, want %s", i, micromarkspec.JSON(log), wantLog)
		}
		if !micromarkspec.SameJSON(t, result, e.ResolveAll[i].Result) {
			t.Errorf("case %d: %s, want %s", i, micromarkspec.JSON(result), e.ResolveAll[i].Result)
		}
	}
}
