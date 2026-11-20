package scheduler_test

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/pkgs/preact/compat/scheduler"
)

// The parity cases of the compat configuration cover this package (see internal/preactspec/compatapi); this is
// its Go API with plain Go funcs.
func TestScheduler(t *testing.T) {
	calls := 0
	got := scheduler.UnstableRunWithPriority(scheduler.UnstableNormalPriority, func() any { calls++; return "done" })
	if got != "done" || calls != 1 {
		t.Errorf("UnstableRunWithPriority returned %v after %d calls", got, calls)
	}
	func() {
		defer func() {
			if e, ok := recover().(*jsvalue.TypeError); !ok || e.Message != "callback is not a function" {
				t.Errorf("a callback that is not a function threw %#v", e)
			}
		}()
		scheduler.UnstableRunWithPriority(scheduler.UnstableIdlePriority, 5)
	}()
	a := scheduler.UnstableNow()
	b := scheduler.UnstableNow()
	if a < 0 || b < a {
		t.Errorf("UnstableNow ran backwards: %v then %v", a, b)
	}
}
