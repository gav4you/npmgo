package smallutils3spec

import (
	"testing"

	"github.com/gav4you/npmgo/internal/js"
)

// tested are the functions of the call cases, each run by a package's parity test. A case of a function not listed
// here would be skipped by every test: this test fails for it, so that it gets one.
var tested = map[string]bool{}

// testedPrograms are the packages of the programs, each run by a package's parity test.
var testedPrograms = map[string]bool{}

func init() {
	for _, f := range []string{
		"isStream", "isStream.writable", "isStream.readable", "isStream.duplex", "isStream.transform",
		"cursor.to", "cursor.move", "cursor.up", "cursor.down", "cursor.forward", "cursor.backward", "cursor.nextLine",
		"cursor.prevLine", "scroll.up", "scroll.down", "erase.up", "erase.down", "erase.lines", "erase.lines detached",
		"naturalCompare", "naturalCompare.alphabet", "stripJsonComments", "bs58.encode", "bs58.decode", "bs58.decodeUnsafe",
		"baseX.make", "baseX.encode", "baseX.decode", "baseX.decodeUnsafe", "moduleDetails",
		"jestRegexUtil.escapePathForRegex", "jestRegexUtil.escapeStrForRegex", "jestRegexUtil.replacePathSepForRegex",
		"jestRegexUtil.replacePathSepForRegexEach", "jestRegexUtil.escapePathForRegexEach",
		"emotion.getRegisteredStyles", "emotion.registerStyles", "emotion.insertStyles", "domelementtype.isTag",
		"JSON.stringify", "jsonStringifySafe", "fastSafeStringify", "fastSafeStringify.stable",
		"u8x.isUint8Array", "u8x.assertUint8Array", "u8x.assertUint8ArrayOrArrayBuffer", "u8x.toUint8Array",
		"u8x.concatUint8Arrays", "u8x.areUint8ArraysEqual", "u8x.compareUint8Arrays", "u8x.uint8ArrayToString",
		"u8x.stringToUint8Array", "u8x.uint8ArrayToBase64", "u8x.base64ToUint8Array", "u8x.stringToBase64",
		"u8x.base64ToString", "u8x.uint8ArrayToHex", "u8x.hexToUint8Array", "u8x.getUintBE", "u8x.indexOf", "u8x.includes",
		"fde.es6", "fde.react", "fde.es6react", "fde.main",
		"fui.getSide", "fui.getAlignment", "fui.getSideAxis", "fui.getAlignmentAxis", "fui.getOppositePlacement",
		"fui.getOppositeAlignmentPlacement", "fui.getExpandedPlacements", "fui.getOppositeAxis", "fui.getAxisLength",
		"fui.getAlignmentSides", "fui.getOppositeAxisPlacements", "fui.round", "fui.floor", "fui.min", "fui.max",
		"fui.clamp", "fui.createCoords", "fui.getPaddingObject", "fui.expandPaddingObject", "fui.evaluate",
		"fui.rectToClientRect", "fuidom.getNodeName", "fuidom.getWindow", "fuidom.getDocumentElement", "fuidom.isNode",
		"fuidom.isElement", "fuidom.isHTMLElement", "fuidom.isShadowRoot", "fuidom.isTableElement", "fuidom.isTopLayer",
		"fuidom.getContainingBlock", "fuidom.isWebKit", "fuidom.isLastTraversableNode", "fuidom.getNodeScroll",
		"fuidom.getParentNode", "fuidom.getNearestOverflowAncestor", "fuidom.getFrameElement", "fuidom.getComputedStyle",
		"fuidom.isOverflowElement", "fuidom.isContainingBlock", "fuidom.getOverflowAncestors",
		"domhandler.cloneNode", "domhandler.cloneNodeImport", "jsre.test", "jsonSchema", "jsonSchema.checkPropertyChange",
		"jsonSchema._validate", "jsonSchema.mustBeValid", "jsonSchema.mustBeValidOf", "links.getLink", "links.substitute",
		"jsglobal.tag", "jsglobal.constructor", "TextDecoder.encoding",
	} {
		tested[f] = true
	}
	for _, p := range []string{"emotionMemoize", "domelementtype", "jsonStringifySafe", "universalify", "yallist", "floatingUi", "istanbul", "domhandler", "jsonSchema", "links"} {
		testedPrograms[p] = true
	}
}

// TestEveryCaseIsRun checks that every call case and program belongs to a function or a module that a test runs.
func TestEveryCaseIsRun(t *testing.T) {
	c, _ := Load(t)
	for _, k := range c.Calls {
		if !tested[k.Fn] {
			t.Errorf("no test runs %s (%s)", k.Name, k.Fn)
		}
	}
	for _, p := range c.Programs {
		if !testedPrograms[p.Pkg] {
			t.Errorf("no test runs the programs of %s", p.Pkg)
		}
	}
	// the cases that never return are run by the TestNeverReturns of these packages' tests
	for _, h := range c.Hangs {
		switch h.Fn {
		case "fde.es6", "fde.es6react", "naturalCompare.alphabet":
		default:
			t.Errorf("no test runs %s (%s), which never returns", h.Name, h.Fn)
		}
	}
}

// TestStreams checks the model of each kind of Node stream against the recording: the typeof of each property
// is-stream reads, and the value of a boolean one.
func TestStreams(t *testing.T) {
	_, e := Load(t)
	var rec map[string][][3]any
	Identity(t, e, "is-stream streams", &rec)
	if len(rec) != len(streamKinds) {
		t.Fatalf("%d kinds recorded, %d modelled", len(rec), len(streamKinds))
	}
	for kind, props := range rec {
		s := &Stream{Kind: kind, props: streamKinds[kind]}
		if s.props == nil {
			t.Errorf("kind %q is not modelled", kind)
			continue
		}
		for _, p := range props {
			key := p[0].(string)
			v := s.Get(key)
			if js.TypeOf(v) != p[1] {
				t.Errorf("%s.%s: typeof %s, recorded %s", kind, key, js.TypeOf(v), p[1])
			}
			if p[2] != nil && v != p[2] {
				t.Errorf("%s.%s: %v, recorded %v", kind, key, v, p[2])
			}
		}
	}
}
