// Copyright (c) Pooya Parsa <pooya@pi0.io> - Daniel Roe <daniel@roe.dev>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from pathe 2.0.3 (dist/utils.cjs, dist/utils.mjs).

// Package utils is a Go translation of the "./utils" entry point of the npm package pathe@2.0.3
// (https://github.com/unjs/pathe): path aliases and file names. The original copyright notice and MIT license are
// preserved in LICENSE.
//
// The entry point has two builds, dist/utils.cjs (the "require" condition) and dist/utils.mjs (the "import" condition),
// the same code but for the name the bundler gave a variable, which V8's TypeErrors show: "_path$1.startsWith is not a
// function" in the require build, "_path.startsWith is not a function" in the import build. This package answers as the
// require build.
//
// Values are JavaScript values in npmgo's model (see internal/js). An alias map's entries are its own enumerable
// string-keyed properties (Object.entries: a *jsvalue.Object's, a string's characters, an array's elements, a host
// object's through OwnPropertyKeys, HasOwnProperty and Get). normalizeAliases marks the object it returns with the
// non-enumerable property Symbol.for("pathe:normalizedAlias"): the model's objects have no non-enumerable properties,
// so the mark is kept beside the object (a weak reference, which the object's collection removes); an object that has
// that symbol as a property of its own counts as marked too.
package utils

import (
	"runtime"
	"strconv"
	"strings"
	"sync"
	"unicode/utf16"
	"weak"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jssort"
	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/pkgs/pathe/internal/path"
)

// TypeError is JavaScript's TypeError, which the functions panic with where the originals throw one.
type TypeError = jsvalue.TypeError

// NormalizedAliasSymbol is Symbol.for("pathe:normalizedAlias").
var NormalizedAliasSymbol = jsvalue.SymbolFor("pathe:normalizedAlias")

var marks = struct {
	sync.Mutex
	set map[weak.Pointer[jsvalue.Object]]struct{}
}{set: map[weak.Pointer[jsvalue.Object]]struct{}{}}

func mark(o *jsvalue.Object) {
	wp := weak.Make(o)
	marks.Lock()
	marks.set[wp] = struct{}{}
	marks.Unlock()
	runtime.AddCleanup(o, func(wp weak.Pointer[jsvalue.Object]) {
		marks.Lock()
		delete(marks.set, wp)
		marks.Unlock()
	}, wp)
}

// IsNormalized is aliases[Symbol.for("pathe:normalizedAlias")]'s truthiness: whether normalizeAliases made the object,
// or it has a truthy own property of that symbol.
func IsNormalized(aliases any) bool {
	o, ok := aliases.(*jsvalue.Object)
	if !ok || o == nil {
		return false
	}
	marks.Lock()
	_, marked := marks.set[weak.Make(o)]
	marks.Unlock()
	return marked || jsvalue.Truthy(o.GetSymbol(NormalizedAliasSymbol))
}

// entries is Object.entries(v).
func entries(v any) [][2]any {
	var out [][2]any
	switch x := v.(type) {
	case jsvalue.Undefined, nil:
		panic(js.TypeError("Cannot convert undefined or null to object"))
	case *jsvalue.Object:
		for _, k := range x.Keys() {
			out = append(out, [2]any{k, x.Get(k)})
		}
		return out
	case string:
		for i, u := range path.Units(x) {
			out = append(out, [2]any{strconv.Itoa(i), path.FromUnits([]uint16{u})})
		}
		return out
	case interface {
		OwnPropertyKeys() []string
		HasOwnProperty(key string) bool
	}:
		for _, k := range x.OwnPropertyKeys() {
			if x.HasOwnProperty(k) {
				out = append(out, [2]any{k, jsop.Get(v, k)})
			}
		}
		return out
	}
	if jsvalue.IsNull(v) {
		panic(js.TypeError("Cannot convert undefined or null to object"))
	}
	if jsvalue.IsArray(v) {
		for i, item := range jsvalue.Items(v) {
			out = append(out, [2]any{strconv.Itoa(i), item})
		}
	}
	return out
}

func splitLength(s string) float64 { return float64(len(strings.Split(s, "/"))) }

// NormalizeAliases is normalizeAliases(_aliases): an object of the aliases sorted by their number of segments (the most
// first), each alias whose target begins with another alias (followed by a separator or the end) rewritten to that
// alias's target, marked as normalized; an object already marked is given back as it is.
func NormalizeAliases(aliases any) any {
	if jsvalue.IsNullish(aliases) {
		panic(js.ReadError(aliases, "Symbol(pathe:normalizedAlias)"))
	}
	if IsNormalized(aliases) {
		return aliases
	}
	list := entries(aliases)
	items := make([]any, len(list))
	for i := range list {
		items[i] = list[i]
	}
	jssort.Sort(items, func(x, y any) float64 {
		a, b := x.([2]any)[0].(string), y.([2]any)[0].(string)
		return splitLength(b) - splitLength(a)
	})
	out := jsvalue.NewObject()
	for _, it := range items {
		e := it.([2]any)
		out.Set(e[0].(string), e[1])
	}
	keys := out.Keys()
	for _, key := range keys {
		for _, alias := range keys {
			if alias == key || strings.HasPrefix(key, alias) {
				continue
			}
			v := out.Get(key)
			if jsvalue.IsNullish(v) {
				continue
			}
			s, ok := v.(string)
			if !ok {
				panic(js.NotAFunction("aliases[key]?.startsWith"))
			}
			if strings.HasPrefix(s, alias) && isPathSeparator(path.At(s, len(path.Units(alias)))) {
				out.Set(key, jsop.Add(out.Get(alias), path.FromUnits(path.Units(s)[len(path.Units(alias)):])))
			}
		}
	}
	mark(out)
	return out
}

// isPathSeparator is pathSeparators.has(v): "/", "\" or undefined.
func isPathSeparator(v any) bool {
	return v == "/" || v == `\` || jsvalue.IsUndefined(v)
}

// hasTrailingSlash is hasTrailingSlash(path = "/"): whether its last character is a slash or a backslash.
func hasTrailingSlash(p any) bool {
	if jsvalue.IsUndefined(p) {
		p = "/"
	}
	n := jsvalue.ToNumber(jsop.Get(p, "length")) - 1
	lastChar := jsop.Get(p, jsvalue.ToString(n))
	return lastChar == "/" || lastChar == `\`
}

// startsWith is s.startsWith(search) for the string s that expr's callee reads.
func startsWith(s any, search any, expr string) bool {
	str := path.Str(s, "startsWith", expr)
	if _, ok := search.(*jsvalue.RegExp); ok {
		panic(js.TypeError("First argument to String.prototype.startsWith must not be a regular expression"))
	}
	return strings.HasPrefix(str, jsvalue.ToString(search))
}

// sliceFrom is s.slice(n) for a string s and n's number (undefined is 0).
func sliceFrom(s string, n any) string {
	u := path.Units(s)
	f := 0.0
	if !jsvalue.IsUndefined(n) {
		f = jsvalue.ToNumber(n)
	}
	switch {
	case f != f:
		f = 0
	case f < 0:
		f = max(float64(len(u))+f, 0)
	default:
		f = min(f, float64(len(u)))
	}
	return path.FromUnits(u[int(f):])
}

// sliceButLast is v.slice(0, -1) for a value whose last element is a slash (a string's, or an array's).
func sliceButLast(v any) any {
	if s, ok := v.(string); ok {
		u := path.Units(s)
		return path.FromUnits(u[:len(u)-1])
	}
	if jsvalue.IsArray(v) {
		items := jsvalue.Items(v)
		return jsvalue.NewArray(items[:len(items)-1]...)
	}
	return path.Str(v, "slice", "alias.slice")
}

// ResolveAlias is resolveAlias(path, aliases): the path with the first alias (by normalizeAliases' order) it begins
// with (followed by a separator or the end) replaced by that alias's target, or the path itself (normalizeWindowsPath).
func ResolveAlias(p any, aliases any) any {
	pp := path.NormalizeWindowsPath(p)
	aliases = NormalizeAliases(aliases)
	for _, e := range entries(aliases) {
		alias, to := e[0].(string), e[1]
		if !startsWith(pp, alias, "_path$1.startsWith") {
			continue
		}
		a := alias
		if hasTrailingSlash(alias) {
			a = sliceButLast(alias).(string)
		}
		s := pp.(string)
		if hasTrailingSlash(path.At(s, len(path.Units(a)))) {
			return path.Join(to, sliceFrom(s, float64(len(path.Units(alias)))))
		}
	}
	return pp
}

// ReverseResolveAlias is reverseResolveAlias(path, aliases): the paths that the path is with an alias's target that it
// begins with replaced by the alias, the longest first.
func ReverseResolveAlias(p any, aliases any) []any {
	pp := path.NormalizeWindowsPath(p)
	aliases = NormalizeAliases(aliases)
	matches := []any{}
	for _, e := range entries(aliases) {
		to, alias := e[0], e[1]
		if !startsWith(pp, alias, "_path$1.startsWith") {
			continue
		}
		a := alias
		if hasTrailingSlash(alias) {
			a = sliceButLast(alias)
		}
		s := pp.(string)
		at := jsvalue.ToNumber(jsop.Get(a, "length"))
		var c any = jsvalue.Undefined{}
		if at == at && at >= 0 && at == float64(int(at)) {
			c = path.At(s, int(at))
		}
		if hasTrailingSlash(c) {
			matches = append(matches, path.Join(to, sliceFrom(s, jsop.Get(alias, "length"))))
		}
	}
	jssort.Sort(matches, func(x, y any) float64 {
		return float64(len(utf16.Encode([]rune(y.(string))))) - float64(len(utf16.Encode([]rune(x.(string)))))
	})
	return matches
}

// Filename is filename(path): the last segment of the path without its extension (a segment whose only dot is its
// first character is whole), or undefined for a path that ends with a separator.
func Filename(p any) any {
	s := path.Str(p, "split", "path.split")
	segments := splitSlash(s)
	base := segments[len(segments)-1]
	if base == "" {
		return jsvalue.Undefined{}
	}
	u := path.Units(base)
	separatorIndex := -1
	for i := len(u) - 1; i >= 0; i-- {
		if u[i] == '.' {
			separatorIndex = i
			break
		}
	}
	if separatorIndex <= 0 {
		return base
	}
	return path.FromUnits(u[:separatorIndex])
}

// splitSlash is s.split(/[/\\]/): at each slash and each backslash.
func splitSlash(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '/' || s[i] == '\\' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return append(out, s[start:])
}
