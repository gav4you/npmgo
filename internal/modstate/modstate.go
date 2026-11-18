// Package modstate resets the module-level state of ports whose JavaScript originals keep state in their
// modules (counters, queues, the component being rendered), so that a parity test can start each case as if the
// modules had been freshly loaded, as its oracle does.
//
// Written for this project (MIT, Copyright (c) 2026 npmgo contributors).
package modstate

import "sync"

var (
	mu     sync.Mutex
	resets []func()
)

// Register adds a module's reset function; packages call it from init, so resets run in initialisation order.
func Register(reset func()) {
	mu.Lock()
	defer mu.Unlock()
	resets = append(resets, reset)
}

// Reset runs every registered reset function.
func Reset() {
	mu.Lock()
	list := append([]func(){}, resets...)
	mu.Unlock()
	for _, f := range list {
		f()
	}
}
