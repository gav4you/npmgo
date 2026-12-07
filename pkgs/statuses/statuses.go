// Copyright (c) 2014 Jonathan Ong <me@jongleberry.com>. Copyright (c) 2016 Douglas Christopher Wilson
// <doug@somethingdoug.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from statuses 2.0.2 (index.js, codes.json).

// Package statuses is a Go translation of the npm package statuses@2.0.2 (https://github.com/jshttp/statuses): the
// HTTP status codes and their messages. The original copyright notice and MIT license are preserved in LICENSE.
//
// The package has one build (index.js, which loads codes.json), which every export condition loads.
//
// The module is the function status, with the tables as its properties: Message (codes.json: each code, as a string
// key, with its message), Code (each message in lower case, with its code), Codes (the codes, as numbers, in
// Message's order), Redirect, Empty and Retry (codes that redirect, that have no body, that are to be retried, each
// true). They are JavaScript objects in npmgo's model (see internal/js): a program may change them, and Status reads
// Message and Code when it is called, as the original reads status.message and status.code.
package statuses

import (
	"math"

	"github.com/gav4you/npmgo/internal/jsnum"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// Error is JavaScript's Error, which Status panics with for a code or a message it does not know.
	Error = jsvalue.Error
	// TypeError is JavaScript's TypeError, which Status panics with for a code that is no number and no string.
	TypeError = jsvalue.TypeError
)

// codes is codes.json, in its order.
var codes = []any{
	"100", "Continue",
	"101", "Switching Protocols",
	"102", "Processing",
	"103", "Early Hints",
	"200", "OK",
	"201", "Created",
	"202", "Accepted",
	"203", "Non-Authoritative Information",
	"204", "No Content",
	"205", "Reset Content",
	"206", "Partial Content",
	"207", "Multi-Status",
	"208", "Already Reported",
	"226", "IM Used",
	"300", "Multiple Choices",
	"301", "Moved Permanently",
	"302", "Found",
	"303", "See Other",
	"304", "Not Modified",
	"305", "Use Proxy",
	"307", "Temporary Redirect",
	"308", "Permanent Redirect",
	"400", "Bad Request",
	"401", "Unauthorized",
	"402", "Payment Required",
	"403", "Forbidden",
	"404", "Not Found",
	"405", "Method Not Allowed",
	"406", "Not Acceptable",
	"407", "Proxy Authentication Required",
	"408", "Request Timeout",
	"409", "Conflict",
	"410", "Gone",
	"411", "Length Required",
	"412", "Precondition Failed",
	"413", "Payload Too Large",
	"414", "URI Too Long",
	"415", "Unsupported Media Type",
	"416", "Range Not Satisfiable",
	"417", "Expectation Failed",
	"418", "I'm a Teapot",
	"421", "Misdirected Request",
	"422", "Unprocessable Entity",
	"423", "Locked",
	"424", "Failed Dependency",
	"425", "Too Early",
	"426", "Upgrade Required",
	"428", "Precondition Required",
	"429", "Too Many Requests",
	"431", "Request Header Fields Too Large",
	"451", "Unavailable For Legal Reasons",
	"500", "Internal Server Error",
	"501", "Not Implemented",
	"502", "Bad Gateway",
	"503", "Service Unavailable",
	"504", "Gateway Timeout",
	"505", "HTTP Version Not Supported",
	"506", "Variant Also Negotiates",
	"507", "Insufficient Storage",
	"508", "Loop Detected",
	"509", "Bandwidth Limit Exceeded",
	"510", "Not Extended",
	"511", "Network Authentication Required",
}

var (
	// Message is status.message, codes.json: each status code (a string key) with its message.
	Message = jsvalue.NewObject(codes...)
	// Code is status.code: each message, in lower case, with its status code.
	Code = createMessageToStatusCodeMap(Message)
	// Codes is status.codes: the status codes, as numbers.
	Codes = createStatusCodeList(Message)
	// Redirect is status.redirect: the status codes for redirects.
	Redirect = jsvalue.NewObject("300", true, "301", true, "302", true, "303", true, "305", true, "307", true, "308", true)
	// Empty is status.empty: the status codes for empty bodies.
	Empty = jsvalue.NewObject("204", true, "205", true, "304", true)
	// Retry is status.retry: the status codes for when you should retry the request.
	Retry = jsvalue.NewObject("502", true, "503", true, "504", true)
)

// createMessageToStatusCodeMap is a map of message to status code.
func createMessageToStatusCodeMap(codes *jsvalue.Object) *jsvalue.Object {
	m := jsvalue.NewObject()
	for _, code := range codes.Keys() {
		message := codes.Get(code)
		status := jsvalue.ToNumber(code)

		// populate map
		m.Put(jsvalue.ToLowerCase(message.(string)), status)
	}
	return m
}

// createStatusCodeList is a list of all status codes.
func createStatusCodeList(codes *jsvalue.Object) *jsvalue.Array {
	out := jsvalue.NewArray()
	for _, code := range codes.Keys() {
		out.Push(jsvalue.ToNumber(code))
	}
	return out
}

// getStatusCode is the status code for given message.
func getStatusCode(message string) any {
	msg := jsvalue.ToLowerCase(message)

	if !Code.Has(msg) {
		panic(&Error{Message: "invalid status message: \"" + message + "\""})
	}

	return Code.Get(msg)
}

// getStatusMessage is the status message for given code.
func getStatusMessage(code float64) any {
	if !Message.Has(jsnum.String(code)) {
		panic(&Error{Message: "invalid status code: " + jsnum.String(code)})
	}

	return Message.Get(jsnum.String(code))
}

// Status is the module, status(code): given a number, its message, panicking with an Error when it is no known
// status code; given a string, the message of the number parseInt reads from it, or, when it reads none, the code of
// the message (in any case). It panics with a TypeError for a code that is no number and no string.
func Status(code any) any {
	if jsvalue.IsNumber(code) {
		return getStatusMessage(jsvalue.Float(code))
	}

	str, ok := code.(string)
	if !ok {
		panic(&TypeError{Message: "code must be a number or string"})
	}

	// '403'
	n := jsnum.ParseIntRadix(str, 10)
	if !math.IsNaN(n) {
		return getStatusMessage(n)
	}

	return getStatusCode(str)
}
