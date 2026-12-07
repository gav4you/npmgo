// Copyright 2019 Amazon.com, Inc. or its affiliates. All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0
//
// Translated to Go by the npmgo contributors from @smithy/types 4.13.0 (dist-cjs/index.js; dist-es/extensions/checksum.js
// and extensions/defaultClientConfiguration.js are the same code).

package types

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/jsx"
)

// DefaultClientConfiguration is the object getDefaultClientConfiguration returns: its two methods, which share the
// list of checksum algorithms. It is also a host object (internal/js's Getter, Haser and Keyser), so that a JavaScript
// reading of it (ResolveDefaultRuntimeConfig's, or a caller's) finds the two methods as the original's own properties,
// each the same function at every read.
type DefaultClientConfiguration struct {
	checksumAlgorithms *jsvalue.Array
	add                func(algo any)
	list               func() any
}

// GetDefaultClientConfiguration is getDefaultClientConfiguration(runtimeConfig), which is
// getChecksumConfiguration(runtimeConfig): a list of checksum algorithms that holds a SHA256 algorithm when
// runtimeConfig.sha256 is not undefined, then an MD5 algorithm when runtimeConfig.md5 is neither null nor undefined.
// Each algorithm is a *jsvalue.Object of two functions: algorithmId, which returns the AlgorithmId member's value, and
// checksumConstructor, which reads runtimeConfig.sha256 (or md5) when it is called. Reading a property of null or
// undefined panics with V8's TypeError.
func GetDefaultClientConfiguration(runtimeConfig any) *DefaultClientConfiguration {
	checksumAlgorithms := jsvalue.NewArray()
	if !jsvalue.IsUndefined(jsx.Get(runtimeConfig, "sha256")) {
		checksumAlgorithms.Push(jsvalue.NewObject(
			"algorithmId", func() any { return string(AlgorithmId_SHA256) },
			"checksumConstructor", func() any { return jsx.Get(runtimeConfig, "sha256") },
		))
	}
	if !jsvalue.IsNullish(jsx.Get(runtimeConfig, "md5")) {
		checksumAlgorithms.Push(jsvalue.NewObject(
			"algorithmId", func() any { return string(AlgorithmId_MD5) },
			"checksumConstructor", func() any { return jsx.Get(runtimeConfig, "md5") },
		))
	}
	c := &DefaultClientConfiguration{checksumAlgorithms: checksumAlgorithms}
	c.add = func(algo any) { checksumAlgorithms.Push(algo) }
	c.list = func() any { return checksumAlgorithms }
	return c
}

// AddChecksumAlgorithm is addChecksumAlgorithm(algo): it pushes algo, whatever it is, onto the list.
func (c *DefaultClientConfiguration) AddChecksumAlgorithm(algo any) { c.add(algo) }

// ChecksumAlgorithms is checksumAlgorithms(): the list itself (the same array at every call).
func (c *DefaultClientConfiguration) ChecksumAlgorithms() *jsvalue.Array { return c.checksumAlgorithms }

// Get reads the object's property name: one of the two methods, or what every object inherits.
func (c *DefaultClientConfiguration) Get(name string) any {
	switch name {
	case "addChecksumAlgorithm":
		return c.add
	case "checksumAlgorithms":
		return c.list
	}
	return js.Get(jsvalue.NewObject(), name)
}

// Has is the `in` check of name: the two methods and what every object inherits.
func (c *DefaultClientConfiguration) Has(name string) bool {
	return name == "addChecksumAlgorithm" || name == "checksumAlgorithms" || js.ObjectPrototypeNames[name]
}

// Keys lists the object's own keys, in the original's order.
func (c *DefaultClientConfiguration) Keys() []string {
	return []string{"addChecksumAlgorithm", "checksumAlgorithms"}
}

// ResolveDefaultRuntimeConfig is resolveDefaultRuntimeConfig(config), which is resolveChecksumRuntimeConfig(config): a
// new object with, for each algorithm of config.checksumAlgorithms() (a method call, whose result's forEach is used: an
// array's, a Set's, a Map's, a typed array's, or the object's own), the property algorithm.algorithmId() set to
// algorithm.checksumConstructor(). The key is made a property key after both calls, as V8 does (a symbol is a symbol
// key). Each call panics with V8's TypeError for a value that is no function, and a read of null or undefined.
//
// A key "__proto__" sets the prototype of JavaScript's object to an object value (or does nothing); the model's
// objects have no prototype, and the assignment creates no property (see jsvalue.Object.Put).
func ResolveDefaultRuntimeConfig(config any) *jsvalue.Object {
	runtimeConfig := jsvalue.NewObject()
	list := jsx.CallMethod(config, "checksumAlgorithms", "clientConfig.checksumAlgorithms")
	jsx.ForEach(list, "clientConfig.checksumAlgorithms(...).forEach", func(checksumAlgorithm, _, _ any) {
		key := jsx.CallMethod(checksumAlgorithm, "algorithmId", "checksumAlgorithm.algorithmId")
		value := jsx.CallMethod(checksumAlgorithm, "checksumConstructor", "checksumAlgorithm.checksumConstructor")
		jsx.SetKey(runtimeConfig, key, value)
	})
	return runtimeConfig
}
