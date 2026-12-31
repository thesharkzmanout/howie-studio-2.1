// Howie Studio 8-channel Householder FDN Hall Reverb (lifted from v1.91 hall.go)
// Platforms: darwin, linux, windows
package main

import "math"

// main.hall (size: 147632 bytes, platforms: darwin, linux, windows)
type hall struct {
	d    [8][4096]float32 // +0x0
	n    int              // +0x20000
	lp   [8]float32       // +0x20008
	hp   [8]float32       // +0x20028
	ap   [4][1024]float32 // +0x20048
	ln   [8]int           // +0x24048
	g    [8]float32       // +0x24088
	damp float32          // +0x240a8
}

var hallLen = [8]float64{1423, 1583, 1789, 1951, 2137, 2309, 2551, 2797}

func newHall(size, decay, damp float64) *hall {
	if decay < 0.01 || math.IsNaN(decay) {
		decay = 0.01
	}
	if damp < 0 || math.IsNaN(damp) {
		damp = 0
	}
	dCoef := 1 - math.Exp(-2*math.Pi*damp/48000)
	if dCoef < 0 {
		dCoef = 0
	} else if dCoef > 1 {
		dCoef = 1
	}
	h := &hall{
		damp: float32(dCoef),
	}
	for i, base := range hallLen {
		n := int(base * size)
		if n < 1 {
			n = 1
		} else if n > 4095 {
			n = 4095
		}
		h.ln[i] = n
		h.g[i] = float32(math.Pow(10, -3*float64(n)/(48000*decay)))
	}
	return h
}

func (h *hall) run(L, R []float32, mix float32) {
	apLen := [4]int{211, 337, 263, 397}
	n := len(L)
	if len(R) < n {
		n = len(R)
	}
	for i := 0; i < n; i++ {
		p := h.n
		h.n = p + 1
		in := [2]float32{L[i], R[i]}
		for j := 0; j < 4; j++ {
			buf := &h.ap[j]
			d := buf[(p-apLen[j])&1023]
			v := in[j&1] - 0.62*d
			buf[p&1023] = v
			in[j&1] = d + 0.62*v
		}
		var tap [8]float32
		var sum float32
		for j := 0; j < 8; j++ {
			d := h.d[j][(p-h.ln[j])&4095]
			h.lp[j] += h.damp * (d - h.lp[j])
			h.hp[j] += 0.02 * (h.lp[j] - h.hp[j])
			tap[j] = (h.lp[j] - h.hp[j]) * h.g[j]
			sum += tap[j]
		}
		fb := sum * 0.25
		for j := 0; j < 8; j++ {
			h.d[j][p&4095] = tap[j] - fb + in[j&1]*0.35
		}
		L[i] += (tap[0] - tap[2] + tap[4] - tap[6]) * mix
		R[i] += (tap[1] - tap[3] + tap[5] - tap[7]) * mix
	}
}
