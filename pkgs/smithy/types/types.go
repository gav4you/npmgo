// Copyright 2019 Amazon.com, Inc. or its affiliates. All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0
//
// Translated to Go by the npmgo contributors from @smithy/types 4.13.0 (dist-cjs/index.js, which bundles the dist-es
// modules that hold code: auth/auth.js, auth/HttpApiKeyAuth.js, endpoint.js, extensions/checksum.js,
// extensions/defaultClientConfiguration.js, http.js, middleware.js, profile.js and transfer.js).

// Package types is a Go translation of the npm package @smithy/types@4.13.0
// (https://github.com/smithy-lang/smithy-typescript), the shared types of the Smithy TypeScript runtime. The package
// is almost all TypeScript types, which have no JavaScript and no Go counterpart here; this is what its JavaScript
// builds export: seven enums, the constant SMITHY_CONTEXT_KEY, and getDefaultClientConfiguration and
// resolveDefaultRuntimeConfig. The original copyright notice and Apache License 2.0 are preserved in LICENSE.
//
// An enum is a Go type with a constant for each member, named Enum_MEMBER as in the OpenTelemetry ports
// (FieldPosition_HEADER). JavaScript's enums are objects that a program can change (AlgorithmId.SHA256 = "x"); Go
// constants cannot change, which is a limit for getDefaultClientConfiguration, whose algorithmId functions read
// AlgorithmId when they are called.
//
// Values are JavaScript values in npmgo's model (internal/jsvalue): undefined is jsvalue.Undefined{}, null is nil, an
// object a *jsvalue.Object (or a host object, see internal/js), an array a *jsvalue.Array or a Go slice. Where the
// original throws, Go panics with the JavaScript error.
//
// The package has one build: Node loads dist-cjs (its "main"), bundlers dist-es (its "module"), which is the same code;
// it has no "exports", "browser" or "react-native" field.
package types

// HttpAuthLocation is the enum HttpAuthLocation (auth/auth.js).
type HttpAuthLocation string

// The HttpAuthLocation members.
const (
	HttpAuthLocation_HEADER HttpAuthLocation = "header"
	HttpAuthLocation_QUERY  HttpAuthLocation = "query"
)

// HttpApiKeyAuthLocation is the enum HttpApiKeyAuthLocation (auth/HttpApiKeyAuth.js).
type HttpApiKeyAuthLocation string

// The HttpApiKeyAuthLocation members.
const (
	HttpApiKeyAuthLocation_HEADER HttpApiKeyAuthLocation = "header"
	HttpApiKeyAuthLocation_QUERY  HttpApiKeyAuthLocation = "query"
)

// EndpointURLScheme is the enum EndpointURLScheme (endpoint.js).
type EndpointURLScheme string

// The EndpointURLScheme members.
const (
	EndpointURLScheme_HTTP  EndpointURLScheme = "http"
	EndpointURLScheme_HTTPS EndpointURLScheme = "https"
)

// AlgorithmId is the enum AlgorithmId (extensions/checksum.js).
type AlgorithmId string

// The AlgorithmId members.
const (
	AlgorithmId_MD5    AlgorithmId = "md5"
	AlgorithmId_CRC32  AlgorithmId = "crc32"
	AlgorithmId_CRC32C AlgorithmId = "crc32c"
	AlgorithmId_SHA1   AlgorithmId = "sha1"
	AlgorithmId_SHA256 AlgorithmId = "sha256"
)

// FieldPosition is the numeric enum FieldPosition (http.js). As a TypeScript numeric enum, its JavaScript object also
// maps each value back to its name (FieldPosition[0] is "HEADER"): that is String.
type FieldPosition float64

// The FieldPosition members.
const (
	FieldPosition_HEADER  FieldPosition = 0
	FieldPosition_TRAILER FieldPosition = 1
)

// String is the reverse mapping FieldPosition[p]: the member's name, or "" for a number that is no member (JavaScript
// reads undefined).
func (p FieldPosition) String() string {
	switch p {
	case FieldPosition_HEADER:
		return "HEADER"
	case FieldPosition_TRAILER:
		return "TRAILER"
	}
	return ""
}

// SMITHY_CONTEXT_KEY is the key of the Smithy context in a middleware handler's context (middleware.js).
const SMITHY_CONTEXT_KEY = "__smithy_context"

// IniSectionType is the enum IniSectionType (profile.js).
type IniSectionType string

// The IniSectionType members.
const (
	IniSectionType_PROFILE     IniSectionType = "profile"
	IniSectionType_SSO_SESSION IniSectionType = "sso-session"
	IniSectionType_SERVICES    IniSectionType = "services"
)

// RequestHandlerProtocol is the enum RequestHandlerProtocol (transfer.js).
type RequestHandlerProtocol string

// The RequestHandlerProtocol members.
const (
	RequestHandlerProtocol_HTTP_0_9 RequestHandlerProtocol = "http/0.9"
	RequestHandlerProtocol_HTTP_1_0 RequestHandlerProtocol = "http/1.0"
	RequestHandlerProtocol_TDS_8_0  RequestHandlerProtocol = "tds/8.0"
)

// Enum is one of the package's enums as its JavaScript object lists it: the keys in the object's own-key order (for
// FieldPosition, the reverse mapping's index keys "0" and "1" first) with their values (a string, or a float64 for
// FieldPosition's names).
type Enum struct {
	Name   string
	Keys   []string
	Values []any
}

// Enums lists the seven enums in the order dist-cjs/index.js defines them.
func Enums() []Enum {
	return []Enum{
		{"HttpAuthLocation", []string{"HEADER", "QUERY"}, []any{string(HttpAuthLocation_HEADER), string(HttpAuthLocation_QUERY)}},
		{"HttpApiKeyAuthLocation", []string{"HEADER", "QUERY"},
			[]any{string(HttpApiKeyAuthLocation_HEADER), string(HttpApiKeyAuthLocation_QUERY)}},
		{"EndpointURLScheme", []string{"HTTP", "HTTPS"}, []any{string(EndpointURLScheme_HTTP), string(EndpointURLScheme_HTTPS)}},
		{"AlgorithmId", []string{"MD5", "CRC32", "CRC32C", "SHA1", "SHA256"}, []any{string(AlgorithmId_MD5),
			string(AlgorithmId_CRC32), string(AlgorithmId_CRC32C), string(AlgorithmId_SHA1), string(AlgorithmId_SHA256)}},
		{"FieldPosition", []string{"0", "1", "HEADER", "TRAILER"}, []any{FieldPosition_HEADER.String(),
			FieldPosition_TRAILER.String(), float64(FieldPosition_HEADER), float64(FieldPosition_TRAILER)}},
		{"IniSectionType", []string{"PROFILE", "SSO_SESSION", "SERVICES"}, []any{string(IniSectionType_PROFILE),
			string(IniSectionType_SSO_SESSION), string(IniSectionType_SERVICES)}},
		{"RequestHandlerProtocol", []string{"HTTP_0_9", "HTTP_1_0", "TDS_8_0"}, []any{string(RequestHandlerProtocol_HTTP_0_9),
			string(RequestHandlerProtocol_HTTP_1_0), string(RequestHandlerProtocol_TDS_8_0)}},
	}
}
