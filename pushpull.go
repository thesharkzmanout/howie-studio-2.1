// Recovered from Howie Studio (howiestudio/pushpull.go)
// Platforms: darwin, linux, windows
package main

// main.pushPull (size: 1440 bytes, platforms: darwin, linux, windows)
type pushPull struct {
	a lr4 // +0x0
	b lr4 // +0x1a0
	ap lr4 // +0x340
	pk [3]float64 // +0x4e0
	env [3]float64 // +0x4f8
	g [3]float64 // +0x510
	n int // +0x528
	on bool // +0x530
	depth float64 // +0x538
	mk [3]float64 // +0x540
	by [3]float64 // +0x558
	in [3]float64 // +0x570
	out [3]float64 // +0x588
}

// ============================================================================
// Recovered Function Map (9 symbols in pushpull.go)
// ============================================================================
// L0042-L0049 (  384 B)  main.ppMove
// L0052-L0109 ( 2752 B)  main.(*pushPull).Run  func([]float32, []float32, []float64, *FxCtx)
// L0115-L0131 ( 2816 B)  main.init.13
// L0115-L0131 ( 2816 B)  main.init.15
//     L0116-L0116 (  192 B)  main.init.13.func1
//     L0116-L0116 (  192 B)  main.init.15.func1
//     L0122-L0130 (  544 B)  main.init.13.func2
//     L0122-L0130 (  544 B)  main.init.15.func2
// L0134-L0187 ( 3936 B)  main.(*pan).bands  func(float64, float64, float64, float64)
