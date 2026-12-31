// Recovered from Howie Studio (howiestudio/aac.go)
// Platforms: darwin, linux, windows
package main

// main.aacEnc (size: 224072 bytes, platforms: darwin, linux, windows)
type aacEnc struct {
	f *FFT // +0x0
	win [2048]float64 // +0x8
	c [2048]float64 // +0x4008
	s [2048]float64 // +0x8008
	pc [1024]float64 // +0xc008
	ps [1024]float64 // +0xe008
	re [2048]float64 // +0x10008
	im [2048]float64 // +0x14008
	p43 [8200]float64 // +0x18008
	mask [46][46]float64 // +0x28048
	x [2][1024]float64 // +0x2c268
	x34 [1024]float64 // +0x30268
	q [2][1024]int // +0x32268
	sf [2][46]int // +0x36268
	book [2][46]int // +0x36548
	ms [46]bool // +0x36828
	thr [2][46]float64 // +0x36858
	was [2]float64 // +0x36b38
}

// ============================================================================
// Recovered Function Map (12 symbols in aac.go)
// ============================================================================
// L0047-L0074 (  672 B)  main.newAac
//     L0059-L0061 (  256 B)  main.newAac.func1
// L0079-L0156 ( 3232 B)  main.(*aacEnc).look
// L0159-L0231 ( 3648 B)  main.(*aacEnc).code
//     L0180-L0189 (  384 B)  main.(*aacEnc).code.func1
// L0235-L0254 (  224 B)  main.aacCost
//     L0239-L0250 (  224 B)  main.aacCost.func1
// L0258-L0280 (  896 B)  main.aacEach
// L0282-L0386 ( 3136 B)  main.(*aacEnc).side
//     L0365-L0384 ( 1280 B)  main.(*aacEnc).side.func1
// L0388-L0403 (  544 B)  main.(*aacEnc).frame
// L0409-L0454 ( 4640 B)  main.aacSound
