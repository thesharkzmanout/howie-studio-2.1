// Recovered from Howie Studio (howiestudio/rigamps.go)
// Platforms: darwin, linux, windows
package main

// main.manyAmps (size: 8 bytes, platforms: darwin, linux, windows)
type manyAmps struct {
	d *drv // +0x0
}

// main.manyCabs (size: 20520 bytes, platforms: darwin, linux, windows)
type manyCabs struct {
	c cabFIR // +0x0
	table func() []string // +0x5018
	step func([]float64) int // +0x5020
}

// main.oneAmp (size: 20512 bytes, platforms: darwin, linux, windows)
type oneAmp struct {
	d *drv // +0x0
	c cabFIR // +0x8
}

// ============================================================================
// Recovered Function Map (6 symbols in rigamps.go)
// ============================================================================
// L0012-L0012 (   32 B)  main.(*manyAmps).Latency  func([]float64) int
// L0015-L0019 (  512 B)  main.(*manyAmps).Run  func([]float32, []float32, []float64, *FxCtx)
// L0026-L0026 (   32 B)  main.(*oneAmp).Latency  func([]float64) int
// L0029-L0034 (  640 B)  main.(*oneAmp).Run  func([]float32, []float32, []float64, *FxCtx)
// L0042-L0045 (  352 B)  main.(*manyCabs).Run  func([]float32, []float32, []float64, *FxCtx)
// L0048-L0052 (  480 B)  main.cabRows
