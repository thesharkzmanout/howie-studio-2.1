// Recovered from Howie Studio (howiestudio/ui.go)
// Platforms: darwin, linux, windows
package main

// main.UI (size: 784 bytes, platforms: darwin, linux, windows)
type UI struct {
	noPaste func() // +0x0
	ring uint32 // +0x8
	popHeld bool // +0xc
	c *Canvas // +0x10
	in Input // +0x18
	active string // +0xa8
	focus string // +0xb8
	edit string // +0xc8
	caret int // +0xd8
	sel int // +0xe0
	selAll bool // +0xe8
	clip string // +0xf0
	marking string // +0x100
	markX float64 // +0x110
	markNew bool // +0x118
	doKey int // +0x120
	setSel *[2]int // +0x128
	textIn string // +0x130
	menuIt []MI // +0x140
	cursor int // +0x158
	layers []layer // +0x160
	cur int // +0x178
	top int // +0x180
	lastX float64 // +0x188
	lastY float64 // +0x190
	acc float64 // +0x198
	tip string // +0x1a0
	tipID string // +0x1b0
	tipT float64 // +0x1c0
	now float64 // +0x1c8
	fades map[string]float64 // +0x1d0
	dt float64 // +0x1d8
	last float64 // +0x1e0
	moving bool // +0x1e8
	winID string // +0x1f0
	win [2]float64 // +0x200
	winT float64 // +0x210
	glides map[string]float64 // +0x218
	numAt numHit // +0x220
	numBox [4]float64 // +0x240
	numWas string // +0x260
	numWasS string // +0x270
	numLeft string // +0x280
	numLeftS string // +0x290
	numLeftT float64 // +0x2a0
	spy map[string][4]float64 // +0x2a8
	numSeen func(string, float64, float64, float64) // +0x2b0
	tabTo bool // +0x2b8
	touched bool // +0x2b9
	kindOf string // +0x2c0
	thumb bool // +0x2d0
	grabs [][4]float64 // +0x2d8
	scrolls [][4]float64 // +0x2f0
	kmenu func(string, PD, *float64, func(float64)) // +0x308
}

// ============================================================================
// Recovered Function Map (26 symbols in ui.go)
// ============================================================================
// L0138-L0138 (   32 B)  main.(*UI).live  func() bool
// L0139-L0145 (  448 B)  main.(*UI).in4
// L0150-L0177 (  928 B)  main.(*UI).press
// L0179-L0186 (  384 B)  main.(*UI).hint
// L0189-L0263 ( 1504 B)  main.(*UI).Btn
// L0214-L0242 (  576 B)  main.(*UI).fade
// L0246-L0260 (  448 B)  main.(*UI).glide
// L0267-L0283 ( 1312 B)  main.(*UI).Flat
// L0286-L0324 ( 1696 B)  main.fmtP
// L0326-L0334 (  224 B)  main.trim
// L0338-L0394 ( 2624 B)  main.(*UI).dragVal
// L0398-L0481 ( 5472 B)  main.(*UI).Knob
//     L0432-L0432 (   64 B)  main.(*UI).Knob.func1
// L0483-L0507 ( 1408 B)  main.(*UI).HSlider
// L0521-L0624 ( 2784 B)  main.(*UI).Menu
//     L0564-L0623 ( 2976 B)  main.(*UI).Menu.func2
// L0637-L0646 (  160 B)  main.(*UI).Close  func()
// L0649-L0701 ( 3296 B)  main.(*UI).Field
//     L0681-L0681 (  128 B)  main.(*UI).Field.func1
// L0700-L0702 (  256 B)  main.(*UI).Focus  func(string, string)
// L0703-L0713 (  320 B)  main.caretAt
// L0717-L0738 (  928 B)  main.(*UI).VMeter
// L0739-L0751 (  768 B)  main.(*UI).HMeter
// L0754-L0781 ( 2048 B)  main.(*UI).Win
// L0783-L0788 (  352 B)  main.(*UI).Para
// L0790-L0807 (  992 B)  main.wrap
