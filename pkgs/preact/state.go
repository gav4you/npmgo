// Copyright (c) 2015-present Jason Miller. MIT License; see LICENSE.
// Written for the Go port by the npmgo contributors.

package preact

import (
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/modstate"
)

// resetState puts preact's module-level state back as a fresh load of the module leaves it (the parity tests
// start every case so, as the oracle loads preact afresh for each).
func resetState() {
	vnodeId = 0
	rerenderQueue = nil
	rerenderCount = 0
	prevDebounce = nil
	eventClock = 0
	contextId = 0
	refCleanups = map[any]any{}
	EMPTY_OBJ = &jsvalue.Object{}
}

func init() { modstate.Register(resetState) }
