//go:build !amd64

// Recovered portable fallback for non-amd64 targets (e.g. macOS arm64)
package main

import "unsafe"

func fillPix(p *uint32, n int, c uint32) {
	if n <= 0 {
		return
	}
	s := unsafe.Slice(p, n)
	for i := range s {
		s[i] = c
	}
}

func mixPix(p *uint32, n int, c uint32, a uint32) {
	if n <= 0 {
		return
	}
	s := unsafe.Slice(p, n)
	inv := 255 - a
	sr := (c >> 16) & 0xff
	sg := (c >> 8) & 0xff
	sb := c & 0xff
	for i, d := range s {
		dr := (d >> 16) & 0xff
		dg := (d >> 8) & 0xff
		db := d & 0xff
		r := (dr*inv + sr*a + 128) >> 8
		g := (dg*inv + sg*a + 128) >> 8
		b := (db*inv + sb*a + 128) >> 8
		s[i] = 0xff000000 | (r << 16) | (g << 8) | b
	}
}

func cpuFMA() bool { return false }

func cmacF(dstRe, dstIm, aRe, aIm, bRe, bIm *float32, n int) {
	dr := unsafe.Slice(dstRe, n)
	di := unsafe.Slice(dstIm, n)
	ar := unsafe.Slice(aRe, n)
	ai := unsafe.Slice(aIm, n)
	br := unsafe.Slice(bRe, n)
	bi := unsafe.Slice(bIm, n)
	for i := 0; i < n; i++ {
		dr[i] += ar[i]*br[i] - ai[i]*bi[i]
		di[i] += ar[i]*bi[i] + ai[i]*br[i]
	}
}

func dotF(a, b *float32, n int) float32 {
	sa := unsafe.Slice(a, n)
	sb := unsafe.Slice(b, n)
	var sum float32
	for i := 0; i < n; i++ {
		sum += sa[i] * sb[i]
	}
	return sum
}

func setCSR(v uint32) uint32 { return 0 }
