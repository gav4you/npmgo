package smallutils2spec

import "testing"

// tested are the functions of the call cases, each run by a package's parity test (pkgs/... and internal/jslocale,
// internal/jssort, pkgs/pathe/internal/zeptomatch). A case of a function not listed here would be skipped by every
// test: this test fails for it, so that it gets one.
var tested = map[string]bool{}

func init() {
	for _, f := range []string{"camelCase", "classNames", "classNamesBind", "classNamesDedupe", "commaTokens.parse",
		"commaTokens.stringify", "contentType.format", "contentType.parse", "deepmerge", "deepmerge.all", "encodeUrl", "equal",
		"escapeStringRegexp", "ieee754.read", "ieee754.write", "isArray", "normalizePath", "objectAssign",
		"objectAssignPonyfill", "pathe.basename", "pathe.default.get", "pathe.dirname", "pathe.extname", "pathe.format",
		"pathe.isAbsolute", "pathe.join", "pathe.matchesGlob", "pathe.matchesGlobEach", "pathe.normalize",
		"pathe.normalizeString", "pathe.parse", "pathe.posix.get", "pathe.relative", "pathe.resolve", "pathe.toNamespacedPath",
		"pathe.utils.filename", "pathe.utils.normalizeAliases", "pathe.utils.resolveAlias", "pathe.utils.reverseResolveAlias",
		"pathe.win32.get", "punycode.decode", "punycode.encode", "punycode.toASCII", "punycode.toUnicode", "punycode.ucs2.decode",
		"punycode.ucs2.encode", "rangeParser", "regex.test", "sort", "spaceTokens.parse", "spaceTokens.stringify",
		"stableStringify", "status", "toLocaleLowerCase", "toLocaleUpperCase"} {
		tested[f] = true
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
		switch p.Pkg {
		case "statuses", "once", "wrappy", "eventemitter3":
		default:
			t.Errorf("no test runs the programs of %s", p.Pkg)
		}
	}
}
