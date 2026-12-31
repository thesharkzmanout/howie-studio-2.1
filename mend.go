// Recovered from Howie Studio (howiestudio/mend.go)
// Platforms: darwin, linux, windows
package main

// main.mender (size: 416 bytes, platforms: darwin, linux, windows)
type mender struct {
	s *stft // +0x0
	pw []float64 // +0x8
	g []float64 // +0x20
	xi []float64 // +0x38
	nf []float64 // +0x50
	top []float64 // +0x68
	sl []float64 // +0x80
	min [10][]float64 // +0x98
	k int // +0x188
	mi int // +0x190
	run4 int // +0x198
}

// main.shaper2 (size: 32 bytes, platforms: darwin, linux, windows)
type shaper2 struct {
	now float64 // +0x0
	was float64 // +0x8
	long float64 // +0x10
	h float64 // +0x18
}

// ============================================================================
// Recovered Function Map (20 symbols in mend.go)
// ============================================================================
// L0029-L0044 (  576 B)  main.newMender
// L0048-L0128 (  480 B)  main.(*mender).run
//     L0052-L0127 ( 2880 B)  main.(*mender).run.func1
// L0130-L0157 (  352 B)  main.init.11
// L0130-L0157 (  352 B)  main.init.12
//     L0132-L0134 (  192 B)  main.init.11.func1
//     L0132-L0134 (  192 B)  main.init.12.func1
// L0134-L0134 (  224 B)  main.init.11.func1.1
// L0134-L0134 (  224 B)  main.init.12.func1.1
//     L0136-L0138 (  192 B)  main.init.11.func2
//     L0136-L0138 (  192 B)  main.init.12.func2
// L0138-L0138 (  224 B)  main.init.11.func2.1
// L0138-L0138 (  224 B)  main.init.12.func2.1
//     L0140-L0154 (  224 B)  main.init.11.func3
//     L0140-L0154 (  224 B)  main.init.12.func3
// L0143-L0154 (  736 B)  main.init.11.func3.1
// L0143-L0154 (  736 B)  main.init.12.func3.1
//     L0156-L0156 (   64 B)  main.init.11.func4
//     L0156-L0156 (   64 B)  main.init.12.func4
// L0162-L0189 ( 1088 B)  main.(*shaper2).Run  func([]float32, []float32, []float64, *FxCtx)
