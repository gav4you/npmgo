package jsre

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

// TestNotModelled checks the panics for the flags i, m, u and v and for a backreference.
func TestNotModelled(t *testing.T) {
	for _, c := range [][2]string{{"a", "i"}, {"a", "m"}, {"a", "u"}, {"a", "v"}, {"(a)\\1", ""}} {
		func() {
			defer func() {
				if _, ok := recover().(*jsvalue.Error); !ok {
					t.Errorf("%v: no Error", c)
				}
			}()
			Compile(c[0], c[1])
		}()
	}
}
