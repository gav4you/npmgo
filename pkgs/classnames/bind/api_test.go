package bind

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

func TestBind(t *testing.T) {
	styles := jsvalue.NewObject("a", "A_1", "b", "B_2")
	if got := Bind(styles)("a", "c", map[string]bool{}, jsvalue.NewObject("b", true)); got != "A_1 c B_2" {
		t.Errorf("Bind: %q", got)
	}
	if got := ClassNames("a", []any{"b", 0, "c"}); got != "a b c" {
		t.Errorf("ClassNames: %q", got)
	}
}
