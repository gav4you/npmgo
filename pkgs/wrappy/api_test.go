package wrappy

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

// TestObjectKeysOfNull checks that a nil Go map (null to the model) has no keys: Object.keys throws for it.
func TestObjectKeysOfNull(t *testing.T) {
	defer func() {
		if e, ok := recover().(*jsvalue.TypeError); !ok || e.Message != "Cannot convert undefined or null to object" {
			t.Errorf("recovered %v", e)
		}
	}()
	ObjectKeys(map[string]int(nil))
}
