// Recovered from Howie Studio (howiestudio/waves.go)
// Platforms: darwin, linux, windows
package main

// main.pkCh (size: 368 bytes, platforms: darwin, linux, windows)
type pkCh struct {
	mn [4][]float32 // +0x0
	mx [4][]float32 // +0x60
	sq [4][]float32 // +0xc0
	a [4]float32 // +0x120
	b [4]float32 // +0x130
	s [4]float32 // +0x140
	n [4]int // +0x150
}

// ============================================================================
// Recovered Function Map (17 symbols in waves.go)
// ============================================================================
// L0024-L0035 (  320 B)  main.(*pkCh).push
// L0036-L0046 (  736 B)  main.(*pkCh).flush  func(int)
// L0047-L0068 (  448 B)  main.(*pkCh).add
// L0076-L0095 ( 1184 B)  main.buildPeaksKind
// L0097-L0105 (  352 B)  main.buildPeaks
// L0109-L0145 ( 1344 B)  main.(*pkCh).span
// L0159-L0167 (  288 B)  main.(*waveOpt).fade
// L0179-L0334 ( 5408 B)  main.(*App).waveAt
//     L0228-L0238 (  384 B)  main.(*App).waveAt.func1
//     L0249-L0254 (  160 B)  main.(*App).waveAt.func2
//     L0257-L0266 (  512 B)  main.(*App).waveAt.func3
//     L0269-L0284 (  800 B)  main.(*App).waveAt.func4
// L0335-L0347 (  576 B)  main.cubicAt
// L0351-L0379 ( 1728 B)  main.(*Canvas).col
// L0380-L0400 (  576 B)  main.(*Canvas).colNow
// L0412-L0435 (  832 B)  main.(*App).takeFeed
// L0437-L0476 ( 2048 B)  main.(*App).drawTake
