// Recovered from Howie Studio (howiestudio/drive.go)
// Platforms: darwin, linux, windows
package main

import "sync"

// main.curveEq19 (size: 2144 bytes, platforms: darwin, linux, windows)
type curveEq19 struct {
	b [19]bq // +0x0
	g float64 // +0x7b8
	want curve // +0x7c0
	ok bool // +0x858
}

// main.drv (size: 16192 bytes, platforms: darwin, linux, windows)
type drv struct {
	pre curveEq19 // +0x0
	pos curveEq19 // +0x860
	os os2 // +0x10c0
	m *drvModel // +0x16c0
	key [8]float64 // +0x16c8
	lvl float64 // +0x1708
	tab [2049]float32 // +0x1710
	tk [3]float64 // +0x3718
	dl [2]*dly // +0x3730
	dry [2][128]float64 // +0x3740
}

// main.drvModel (size: 496 bytes, platforms: darwin, linux, windows)
type drvModel struct {
	name string // +0x0
	drive []float64 // +0x10
	small []curve // +0x28
	tones []drvTone // +0x40
	full curve // +0x58
	lev [5]float64 // +0xf0
	hard float64 // +0x118
	neg float64 // +0x120
	lean float64 // +0x128
	mid float64 // +0x130
	dry float64 // +0x138
	before bool // +0x140
	behind struct { want curve; ok bool } // +0x148
	mu sync.Mutex // +0x1e8
}

// main.stompX (size: 8 bytes, platforms: darwin, linux, windows)
type stompX struct {
	d *drv // +0x0
}

// ============================================================================
// Recovered Function Map (12 symbols in drive.go)
// ============================================================================
// L0083-L0115 ( 1280 B)  main.(*curveEq19).set
// L0116-L0125 (  320 B)  main.(*curveEq19).run
// L0152-L0165 (  544 B)  main.curveAlong
// L0169-L0188 (  480 B)  main.bend
//     L0211-L0211 (   32 B)  main.init.func49.func1
// L0233-L0265 ( 2016 B)  main.(*drvModel).after
//     L0235-L0235 (   64 B)  main.(*drvModel).after.deferwrap1
// L0267-L0274 (  480 B)  main.(*curveEq19).phase
// L0278-L0317 ( 3168 B)  main.(*drv).set
// L0329-L0365 ( 2240 B)  main.(*drv).run
// L0372-L0372 (   32 B)  main.(*stompX).Latency  func([]float64) int
// L0375-L0379 (  480 B)  main.(*stompX).Run  func([]float32, []float32, []float64, *FxCtx)
