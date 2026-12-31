// Recovered from Howie Studio (howiestudio/glide.go)
// Platforms: darwin, linux, windows
package main

// main.choir (size: 64 bytes, platforms: darwin, linux, windows)
type choir struct {
	v *voicefx // +0x0
	g [2]*glide // +0x8
	dl [2]*dly // +0x18
	rt [3]float64 // +0x28
}

// main.glide (size: 396176 bytes, platforms: darwin, linux, windows)
type glide struct {
	in [2][16400]float32 // +0x0
	out [2][16384]float64 // +0x20080
	n int64 // +0x60080
	next int64 // +0x60088
	hop int64 // +0x60090
	f *FFT // +0x60098
	re []float64 // +0x600a0
	im []float64 // +0x600b8
	dr []float64 // +0x600d0
	di []float64 // +0x600e8
	mag [2][]float64 // +0x60100
	ph [2][]float64 // +0x60130
	sum []float64 // +0x60160
	sum0 []float64 // +0x60178
	dt [2][]float64 // +0x60190
	dt0 [2][]float64 // +0x601c0
	syn [2][]float64 // +0x601f0
	syn0 [2][]float64 // +0x60220
	heap pvoc // +0x60250
	done []bool // +0x60310
	s0 float64 // +0x60328
	top0 float64 // +0x60330
	qs [128][2]float64 // +0x60338
	rnd uint32 // +0x60b38
	env [2][]float64 // +0x60b40
	per float64 // +0x60b70
	que []int // +0x60b78
}

// main.glideFX (size: 2072 bytes, platforms: darwin, linux, windows)
type glideFX struct {
	dl [2]*dly // +0x0
	a [128]float64 // +0x10
	b [128]float64 // +0x410
	f func([]float32, []float32, []float64, []float64, []float64, *FxCtx) // +0x810
}

// main.morph (size: 8528 bytes, platforms: darwin, linux, windows)
type morph struct {
	g *glide // +0x0
	yin yin // +0x8
	v *voicefx // +0x2128
	dl [2]*dly // +0x2130
	dm [2]*dly // +0x2140
}

// main.twoWays (size: 40 bytes, platforms: darwin, linux, windows)
type twoWays struct {
	clean FX // +0x0
	quick FX // +0x10
	mon bool // +0x20
}

// ============================================================================
// Recovered Function Map (16 symbols in glide.go)
// ============================================================================
// L0047-L0059 (  864 B)  main.newGlide
// L0064-L0081 (  384 B)  main.(*glide).do
// L0084-L0194 ( 5312 B)  main.(*glide).frame  func(float64, float64)
// L0197-L0258 ( 2400 B)  main.(*glide).lay  func(float64, float64, float64, float64)
//     L0232-L0239 (  960 B)  main.(*glide).lay.func3
// L0262-L0315 ( 1952 B)  main.(*glide).throat  func(float64, float64)
// L0326-L0326 (   32 B)  main.(*morph).Latency  func([]float64) int
// L0327-L0361 ( 2912 B)  main.(*morph).Run  func([]float32, []float32, []float64, *FxCtx)
// L0370-L0370 (   32 B)  main.(*glideFX).Latency  func([]float64) int
// L0371-L0381 ( 1184 B)  main.(*glideFX).Run  func([]float32, []float32, []float64, *FxCtx)
// L0388-L0388 (   96 B)  main.(*glide).move  func(float64, float64, float64) (float64, float64)
// L0403-L0407 (  256 B)  main.(*twoWays).Latency  func([]float64) int
// L0409-L0412 (  192 B)  main.(*twoWays).Run  func([]float32, []float32, []float64, *FxCtx)
// L0422-L0423 (  832 B)  main.newChoir
// L0425-L0425 (   32 B)  main.(*choir).Latency  func([]float64) int
// L0426-L0458 ( 1632 B)  main.(*choir).Run  func([]float32, []float32, []float64, *FxCtx)
