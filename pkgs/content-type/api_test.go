package contenttype

import "testing"

// TestRoundTrip formats what Parse gives (a *ContentType is an object to Format).
func TestRoundTrip(t *testing.T) {
	c := Parse(`Text/HTML; Charset="UTF-8"; q="a\"b"`)
	if c.Type != "text/html" || c.Parameters.Get("charset") != "UTF-8" {
		t.Fatalf("parse: %+v", c)
	}
	if got := Format(c); got != `text/html; charset=UTF-8; q="a\"b"` {
		t.Errorf("format: %v", got)
	}
	if c.Get("nope") != nil && c.Keys()[1] != "type" {
		t.Error("keys")
	}
}
