package utilbufferfrom_test

import (
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
	"github.com/gav4you/npmgo/internal/nodebuf"
	isarraybuffer "github.com/gav4you/npmgo/pkgs/smithy/is-array-buffer"
	utilbufferfrom "github.com/gav4you/npmgo/pkgs/smithy/util-buffer-from"
)

// FromArrayBuffer views the ArrayBuffer's own bytes, at the offset; FromString gives a buffer of its own at offset 0
// (Node cuts short strings from its pool).
func TestBuffers(t *testing.T) {
	data := []byte{1, 2, 3, 4}
	ab := jsvalue.NewArrayBuffer(data)
	v := utilbufferfrom.FromArrayBuffer(ab, 1)
	if v.Buffer() != ab || v.ByteOffset() != 1 || v.Length() != 3 {
		t.Errorf("FromArrayBuffer(ab, 1): offset %d, length %d", v.ByteOffset(), v.Length())
	}
	data[2] = 9
	if v.At(1) != 9.0 {
		t.Errorf("FromArrayBuffer does not share the bytes")
	}
	s := utilbufferfrom.FromString("abc")
	if s.ByteOffset() != 0 || s.Buffer().ByteLength() != 3 {
		t.Errorf("FromString: offset %d, buffer %d", s.ByteOffset(), s.Buffer().ByteLength())
	}
	if !isarraybuffer.IsArrayBuffer(ab) || isarraybuffer.IsArrayBuffer((*jsvalue.ArrayBuffer)(nil)) || isarraybuffer.IsArrayBuffer(data) {
		t.Errorf("IsArrayBuffer")
	}
}

func TestErrors(t *testing.T) {
	for _, c := range []struct {
		f    func()
		want string
	}{
		{func() { utilbufferfrom.FromArrayBuffer(jsvalue.NewArrayBuffer(make([]byte, 2)), 3) }, "RangeError ERR_BUFFER_OUT_OF_BOUNDS"},
		{func() { utilbufferfrom.FromString("x", "nope") }, "TypeError ERR_UNKNOWN_ENCODING"},
	} {
		func() {
			defer func() {
				e, ok := recover().(*nodebuf.Error)
				if !ok || e.Name+" "+e.Code != c.want {
					t.Errorf("%v, want %s", e, c.want)
				}
			}()
			c.f()
		}()
	}
}
