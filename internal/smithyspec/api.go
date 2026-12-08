package smithyspec

import (
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/nodeurl"
	isarraybuffer "github.com/gav4you/npmgo/pkgs/smithy/is-array-buffer"
	propertyprovider "github.com/gav4you/npmgo/pkgs/smithy/property-provider"
	protocolhttp "github.com/gav4you/npmgo/pkgs/smithy/protocol-http"
	querystringparser "github.com/gav4you/npmgo/pkgs/smithy/querystring-parser"
	"github.com/gav4you/npmgo/pkgs/smithy/types"
	urlparser "github.com/gav4you/npmgo/pkgs/smithy/url-parser"
	utilbase64 "github.com/gav4you/npmgo/pkgs/smithy/util-base64"
	base64browser "github.com/gav4you/npmgo/pkgs/smithy/util-base64/browser"
	utilbufferfrom "github.com/gav4you/npmgo/pkgs/smithy/util-buffer-from"
	utilmiddleware "github.com/gav4you/npmgo/pkgs/smithy/util-middleware"
	utilutf8 "github.com/gav4you/npmgo/pkgs/smithy/util-utf8"
	utf8browser "github.com/gav4you/npmgo/pkgs/smithy/util-utf8/browser"
)

// arg is args[i], or undefined.
func arg(args []any, i int) any {
	if i < len(args) {
		return args[i]
	}
	return jsvalue.Undefined{}
}

func rest(args []any, i int) []any {
	if i < len(args) {
		return args[i:]
	}
	return nil
}

func one[T any](f func(any) T) Func { return func(_ Q, a []any) any { return f(arg(a, 0)) } }

// Ports is the API of the ports, by the names the cases use. Fields and Funcs whose package a parity test does not
// cover are still listed: every case runs against the same API.
func Ports() *API {
	funcs := map[string]Func{
		"is-array-buffer/isArrayBuffer": one(isarraybuffer.IsArrayBuffer),
		"util-buffer-from/fromArrayBuffer": func(_ Q, a []any) any {
			return utilbufferfrom.FromArrayBuffer(arg(a, 0), rest(a, 1)...)
		},
		"util-buffer-from/fromString":         func(_ Q, a []any) any { return utilbufferfrom.FromString(arg(a, 0), rest(a, 1)...) },
		"util-utf8/fromUtf8":                  one(utilutf8.FromUtf8),
		"util-utf8/toUint8Array":              one(utilutf8.ToUint8Array),
		"util-utf8/toUtf8":                    one(utilutf8.ToUtf8),
		"util-utf8 (browser)/fromUtf8":        one(utf8browser.FromUtf8),
		"util-utf8 (browser)/toUint8Array":    one(utf8browser.ToUint8Array),
		"util-utf8 (browser)/toUtf8":          one(utf8browser.ToUtf8),
		"util-base64/fromBase64":              one(utilbase64.FromBase64),
		"util-base64/toBase64":                one(utilbase64.ToBase64),
		"util-base64 (browser)/fromBase64":    one(base64browser.FromBase64),
		"util-base64 (browser)/toBase64":      one(base64browser.ToBase64),
		"types/getDefaultClientConfiguration": one(types.GetDefaultClientConfiguration),
		"types/resolveDefaultRuntimeConfig":   one(types.ResolveDefaultRuntimeConfig),
		"util-middleware/getSmithyContext":    one(utilmiddleware.GetSmithyContext),
		"util-middleware/normalizeProvider": func(q Q, a []any) any {
			return utilmiddleware.NormalizeProvider(q, arg(a, 0))
		},
		"property-provider/chain":      func(q Q, a []any) any { return propertyprovider.Chain(q, a...) },
		"property-provider/fromStatic": func(q Q, a []any) any { return propertyprovider.FromStatic(q, arg(a, 0)) },
		"property-provider/memoize": func(q Q, a []any) any {
			return propertyprovider.Memoize(q, arg(a, 0), rest(a, 1)...)
		},
		"property-provider/ProviderError.from": func(_ Q, a []any) any {
			return propertyprovider.From(arg(a, 0), rest(a, 1)...)
		},
		"property-provider/CredentialsProviderError.from": func(_ Q, a []any) any {
			return propertyprovider.CredentialsProviderErrorFrom(arg(a, 0), rest(a, 1)...)
		},
		"property-provider/TokenProviderError.from": func(_ Q, a []any) any {
			return propertyprovider.TokenProviderErrorFrom(arg(a, 0), rest(a, 1)...)
		},
		"protocol-http/HttpRequest.clone":                    one(protocolhttp.CloneHttpRequest),
		"protocol-http/HttpRequest.isInstance":               one(protocolhttp.IsHttpRequest),
		"protocol-http/HttpResponse.isInstance":              one(protocolhttp.IsHttpResponse),
		"protocol-http/getHttpHandlerExtensionConfiguration": one(protocolhttp.GetHttpHandlerExtensionConfiguration),
		"protocol-http/resolveHttpHandlerRuntimeConfig":      one(protocolhttp.ResolveHttpHandlerRuntimeConfig),
		"protocol-http/isValidHostname":                      one(protocolhttp.IsValidHostname),
		"querystring-parser/parseQueryString":                one(querystringparser.ParseQueryString),
		"url-parser/parseUrl":                                one(urlparser.ParseUrl),
	}
	classes := map[string]Func{
		"property-provider/ProviderError": func(_ Q, a []any) any {
			return propertyprovider.NewProviderError(arg(a, 0), rest(a, 1)...)
		},
		"property-provider/CredentialsProviderError": func(_ Q, a []any) any {
			return propertyprovider.NewCredentialsProviderError(arg(a, 0), rest(a, 1)...)
		},
		"property-provider/TokenProviderError": func(_ Q, a []any) any {
			return propertyprovider.NewTokenProviderError(arg(a, 0), rest(a, 1)...)
		},
		"protocol-http/Field":        one(protocolhttp.NewField),
		"protocol-http/Fields":       one(protocolhttp.NewFields),
		"protocol-http/HttpRequest":  one(protocolhttp.NewHttpRequest),
		"protocol-http/HttpResponse": one(protocolhttp.NewHttpResponse),
		"node/URL": func(_ Q, a []any) any {
			s, ok := arg(a, 0).(string)
			if !ok {
				panic(harnessError{"node/URL takes a string"})
			}
			return nodeurl.Parse(s)
		},
	}
	return &API{Funcs: funcs, Classes: classes, Method: method, Builtin: builtin, Describe: describe}
}

func undef(f func()) any { f(); return jsvalue.Undefined{} }

// method calls the methods of the ports' objects.
func method(recv any, name string, a []any) (any, bool) {
	switch x := recv.(type) {
	case *types.DefaultClientConfiguration:
		switch name {
		case "checksumAlgorithms":
			return x.ChecksumAlgorithms(), true
		case "addChecksumAlgorithm":
			return undef(func() { x.AddChecksumAlgorithm(arg(a, 0)) }), true
		}
	case *protocolhttp.Field:
		switch name {
		case "add":
			return undef(func() { x.Add(arg(a, 0)) }), true
		case "set":
			return undef(func() { x.Set(arg(a, 0)) }), true
		case "remove":
			return undef(func() { x.Remove(arg(a, 0)) }), true
		case "toString":
			return x.ToString(), true
		case "get":
			return x.GetValues(), true
		}
	case *protocolhttp.Fields:
		switch name {
		case "setField":
			return undef(func() { x.SetField(arg(a, 0)) }), true
		case "getField":
			return x.GetField(arg(a, 0)), true
		case "removeField":
			return undef(func() { x.RemoveField(arg(a, 0)) }), true
		case "getByType":
			return x.GetByType(arg(a, 0)), true
		}
	case *protocolhttp.HttpRequest:
		if name == "clone" {
			return x.Clone(), true
		}
	case *protocolhttp.HttpHandlerExtensionConfiguration:
		switch name {
		case "setHttpHandler":
			return undef(func() { x.SetHttpHandler(arg(a, 0)) }), true
		case "httpHandler":
			return x.HttpHandler(), true
		case "updateHttpClientConfig":
			return undef(func() { x.UpdateHttpClientConfig(arg(a, 0), arg(a, 1)) }), true
		case "httpHandlerConfigs":
			return x.HttpHandlerConfigs(), true
		}
	}
	return nil, false
}

// builtin describes the ports' stand-ins for Object.prototype and the functions of Array.prototype.
func builtin(v any) (any, bool) {
	switch x := v.(type) {
	case *querystringparser.Prototype:
		if x == querystringparser.ObjectPrototype {
			return map[string]any{"$": "Object.prototype"}, true
		}
	case *protocolhttp.Prototype:
		if x == protocolhttp.ObjectPrototype {
			return map[string]any{"$": "Object.prototype"}, true
		}
	case *querystringparser.ArrayMethod:
		return map[string]any{"$": "builtin", "of": "Array.prototype", "name": x.Name}, true
	case *protocolhttp.Method:
		if x.Of == "Array.prototype" { // the oracle names the functions of Object.prototype and Array.prototype only
			return map[string]any{"$": "builtin", "of": x.Of, "name": x.Name}, true
		}
	}
	return nil, false
}

// describe describes the ports' own values.
func describe(v any, d func(any) any) (any, bool) {
	switch x := v.(type) {
	case *propertyprovider.ProviderError:
		keys := []any{}
		for _, k := range x.Keys() {
			keys = append(keys, []any{Str(k), d(x.Get(k))})
		}
		out := map[string]any{"$": "perr", "class": x.Constructor(), "keys": keys, "message": d(x.Message()),
			"ownMessage": x.HasOwnMessage(), "error": true}
		if syms := x.SymbolKeys(); len(syms) > 0 {
			list := []any{}
			for _, s := range syms {
				list = append(list, []any{d(s), d(x.GetSymbol(s))})
			}
			out["syms"] = list
		}
		return out, true
	case *querystringparser.Query:
		var proto any
		if p := x.Proto(); p != querystringparser.ObjectPrototype {
			proto = p
		}
		return ObjDesc(x.Own(), proto, d), true
	case *protocolhttp.Fields:
		own, proto := x.Entries()
		return map[string]any{"$": "inst", "class": "Fields", "props": []any{
			[]any{"entries", ObjDesc(own, proto, d)}, []any{"encoding", d(x.Encoding)}}}, true
	case *protocolhttp.Field, *protocolhttp.HttpRequest, *protocolhttp.HttpResponse:
		var class string
		switch v.(type) {
		case *protocolhttp.Field:
			class = "Field"
		case *protocolhttp.HttpRequest:
			class = "HttpRequest"
		default:
			class = "HttpResponse"
		}
		h := v.(interface {
			Keys() []string
			Get(string) any
		})
		props := []any{}
		for _, k := range h.Keys() {
			props = append(props, []any{Str(k), d(h.Get(k))})
		}
		return map[string]any{"$": "inst", "class": class, "props": props}, true
	}
	return nil, false
}
