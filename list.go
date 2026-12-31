// Recovered from Howie Studio (howiestudio/list.go)
// Platforms: darwin, linux, windows
package main

import "sync"

// main.drawList (size: 328 bytes, platforms: darwin, linux, windows)
type drawList struct {
	ops []drawOp // +0x0
	pts []float64 // +0x18
	gl []glyphAt // +0x30
	rows []string // +0x48
	pic []uint32 // +0x60
	sum []uint64 // +0x78
	was []uint64 // +0x90
	tw int // +0xa8
	th int // +0xb0
	w int // +0xb8
	h int // +0xc0
	s float64 // +0xc8
	pix *uint32 // +0xd0
	dirty []irect // +0xd8
	all bool // +0xf0
	sh *Canvas // +0xf8
	px0 int // +0x100
	px1 int // +0x108
	helpers chan func() // +0x110
	wg sync.WaitGroup // +0x118
	wrong int // +0x128
	painted int // +0x130
	tiles int // +0x138
	hot int // +0x140
}

// ============================================================================
// Recovered Function Map (9 symbols in list.go)
// ============================================================================
// L0076-L0089 (  384 B)  main.(*Canvas).begin  func()
// L0126-L0160 (  736 B)  main.(*drawList).hash
// L0164-L0289 ( 5440 B)  main.(*Canvas).flush
// L0294-L0342 ( 1376 B)  main.(*Canvas).paintBoxes  func(int)
//     L0297-L0316 (  768 B)  main.(*Canvas).paintBoxes.func1
//     L0328-L0333 (  128 B)  main.(*Canvas).paintBoxes.func2
//     L0338-L0338 (  128 B)  main.(*Canvas).paintBoxes.func3
//     L0338-L0338 (   64 B)  main.(*Canvas).paintBoxes.func3.deferwrap1
// L0345-L0395 ( 1664 B)  main.(*Canvas).play
