package uint8arrayextras

import (
	"strings"
	"testing"
)

// TestNotModelled checks that every label of an encoding that Node decodes and the port does not panics with an Error
// that names the encoding (not with Node's RangeError, which would say that Node does not support it), in any case and
// with whitespace around it.
func TestNotModelled(t *testing.T) {
	modelled := map[string]bool{"utf-8": true, "utf-16le": true, "utf-16be": true, "windows-1252": true, "replacement": true}
	n := 0
	for label, name := range encodingLabels {
		if modelled[name] {
			continue
		}
		n++
		for _, l := range []string{label, " " + strings.ToUpper(label) + "\n"} {
			func() {
				defer func() {
					want := "uint8array-extras: the encoding " + name + " is not modelled"
					if e, ok := recover().(*Error); !ok || e.Message != want {
						t.Errorf("%q: got %v, want %s", l, e, want)
					}
				}()
				Uint8ArrayToString([]byte{1}, l)
			}()
		}
	}
	if n != 190 {
		t.Errorf("%d labels of encodings that are not modelled, want 190", n)
	}
}

// TestDOMException checks the error of atob.
func TestDOMException(t *testing.T) {
	defer func() {
		if e, ok := recover().(*DOMException); !ok || e.Error() != "Invalid character" || e.Name != "InvalidCharacterError" {
			t.Errorf("got %v", e)
		}
	}()
	Base64ToUint8Array("*")
}
