// Math.log as V8 computes it: V8 implements it with its own port of fdlibm (src/base/ieee754.cc), so Node returns the
// same bits on every platform. This file translates the same fdlibm routine (e_log.c). The original's write() takes
// its first guess of a number's exponent from Math.log(value) / Math.LN2, and for a subnormal number in a format
// with a wider exponent than a double's that guess decides the bytes it writes: Go's math.Log is not V8's to the
// last bit, and on some toolchains not for subnormal numbers at all.
//
// Every product that feeds an addition or subtraction is wrapped in an explicit float64 conversion: Go may otherwise
// fuse it into a fused multiply-add on arm64, ppc64le, s390x and riscv64, which changes the last bit.
//
// ====================================================
// Copyright (C) 1993 by Sun Microsystems, Inc. All rights reserved.
//
// Developed at SunSoft, a Sun Microsystems, Inc. business.
// Permission to use, copy, modify, and distribute this
// software is freely granted, provided that this notice
// is preserved.
// ====================================================

package ieee754

import "math"

const (
	ln2Hi = 6.93147180369123816490e-01 // 0x3fe62e42, 0xfee00000
	ln2Lo = 1.90821492927058770002e-10 // 0x3dea39ef, 0x35793c76
	two54 = 1.80143985094819840000e+16 // 0x43500000, 0x00000000
	lg1   = 6.666666666666735130e-01   // 0x3FE55555, 0x55555593
	lg2   = 3.999999999940941908e-01   // 0x3FD99999, 0x9997FA04
	lg3   = 2.857142874366239149e-01   // 0x3FD24924, 0x94229359
	lg4   = 2.222219843214978396e-01   // 0x3FCC71C5, 0x1D8E78AF
	lg5   = 1.818357216161805012e-01   // 0x3FC74664, 0x96CB03DE
	lg6   = 1.531383769920937332e-01   // 0x3FC39A09, 0xD078C69F
	lg7   = 1.479819860511658591e-01   // 0x3FC2F112, 0xDF3E5244
)

// log is Math.log(x) (fdlibm's __ieee754_log).
func log(x float64) float64 {
	bits := math.Float64bits(x)
	hx := int32(bits >> 32) // high word of x
	lx := uint32(bits)      // low word of x

	k := int32(0)
	if hx < 0x00100000 { // x < 2**-1022
		if (hx&0x7fffffff)|int32(lx) == 0 {
			return math.Inf(-1) // log(+-0)=-inf
		}
		if hx < 0 {
			return math.NaN() // log(-#) = NaN
		}
		k -= 54
		x *= two54 // subnormal number, scale up x
		hx = int32(math.Float64bits(x) >> 32)
	}
	if hx >= 0x7ff00000 {
		return x + x
	}
	k += (hx >> 20) - 1023
	hx &= 0x000fffff
	i := (hx + 0x95f64) & 0x100000
	// normalize x or x/2
	x = math.Float64frombits(uint64(uint32(hx|(i^0x3ff00000)))<<32 | uint64(uint32(math.Float64bits(x))))
	k += i >> 20
	f := x - 1.0
	if (0x000fffff & (2 + hx)) < 3 { // |f| < 2**-20
		if f == 0 {
			if k == 0 {
				return 0
			}
			dk := float64(k)
			return float64(dk*ln2Hi) + float64(dk*ln2Lo)
		}
		r := float64(float64(f*f) * (0.5 - float64(0.33333333333333333*f)))
		if k == 0 {
			return f - r
		}
		dk := float64(k)
		return float64(dk*ln2Hi) - ((r - float64(dk*ln2Lo)) - f)
	}
	s := f / (2.0 + f)
	dk := float64(k)
	z := s * s
	i = hx - 0x6147a
	w := z * z
	j := 0x6b851 - hx
	t1 := float64(w * (lg2 + float64(w*(lg4+float64(w*lg6)))))
	t2 := float64(z * (lg1 + float64(w*(lg3+float64(w*(lg5+float64(w*lg7)))))))
	i |= j
	r := t2 + t1
	if i > 0 {
		hfsq := float64(float64(0.5*f) * f)
		if k == 0 {
			return f - (hfsq - float64(s*(hfsq+r)))
		}
		return float64(dk*ln2Hi) - ((hfsq - (float64(s*(hfsq+r)) + float64(dk*ln2Lo))) - f)
	}
	if k == 0 {
		return f - float64(s*(f-r))
	}
	return float64(dk*ln2Hi) - ((float64(s*(f-r)) - float64(dk*ln2Lo)) - f)
}
