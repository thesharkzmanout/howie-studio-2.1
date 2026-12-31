// Recovered from Howie Studio (howiestudio/rigmisc.go)
// Platforms: darwin, linux, windows
package main

// main.backX (size: 24 bytes, platforms: darwin, linux, windows)
type backX struct {
	d [2]*dly // +0x0
	ph float64 // +0x10
}

// main.banditX (size: 16 bytes, platforms: darwin, linux, windows)
type banditX struct {
	env float64 // +0x0
	n int // +0x8
}

// main.bright4 (size: 232 bytes, platforms: darwin, linux, windows)
type bright4 struct {
	hp bq // +0x0
	up bq // +0x68
	d [2]*dly // +0xd0
	g float64 // +0xe0
}

// main.crushX (size: 40 bytes, platforms: darwin, linux, windows)
type crushX struct {
	at float64 // +0x0
	h [2]float64 // +0x8
	was [2]float64 // +0x18
}

// main.dlayPlus (size: 320 bytes, platforms: darwin, linux, windows)
type dlayPlus struct {
	d [2]*dly // +0x0
	hp bq // +0x10
	lp bq // +0x78
	t [2][2]hop // +0xe0
}

// main.exciteX (size: 224 bytes, platforms: darwin, linux, windows)
type exciteX struct {
	hp bq // +0x0
	h2 bq // +0x68
	env [2]float64 // +0xd0
}

// main.killX (size: 416 bytes, platforms: darwin, linux, windows)
type killX struct {
	b [4]bq // +0x0
}

// main.pitchX (size: 40 bytes, platforms: darwin, linux, windows)
type pitchX struct {
	v shifter // +0x0
	n int // +0x10
	dl [2]*dly // +0x18
}

// main.spliceX (size: 131104 bytes, platforms: darwin, linux, windows)
type spliceX struct {
	x [2][16384]float32 // +0x0
	n int // +0x20000
	a float64 // +0x20008
	b float64 // +0x20010
	fade int // +0x20018
}

// main.stackX (size: 128 bytes, platforms: darwin, linux, windows)
type stackX struct {
	v [6]shifter // +0x0
	mk func() shifter // +0x60
	n int // +0x68
	dl [2]*dly // +0x70
}

// ============================================================================
// Recovered Function Map (16 symbols in rigmisc.go)
// ============================================================================
// L0028-L0035 (  256 B)  main.(*spliceX).rd  func(int, float64) float64
// L0039-L0079 (  800 B)  main.(*spliceX).jump
// L0082-L0084 (  160 B)  main.(*spliceX).move  func(float64, float64, float64) (float64, float64)
// L0088-L0112 (  768 B)  main.(*spliceX).pull
// L0125-L0125 (   32 B)  main.(*stackX).Latency  func([]float64) int
// L0126-L0152 ( 1568 B)  main.(*stackX).Run  func([]float32, []float32, []float64, *FxCtx)
// L0167-L0167 (   32 B)  main.(*pitchX).Latency  func([]float64) int
// L0170-L0184 ( 1216 B)  main.(*pitchX).Run  func([]float32, []float32, []float64, *FxCtx)
// L0197-L0221 ( 1184 B)  main.(*exciteX).Run  func([]float32, []float32, []float64, *FxCtx)
// L0233-L0255 ( 2048 B)  main.(*bright4).Run  func([]float32, []float32, []float64, *FxCtx)
// L0260-L0268 (  512 B)  main.(*killX).Run  func([]float32, []float32, []float64, *FxCtx)
// L0277-L0299 ( 1504 B)  main.(*backX).Run  func([]float32, []float32, []float64, *FxCtx)
// L0309-L0342 ( 1344 B)  main.(*crushX).Run  func([]float32, []float32, []float64, *FxCtx)
// L0350-L0374 ( 1216 B)  main.(*banditX).Run  func([]float32, []float32, []float64, *FxCtx)
//     L0363-L0369 (  448 B)  main.(*banditX).Run.func1
// L0384-L0406 ( 2048 B)  main.(*dlayPlus).Run  func([]float32, []float32, []float64, *FxCtx)
