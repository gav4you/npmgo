// Copyright (c) 2015-present Jason Miller. MIT License; see LICENSE.
// Translated to Go by the npmgo contributors from preact 10.28.4, compat/scheduler.js.

// Package scheduler is preact/compat/scheduler: the experimental React APIs exported from the "scheduler" npm
// package that some libraries use although they are marked unstable. It is not a full replacement for the scheduler
// package; it has the shims that make those libraries work with Preact.
package scheduler

import (
	"time"

	"github.com/gav4you/npmgo/internal/js"
)

// The priority levels (unstable_ImmediatePriority ... unstable_IdlePriority).
const (
	UnstableImmediatePriority    = 1
	UnstableUserBlockingPriority = 2
	UnstableNormalPriority       = 3
	UnstableLowPriority          = 4
	UnstableIdlePriority         = 5
)

// UnstableRunWithPriority is unstable_runWithPriority(priority, callback): it calls callback, without arguments,
// and returns what it returns. The priority is not used.
func UnstableRunWithPriority(priority any, callback any) any {
	return js.Call(callback, "callback")
}

// timeOrigin is the time origin of performance.now: when the program started.
var timeOrigin = time.Now()

// UnstableNow is unstable_now, which is performance.now bound to performance: the milliseconds since the program
// started, with a fraction, on a monotonic clock.
func UnstableNow() float64 {
	return float64(time.Since(timeOrigin).Nanoseconds()) / 1e6
}
