// Recovered from Howie Studio (howiestudio/rigdyn.go)
// Platforms: darwin, linux, windows
package main

// main.compandX (size: 16 bytes, platforms: darwin, linux, windows)
type compandX struct {
	pw float64 // +0x0
	gr float64 // +0x8
}

// main.fet76 (size: 24 bytes, platforms: darwin, linux, windows)
type fet76 struct {
	env float64 // +0x0
	gr float64 // +0x8
	dc float64 // +0x10
}

// main.pumpX (size: 32 bytes, platforms: darwin, linux, windows)
type pumpX struct {
	pos float64 // +0x0
	g float64 // +0x8
	gr float64 // +0x10
	on bool // +0x18
}

// main.ringMax (size: 72 bytes, platforms: darwin, linux, windows)
type ringMax struct {
	v []float64 // +0x0
	at []int // +0x18
	h int // +0x30
	n int // +0x38
	t int // +0x40
}

// main.squeezeX (size: 232 bytes, platforms: darwin, linux, windows)
type squeezeX struct {
	hp bq // +0x0
	lp bq // +0x68
	g float64 // +0xd0
	gr float64 // +0xd8
	on bool // +0xe0
}

// main.vintLim (size: 640 bytes, platforms: darwin, linux, windows)
type vintLim struct {
	mx ringMax // +0x0
	d [2]*dly // +0x48
	g float64 // +0x58
	sm [64]float64 // +0x60
	sum float64 // +0x260
	k int // +0x268
	gr float64 // +0x270
	primed bool // +0x278
}

// ============================================================================
// Recovered Function Map (12 symbols in rigdyn.go)
// ============================================================================
// L0014-L0014 (   32 B)  main.(*fet76).GR  func() float64
// L0019-L0045 ( 1280 B)  main.(*fet76).Run  func([]float32, []float32, []float64, *FxCtx)
// L0056-L0070 (  736 B)  main.(*ringMax).put
// L0086-L0086 (   32 B)  main.(*vintLim).GR  func() float64
// L0087-L0087 (   32 B)  main.(*vintLim).Latency  func([]float64) int
// L0090-L0145 ( 1984 B)  main.(*vintLim).Run  func([]float32, []float32, []float64, *FxCtx)
// L0153-L0153 (   32 B)  main.(*squeezeX).GR  func() float64
// L0156-L0179 ( 1184 B)  main.(*squeezeX).Run  func([]float32, []float32, []float64, *FxCtx)
// L0183-L0183 (   32 B)  main.(*compandX).GR  func() float64
// L0190-L0237 ( 1472 B)  main.(*compandX).Run  func([]float32, []float32, []float64, *FxCtx)
// L0244-L0244 (   32 B)  main.(*pumpX).GR  func() float64
// L0247-L0273 (  896 B)  main.(*pumpX).Run  func([]float32, []float32, []float64, *FxCtx)
