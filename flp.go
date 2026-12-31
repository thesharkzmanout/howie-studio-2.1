// Recovered from Howie Studio (howiestudio/flp.go)
// Platforms: darwin, linux, windows
package main

// main.flPlug (size: 168 bytes, platforms: darwin, linux, windows)
type flPlug struct {
	name string // +0x0
	kind string // +0x10
	data []uint8 // +0x20
	vst string // +0x38
	maker string // +0x48
	file string // +0x58
	guid []uint8 // +0x68
	state []uint8 // +0x80
	mix float64 // +0x98
	off bool // +0xa0
}

// main.flSong (size: 240 bytes, platforms: darwin, linux, windows)
type flSong struct {
	ver [3]int // +0x0
	title string // +0x18
	form int // +0x28
	ppq int // +0x30
	bpm float64 // +0x38
	noBPM bool // +0x40
	sig int // +0x48
	cur int // +0x50
	swing int // +0x58
	chans []*flChan // +0x60
	pats map[int]*flPat // +0x78
	arrs []*flArr // +0x80
	ins []*flInsert // +0x98
	links []flLink // +0xb0
	loose []*flPlug // +0xc8
	pitch float64 // +0xe0
	readable float64 // +0xe8
}

// ============================================================================
// Recovered Function Map (11 symbols in flp.go)
// ============================================================================
// L0119-L0119 (   96 B)  main.li32
// L0128-L0197 ( 1248 B)  main.flEvents
// L0201-L0229 (  608 B)  main.flSense
// L0232-L0261 (  960 B)  main.(*flSong).text
// L0264-L0298 ( 1056 B)  main.readFL
// L0301-L0547 (14016 B)  main.(*flSong).take
// L0550-L0606 ( 1664 B)  main.(*flSong).mixer  func([]uint8)
// L0609-L0661 ( 1376 B)  main.flItems
// L0664-L0676 (  768 B)  main.flPoints
// L0680-L0706 (  864 B)  main.(*flPlug).wrapped  func()
// L0710-L0714 (  192 B)  main.flDB
