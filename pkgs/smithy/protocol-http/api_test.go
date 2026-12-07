package protocolhttp_test

import (
	"testing"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
	protocolhttp "github.com/gav4you/npmgo/pkgs/smithy/protocol-http"
	querystringparser "github.com/gav4you/npmgo/pkgs/smithy/querystring-parser"
)

func TestHttpRequest(t *testing.T) {
	r := protocolhttp.NewHttpRequest(jsvalue.NewObject("protocol", "http", "path", "x",
		"query", querystringparser.ParseQueryString("a=1&a=2")))
	if r.Protocol != "http:" || r.Path != "/x" || r.Method != "GET" || r.Hostname != "localhost" {
		t.Errorf("defaults: %+v", r)
	}
	c := r.Clone()
	if c.Headers == r.Headers {
		t.Errorf("clone shares the headers object")
	}
	q := c.Query.(*jsvalue.Object)
	a := q.Get("a").(*jsvalue.Array)
	a.Push("3") // the clone's arrays are copies
	if orig := r.Query.(*querystringparser.Query).Get("a").(*jsvalue.Array); orig.Len() != 2 {
		t.Errorf("clone shares the query's arrays")
	}
	if !protocolhttp.IsHttpRequest(r) || !protocolhttp.IsHttpRequest(c) || protocolhttp.IsHttpResponse(r) {
		t.Errorf("isInstance")
	}
	if js.Get(r, "clone") == nil || !js.Has(r, "body") || len(r.Keys()) != 11 {
		t.Errorf("the request as a host object")
	}
}

func TestFields(t *testing.T) {
	f := protocolhttp.NewField(jsvalue.NewObject("name", "Accept", "values", []any{"a"}))
	f.Add("b c") // a Go slice becomes an array of its elements and the value
	if got := f.String(); got != `a, "b c"` {
		t.Errorf("toString: %q", got)
	}
	if got := jsvalue.ToString(f); got != `a, "b c"` {
		t.Errorf("a field's string is its toString: %q", got)
	}
	fs := protocolhttp.NewFields(jsvalue.NewObject("fields", []any{f}))
	if fs.GetField("ACCEPT") != f || fs.Encoding != "utf-8" {
		t.Errorf("getField")
	}
	if _, isBuiltin := fs.GetField("constructor").(*js.Builtin); !isBuiltin {
		t.Errorf("getField reads what the entries inherit")
	}
	if fs.GetField("__proto__") != protocolhttp.ObjectPrototype {
		t.Errorf("getField(__proto__) is Object.prototype")
	}
	if got := fs.GetByType(0.0); got.Len() != 1 {
		t.Errorf("getByType: %d", got.Len())
	}
}

func TestIsValidHostname(t *testing.T) {
	for s, want := range map[string]bool{"a.b-c": true, "a": false, "-a": false, "A.b": false, "a\xED\xA0\x80b": false} {
		if got := protocolhttp.IsValidHostname(s); got != want {
			t.Errorf("IsValidHostname(%q) = %v", s, got)
		}
	}
}
