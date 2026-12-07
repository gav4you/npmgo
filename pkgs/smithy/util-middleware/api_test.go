package utilmiddleware_test

import (
	"reflect"
	"testing"

	"github.com/gav4you/npmgo/internal/jsloop"
	"github.com/gav4you/npmgo/internal/jspromise"
	"github.com/gav4you/npmgo/internal/jsvalue"
	utilmiddleware "github.com/gav4you/npmgo/pkgs/smithy/util-middleware"
)

func TestGetSmithyContext(t *testing.T) {
	ctx := jsvalue.NewObject()
	a := utilmiddleware.GetSmithyContext(ctx)
	if b := utilmiddleware.GetSmithyContext(ctx); a != b || ctx.Get("__smithy_context") != a {
		t.Errorf("the context is made once")
	}
	// on a Go slice the assignment is not kept (a stated limit): each call makes another object
	s := []any{}
	if utilmiddleware.GetSmithyContext(s) == utilmiddleware.GetSmithyContext(s) {
		t.Errorf("a Go slice kept the context")
	}
}

func TestNormalizeProvider(t *testing.T) {
	loop := jsloop.NewVirtual(0)
	f := func() any { return 1 }
	if got := utilmiddleware.NormalizeProvider(loop, f); reflect.ValueOf(got).Pointer() != reflect.ValueOf(f).Pointer() {
		t.Errorf("a function is returned as it is")
	}
	p := utilmiddleware.NormalizeProvider(loop, "v").(func() *jspromise.Promise)
	if p() != p() {
		t.Errorf("the provider returns one promise")
	}
	loop.Run()
	if p().Result() != "v" {
		t.Errorf("the promise holds the value")
	}
}
