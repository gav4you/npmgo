package nodeurl

import (
	"testing"

	"github.com/gav4you/npmgo/internal/js"
)

func TestUnsupported(t *testing.T) {
	for _, s := range []string{"http://é.com/", "http://xn--9ca.com/", "http://XN--a/", "http://%C3%A9/", "http://a.xn--/",
		"http://%FF/", "file://é/"} {
		func() {
			defer func() {
				if _, ok := recover().(*Unsupported); !ok {
					t.Errorf("%q does not panic with *Unsupported", s)
				}
			}()
			Parse(s)
		}()
	}
	func() {
		defer func() {
			e, _ := recover().(*Unsupported)
			if e == nil || e.Input != "http://%C3%89.com/p" || e.Domain != "É.com" ||
				e.Error() != `nodeurl: the domain "É.com" needs IDNA (UTS #46) processing, which is not ported` {
				t.Errorf("the panic for a domain that needs IDNA: %#v", e)
			}
		}()
		Parse("http://%C3%89.com/p")
	}()
	// an opaque host needs no IDNA processing
	if u := Parse("sc://é/"); u.Hostname() != "%C3%A9" {
		t.Errorf("sc://é/ has the host %q", u.Hostname())
	}
}

func TestInvalid(t *testing.T) {
	defer func() {
		e, ok := recover().(*Error)
		if !ok || e.Name != "TypeError" || e.Code != "ERR_INVALID_URL" || e.Message != "Invalid URL" || e.Input != "x�" {
			t.Errorf("an invalid URL: %#v", e)
		}
	}()
	Parse("x\xED\xA0\x80") // a lone surrogate is U+FFFD in the error's input
}

func TestGetters(t *testing.T) {
	u := Parse("HTTP://u:p@[::FFFF:1.2.3.4]:8080/a/../b?q#f")
	for name, want := range map[string]string{
		"href": "http://u:p@[::ffff:102:304]:8080/b?q#f", "protocol": "http:", "hostname": "[::ffff:102:304]",
		"port": "8080", "pathname": "/b", "search": "?q",
	} {
		if got := js.Get(u, name); got != want {
			t.Errorf("%s = %v, want %q", name, got, want)
		}
		if !js.Has(u, name) {
			t.Errorf("%q in url is false", name)
		}
	}
	if js.Has(u, "username") || js.Get(u, "hash") != js.Undefined {
		t.Errorf("the getters that are not modelled read as absent")
	}
	if got := Parse("sc:").Pathname(); got != "" {
		t.Errorf("an empty opaque path: %q", got)
	}
	if got := Parse("sc:/.//p").Href(); got != "sc:/.//p" {
		t.Errorf("a path that starts with an empty segment keeps /. in href: %q", got)
	}
}

func TestIPv6Serializer(t *testing.T) {
	for in, want := range map[[8]uint16]string{
		{}:                       "::",
		{1, 0, 0, 1, 0, 0, 0, 1}: "1:0:0:1::1",
		{1, 0, 0, 0, 1, 0, 0, 1}: "1::1:0:0:1",
		{0, 1, 0, 1, 0, 1, 0, 1}: "0:1:0:1:0:1:0:1",
		{1, 2, 3, 4, 5, 6, 7, 0}: "1:2:3:4:5:6:7:0",
	} {
		if got := serializeIPv6(in); got != want {
			t.Errorf("serializeIPv6(%v) = %q, want %q", in, got, want)
		}
	}
}

// Node's parser (Ada) keeps a file URL's only segment when it starts with a drive letter; the URL Standard only when
// it is one. Checked against Node v25.9.0.
func TestShortenAsAda(t *testing.T) {
	for in, want := range map[string]string{
		"file:///C:x/..":         "file:///C:x/",
		"file:///C:x/../y":       "file:///C:x/y",
		"file:///a:b/%2e%2E/c":   "file:///a:b/c",
		"file:///c:x/y/../../..": "file:///c:x/",
		"file://host/C:x/..":     "file://host/C:x/",
		"file:C:x/..":            "file:///C:x/",
		"file:///C:/../..":       "file:///C:/",
		"file:///C|x/..":         "file:///",
		"file:///ab:/..":         "file:///",
		"file:///1:x/..":         "file:///",
		"file:///C%3Ax/..":       "file:///",
		"http://h/C:x/..":        "http://h/",
		"sc://h/C:x/..":          "sc://h/",
	} {
		if got := Parse(in).Href(); got != want {
			t.Errorf("new URL(%q).href = %q, want %q", in, got, want)
		}
	}
}
