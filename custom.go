// Recovered from Howie Studio (howiestudio/custom.go)
// Platforms: darwin, linux, windows
package main

// main.rack (size: 176 bytes, platforms: darwin, linux, windows)
type rack struct {
	c *CustomFx // +0x0
	fx []FX // +0x8
	def []*FxDef // +0x20
	p [][]float64 // +0x38
	mix []float64 // +0x50
	tl []float32 // +0x68
	tr []float32 // +0x80
	dl []*[2]*dly // +0x98
}

// ============================================================================
// Recovered Function Map (9 symbols in custom.go)
// ============================================================================
// L0055-L0068 ( 1760 B)  main.newRack
// L0070-L0086 (  960 B)  main.(*rack).apply
// L0087-L0094 (  416 B)  main.(*rack).Latency  func([]float64) int
// L0096-L0103 (  256 B)  main.(*rack).GR  func() float64
// L0105-L0113 (  672 B)  main.(*rack).Run  func([]float32, []float32, []float64, *FxCtx)
// L0117-L0144 ( 2240 B)  main.runMix
// L0146-L0166 ( 1216 B)  main.regCustom
//     L0152-L0152 (   64 B)  main.regCustom.func1
// L0169-L0204 (22432 B)  main.builtinKnobs
