package istanbullibcoverage

import (
	"testing"

	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsjson"
	"github.com/gav4you/npmgo/internal/jsop"
	"github.com/gav4you/npmgo/internal/jsvalue"
	spec "github.com/gav4you/npmgo/internal/smallutils3spec"
)

func init() {
	// an instance of a class is described by its own property data and its class; an object with no prototype has
	// the class null
	spec.AddDescriber(func(st *spec.State, v any, inside map[any]bool, top bool) (any, bool) {
		var data any
		var cls string
		switch x := v.(type) {
		case *CoverageSummary:
			data, cls = x.Data, "CoverageSummary"
		case *CoverageMap:
			data, cls = x.Data, "CoverageMap"
		case *FileCoverage:
			data, cls = x.Data, "FileCoverage"
		case *NullObject:
			if inside[v] {
				return map[string]any{"$": "cycle"}, true
			}
			inside[v] = true
			props := []any{}
			for _, k := range x.Keys() {
				props = append(props, []any{k, st.DescribeIn(x.Object.Get(k), inside, false)})
			}
			delete(inside, v)
			return map[string]any{"$": "obj", "props": props, "cls": nil}, true
		default:
			return nil, false
		}
		if inside[v] {
			return map[string]any{"$": "cycle"}, true
		}
		inside[v] = true
		out := map[string]any{"$": "obj", "props": []any{[]any{"data", st.DescribeIn(data, inside, false)}}, "cls": cls}
		delete(inside, v)
		return out, true
	})
}

// TestParityExports checks the recording of the module's exports.
func TestParityExports(t *testing.T) {
	_, e := spec.Load(t)
	want := []any{[]any{"(module)", "object"}, []any{"createCoverageSummary", "function", 1.0, "createCoverageSummary"},
		[]any{"createCoverageMap", "function", 1.0, "createCoverageMap"},
		[]any{"createFileCoverage", "function", 1.0, "createFileCoverage"}, []any{"classes", "object"}}
	if !spec.Same(want, e.Exports["istanbul-lib-coverage"]) {
		t.Errorf("recorded %s", e.Exports["istanbul-lib-coverage"])
	}
}

// method calls a method of an instance as JavaScript does: the function value its name reads, with it as this.
func method(v any, name string, args []any) (any, bool) {
	m := jsop.Get(v, name)
	if !js.IsFunction(m) {
		return nil, false
	}
	return jsop.Call(m, v, name, args...), true
}

// TestParityPrograms runs the recorded programs.
func TestParityPrograms(t *testing.T) {
	a := spec.Arg
	m := spec.Module{
		Call: func(fn string, args []any) (any, bool) {
			switch fn {
			case "createFileCoverage":
				return CreateFileCoverage(args...), true
			case "createCoverageMap":
				return CreateCoverageMap(args...), true
			case "createCoverageSummary":
				return CreateCoverageSummary(args...), true
			case "findNearestContainer":
				return FindNearestContainer(a(args, 0), a(args, 1)), true
			case "addHits":
				return AddHits(a(args, 0), a(args, 1)), true
			case "addNearestContainerHits":
				return AddNearestContainerHits(a(args, 0), a(args, 1), a(args, 2), a(args, 3)), true
			}
			return nil, false
		},
		New: func(ctor string, args []any) (any, bool) {
			switch ctor {
			case "FileCoverage":
				return NewFileCoverage(a(args, 0), args[min(1, len(args)):]...), true
			case "CoverageMap":
				return NewCoverageMap(args...), true
			case "CoverageSummary":
				return NewCoverageSummary(args...), true
			}
			return nil, false
		},
		Method: method,
		Get:    func(v any, key string) any { return jsop.Get(v, key) },
		Set:    func(v any, key string, value any) { js.Set(v, key, value) },
		Keys:   func(v any) []string { return keys(v) },
		JSON: func(v any) any {
			s, ok := jsjson.Stringify(v, nil, nil)
			if !ok {
				return jsvalue.Undefined{}
			}
			return s
		},
	}
	if spec.RunPrograms(t, "istanbul", m, nil) == 0 {
		t.Fatal("no programs")
	}
}
