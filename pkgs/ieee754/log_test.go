package ieee754

import (
	"math"
	"testing"
)

// TestLog checks log against Math.log: the expected bits were produced by V8 (Node v25.9.0). The translation also
// matched V8 on a sweep of 3,352,464 values (every power of two and its neighbours, the mantissas at which the
// algorithm branches at every exponent, 300,000 subnormal numbers, 2,000,000 random bit patterns, 700,000 values
// around 1); Go's math.Log differed from V8 on 319,766 of them.
func TestLog(t *testing.T) {
	for _, c := range [][2]uint64{
		{0x0000000000000000, 0xfff0000000000000}, // 0: -Infinity
		{0x8000000000000000, 0xfff0000000000000}, // -0: -Infinity
		{0x7ff0000000000000, 0x7ff0000000000000}, // Infinity
		{0x7ff8000000000000, 0x7ff8000000000000}, // NaN
		{0xbff0000000000000, 0x7ff0000000000001}, // a negative number: NaN
		{0x8000000000000001, 0x7ff0000000000001}, // NaN
		{0x3ff0000000000000, 0x0000000000000000}, // 1: 0
		{0x4000000000000000, 0x3fe62e42fefa39ef},
		{0x3fe0000000000000, 0xbfe62e42fefa39ef},
		{0x4005bf0a8b145769, 0x3ff0000000000000}, // e
		{0x4024000000000000, 0x40026bb1bbb55516},
		{0x444b1ae4d6e2ef50, 0x40482d59465dffac},
		{0x3e7ad7f29abcaf48, 0xc0301e3b843eaa73},
		{0x0000000000000001, 0xc0874385446d71c3}, // the smallest subnormal
		{0x0000000000000002, 0xc0873df9b3adb335},
		{0x0000000080000000, 0xc086979ebd355e82}, // a subnormal
		{0x000012688b70e62b, 0xc0864e69394d9508},
		{0x000fffffffffffff, 0xc086232bdd7abcd2}, // the greatest subnormal
		{0x0010000000000000, 0xc086232bdd7abcd2}, // the smallest normal
		{0x7fefffffffffffff, 0x40862e42fefa39ef}, // the greatest
		{0x3ff0000000000001, 0x3cafffffffffffff}, // 1 + 2**-52: |f| < 2**-20
		{0x3fefffffffffffff, 0xbca0000000000000}, // 1 - 2**-53
		{0x3ff00000ffffffff, 0x3eaffffeffe00aad}, // |f| just under 2**-20
		{0x3ff0000100000000, 0x3eafffff00000aab}, // |f| = 2**-20
		{0x3feffffe00000000, 0xbeb0000080000555},
		{0x4000000000000001, 0x3fe62e42fefa39f1}, // f tiny, k = 1
		{0x3fdfffffffffffff, 0xbfe62e42fefa39f0},
		{0x3ff6a09e667f3bcc, 0x3fd62e42fefa39ee}, // sqrt(2) rounded down: x normalized
		{0x3ff6a09e667f3bcd, 0x3fd62e42fefa39f0}, // sqrt(2) rounded up: x/2 normalized
		{0x3ff6147a00000000, 0x3fd49d018ee476fa}, // the threshold 0x6147a
		{0x3ff6147900000000, 0x3fd49cfea8dcdd01},
		{0x3ff6b85100000000, 0x3fd67126ed7cbb58}, // the threshold 0x6b851
		{0x3ff6b85200000000, 0x3fd67129be9d3c0e},
		{0x3ff8000000000000, 0x3fd9f323ecbf984c}, // 1.5
		{0x3ff4000000000000, 0x3fcc8ff7c79a9a22}, // 1.25
		{0x3fe8000000000000, 0xbfd269621134db92}, // 0.75
		{0x4008000000000000, 0x3ff193ea7aad030a},
		{0x401c000000000000, 0x3fff2272ae325a57},
		{0x4059000000000000, 0x40126bb1bbb55516},
		{0x3fb999999999999a, 0xc0026bb1bbb55515},
		{0x7e37e43c8800759c, 0x4085963447f87fb5},
		{0x01a56e1fc2f8f359, 0xc085963447f87fb5},
		{0x419d6f3454800000, 0x4032a1a38bd4ad4b},
		{0x000fffff00000000, 0xc086232bddfabcd6},
		{0x0000000100000000, 0xc08692132c759ff4}, // 2**-1042
		{0x4340000000000000, 0x40425e4f7b2737fa}, // 2**53
		{0x400921fb54442d18, 0x3ff250d048e7a1bd},
		{0x7fe1ccf385ebc8a0, 0x40862991d5d62a5e},
		{0x0008000000000000, 0xc08628b76e3a7b61}, // 2**-1023
		// values that tell the algorithm's branches apart (found by changing each branch and sweeping)
		{0x3ff0000099ffc258, 0x3ea33ff7ee5c4c81}, // |f| < 2**-20: the short series, not the long one
		{0x3ff00000b9edf32e, 0x3ea73dbddeb63d72},
		{0x3ff7fffffffffffe, 0x3fd9f323ecbf9846}, // the second form (i <= 0)
		{0x3ff8000000000001, 0x3fd9f323ecbf984e},
		{0x20061479ffffffff, 0xc0761e049d1703b4},
		{0x00024f6cef5ec8dd, 0xc08632a7378d9b20}, // a subnormal number in the second form
		{0x3ff6147afffffffc, 0x3fd49d0474ebef4b}, // the first form (i > 0)
		{0x1fc6a09f00000001, 0xc07649fcd24c67b6},
	} {
		x, want := math.Float64frombits(c[0]), math.Float64frombits(c[1])
		got := log(x)
		if math.IsNaN(want) {
			if !math.IsNaN(got) { // NaN sign and payload bits differ between CPUs
				t.Errorf("log(%v) = %v, want NaN", x, got)
			}
			continue
		}
		if math.Float64bits(got) != c[1] {
			t.Errorf("log(%v) = %v (%#x), want %v (%#x)", x, got, math.Float64bits(got), want, c[1])
		}
	}
}

// TestWriteSubnormalWide writes subnormal doubles in formats whose exponent is wider than a double's, where the
// original's first guess of the exponent, Math.floor(Math.log(value) / Math.LN2), decides the exponent it writes
// (2**-e overflows, so its two corrections do not apply): the bytes are V8's (the parity cases record them too).
func TestWriteSubnormalWide(t *testing.T) {
	for _, c := range []struct {
		value        float64
		mLen, nBytes float64
		want         []byte
	}{
		{5e-324, 64, 10, []byte{0, 0, 0, 0, 0, 0, 0, 0, 0xce, 0x3b}},
		{-1.0609978955e-314, 64, 10, []byte{0, 0, 0, 0, 0, 0, 0, 0, 0xed, 0xbb}},
		{5e-324, 112, 16, []byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0xce, 0x3b}},
	} {
		buffer := make([]byte, int(c.nBytes))
		Write(buffer, c.value, 0.0, true, c.mLen, c.nBytes)
		if string(buffer) != string(c.want) {
			t.Errorf("write(%v, %v, %v) = %v, want %v", c.value, c.mLen, c.nBytes, buffer, c.want)
		}
	}
}
