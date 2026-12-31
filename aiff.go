// Howie Studio AIFF/AIFC audio decoder (lifted from v1.91 aiff.go)
// Platforms: darwin, linux, windows
package main

import (
	"encoding/binary"
	"errors"
	"math"
)

// readAIFF decodes AIFF and AIFC audio files (NONE/twos/sowt PCM and fl32/fl64 IEEE float).
func readAIFF(b []byte) (L, R []float32, rate int, err error) {
	if len(b) < 12 || string(b[0:4]) != "FORM" || (string(b[8:12]) != "AIFF" && string(b[8:12]) != "AIFC") {
		return nil, nil, 0, errors.New("this kind of AIFF is not supported")
	}
	ch, bits := 0, 0
	enc := "NONE"
	var pcm []byte
	for off := 12; off+8 <= len(b); {
		id := string(b[off : off+4])
		sz := int(binary.BigEndian.Uint32(b[off+4 : off+8]))
		if sz < 0 {
			break
		}
		d := b[off+8:]
		if sz < len(d) {
			d = d[:sz]
		}
		switch id {
		case "COMM":
			if len(d) >= 18 {
				ch = int(binary.BigEndian.Uint16(d[0:2]))
				bits = int(binary.BigEndian.Uint16(d[6:8]))
				exp := int(binary.BigEndian.Uint16(d[8:10])&0x7fff) - 16383
				if exp >= 0 && exp < 63 {
					m := binary.BigEndian.Uint64(d[10:18])
					rate = int(math.Round(math.Ldexp(float64(m), exp-63)))
				}
				if len(d) >= 22 && string(b[8:12]) == "AIFC" {
					enc = string(d[18:22])
				}
			}
		case "SSND":
			if len(d) > 8 {
				skip := int(binary.BigEndian.Uint32(d[0:4]))
				if skip >= 0 && 8+skip < len(d) {
					pcm = d[8+skip:]
				}
			}
		}
		step := 8 + sz + (sz & 1)
		if step <= 0 || off+step < off {
			break
		}
		off += step
	}
	wb := (bits + 7) / 8
	var sample func([]byte) float64
	switch enc {
	case "NONE", "twos":
		if wb >= 1 && wb <= 4 {
			sample = func(p []byte) float64 {
				var v uint32
				for i := 0; i < wb; i++ {
					v |= uint32(p[i]) << (24 - i*8)
				}
				return float64(int32(v)) * (1.0 / (1 << 31))
			}
		}
	case "sowt":
		if wb >= 1 && wb <= 4 {
			sample = func(p []byte) float64 {
				var v uint32
				for i := 0; i < wb; i++ {
					v |= uint32(p[wb-1-i]) << (24 - i*8)
				}
				return float64(int32(v)) * (1.0 / (1 << 31))
			}
		}
	case "fl32", "FL32":
		wb = 4
		sample = func(p []byte) float64 {
			return float64(math.Float32frombits(binary.BigEndian.Uint32(p)))
		}
	case "fl64", "FL64":
		wb = 8
		sample = func(p []byte) float64 {
			return math.Float64frombits(binary.BigEndian.Uint64(p))
		}
	}
	if sample == nil || ch < 1 || ch > 64 || wb <= 0 || (wb > 4 && wb != 8) || rate < 1000 || rate > 800000 {
		return nil, nil, 0, errors.New("this kind of AIFF is not supported")
	}
	n := len(pcm) / (ch * wb)
	L = make([]float32, n)
	if ch > 1 {
		R = make([]float32, n)
	}
	for i := 0; i < n; i++ {
		p := pcm[i*ch*wb:]
		L[i] = float32(sample(p))
		if ch > 1 {
			R[i] = float32(sample(p[wb:]))
		}
	}
	return L, R, rate, nil
}
