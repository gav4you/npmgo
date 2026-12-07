package uint8arrayextras

import "testing"

// TestNotModelled checks that an encoding that the ICU of Node decodes and the port does not panics with an Error.
func TestNotModelled(t *testing.T) {
	defer func() {
		if _, ok := recover().(*Error); !ok {
			t.Error("no Error")
		}
	}()
	Uint8ArrayToString([]byte{1}, "shift_jis")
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
