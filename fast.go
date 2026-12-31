// Howie Studio SIMD & fast math helpers (lifted from v1.91 fast.go)
// Platforms: darwin, linux, windows
package main

import (
	"math"
	"unsafe"
)

var hasFMA = cpuFMA()

// cmac32 computes split-complex multiply-accumulate:
// dst[:n] += a[:n]*b[:n] - a[n:2n]*b[n:2n]
// dst[n:2n] += a[:n]*b[n:2n] + a[n:2n]*b[:n]
func cmac32(dst, a, b []float32) {
	n := len(dst) / 2
	if n == 0 {
		return
	}
	if len(a) < 2*n || len(b) < 2*n {
		return
	}
	_ = a[2*n-1]
	_ = b[2*n-1]
	i := 0
	if hasFMA && n >= 8 {
		m := n &^ 7
		cmacF(&dst[0], &dst[n], &a[0], &a[n], &b[0], &b[n], m)
		i = m
	}
	for ; i < n; i++ {
		ar, ai, br, bi := a[i], a[i+n], b[i], b[i+n]
		dst[i] += ar*br - ai*bi
		dst[i+n] += ar*bi + ai*br
	}
}

// dot32 computes the float32 dot product of a and b (uses AVX2+FMA when available and len is multiple of 16).
func dot32(a, b []float32) float32 {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	if n == 0 {
		return 0
	}
	if hasFMA && n&15 == 0 {
		return dotF(&a[0], &b[0], n)
	}
	var sum float32
	for i := 0; i < n; i++ {
		sum += a[i] * b[i]
	}
	return sum
}

// db2 converts decibels to linear amplitude: 10^(db/20).
func db2(db float64) float64 {
	x := db * 0.16609640474436813 // log2(10) / 20
	if !(x > -1000 && x < 1000) {
		return math.Pow(10, db/20)
	}
	k := math.Floor(x)
	t := (x - k) * math.Ln2
	p := 1 + t*(1+t*(0.5+t*(1.0/6+t*(1.0/24+t*(1.0/120+t*(1.0/720+t*(1.0/5040+t*(1.0/40320))))))))
	return p * math.Float64frombits(uint64(int64(k)+1023)<<52)
}

// todb converts linear amplitude to decibels: 20*log10(v), floored at -180 dB.
func todb(v float64) float64 {
	if !(v >= 1e-9 && v < 1e300) {
		if v < 1e-9 || math.IsNaN(v) {
			return -180
		}
		return 20 * math.Log10(v)
	}
	bits := math.Float64bits(v)
	e := int(bits>>52) - 1023
	m := math.Float64frombits((bits & 0xfffffffffffff) | 0x3ff0000000000000)
	if m > math.Sqrt2 {
		m *= 0.5
		e++
	}
	y := (m - 1) / (m + 1)
	y2 := y * y
	return float64(e)*6.020599913279624 + 17.37177927613007*y*(1+y2*(1.0/3+y2*(1.0/5+y2*(1.0/7+y2*(1.0/9+y2*(1.0/11))))))
}

// same compares two uint32 pixel slices using runtime.memequal.
func same(a, b []uint32) bool {
	if len(a) != len(b) {
		return false
	}
	if len(a) == 0 || &a[0] == &b[0] {
		return true
	}
	return unsafe.String((*byte)(unsafe.Pointer(&a[0])), len(a)*4) ==
		unsafe.String((*byte)(unsafe.Pointer(&b[0])), len(b)*4)
}

// quickZero enables x86 MXCSR Flush-To-Zero + Denormals-Are-Zero (0x9fc0)
// and returns a restore callback.
func quickZero() func() {
	old := setCSR(0x9fc0)
	return func() { setCSR(old) }
}
