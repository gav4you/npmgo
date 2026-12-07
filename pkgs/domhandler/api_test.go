package domhandler

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

// TestCloneProto checks the copies of attribs with an own __proto__ key in the two builds: the import build keeps it
// as an own property; the require build assigns it, which sets the copy's prototype (not modelled) and makes no
// property.
func TestCloneProto(t *testing.T) {
	attribs := jsvalue.NewObject()
	attribs.Set("__proto__", jsvalue.NewObject("x", 1.0))
	attribs.Set("k", "v")
	node := jsvalue.NewObject("type", "tag", "name", "p", "attribs", attribs)
	req := CloneNode(node).(*Node).Get("attribs").(*jsvalue.Object)
	imp := CloneNodeImport(node).(*Node).Get("attribs").(*jsvalue.Object)
	if len(req.Keys()) != 1 || req.Get("k") != "v" {
		t.Errorf("require build: %v", req.Keys())
	}
	if len(imp.Keys()) != 2 || !imp.Has("__proto__") {
		t.Errorf("import build: %v", imp.Keys())
	}
}

// TestDefaultOptions checks that a handler made without options has the one defaultOpts object of the module.
func TestDefaultOptions(t *testing.T) {
	if NewDomHandler().Get("options") != DefaultOptions() {
		t.Error("the default options are not the object of the module")
	}
	if NewElement("p", nil).Class() != "Element" || NewElement("p", nil).JSConstructorName() != "Element" {
		t.Error("class")
	}
	if (&Thrown{Value: "x"}).Error() != "thrown: x" {
		t.Error("Thrown")
	}
}
