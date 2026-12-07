package universalify

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsloop"
	"github.com/gav4you/npmgo/internal/jspromise"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// queue is a microtask queue with no UnhandledRejection.
type queue struct{ tasks []func() }

func (q *queue) QueueMicrotask(f func()) { q.tasks = append(q.tasks, f) }

func (q *queue) run() {
	for len(q.tasks) > 0 {
		f := q.tasks[0]
		q.tasks = q.tasks[1:]
		f()
	}
}

var _ jsloop.Microtasks = (*queue)(nil)

// TestUnhandledPanics checks that a callback that throws, on a queue with no UnhandledRejection, panics with its error
// in the microtask, as the default of Node raises an unhandled rejection.
func TestUnhandledPanics(t *testing.T) {
	q := &queue{}
	fn := jsfunc.New("f", 0, func(any, ...any) any { return jspromise.Resolve(q, 1.0) })
	cb := jsfunc.New("cb", 2, func(any, ...any) any { panic(&jsvalue.Error{Message: "cb"}) })
	FromPromise(q, fn).CallJS(cb)
	defer func() {
		if e, ok := recover().(*jsvalue.Error); !ok || e.Message != "cb" {
			t.Errorf("got %v", e)
		}
	}()
	q.run()
	t.Error("no panic")
}

// TestWrapper checks the wrapper as a function value.
func TestWrapper(t *testing.T) {
	w := FromCallback(&queue{}, jsfunc.New("named", 0, nil))
	if w.JSTypeOf() != "function" || w.Get("name") != "named" || w.Get("length") != 0.0 || !w.Has("name") || !w.Has("call") {
		t.Error("wrapper properties")
	}
}
