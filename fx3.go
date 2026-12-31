// Recovered from Howie Studio (howiestudio/fx3.go)
// Platforms: darwin, linux, windows
package main

// main.lateFX (size: 24 bytes, platforms: darwin, linux, windows)
type lateFX struct {
	FX // +0x0
	n int // +0x10
}

// main.loopcomp (size: 136 bytes, platforms: darwin, linux, windows)
type loopcomp struct {
	comp // +0x0
}

// main.pedalcomp (size: 240 bytes, platforms: darwin, linux, windows)
type pedalcomp struct {
	comp // +0x0
	lp bq // +0x88
}

// main.twoway (size: 136 bytes, platforms: darwin, linux, windows)
type twoway struct {
	comp // +0x0
}

// main.varimu (size: 144 bytes, platforms: darwin, linux, windows)
type varimu struct {
	comp // +0x0
	slow float64 // +0x88
}

// ============================================================================
// Recovered Function Map (47 symbols in fx3.go)
// ============================================================================
// L0006-L0230 (20960 B)  main.init.6
// L0006-L0230 (20960 B)  main.init.7
//     L0007-L0007 (   64 B)  main.init.6.func1
//     L0007-L0007 (   64 B)  main.init.7.func1
//     L0010-L0253 (  704 B)  main.init.6.func2
//     L0010-L0253 (  704 B)  main.init.7.func2
// L0015-L0033 ( 1728 B)  main.init.6.func2.1
// L0015-L0033 ( 1728 B)  main.init.7.func2.1
//     L0036-L0039 (  512 B)  main.init.6.func3
//     L0036-L0039 (  512 B)  main.init.7.func3
// L0039-L0058 ( 1504 B)  main.init.6.func3.1
// L0039-L0058 ( 1504 B)  main.init.7.func3.1
//     L0061-L0072 (  352 B)  main.init.6.func4
//     L0061-L0072 (  352 B)  main.init.7.func4
// L0072-L0127 ( 1824 B)  main.init.6.func4.1
// L0072-L0127 ( 1824 B)  main.init.7.func4.1
//     L0130-L0132 (  192 B)  main.init.6.func5
//     L0130-L0132 (  192 B)  main.init.7.func5
// L0132-L0157 ( 1248 B)  main.init.6.func5.1
// L0132-L0157 ( 1248 B)  main.init.7.func5.1
//     L0160-L0160 (   64 B)  main.init.6.func6
//     L0160-L0160 (   64 B)  main.init.7.func6
//     L0162-L0162 (   64 B)  main.init.6.func7
//     L0162-L0162 (   64 B)  main.init.7.func7
//     L0164-L0164 (   64 B)  main.init.6.func8
//     L0164-L0164 (   64 B)  main.init.7.func8
//     L0166-L0166 (   64 B)  main.init.6.func9
//     L0166-L0166 (   64 B)  main.init.7.func9
//     L0169-L0171 (  224 B)  main.init.6.func10
//     L0169-L0171 (  224 B)  main.init.7.func10
// L0171-L0182 (  640 B)  main.init.6.func10.1
// L0171-L0182 (  640 B)  main.init.7.func10.1
//     L0185-L0189 (  224 B)  main.init.6.func11
//     L0185-L0189 (  224 B)  main.init.7.func11
// L0189-L0210 ( 1184 B)  main.init.6.func11.1
// L0189-L0210 ( 1184 B)  main.init.7.func11.1
// L0199-L0203 (  512 B)  main.init.6.func11.1.1
// L0199-L0203 (  512 B)  main.init.7.func11.1.1
//     L0213-L0253 (  256 B)  main.init.6.func12
//     L0213-L0253 (  256 B)  main.init.7.func12
// L0216-L0228 ( 1152 B)  main.init.6.func12.1
// L0216-L0228 ( 1152 B)  main.init.7.func12.1
// L0252-L0252 (   32 B)  main.(*lateFX).Latency  func([]float64) int
// L0257-L0277 (  896 B)  main.(*twoway).Run  func([]float32, []float32, []float64, *FxCtx)
// L0281-L0298 ( 1024 B)  main.(*loopcomp).Run  func([]float32, []float32, []float64, *FxCtx)
// L0305-L0325 ( 1056 B)  main.(*pedalcomp).Run  func([]float32, []float32, []float64, *FxCtx)
// L0332-L0352 ( 1472 B)  main.(*varimu).Run  func([]float32, []float32, []float64, *FxCtx)
