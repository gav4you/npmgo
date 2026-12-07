package types_test

import (
	"reflect"
	"testing"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/pkgs/smithy/types"
)

func TestFieldPosition(t *testing.T) {
	if types.FieldPosition_HEADER.String() != "HEADER" || types.FieldPosition_TRAILER.String() != "TRAILER" ||
		types.FieldPosition(2).String() != "" {
		t.Errorf("the reverse mapping")
	}
}

// The configuration is a host object whose methods are the same function at every read.
func TestDefaultClientConfiguration(t *testing.T) {
	c := types.GetDefaultClientConfiguration(jsvalue.NewObject("md5", "M"))
	a, b := js.Get(c, "checksumAlgorithms"), js.Get(c, "checksumAlgorithms")
	if reflect.ValueOf(a).Pointer() != reflect.ValueOf(b).Pointer() || !js.Same(a, b) {
		t.Errorf("checksumAlgorithms reads two functions")
	}
	if c.ChecksumAlgorithms() != c.ChecksumAlgorithms() || c.ChecksumAlgorithms().Len() != 1 {
		t.Errorf("checksumAlgorithms returns one array")
	}
	r := types.ResolveDefaultRuntimeConfig(c)
	if r.Get("md5") != "M" || len(r.Keys()) != 1 {
		t.Errorf("resolve: %v", r.Keys())
	}
	// a key "__proto__" would set the prototype of JavaScript's object, which the model does not have: no property
	c.AddChecksumAlgorithm(jsvalue.NewObject("algorithmId", func() any { return "__proto__" },
		"checksumConstructor", func() any { return jsvalue.NewObject() }))
	if r := types.ResolveDefaultRuntimeConfig(c); r.Has("__proto__") {
		t.Errorf("__proto__ became a property")
	}
}
