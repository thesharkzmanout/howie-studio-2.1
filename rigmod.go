// Recovered from Howie Studio (howiestudio/rigmod.go)
// Platforms: darwin, linux, windows
package main

// main.autoFilt (size: 224 bytes, platforms: darwin, linux, windows)
type autoFilt struct {
	ph float64 // +0x0
	env float64 // +0x8
	b [2]bq // +0x10
}

// main.autoWahX (size: 224 bytes, platforms: darwin, linux, windows)
type autoWahX struct {
	ph float64 // +0x0
	env float64 // +0x8
	hp bq // +0x10
	f bq // +0x78
}

// main.octX (size: 648 bytes, platforms: darwin, linux, windows)
type octX struct {
	hp bq // +0x0
	trk bq // +0x68
	lp [2]bq // +0xd0
	tn [2]bq // +0x1a0
	up bool // +0x270
	n int // +0x278
	s float64 // +0x280
}

// main.ph72X (size: 560 bytes, platforms: darwin, linux, windows)
type ph72X struct {
	phaserX // +0x0
}

// main.phase45 (size: 136 bytes, platforms: darwin, linux, windows)
type phase45 struct {
	ph float64 // +0x0
	z [2][4][2]float64 // +0x8
}

// main.phaserX (size: 560 bytes, platforms: darwin, linux, windows)
type phaserX struct {
	ph float64 // +0x0
	ch [2]phaseCh // +0x8
	c [2]float64 // +0x218
	run bool // +0x228
}

// main.rockX (size: 560 bytes, platforms: darwin, linux, windows)
type rockX struct {
	phaserX // +0x0
}

// main.tremX (size: 8 bytes, platforms: darwin, linux, windows)
type tremX struct {
	ph float64 // +0x0
}

// main.vibeX (size: 360 bytes, platforms: darwin, linux, windows)
type vibeX struct {
	ph float64 // +0x0
	hp bq // +0x8
	a bq // +0x70
	b bq // +0xd8
	d [2]*dly // +0x140
	t [2]float64 // +0x150
	started bool // +0x160
}

// main.voices2 (size: 24 bytes, platforms: darwin, linux, windows)
type voices2 struct {
	a float64 // +0x0
	b float64 // +0x8
	d *dly // +0x10
}

// ============================================================================
// Recovered Function Map (12 symbols in rigmod.go)
// ============================================================================
// L0020-L0065 (  256 B)  main.(*rockX).Run  func([]float32, []float32, []float64, *FxCtx)
// L0030-L0065 (  224 B)  main.(*ph72X).Run  func([]float32, []float32, []float64, *FxCtx)
// L0059-L0061 (  160 B)  main.apC
// L0069-L0107 ( 2176 B)  main.(*phaserX).sweep
// L0115-L0137 (  960 B)  main.(*phase45).Run  func([]float32, []float32, []float64, *FxCtx)
// L0149-L0190 ( 2368 B)  main.(*vibeX).Run  func([]float32, []float32, []float64, *FxCtx)
// L0199-L0210 (  672 B)  main.(*tremX).Run  func([]float32, []float32, []float64, *FxCtx)
// L0215-L0223 (  256 B)  main.setShape
// L0241-L0263 ( 1664 B)  main.(*autoFilt).Run  func([]float32, []float32, []float64, *FxCtx)
// L0271-L0300 ( 1920 B)  main.(*autoWahX).Run  func([]float32, []float32, []float64, *FxCtx)
// L0308-L0321 ( 1184 B)  main.(*voices2).Run  func([]float32, []float32, []float64, *FxCtx)
// L0332-L0361 ( 1440 B)  main.(*octX).Run  func([]float32, []float32, []float64, *FxCtx)
