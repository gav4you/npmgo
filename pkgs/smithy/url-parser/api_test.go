package urlparser_test

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/nodeurl"
	urlparser "github.com/gav4you/npmgo/pkgs/smithy/url-parser"
)

func TestParseUrl(t *testing.T) {
	o := urlparser.ParseUrl("https://s3.us-east-1.amazonaws.com:8443/b/k?versionId=1")
	if o.Get("hostname") != "s3.us-east-1.amazonaws.com" || o.Get("port") != 8443.0 || o.Get("path") != "/b/k" {
		t.Errorf("endpoint: %v", o.Keys())
	}
	if keys := o.Keys(); len(keys) != 5 || keys[0] != "hostname" || keys[4] != "query" {
		t.Errorf("keys: %v", keys)
	}
	if u := urlparser.ParseUrl(nodeurl.Parse("http://a/")); !jsvalue.IsUndefined(u.Get("query")) || !jsvalue.IsUndefined(u.Get("port")) {
		t.Errorf("a URL object without a query or a port")
	}
}

// A domain that needs IDNA processing is not ported.
func TestUnsupported(t *testing.T) {
	defer func() {
		if _, ok := recover().(*nodeurl.Unsupported); !ok {
			t.Errorf("no *nodeurl.Unsupported panic")
		}
	}()
	urlparser.ParseUrl("https://xn--9ca.example/")
}

func TestInvalid(t *testing.T) {
	defer func() {
		if e, ok := recover().(*nodeurl.Error); !ok || e.Code != "ERR_INVALID_URL" {
			t.Errorf("an invalid URL: %v", e)
		}
	}()
	urlparser.ParseUrl("not a url")
}
