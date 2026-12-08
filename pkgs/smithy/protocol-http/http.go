// Copyright 2019 Amazon.com, Inc. or its affiliates. All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0
//
// Translated to Go by the npmgo contributors from @smithy/protocol-http 5.3.11 (dist-cjs/index.js; dist-es/
// extensions/httpExtensionConfiguration.js, httpRequest.js, httpResponse.js and isValidHostname.js are the same
// code).

// Package protocolhttp is a Go translation of the npm package @smithy/protocol-http@5.3.11
// (https://github.com/smithy-lang/smithy-typescript): the HTTP request and response of the Smithy TypeScript runtime,
// header and trailer fields, the HTTP handler's extension configuration, and a host-name check. The original copyright
// notice and Apache License 2.0 are preserved in LICENSE.
//
// Values are JavaScript values in npmgo's model (internal/jsvalue): undefined is jsvalue.Undefined{}, null is nil, an
// object a *jsvalue.Object or a host object (see internal/js), an array a *jsvalue.Array or a Go slice. The classes'
// properties are any values, as in JavaScript. Where the original throws, Go panics with the JavaScript error. The
// instances are host objects (internal/js's Getter, Haser and Keyser), so that JavaScript readings of them (clone's
// spread, isInstance's `in` checks) see the original's own properties; a property a JavaScript program would add to an
// instance is not modelled, nor are the classes' prototypes beyond the methods (constructor reads Object's).
//
// The package has one build: Node loads dist-cjs (its "main"), bundlers dist-es (its "module"), which is the same code;
// it has no "exports", "browser" or "react-native" field. dist-es/httpHandler.js and types.js hold no code.
package protocolhttp

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/jsx"
	"github.com/gav4you/npmgo/internal/nodebuf"
)

// HttpHandlerExtensionConfiguration is the object getHttpHandlerExtensionConfiguration returns: four methods over
// runtimeConfig. It is a host object whose own properties are the four methods, each the same function at every read.
type HttpHandlerExtensionConfiguration struct {
	runtimeConfig any
	methods       map[string]any
}

// GetHttpHandlerExtensionConfiguration is getHttpHandlerExtensionConfiguration(runtimeConfig). Nothing is read until a
// method is called.
func GetHttpHandlerExtensionConfiguration(runtimeConfig any) *HttpHandlerExtensionConfiguration {
	c := &HttpHandlerExtensionConfiguration{runtimeConfig: runtimeConfig}
	c.methods = map[string]any{
		"setHttpHandler":         func(handler any) { c.SetHttpHandler(handler) },
		"httpHandler":            func() any { return c.HttpHandler() },
		"updateHttpClientConfig": func(key, value any) { c.UpdateHttpClientConfig(key, value) },
		"httpHandlerConfigs":     func() any { return c.HttpHandlerConfigs() },
	}
	return c
}

var configurationKeys = []string{"setHttpHandler", "httpHandler", "updateHttpClientConfig", "httpHandlerConfigs"}

// SetHttpHandler is setHttpHandler(handler): runtimeConfig.httpHandler = handler, in strict-mode code (V8's TypeError
// for a primitive runtimeConfig, null and undefined).
func (c *HttpHandlerExtensionConfiguration) SetHttpHandler(handler any) {
	jsx.Set(c.runtimeConfig, "httpHandler", handler)
}

// HttpHandler is httpHandler(): runtimeConfig.httpHandler.
func (c *HttpHandlerExtensionConfiguration) HttpHandler() any {
	return jsx.Get(c.runtimeConfig, "httpHandler")
}

// UpdateHttpClientConfig is updateHttpClientConfig(key, value): runtimeConfig.httpHandler?.updateHttpClientConfig(key,
// value), a method call on the handler unless it is null or undefined (V8's TypeError, "runtimeConfig.httpHandler?.
// updateHttpClientConfig is not a function", when it has no such method).
func (c *HttpHandlerExtensionConfiguration) UpdateHttpClientConfig(key, value any) {
	handler := jsx.Get(c.runtimeConfig, "httpHandler")
	if jsvalue.IsNullish(handler) {
		return
	}
	jsx.CallMethod(handler, "updateHttpClientConfig", "runtimeConfig.httpHandler?.updateHttpClientConfig", key, value)
}

// HttpHandlerConfigs is httpHandlerConfigs(): runtimeConfig.httpHandler.httpHandlerConfigs().
func (c *HttpHandlerExtensionConfiguration) HttpHandlerConfigs() any {
	return jsx.CallMethod(jsx.Get(c.runtimeConfig, "httpHandler"), "httpHandlerConfigs",
		"runtimeConfig.httpHandler.httpHandlerConfigs")
}

// Get reads the object's property name.
func (c *HttpHandlerExtensionConfiguration) Get(name string) any {
	if m, ok := c.methods[name]; ok {
		return m
	}
	return js.Get(jsvalue.NewObject(), name)
}

// Has is the `in` check of name.
func (c *HttpHandlerExtensionConfiguration) Has(name string) bool {
	_, ok := c.methods[name]
	return ok || js.ObjectPrototypeNames[name]
}

// Keys lists the own keys, in the original's order.
func (c *HttpHandlerExtensionConfiguration) Keys() []string {
	return append([]string(nil), configurationKeys...)
}

// ResolveHttpHandlerRuntimeConfig is resolveHttpHandlerRuntimeConfig(config): { httpHandler: config.httpHandler() }, a
// method call on config.
func ResolveHttpHandlerRuntimeConfig(config any) *jsvalue.Object {
	return jsvalue.NewObject("httpHandler",
		jsx.CallMethod(config, "httpHandler", "httpHandlerExtensionConfiguration.httpHandler"))
}

// requestKeys are HttpRequest's fields, in the order the class declares them: its own keys.
var requestKeys = []string{"method", "protocol", "hostname", "port", "path", "query", "headers", "username",
	"password", "fragment", "body"}

// HttpRequest is an instance of the original's HttpRequest. Its fields are its own properties, in that order.
type HttpRequest struct {
	Method, Protocol, Hostname, Port, Path, Query, Headers, Username, Password, Fragment, Body any
}

// NewHttpRequest is new HttpRequest(options). options' properties are read in the constructor's order: method (|| "GET"),
// hostname (|| "localhost"), port, query (|| {}), headers (|| {}), body, protocol (a truthy one ends in ":" or gets
// one: options.protocol.slice(-1), then the template `${options.protocol}:`; || "https:"), path (a truthy one starts
// with "/" or gets one: options.path.charAt(0), then `/${options.path}`; || "/"), username, password, fragment. The
// slice and charAt of a value that is no string are its methods (an array's slice gives an array, so ":" is added); a
// value without them panics with V8's TypeError ("options.path.charAt is not a function"). Reading the options of null
// or undefined panics with V8's TypeError.
func NewHttpRequest(options any) *HttpRequest {
	r := &HttpRequest{}
	r.Method = or(jsx.Get(options, "method"), "GET")
	r.Hostname = or(jsx.Get(options, "hostname"), "localhost")
	r.Port = jsx.Get(options, "port")
	r.Query = or(jsx.Get(options, "query"), func() any { return jsvalue.NewObject() })
	r.Headers = or(jsx.Get(options, "headers"), func() any { return jsvalue.NewObject() })
	r.Body = jsx.Get(options, "body")
	if jsvalue.Truthy(jsx.Get(options, "protocol")) {
		if !jsvalue.StrictEquals(sliceLast(jsx.Get(options, "protocol")), ":") {
			r.Protocol = jsvalue.ToString(jsx.Get(options, "protocol")) + ":"
		} else {
			r.Protocol = jsx.Get(options, "protocol")
		}
	} else {
		r.Protocol = "https:"
	}
	if jsvalue.Truthy(jsx.Get(options, "path")) {
		if !jsvalue.StrictEquals(charAt0(jsx.Get(options, "path")), "/") {
			r.Path = "/" + jsvalue.ToString(jsx.Get(options, "path"))
		} else {
			r.Path = jsx.Get(options, "path")
		}
	} else {
		r.Path = "/"
	}
	r.Username = jsx.Get(options, "username")
	r.Password = jsx.Get(options, "password")
	r.Fragment = jsx.Get(options, "fragment")
	return r
}

// or is a || b; b may be a func that makes the value (an object literal is made only when it is reached).
func or(a, b any) any {
	if jsvalue.Truthy(a) {
		return a
	}
	if f, ok := b.(func() any); ok {
		return f()
	}
	return b
}

// sliceLast is v.slice(-1): a string's last code unit; an array's, a typed array's or an ArrayBuffer's slice gives an
// object (stood for by v itself, which is never ":"); anything else through its slice method.
func sliceLast(v any) any {
	switch x := v.(type) {
	case string:
		units := nodebuf.Units(x)
		return nodebuf.FromUnits(units[max(len(units)-1, 0):])
	case *jsvalue.TypedArray, *jsvalue.ArrayBuffer, []byte:
		if !jsvalue.IsNull(v) {
			return v
		}
	}
	if jsvalue.IsArray(v) {
		return v
	}
	return jsx.CallMethod(v, "slice", "options.protocol.slice", -1.0)
}

// charAt0 is v.charAt(0): a string's first code unit; anything else through its charAt method.
func charAt0(v any) any {
	if s, ok := v.(string); ok {
		units := nodebuf.Units(s)
		return nodebuf.FromUnits(units[:min(1, len(units))])
	}
	return jsx.CallMethod(v, "charAt", "options.path.charAt", 0.0)
}

// CloneHttpRequest is HttpRequest.clone(request): new HttpRequest({ ...request, headers: { ...request.headers } }),
// whose query, when truthy, is replaced by cloneQuery(query): a new *jsvalue.Object of its own enumerable keys
// (Object.keys), each array value copied ([...param]). The spread copies the own enumerable properties of an object,
// a host object (an HttpRequest), an array or a string; reading request.headers panics with V8's TypeError for null and
// undefined.
func CloneHttpRequest(request any) *HttpRequest {
	options := jsx.Spread(request)
	options.Set("headers", jsx.Spread(jsx.Get(request, "headers")))
	cloned := NewHttpRequest(options)
	if jsvalue.Truthy(cloned.Query) {
		cloned.Query = cloneQuery(cloned.Query)
	}
	return cloned
}

// cloneQuery is cloneQuery(query): Object.keys(query).reduce((carry, paramName) => ({ ...carry, [paramName]:
// Array.isArray(param) ? [...param] : param }), {}), each value read once, as query[paramName] (Object.keys reads
// none).
func cloneQuery(query any) *jsvalue.Object {
	carry := jsvalue.NewObject()
	for _, paramName := range jsx.OwnKeys(query) {
		param := jsx.Get(query, paramName)
		next := carry.Clone()
		if jsvalue.IsArray(param) {
			next.Set(paramName, jsvalue.NewArray(jsvalue.Items(param)...))
		} else {
			next.Set(paramName, param)
		}
		carry = next
	}
	return carry
}

// Clone is request.clone(): CloneHttpRequest(request).
func (r *HttpRequest) Clone() *HttpRequest { return CloneHttpRequest(r) }

// IsHttpRequest is HttpRequest.isInstance(request): false for a falsy value; otherwise "method", "protocol",
// "hostname" and "path" must be `in` it (V8's TypeError for a truthy primitive: "Cannot use 'in' operator to search for
// 'method' in abc"), and typeof request.query and request.headers "object" (null is one).
func IsHttpRequest(request any) bool {
	if !jsvalue.Truthy(request) {
		return false
	}
	return jsx.Has(request, "method") && jsx.Has(request, "protocol") && jsx.Has(request, "hostname") &&
		jsx.Has(request, "path") && jsvalue.TypeOf(jsx.Get(request, "query")) == "object" &&
		jsvalue.TypeOf(jsx.Get(request, "headers")) == "object"
}

// Get reads the request's property name: its fields, the method clone, then what every object inherits.
func (r *HttpRequest) Get(name string) any {
	switch name {
	case "method":
		return r.Method
	case "protocol":
		return r.Protocol
	case "hostname":
		return r.Hostname
	case "port":
		return r.Port
	case "path":
		return r.Path
	case "query":
		return r.Query
	case "headers":
		return r.Headers
	case "username":
		return r.Username
	case "password":
		return r.Password
	case "fragment":
		return r.Fragment
	case "body":
		return r.Body
	case "clone":
		return func() any { return r.Clone() }
	}
	return js.Get(jsvalue.NewObject(), name)
}

// Has is the `in` check of name.
func (r *HttpRequest) Has(name string) bool {
	for _, k := range requestKeys {
		if k == name {
			return true
		}
	}
	return name == "clone" || js.ObjectPrototypeNames[name]
}

// Keys lists the own keys: the fields, in order.
func (r *HttpRequest) Keys() []string { return append([]string(nil), requestKeys...) }

// HttpResponse is an instance of the original's HttpResponse. Its fields are its own properties, in that order.
type HttpResponse struct {
	StatusCode, Reason, Headers, Body any
}

// NewHttpResponse is new HttpResponse(options): statusCode, reason, headers (|| {}) and body, read in that order.
func NewHttpResponse(options any) *HttpResponse {
	return &HttpResponse{
		StatusCode: jsx.Get(options, "statusCode"),
		Reason:     jsx.Get(options, "reason"),
		Headers:    or(jsx.Get(options, "headers"), func() any { return jsvalue.NewObject() }),
		Body:       jsx.Get(options, "body"),
	}
}

// IsHttpResponse is HttpResponse.isInstance(response): false for a falsy value; otherwise typeof response.statusCode
// must be "number" and typeof response.headers "object".
func IsHttpResponse(response any) bool {
	if !jsvalue.Truthy(response) {
		return false
	}
	return jsvalue.TypeOf(jsx.Get(response, "statusCode")) == "number" &&
		jsvalue.TypeOf(jsx.Get(response, "headers")) == "object"
}

// Get reads the response's property name.
func (r *HttpResponse) Get(name string) any {
	switch name {
	case "statusCode":
		return r.StatusCode
	case "reason":
		return r.Reason
	case "headers":
		return r.Headers
	case "body":
		return r.Body
	}
	return js.Get(jsvalue.NewObject(), name)
}

// Has is the `in` check of name.
func (r *HttpResponse) Has(name string) bool {
	switch name {
	case "statusCode", "reason", "headers", "body":
		return true
	}
	return js.ObjectPrototypeNames[name]
}

// Keys lists the own keys, in order.
func (r *HttpResponse) Keys() []string { return []string{"statusCode", "reason", "headers", "body"} }

// IsValidHostname is isValidHostname(hostname): /^[a-z0-9][a-z0-9\.\-]*[a-z0-9]$/.test(hostname), on hostname's
// string (undefined is "undefined"; a symbol panics with V8's TypeError).
func IsValidHostname(hostname any) bool {
	s := jsvalue.ToString(hostname)
	if len(s) < 2 || !alnum(s[0]) || !alnum(s[len(s)-1]) {
		return false
	}
	for i := 1; i < len(s)-1; i++ {
		if !alnum(s[i]) && s[i] != '.' && s[i] != '-' {
			return false
		}
	}
	return true
}

func alnum(c byte) bool { return c >= 'a' && c <= 'z' || c >= '0' && c <= '9' }
