// Copyright 2018-2020 Amazon.com, Inc. or its affiliates. All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0
//
// Translated to Go by the npmgo contributors from @smithy/url-parser 4.2.11 (dist-cjs/index.js; dist-es/index.js is
// the same code).

// Package urlparser is a Go translation of the npm package @smithy/url-parser@4.2.11
// (https://github.com/smithy-lang/smithy-typescript): a URL to the endpoint object of the Smithy TypeScript runtime
// (hostname, port, protocol, path and query). The original copyright notice and Apache License 2.0 are preserved in
// LICENSE.
//
// A string is parsed by Node's URL class, which internal/nodeurl translates (the WHATWG URL Standard's parser, as
// Node's Ada runs it); a domain that needs Unicode IDNA processing (one that is not all ASCII after percent-decoding,
// or that has a label starting with "xn--") is not ported, and parsing it panics with *nodeurl.Unsupported. Any other
// value is read as JavaScript destructures it (a *nodeurl.URL, a *jsvalue.Object, a host object).
//
// The package has one build: Node loads dist-cjs (its "main"), bundlers dist-es (its "module"), which is the same code;
// it has no "exports", "browser" or "react-native" field.
package urlparser

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsnum"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/jsx"
	"github.com/gav4you/npmgo/internal/nodeurl"
	querystringparser "github.com/gav4you/npmgo/pkgs/smithy/querystring-parser"
)

// ParseUrl is parseUrl(url). A string is first parsed (parseUrl(new URL(url))): one that does not parse panics with
// Node's TypeError ERR_INVALID_URL, a *nodeurl.Error. Then hostname, pathname, port, protocol and search are read from
// url in that order (destructuring null or undefined panics with V8's TypeError), and the result is a new object with
// hostname, port (parseInt(port) when port is truthy, otherwise undefined), protocol, path (the pathname) and query
// (querystring-parser's ParseQueryString(search) when search is truthy, otherwise undefined), in that order.
func ParseUrl(url any) *jsvalue.Object {
	if s, ok := url.(string); ok {
		return ParseUrl(nodeurl.Parse(s))
	}
	if jsvalue.IsUndefined(url) {
		panic(js.TypeError("Cannot destructure property 'hostname' of 'url' as it is undefined."))
	}
	if jsvalue.IsNull(url) {
		panic(js.TypeError("Cannot destructure property 'hostname' of 'url' as it is null."))
	}
	hostname := jsx.Get(url, "hostname")
	pathname := jsx.Get(url, "pathname")
	port := jsx.Get(url, "port")
	protocol := jsx.Get(url, "protocol")
	search := jsx.Get(url, "search")
	var query any = jsvalue.Undefined{}
	if jsvalue.Truthy(search) {
		query = querystringparser.ParseQueryString(search)
	}
	var portValue any = jsvalue.Undefined{}
	if jsvalue.Truthy(port) {
		portValue = jsnum.ParseInt(jsvalue.ToString(port))
	}
	return jsvalue.NewObject("hostname", hostname, "port", portValue, "protocol", protocol, "path", pathname,
		"query", query)
}
