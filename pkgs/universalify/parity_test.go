package universalify

import (
	"testing"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsloop"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jspromise"
	"github.com/gav4you/npmgo/internal/jsvalue"
	spec "github.com/gav4you/npmgo/internal/smallutils3spec"
)

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	want := []any{[]any{"(module)", "object"}, []any{"fromCallback", "function", 1.0, ""}, []any{"fromPromise", "function", 1.0, ""}}
	if !spec.Same(want, e.Exports["universalify"]) {
		t.Errorf("recorded %s", e.Exports["universalify"])
	}
}

// module is the programs' module on a virtual loop, whose unhandled rejections Drain gives.
func module() spec.Module {
	loop := jsloop.NewVirtual(0)
	var unhandled []any
	loop.OnUnhandledRejection = func(reason any) { unhandled = append(unhandled, reason) }
	return spec.Module{
		Call: func(fn string, args []any) (any, bool) {
			switch fn {
			case "fromCallback":
				return FromCallback(loop, spec.Arg(args, 0)), true
			case "fromPromise":
				return FromPromise(loop, spec.Arg(args, 0)), true
			}
			return nil, false
		},
		Apply: func(f any, this any, args []any) any { return jsop.Call(f, this, "w", args...) },
		Get:   func(v any, key string) any { return jsop.Get(v, key) },
		Set:   func(v any, key string, value any) { js.Set(v, key, value) },
		Settle: func(p any, fulfilled, rejected func(any)) {
			p.(*jspromise.Promise).Then(
				func(v any) any { fulfilled(v); return jsvalue.Undefined{} },
				func(r any) any { rejected(r); return jsvalue.Undefined{} })
		},
		Drain: func() []any {
			loop.RunMicrotasks()
			out := unhandled
			unhandled = nil
			return out
		},
		Queue: loop,
	}
}

// TestParityPrograms runs the recorded programs, each on a loop of its own.
func TestParityPrograms(t *testing.T) {
	c, e := spec.Load(t)
	n := 0
	for i, p := range c.Programs {
		if p.Pkg != "universalify" {
			continue
		}
		n++
		got := spec.RunProgram(&p, module(), nil)
		if want := spec.Record(e.Programs[i][1]); !spec.Same(got, want) {
			t.Errorf("%s:\n got %s\nwant %s", p.Name, spec.JSON(got), want)
		}
	}
	if n == 0 {
		t.Fatal("no programs")
	}
}
