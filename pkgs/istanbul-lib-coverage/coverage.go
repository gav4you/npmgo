// Copyright 2012-2015, Yahoo Inc. Copyrights licensed under the New BSD License (see LICENSE).
// Translated to Go by the npmgo contributors from istanbul-lib-coverage 3.2.2 (index.js, lib/coverage-map.js,
// lib/coverage-summary.js, lib/file-coverage.js, lib/data-properties.js and lib/percent.js).

// Package istanbullibcoverage is a Go translation of the npm package istanbul-lib-coverage@3.2.2
// (https://github.com/istanbuljs/istanbuljs/tree/main/packages/istanbul-lib-coverage): istanbul's coverage objects: a
// file's coverage, a map of them, and summaries, which can be merged. The original copyright notice and BSD-3-Clause
// license are preserved in LICENSE.
//
// The package has one build (index.js), which every export condition loads.
//
// A *CoverageSummary, a *CoverageMap and a *FileCoverage are JavaScript objects of those classes, whose one own property
// is data, the raw object they wrap (any value the program gives: the original reads and writes it as JavaScript
// does, so a host object's reads are logged); the classes' getters (lines, statements, ... of a summary, path,
// statementMap, ... of a file's coverage) are the methods Get and Prop. Their methods take and give JavaScript values
// in npmgo's model (see internal/js), with V8's errors: a coverage's location of no line, a value that is not
// iterable or has no filter, a BigInt among the counts. The objects the original makes with no prototype (a map's data,
// getLineCoverage's map) are *NullObject.
package istanbullibcoverage

import (
	"strconv"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsfunc"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

type (
	// TypeError is JavaScript's TypeError, which the methods panic with where V8 throws one.
	TypeError = jsvalue.TypeError
	// Error is JavaScript's Error (an invalid coverage object, no coverage for a file), and the *jsvalue.Error the
	// methods panic with for what they do not model.
	Error = jsvalue.Error
)

// summaryKeys are the properties of a summary (dataProperties of CoverageSummary).
var summaryKeys = []string{"lines", "statements", "functions", "branches", "branchesTrue"}

// fileKeys are the properties of a file's coverage (dataProperties of FileCoverage).
var fileKeys = []string{"path", "statementMap", "fnMap", "branchMap", "s", "f", "b", "bT", "all"}

// CoverageSummary is an instance of CoverageSummary.
type CoverageSummary struct{ Data any }

// CoverageMap is an instance of CoverageMap.
type CoverageMap struct{ Data any }

// FileCoverage is an instance of FileCoverage.
type FileCoverage struct{ Data any }

// Get reads property key of the summary: data, a getter of its data's properties, or undefined.
func (s *CoverageSummary) Get(key string) any {
	if key == "data" {
		return s.Data
	}
	for _, k := range summaryKeys {
		if k == key {
			return get(s.Data, key)
		}
	}
	if m, ok := summaryMethods[key]; ok {
		return m
	}
	return jsvalue.Undefined{}
}

// Set assigns data (the getters have no setters: an assignment to one throws, which the ports never make).
func (s *CoverageSummary) Set(key string, value any) { setData(&s.Data, key, value) }

// Keys lists the own enumerable keys: data.
func (s *CoverageSummary) Keys() []string { return []string{"data"} }

// JSConstructorName is the class's name.
func (s *CoverageSummary) JSConstructorName() string { return "CoverageSummary" }

// Get reads property key of the map: data, or undefined.
func (m *CoverageMap) Get(key string) any {
	if key == "data" {
		return m.Data
	}
	if f, ok := mapMethods[key]; ok {
		return f
	}
	return jsvalue.Undefined{}
}

// Set assigns data.
func (m *CoverageMap) Set(key string, value any) { setData(&m.Data, key, value) }

// Keys lists the own enumerable keys: data.
func (m *CoverageMap) Keys() []string { return []string{"data"} }

// JSConstructorName is the class's name.
func (m *CoverageMap) JSConstructorName() string { return "CoverageMap" }

// Get reads property key of the file's coverage: data, a getter of its data's properties, or undefined.
func (f *FileCoverage) Get(key string) any {
	if key == "data" {
		return f.Data
	}
	for _, k := range fileKeys {
		if k == key {
			return get(f.Data, key)
		}
	}
	if m, ok := fileMethods[key]; ok {
		return m
	}
	return jsvalue.Undefined{}
}

// Set assigns data.
func (f *FileCoverage) Set(key string, value any) { setData(&f.Data, key, value) }

// Keys lists the own enumerable keys: data.
func (f *FileCoverage) Keys() []string { return []string{"data"} }

// JSConstructorName is the class's name.
func (f *FileCoverage) JSConstructorName() string { return "FileCoverage" }

func setData(data *any, key string, value any) {
	if key != "data" {
		panic(&Error{Message: "istanbul-lib-coverage: an assignment to " + key + " is not modelled"})
	}
	*data = value
}

// ---- lib/percent.js is percent (object.go) ----

// ---- lib/coverage-summary.js ----

func blankSummary() *jsvalue.Object {
	empty := func() *jsvalue.Object {
		return jsvalue.NewObject("total", 0.0, "covered", 0.0, "skipped", 0.0, "pct", "Unknown")
	}

	return jsvalue.NewObject(
		"lines", empty(),
		"statements", empty(),
		"functions", empty(),
		"branches", empty(),
		"branchesTrue", empty(),
	)
}

// assertValidSummary asserts that a data object "looks like" a summary coverage object.
func assertValidSummary(obj any) {
	valid := jsvalue.Truthy(obj) && jsvalue.Truthy(get(obj, "lines")) && jsvalue.Truthy(get(obj, "statements")) &&
		jsvalue.Truthy(get(obj, "functions")) && jsvalue.Truthy(get(obj, "branches"))
	if !valid {
		panic(&Error{Message: "Invalid summary coverage object, missing keys, found:" + joinKeys(obj)})
	}
}

// NewCoverageSummary is new CoverageSummary(obj): a blank summary for a falsy obj, the data of another summary, or obj
// itself.
func NewCoverageSummary(obj ...any) *CoverageSummary {
	o := arg(obj, 0)
	s := &CoverageSummary{}
	if !jsvalue.Truthy(o) {
		s.Data = blankSummary()
	} else if other, ok := o.(*CoverageSummary); ok {
		s.Data = other.Data
	} else {
		s.Data = o
	}
	assertValidSummary(s.Data)
	return s
}

func arg(args []any, i int) any {
	if i < len(args) {
		return args[i]
	}
	return jsvalue.Undefined{}
}

// Merge is merge(obj): it adds each of obj's totals to this one's and gives the summary.
func (s *CoverageSummary) Merge(obj any) *CoverageSummary {
	for _, key := range []string{"lines", "statements", "branches", "functions", "branchesTrue"} {
		if jsvalue.Truthy(get(obj, key)) {
			for _, field := range []string{"total", "covered", "skipped"} {
				target := s.Get(key)
				set(target, field, jsop.Add(get(target, field), get(get(obj, key), field)))
			}
			target := s.Get(key)
			set(target, "pct", percent(get(s.Get(key), "covered"), get(s.Get(key), "total")))
		}
	}

	return s
}

// ToJSON is toJSON(): the data.
func (s *CoverageSummary) ToJSON() any { return s.Data }

// IsEmpty is isEmpty(): whether there are no lines.
func (s *CoverageSummary) IsEmpty() bool { return js.Same(get(s.Get("lines"), "total"), 0.0) }

// ---- lib/coverage-map.js ----

func loadMap(source any) *NullObject {
	data := NewNullObject()
	if !jsvalue.Truthy(source) {
		return data
	}

	for _, e := range entries(source) {
		k, cov := e[0].(string), e[1]
		var fc *FileCoverage
		if f, ok := cov.(*FileCoverage); ok {
			fc = f
		} else {
			fc = NewFileCoverage(cov)
		}
		data.Set(k, fc)
	}

	return data
}

// NewCoverageMap is new CoverageMap(obj): the data of another map, or a map of obj's file coverages (each made one
// where it is not).
func NewCoverageMap(obj ...any) *CoverageMap {
	o := arg(obj, 0)
	m := &CoverageMap{}
	if other, ok := o.(*CoverageMap); ok {
		m.Data = other.Data
	} else {
		m.Data = loadMap(o)
	}
	return m
}

// Merge is merge(obj): each file coverage of obj (a map, or its raw data) is added to this map.
func (m *CoverageMap) Merge(obj any) {
	other, ok := obj.(*CoverageMap)
	if !ok {
		other = NewCoverageMap(obj)
	}
	for _, fc := range values(other.Data) {
		m.AddFileCoverage(fc)
	}
}

// Filter is filter(callback): the files for which callback(file) is falsy are removed.
func (m *CoverageMap) Filter(callback any) {
	for _, k := range keys(m.Data) {
		if !jsvalue.Truthy(jsop.Call(callback, jsvalue.Undefined{}, "callback", k)) {
			del(m.Data, k)
		}
	}
}

// ToJSON is toJSON(): the data.
func (m *CoverageMap) ToJSON() any { return m.Data }

// Files is files(): the files of the map.
func (m *CoverageMap) Files() *jsvalue.Array {
	out := jsvalue.NewArray()
	for _, k := range keys(m.Data) {
		out.Push(k)
	}
	return out
}

// FileCoverageFor is fileCoverageFor(file): the file's coverage, or Error "No file coverage available for: file".
func (m *CoverageMap) FileCoverageFor(file any) any {
	fc := get(m.Data, jsop.Key(file))
	if !jsvalue.Truthy(fc) {
		panic(&Error{Message: "No file coverage available for: " + jsvalue.ToString(file)})
	}
	return fc
}

// AddFileCoverage is addFileCoverage(fc): fc's coverage is merged into the map's for its path, or added.
func (m *CoverageMap) AddFileCoverage(fc any) {
	cov := NewFileCoverage(fc)
	path := jsop.Key(cov.Get("path"))
	if existing := get(m.Data, path); jsvalue.Truthy(existing) {
		callMerge(get(m.Data, path), cov)
	} else {
		set(m.Data, path, cov)
	}
}

// callMerge is target.merge(cov) on a value of the map's data.
func callMerge(target any, cov *FileCoverage) {
	if f, ok := target.(*FileCoverage); ok {
		f.Merge(cov)
		return
	}
	method := get(target, "merge")
	jsop.Call(method, target, "this.data[path].merge", cov)
}

// GetCoverageSummary is getCoverageSummary(): the summary of every file coverage of the map.
func (m *CoverageMap) GetCoverageSummary() *CoverageSummary {
	ret := NewCoverageSummary()
	for _, fc := range values(m.Data) {
		var summary any
		if f, ok := fc.(*FileCoverage); ok {
			summary = f.ToSummary()
		} else {
			summary = jsop.Call(get(fc, "toSummary"), fc, "fc.toSummary")
		}
		ret.Merge(summary)
	}

	return ret
}

// ---- lib/file-coverage.js ----

// emptyCoverage returns a data object that represents empty coverage.
func emptyCoverage(filePath any, reportLogic any) *jsvalue.Object {
	cov := jsvalue.NewObject(
		"path", filePath,
		"statementMap", jsvalue.NewObject(),
		"fnMap", jsvalue.NewObject(),
		"branchMap", jsvalue.NewObject(),
		"s", jsvalue.NewObject(),
		"f", jsvalue.NewObject(),
		"b", jsvalue.NewObject(),
	)
	if jsvalue.Truthy(reportLogic) {
		cov.Set("bT", jsvalue.NewObject())
	}
	return cov
}

// assertValidObject asserts that a data object "looks like" a coverage object.
func assertValidObject(obj any) {
	valid := jsvalue.Truthy(obj)
	for _, k := range []string{"path", "statementMap", "fnMap", "branchMap", "s", "f", "b"} {
		valid = valid && jsvalue.Truthy(get(obj, k))
	}
	if !valid {
		panic(&Error{Message: "Invalid file coverage object, missing keys, found:" + joinKeys(obj)})
	}
}

// keyFromLoc is ({ start, end }) => `${start.line}|${start.column}|${end.line}|${end.column}`.
func keyFromLoc(loc any) string {
	if jsvalue.IsNullish(loc) {
		panic(js.TypeError("Cannot destructure property 'start' of 'undefined' as it is " + jsvalue.ToString(loc) + "."))
	}
	start, end := get(loc, "start"), get(loc, "end")
	return jsvalue.ToString(get(start, "line")) + "|" + jsvalue.ToString(get(start, "column")) + "|" +
		jsvalue.ToString(get(end, "line")) + "|" + jsvalue.ToString(get(end, "column"))
}

func isObj(o any) bool { return jsvalue.Truthy(o) && typeofObject(o) }

func isLineCol(o any) bool {
	return isObj(o) && js.TypeOf(get(o, "line")) == "number" && js.TypeOf(get(o, "column")) == "number"
}

func isLoc(o any) bool { return isObj(o) && isLineCol(get(o, "start")) && isLineCol(get(o, "end")) }

func getLoc(o any) any {
	if isLoc(o) {
		return o
	}
	if isLoc(get(o, "loc")) {
		return get(o, "loc")
	}
	return nil
}

func num(v any) float64 { return jsvalue.ToNumber(v) }

// FindNearestContainer is findNearestContainer(item, map) (exported by lib/file-coverage.js for testing): the key of
// the narrowest location of map that contains item's, or null.
func FindNearestContainer(item, mapping any) any {
	itemLoc := getLoc(item)
	if itemLoc == nil {
		return nil
	}
	// the B item is not an identified range in the A set, BUT
	// it may be contained by an identified A range. If so, then
	// any hit of that containing A range counts as a hit of this
	// B range as well. We have to find the *narrowest* containing
	// range to be accurate, since ranges can be hit and un-hit
	// in a nested fashion.
	var nearestContainingItem any
	var containerDistance [4]float64
	var containerKey any
	for _, e := range entries(mapping) {
		i, mapItem := e[0], e[1]
		mapLoc := getLoc(mapItem)
		if mapLoc == nil {
			continue
		}
		// contained if all of line distances are > 0
		// or line distance is 0 and col dist is >= 0
		distance := [4]float64{
			num(get(get(itemLoc, "start"), "line")) - num(get(get(mapLoc, "start"), "line")),
			num(get(get(itemLoc, "start"), "column")) - num(get(get(mapLoc, "start"), "column")),
			num(get(get(mapLoc, "end"), "line")) - num(get(get(itemLoc, "end"), "line")),
			num(get(get(mapLoc, "end"), "column")) - num(get(get(itemLoc, "end"), "column")),
		}
		if distance[0] < 0 || distance[2] < 0 || (distance[0] == 0 && distance[1] < 0) ||
			(distance[2] == 0 && distance[3] < 0) {
			continue
		}
		if nearestContainingItem == nil {
			containerDistance = distance
			nearestContainingItem = mapItem
			containerKey = i
			continue
		}
		// closer line more relevant than closer column
		closerBefore := distance[0] < containerDistance[0] ||
			(distance[0] == 0 && distance[1] < containerDistance[1])
		closerAfter := distance[2] < containerDistance[2] ||
			(distance[2] == 0 && distance[3] < containerDistance[3])
		if closerBefore || closerAfter {
			// closer
			containerDistance = distance
			nearestContainingItem = mapItem
			containerKey = i
		}
	}
	return containerKey
}

// AddHits is addHits(aHits, bHits) (exported for testing): the sum of two numbers, the sums of the elements of two
// arrays, or null.
func AddHits(aHits, bHits any) any {
	if jsvalue.IsNumber(aHits) && jsvalue.IsNumber(bHits) {
		return jsvalue.Float(aHits) + jsvalue.Float(bHits)
	}
	if jsvalue.IsArray(aHits) && jsvalue.IsArray(bHits) {
		out := jsvalue.NewArray()
		for i, a := range jsvalue.Items(aHits) {
			b := get(bHits, strconv.Itoa(i))
			out.Push(jsop.Add(or(a, 0.0), or(b, 0.0)))
		}
		return out
	}
	return nil
}

func or(a, b any) any {
	if jsvalue.Truthy(a) {
		return a
	}
	return b
}

// AddNearestContainerHits is addNearestContainerHits(item, itemHits, map, mapHits) (exported for testing).
func AddNearestContainerHits(item, itemHits, mapping, mapHits any) any {
	container := FindNearestContainer(item, mapping)
	if jsvalue.Truthy(container) {
		return AddHits(itemHits, get(mapHits, jsop.Key(container)))
	}
	return itemHits
}

func mergeProp(aHits, aMap, bHits, bMap any, itemKey func(any) string) (*jsvalue.Object, *jsvalue.Object) {
	aItems := jsvalue.NewObject()
	for _, e := range entries(aHits) {
		item := get(aMap, e[0].(string))
		aItems.Put(itemKey(item), jsvalue.NewArray(e[1], item))
	}
	bItems := jsvalue.NewObject()
	for _, e := range entries(bHits) {
		item := get(bMap, e[0].(string))
		bItems.Put(itemKey(item), jsvalue.NewArray(e[1], item))
	}
	mergedItems := jsvalue.NewObject()
	for _, key := range aItems.Keys() {
		aValue := aItems.Get(key).(*jsvalue.Array)
		aItemHits := aValue.At(0)
		aItem := aValue.At(1)
		bValue := bItems.Get(key)
		if !jsvalue.Truthy(bValue) {
			// not an identified range in b, but might be contained by one
			aItemHits = AddNearestContainerHits(aItem, aItemHits, bMap, bHits)
		} else {
			// is an identified range in b, so add the hits together
			aItemHits = AddHits(aItemHits, bValue.(*jsvalue.Array).At(0))
		}
		mergedItems.Put(key, jsvalue.NewArray(aItemHits, aItem))
	}
	// now find the items in b that are not in a. already added matches.
	for _, key := range bItems.Keys() {
		bValue := bItems.Get(key).(*jsvalue.Array)
		bItemHits := bValue.At(0)
		bItem := bValue.At(1)
		if jsvalue.Truthy(mergedItems.Get(key)) {
			continue
		}
		// not an identified range in b, but might be contained by one
		bItemHits = AddNearestContainerHits(bItem, bItemHits, aMap, aHits)
		mergedItems.Put(key, jsvalue.NewArray(bItemHits, bItem))
	}

	hits := jsvalue.NewObject()
	mapping := jsvalue.NewObject()

	for i, k := range mergedItems.Keys() {
		pair := mergedItems.Get(k).(*jsvalue.Array)
		hits.Put(strconv.Itoa(i), pair.At(0))
		mapping.Put(strconv.Itoa(i), pair.At(1))
	}

	return hits, mapping
}

// NewFileCoverage is new FileCoverage(pathOrObj, reportLogic = false): an empty coverage of a path, the data of
// another coverage, or an object of coverage data.
func NewFileCoverage(pathOrObj any, reportLogic ...any) *FileCoverage {
	var report any = false
	if len(reportLogic) > 0 && !jsvalue.IsUndefined(reportLogic[0]) {
		report = reportLogic[0]
	}
	f := &FileCoverage{}
	if !jsvalue.Truthy(pathOrObj) {
		panic(&Error{Message: "Coverage must be initialized with a path or an object"})
	}
	if s, ok := pathOrObj.(string); ok {
		f.Data = emptyCoverage(s, report)
	} else if other, ok := pathOrObj.(*FileCoverage); ok {
		f.Data = other.Data
	} else if typeofObject(pathOrObj) {
		f.Data = pathOrObj
	} else {
		panic(&Error{Message: "Invalid argument to coverage constructor"})
	}
	assertValidObject(f.Data)
	return f
}

// GetLineCoverage is getLineCoverage(): the greatest count of each line's statements, keyed by line number.
func (f *FileCoverage) GetLineCoverage() *NullObject {
	statementMap := get(f.Data, "statementMap")
	statements := get(f.Data, "s")
	lineMap := NewNullObject()

	for _, e := range entries(statements) {
		st, count := e[0].(string), e[1]
		if !jsvalue.Truthy(get(statementMap, st)) {
			continue
		}
		start := get(get(statementMap, st), "start")
		if jsvalue.IsNullish(start) {
			panic(js.TypeError("Cannot destructure property 'line' of 'statementMap[st].start' as it is " +
				jsvalue.ToString(start) + "."))
		}
		line := jsop.Key(get(start, "line"))
		prevVal := lineMap.Get(line)
		if jsvalue.IsUndefined(prevVal) || jsop.Less(prevVal, count) {
			lineMap.Set(line, count)
		}
	}
	return lineMap
}

// GetUncoveredLines is getUncoveredLines(): the lines (strings) whose count is 0.
func (f *FileCoverage) GetUncoveredLines() *jsvalue.Array {
	lc := f.GetLineCoverage()
	ret := jsvalue.NewArray()
	for _, e := range entries(lc) {
		if js.Same(e[1], 0.0) {
			ret.Push(e[0])
		}
	}
	return ret
}

// GetBranchCoverageByLine is getBranchCoverageByLine(): for each line, its branches' covered, total and coverage.
func (f *FileCoverage) GetBranchCoverageByLine() *jsvalue.Object {
	branchMap := f.Get("branchMap")
	branches := f.Get("b")
	ret := jsvalue.NewObject()
	for _, e := range entries(branchMap) {
		k, m := e[0].(string), e[1]
		line := get(m, "line")
		if !jsvalue.Truthy(line) {
			line = get(get(get(m, "loc"), "start"), "line")
		}
		branchData := get(branches, k)
		key := jsop.Key(line)
		existing := ret.Get(key)
		if !jsvalue.Truthy(existing) {
			existing = jsvalue.NewArray()
		}
		ret.Put(key, existing)
		list := ret.Get(key)
		items := spreadValues(branchData, "branchData")
		if a, ok := list.(*jsvalue.Array); ok {
			a.Push(items...)
		} else {
			arrayMethod(list, "push", "ret[line]")
		}
	}
	for _, e := range entries(ret) {
		k := e[0].(string)
		dataArray := jsvalue.Items(e[1])
		covered := 0
		for _, item := range dataArray {
			if jsop.Greater(item, 0.0) {
				covered++
			}
		}
		coverage := (float64(covered) / float64(len(dataArray))) * 100
		ret.Put(k, jsvalue.NewObject(
			"covered", float64(covered),
			"total", float64(len(dataArray)),
			"coverage", coverage,
		))
	}
	return ret
}

// ToJSON is toJSON(): the data.
func (f *FileCoverage) ToJSON() any { return f.Data }

// Merge is merge(other): other's hits are added to this coverage's (each range's to the same range's, or to the
// narrowest range that contains it); a coverage whose all is true takes or gives nothing.
func (f *FileCoverage) Merge(other any) {
	if js.Same(get(other, "all"), true) {
		return
	}

	if js.Same(f.Get("all"), true) {
		set(f, "data", get(other, "data"))
		return
	}

	hits, mapping := mergeProp(f.Get("s"), f.Get("statementMap"), get(other, "s"), get(other, "statementMap"), keyFromLoc)
	set(f.Data, "s", hits)
	set(f.Data, "statementMap", mapping)

	keyFromLocProp := func(x any) string { return keyFromLoc(get(x, "loc")) }
	keyFromLocationsProp := func(x any) string { return keyFromLoc(get(get(x, "locations"), "0")) }

	hits, mapping = mergeProp(f.Get("f"), f.Get("fnMap"), get(other, "f"), get(other, "fnMap"), keyFromLocProp)
	set(f.Data, "f", hits)
	set(f.Data, "fnMap", mapping)

	hits, mapping = mergeProp(f.Get("b"), f.Get("branchMap"), get(other, "b"), get(other, "branchMap"), keyFromLocationsProp)
	set(f.Data, "b", hits)
	set(f.Data, "branchMap", mapping)

	// Tracking additional information about branch truthiness
	// can be optionally enabled:
	if jsvalue.Truthy(f.Get("bT")) && jsvalue.Truthy(get(other, "bT")) {
		hits, _ = mergeProp(f.Get("bT"), f.Get("branchMap"), get(other, "bT"), get(other, "branchMap"), keyFromLocationsProp)
		set(f.Data, "bT", hits)
	}
}

// computeSimpleTotals is computeSimpleTotals(property): the totals of the counts of a property, or of
// getLineCoverage's.
func (f *FileCoverage) computeSimpleTotals(property string) *jsvalue.Object {
	var stats any
	if property == "getLineCoverage" {
		stats = f.GetLineCoverage()
	} else {
		stats = f.Get(property)
		if js.IsFunction(stats) {
			stats = jsop.Call(stats, f, "stats.call")
		}
	}

	total := float64(len(keys(stats)))
	covered := 0
	for _, v := range values(stats) {
		if jsvalue.Truthy(v) {
			covered++
		}
	}
	ret := jsvalue.NewObject(
		"total", total,
		"covered", float64(covered),
		"skipped", 0.0,
	)
	ret.Set("pct", percent(ret.Get("covered"), ret.Get("total")))
	return ret
}

// computeBranchTotals is computeBranchTotals(property): the totals of the branches' counts of a property.
func (f *FileCoverage) computeBranchTotals(property string) *jsvalue.Object {
	stats := f.Get(property)
	ret := jsvalue.NewObject("total", 0.0, "covered", 0.0, "skipped", 0.0)

	for _, branches := range values(stats) {
		if !jsvalue.IsArray(branches) {
			arrayMethod(branches, "filter", "branches")
		}
		covered := 0
		for _, hits := range jsvalue.Items(branches) {
			if jsop.Greater(hits, 0.0) {
				covered++
			}
		}
		ret.Set("covered", jsop.Add(ret.Get("covered"), float64(covered)))
		ret.Set("total", jsop.Add(ret.Get("total"), get(branches, "length")))
	}
	ret.Set("pct", percent(ret.Get("covered"), ret.Get("total")))
	return ret
}

// ResetHits is resetHits(): every count becomes 0.
func (f *FileCoverage) ResetHits() {
	statements := f.Get("s")
	functions := f.Get("f")
	branches := f.Get("b")
	branchesTrue := f.Get("bT")
	for _, s := range keys(statements) {
		set(statements, s, 0.0)
	}
	for _, fn := range keys(functions) {
		set(functions, fn, 0.0)
	}
	fill := func(list any) {
		for _, b := range keys(list) {
			v := get(list, b)
			a, ok := v.(*jsvalue.Array)
			if !ok {
				arrayMethod(v, "fill", "branches[b]")
			}
			for i := 0; i < a.Len(); i++ {
				a.SetAt(i, 0.0)
			}
		}
	}
	fill(branches)
	// Tracking additional information about branch truthiness
	// can be optionally enabled:
	if jsvalue.Truthy(branchesTrue) {
		fill(branchesTrue)
	}
}

// ToSummary is toSummary(): the coverage's summary.
func (f *FileCoverage) ToSummary() *CoverageSummary {
	ret := jsvalue.NewObject()
	ret.Set("lines", f.computeSimpleTotals("getLineCoverage"))
	ret.Set("functions", f.computeSimpleTotals("f"))
	ret.Set("statements", f.computeSimpleTotals("s"))
	ret.Set("branches", f.computeBranchTotals("b"))
	// Tracking additional information about branch truthiness
	// can be optionally enabled:
	if jsvalue.Truthy(f.Get("bT")) {
		ret.Set("branchesTrue", f.computeBranchTotals("bT"))
	}
	return NewCoverageSummary(ret)
}

// ---- index.js ----

// CreateCoverageSummary is createCoverageSummary(obj): obj where it is a summary, a new summary of it otherwise.
func CreateCoverageSummary(obj ...any) *CoverageSummary {
	if s, ok := arg(obj, 0).(*CoverageSummary); ok && s != nil {
		return s
	}
	return NewCoverageSummary(obj...)
}

// CreateCoverageMap is createCoverageMap(obj).
func CreateCoverageMap(obj ...any) *CoverageMap {
	if m, ok := arg(obj, 0).(*CoverageMap); ok && m != nil {
		return m
	}
	return NewCoverageMap(obj...)
}

// CreateFileCoverage is createFileCoverage(obj).
func CreateFileCoverage(obj ...any) *FileCoverage {
	if f, ok := arg(obj, 0).(*FileCoverage); ok && f != nil {
		return f
	}
	return NewFileCoverage(arg(obj, 0))
}

// ---- the methods as function values ----

// methodTable is the prototype methods of a class as function values, which a read of their names gives (JSON.stringify
// reads toJSON): each calls the Go method on its this, which must be an instance of the class.
func methodTable[T any](class string, methods map[string]func(x T, args []any) any) map[string]*jsfunc.Func {
	out := map[string]*jsfunc.Func{}
	for name, m := range methods {
		out[name] = jsfunc.New(name, 0, func(this any, args ...any) any {
			x, ok := this.(T)
			if !ok {
				panic(&Error{Message: "istanbul-lib-coverage: " + class + ".prototype." + name + " called on another value is not modelled"})
			}
			return m(x, args)
		})
	}
	return out
}

var summaryMethods, mapMethods, fileMethods map[string]*jsfunc.Func

func init() {
	summaryMethods = methodTable("CoverageSummary", map[string]func(*CoverageSummary, []any) any{
		"merge":   func(s *CoverageSummary, a []any) any { return s.Merge(arg(a, 0)) },
		"toJSON":  func(s *CoverageSummary, a []any) any { return s.ToJSON() },
		"isEmpty": func(s *CoverageSummary, a []any) any { return s.IsEmpty() },
	})
	mapMethods = methodTable("CoverageMap", map[string]func(*CoverageMap, []any) any{
		"merge":              func(m *CoverageMap, a []any) any { m.Merge(arg(a, 0)); return jsvalue.Undefined{} },
		"filter":             func(m *CoverageMap, a []any) any { m.Filter(arg(a, 0)); return jsvalue.Undefined{} },
		"toJSON":             func(m *CoverageMap, a []any) any { return m.ToJSON() },
		"files":              func(m *CoverageMap, a []any) any { return m.Files() },
		"fileCoverageFor":    func(m *CoverageMap, a []any) any { return m.FileCoverageFor(arg(a, 0)) },
		"addFileCoverage":    func(m *CoverageMap, a []any) any { m.AddFileCoverage(arg(a, 0)); return jsvalue.Undefined{} },
		"getCoverageSummary": func(m *CoverageMap, a []any) any { return m.GetCoverageSummary() },
	})
	fileMethods = methodTable("FileCoverage", map[string]func(*FileCoverage, []any) any{
		"getLineCoverage":         func(f *FileCoverage, a []any) any { return f.GetLineCoverage() },
		"getUncoveredLines":       func(f *FileCoverage, a []any) any { return f.GetUncoveredLines() },
		"getBranchCoverageByLine": func(f *FileCoverage, a []any) any { return f.GetBranchCoverageByLine() },
		"toJSON":                  func(f *FileCoverage, a []any) any { return f.ToJSON() },
		"merge":                   func(f *FileCoverage, a []any) any { f.Merge(arg(a, 0)); return jsvalue.Undefined{} },
		"computeSimpleTotals": func(f *FileCoverage, a []any) any {
			return f.computeSimpleTotals(jsvalue.ToString(arg(a, 0)))
		},
		"computeBranchTotals": func(f *FileCoverage, a []any) any {
			return f.computeBranchTotals(jsvalue.ToString(arg(a, 0)))
		},
		"resetHits": func(f *FileCoverage, a []any) any { f.ResetHits(); return jsvalue.Undefined{} },
		"toSummary": func(f *FileCoverage, a []any) any { return f.ToSummary() },
	})
}
