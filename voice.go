// Recovered from Howie Studio (howiestudio/voice.go)
// Platforms: darwin, linux, windows
package main

// main.voicer (size: 86608 bytes, platforms: darwin, linux, windows)
type voicer struct {
	x [16400]float32 // +0x0
	n int64 // +0x10040
	yin yin // +0x10048
	est [64]vcEst // +0x12168
	ne int64 // +0x12d68
	mk [512]vcMark // +0x12d70
	nm int64 // +0x14d70
	out [3]vcOut // +0x14d78
	per float64 // +0x15240
	conf float64 // +0x15248
}

// main.yin (size: 8480 bytes, platforms: darwin, linux, windows)
type yin struct {
	lp [2]bq // +0x0
	buf [1024]float64 // +0xd0
	n int // +0x20d0
	dec int // +0x20d8
	per float64 // +0x20e0
	conf float64 // +0x20e8
	lag float64 // +0x20f0
	leap int // +0x20f8
	set bool // +0x2100
	was float64 // +0x2108
	lowest float64 // +0x2110
	highest float64 // +0x2118
}

// ============================================================================
// Recovered Function Map (11 symbols in voice.go)
// ============================================================================
// L0051-L0057 (  320 B)  main.(*voicer).rd
// L0061-L0075 (  352 B)  main.(*voicer).push
// L0080-L0109 (  512 B)  main.(*voicer).at
// L0113-L0123 (  672 B)  main.(*voicer).alike
// L0127-L0183 ( 2080 B)  main.(*voicer).mark  func(float64)
// L0188-L0271 ( 1856 B)  main.(*voicer).pull  func(int, float64) float64
// L0303-L0307 (  256 B)  main.(*voicer).fine
// L0317-L0355 ( 1408 B)  main.(*voicer).slide
// L0359-L0368 (  512 B)  main.(*voicer).near
// L0388-L0408 (  512 B)  main.(*yin).push  func(float64) bool
// L0410-L0523 ( 2688 B)  main.(*yin).look  func()
