package hooks_test

import (
	"reflect"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/preactspec"
	"github.com/gav4you/npmgo/pkgs/preact"
	"github.com/gav4you/npmgo/pkgs/preact/hooks"
)

// The hooks through the Go API, with Go funcs for the component, the effects, their cleanups and the memo
// factories (the parity cases use the case language's functions).
func TestHooksWithGoFuncs(t *testing.T) {
	env := preactspec.NewTestEnv(t, "../../..")
	defer env.Close()

	var log []string
	var set, dispatch func(any)
	var ref *preact.Ref
	computed := 0
	counter := func(props *preact.Object) any {
		s := hooks.UseState(func() any { return 1.0 }) // a lazy initial state
		n := s[0].(float64)
		set = func(v any) { jsvalue.Call(s[1], v) }
		r := hooks.UseReducer(func(state, action any) any { return state.(float64) + action.(float64) }, 100.0)
		dispatch = func(v any) { jsvalue.Call(r[1], v) }
		ref = hooks.UseRef("kept").(*preact.Ref)
		double := hooks.UseMemo(func() any { computed++; return n * 2 }, []any{n})
		hooks.UseLayoutEffect(func() any {
			log = append(log, "layout "+jsvalue.ToString(n))
			return nil
		}, []any{n})
		hooks.UseEffect(func() any {
			log = append(log, "effect "+jsvalue.ToString(n))
			return func() { log = append(log, "cleanup "+jsvalue.ToString(n)) }
		}, []any{n})
		return preact.H("p", nil, jsvalue.ToString(n), "/", jsvalue.ToString(double), "/", jsvalue.ToString(r[0]))
	}
	preact.Render(preact.H(counter, nil), env.Root())
	if got := env.HTML(); got != `<div id="root"><p>1/2/100</p></div>` {
		t.Fatalf("first render: %s", got)
	}
	ref.Current = "changed"
	env.Run() // the effect runs after the frame timeout
	if now := env.Loop().Now(); now != 36 {
		t.Errorf("the effect ran at %d ms, want 36 (the 35 ms frame timeout, then a timer)", now)
	}
	set(1.0) // the same state: no render
	env.Flush()
	set(func(prev any) any { return prev.(float64) + 4 })
	dispatch(5.0)
	env.Flush()
	if got := env.HTML(); got != `<div id="root"><p>5/10/105</p></div>` {
		t.Fatalf("after the updates: %s", got)
	}
	env.Run()
	preact.Render(nil, env.Root())
	want := []string{"layout 1", "effect 1", "layout 5", "cleanup 1", "effect 5", "cleanup 5"}
	if !reflect.DeepEqual(log, want) {
		t.Errorf("log\n got %v\nwant %v", log, want)
	}
	if computed != 2 || ref.Current != "changed" {
		t.Errorf("the memo was computed %d times (want 2); the ref holds %v", computed, ref.Current)
	}
}

// Dependencies that are Go funcs compare by function object: two closures of one literal are two functions, as
// two evaluations of a JavaScript function expression are.
func TestClosureDependencies(t *testing.T) {
	env := preactspec.NewTestEnv(t, "../../..")
	defer env.Close()

	computed := 0
	handler := func(n int) func() int { return func() int { return n } }
	shared := handler(0)
	comp := func(props *preact.Object) any {
		hooks.UseMemo(func() any { computed++; return nil }, []any{props.Get("f")})
		return nil
	}
	for _, f := range []any{shared, shared, handler(1), handler(1)} {
		preact.Render(preact.H(comp, preact.Obj("f", f)), env.Root())
	}
	if computed != 3 {
		t.Errorf("the memo was computed %d times, want 3: once, not for the same closure, then once for each new closure", computed)
	}
}

// frameHost is a host with requestAnimationFrame, as a browser has (Node, where the parity cases are recorded,
// has none).
type frameHost struct {
	preact.Host
	frames    map[int]func()
	next      int
	cancelled []any
}

func (h *frameHost) RequestAnimationFrame(fn func()) any {
	h.next++
	h.frames[h.next] = fn
	return h.next
}

func (h *frameHost) CancelAnimationFrame(id any) {
	h.cancelled = append(h.cancelled, id)
	delete(h.frames, id.(int))
}

// With requestAnimationFrame, effects run in a timer after the next frame, and the 35 ms fallback is cleared; with
// no frame (a hidden tab) the fallback runs them and cancels the frame.
func TestEffectsAfterAnimationFrame(t *testing.T) {
	env := preactspec.NewTestEnv(t, "../../..")
	defer env.Close()
	host := &frameHost{Host: preact.CurrentHost, frames: map[int]func(){}}
	preact.CurrentHost = host

	var log []string
	comp := func(props *preact.Object) any {
		hooks.UseEffect(func() any { log = append(log, "effect "+jsvalue.ToString(props.Get("n"))); return nil })
		return nil
	}
	preact.Render(preact.H(comp, preact.Obj("n", 1.0)), env.Root())
	if len(host.frames) != 1 || env.Loop().Pending() != 1 {
		t.Fatalf("%d frames and %d timers are pending, want 1 and 1", len(host.frames), env.Loop().Pending())
	}
	host.frames[1]() // the browser paints
	if env.Loop().Pending() != 1 || len(log) != 0 {
		t.Fatalf("after the frame %d timers are pending (want 1: the fallback is cleared, the flush is queued); log %v", env.Loop().Pending(), log)
	}
	env.Run()
	if now := env.Loop().Now(); now != 1 || !reflect.DeepEqual(log, []string{"effect 1"}) {
		t.Fatalf("the effect ran at %d ms (want 1): %v", now, log)
	}
	if !reflect.DeepEqual(host.cancelled, []any{1}) {
		t.Errorf("cancelled frames %v, want [1] (done cancels its own frame)", host.cancelled)
	}

	// no frame fires: the timeout runs the effects and cancels the frame
	preact.Render(preact.H(comp, preact.Obj("n", 2.0)), env.Root())
	env.Run()
	if now := env.Loop().Now(); now != 1+35+1 || !reflect.DeepEqual(log, []string{"effect 1", "effect 2"}) {
		t.Errorf("the second effect ran at %d ms (want 37): %v", now, log)
	}
	if !reflect.DeepEqual(host.cancelled, []any{1, 2}) || len(host.frames) != 0 {
		t.Errorf("cancelled frames %v, pending %d", host.cancelled, len(host.frames))
	}
}
