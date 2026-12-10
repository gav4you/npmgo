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

// A []byte is a Uint8Array to the field's methods: remove filters it into a new typed array, a typed array among
// the values has an includes that finds neither a comma nor a space, and add finds no push.
func TestFieldBytes(t *testing.T) {
	b := []byte{1, 2, 1}
	f := protocolhttp.NewField(jsvalue.NewObject("name", "n", "values", b))
	f.Remove(1.0)
	kept, ok := f.Values.(*jsvalue.TypedArray)
	if !ok || kept.Kind() != jsvalue.Uint8Array || kept.Length() != 1 || kept.At(0) != 2.0 || len(b) != 3 || b[0] != 1 {
		t.Errorf("remove from a []byte: %#v (the bytes %v)", f.Values, b)
	}
	f.Remove("2") // strict equality: the string is not the number
	if f.Values.(*jsvalue.TypedArray).Length() != 1 {
		t.Errorf("remove compares strictly")
	}
	g := protocolhttp.NewField(jsvalue.NewObject("name", "n", "values", []any{[]byte{1, 2}, "a b"}))
	if got := g.String(); got != `1,2, "a b"` {
		t.Errorf("toString with a []byte value: %q", got)
	}
	func() {
		defer func() {
			if e, _ := recover().(*jsvalue.TypeError); e == nil || e.Message != "this.values.push is not a function" {
				t.Errorf("add to a []byte: %v", e)
			}
		}()
		f.Add(3.0)
	}()
}

// values is a host object whose map gives what join then returns.
type mapped struct{ join any }

func (m *mapped) Get(name string) any {
	switch name {
	case "map":
		return func(func(any) any) any { return m }
	case "join":
		return func(string) any { return m.join }
	}
	return jsvalue.Undefined{}
}

// toString returns what the values' join returns, as it is; String is its string.
func TestFieldToStringValue(t *testing.T) {
	f := protocolhttp.NewField(jsvalue.NewObject("name", "n", "values", &mapped{join: 5.0}))
	if got := f.ToString(); got != 5.0 {
		t.Errorf("ToString() = %#v", got)
	}
	if got := f.String(); got != "5" {
		t.Errorf("String() = %q", got)
	}
	if got := js.Call(js.Get(f, "toString"), "f.toString"); got != 5.0 {
		t.Errorf("the method toString gives %#v", got)
	}
	f.Set(jsvalue.NewArray("a", "b,c"))
	if got := f.ToString(); got != `a, "b,c"` {
		t.Errorf("ToString() = %#v", got)
	}
}

// A collection given as the options has an inherited values method, which is the field's values.
func TestFieldOfCollection(t *testing.T) {
	values := func(options any) any { return protocolhttp.NewField(options).Values }
	a, ok := values([]any{"a"}).(*protocolhttp.Method)
	if !ok || a.Of != "Array.prototype" || a.Name != "values" || jsvalue.TypeOf(a) != "function" {
		t.Fatalf("new Field(array).values = %#v", a)
	}
	if values(jsvalue.NewArray()) != any(a) {
		t.Errorf("every array inherits the same function")
	}
	for name, v := range map[string]any{"%TypedArray%.prototype": []byte{1}, "Set.prototype": jsvalue.NewSet(), "Map.prototype": jsvalue.NewMap()} {
		if m, _ := values(v).(*protocolhttp.Method); m == nil || m.Of != name || m == a {
			t.Errorf("new Field(%T).values = %#v", v, m)
		}
	}
	for _, v := range []any{(*jsvalue.Set)(nil), (*jsvalue.Map)(nil), (*jsvalue.TypedArray)(nil)} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("new Field(%T(nil)) does not throw", v)
				}
			}()
			protocolhttp.NewField(v)
		}()
	}
	// an own values wins
	if got := values(jsvalue.NewObject("values", "v")); got != "v" {
		t.Errorf("an object's own values: %#v", got)
	}
}

// The instances as host objects: `in` finds their own properties, their class's methods and what every object
// inherits; the methods read as properties are the methods.
func TestHostObjects(t *testing.T) {
	f := protocolhttp.NewField(jsvalue.NewObject("name", "n", "values", jsvalue.NewArray("a")))
	for name, want := range map[string]bool{"name": true, "kind": true, "values": true, "add": true, "set": true, "remove": true,
		"toString": true, "get": true, "valueOf": true, "push": false, "value": false, "": false} {
		if got := js.Has(f, name); got != want {
			t.Errorf("%q in field = %v", name, got)
		}
	}
	js.Call(js.Get(f, "add"), "f.add", "b")
	js.Call(js.Get(f, "remove"), "f.remove", "a")
	if got := js.Call(js.Get(f, "get"), "f.get").(*jsvalue.Array); got.Len() != 1 || got.At(0) != "b" {
		t.Errorf("add, remove and get read as properties: %v", got.Items())
	}
	js.Call(js.Get(f, "set"), "f.set", jsvalue.NewArray("x y"))
	if got := js.Call(js.Get(f, "toString"), "f.toString"); got != `"x y"` {
		t.Errorf("set and toString read as properties: %v", got)
	}
	if keys := f.Keys(); len(keys) != 3 || keys[0] != "name" || keys[1] != "kind" || keys[2] != "values" {
		t.Errorf("a field's own keys: %v", keys)
	}
	r := protocolhttp.NewHttpResponse(jsvalue.NewObject())
	for name, want := range map[string]bool{"statusCode": true, "reason": true, "headers": true, "body": true, "hasOwnProperty": true,
		"status": false, "method": false} {
		if got := js.Has(r, name); got != want {
			t.Errorf("%q in response = %v", name, got)
		}
	}
	if keys := r.Keys(); len(keys) != 4 || keys[0] != "statusCode" || keys[3] != "body" {
		t.Errorf("a response's own keys: %v", keys)
	}
	c := protocolhttp.GetHttpHandlerExtensionConfiguration(jsvalue.NewObject("httpHandler", "h"))
	for name, want := range map[string]bool{"setHttpHandler": true, "httpHandler": true, "updateHttpClientConfig": true,
		"httpHandlerConfigs": true, "toString": true, "handler": false} {
		if got := js.Has(c, name); got != want {
			t.Errorf("%q in configuration = %v", name, got)
		}
	}
	js.Call(js.Get(c, "setHttpHandler"), "c.setHttpHandler", "h2")
	if got := js.Call(js.Get(c, "httpHandler"), "c.httpHandler"); got != "h2" {
		t.Errorf("the configuration's methods read as properties: %v", got)
	}
	if protocolhttp.ObjectPrototype.String() != "Object.prototype" {
		t.Errorf("Object.prototype's name")
	}
}

// Each kind of collection's values method names where it comes from.
func TestMethodNames(t *testing.T) {
	for of, v := range map[string]any{"Array.prototype": []any{}, "%TypedArray%.prototype": jsvalue.NewTypedArray(jsvalue.Int16Array, jsvalue.NewArrayBuffer(make([]byte, 2)), 0),
		"Set.prototype": jsvalue.NewSet(), "Map.prototype": jsvalue.NewMap()} {
		m, _ := protocolhttp.NewField(v).Values.(*protocolhttp.Method)
		if m == nil || m.Of != of || m.Name != "values" || m.JSTypeOf() != "function" {
			t.Errorf("new Field(%T).values = %#v", v, m)
		}
	}
}

// A nil pointer of a Go type is null: the field's methods read a method of null, as JavaScript does.
func TestNilValues(t *testing.T) {
	for _, values := range []any{(*jsvalue.Array)(nil), (*jsvalue.TypedArray)(nil), nil} {
		for method, call := range map[string]func(f *protocolhttp.Field){
			"push":   func(f *protocolhttp.Field) { f.Add("x") },
			"filter": func(f *protocolhttp.Field) { f.Remove("x") },
			"map":    func(f *protocolhttp.Field) { f.ToString() },
		} {
			f := protocolhttp.NewField(jsvalue.NewObject("name", "n", "values", "v"))
			f.Set(values)
			func() {
				defer func() {
					want := "Cannot read properties of null (reading '" + method + "')"
					if e, _ := recover().(*jsvalue.TypeError); e == nil || e.Message != want {
						t.Errorf("%T values, %s: %v, want %q", values, method, e, want)
					}
				}()
				call(f)
			}()
		}
	}
}

// clone is a method of the request's class: `in` finds it, and read as a property it clones the request.
func TestCloneAsAProperty(t *testing.T) {
	r := protocolhttp.NewHttpRequest(jsvalue.NewObject("method", "PUT"))
	for name, want := range map[string]bool{"clone": true, "method": true, "body": true, "isPrototypeOf": true, "clon": false, "statusCode": false} {
		if got := js.Has(r, name); got != want {
			t.Errorf("%q in request = %v", name, got)
		}
	}
	c, ok := js.Call(js.Get(r, "clone"), "r.clone").(*protocolhttp.HttpRequest)
	if !ok || c == r || c.Method != "PUT" {
		t.Errorf("r.clone() read as a property: %#v", c)
	}
	if !jsvalue.IsUndefined(js.Get(r, "clon")) {
		t.Errorf("a name that is no property reads undefined")
	}
}
