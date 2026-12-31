// Recovered from Howie Studio (howiestudio/ahead.go)
// Platforms: darwin, linux, windows
package main

import (
	"sync"
	"sync/atomic"
)

// main.crewT (size: 96 bytes, platforms: darwin, linux, windows)
type crewT struct {
	mu sync.Mutex // +0x0
	live atomic.Bool // +0x8
	next atomic.Int32 // +0xc
	left atomic.Int32 // +0x10
	n atomic.Int32 // +0x14
	job *trackJob // +0x18
	list []*Track // +0x20
	wake []chan struct {} // +0x38
	once sync.Once // +0x50
}

// main.player (size: 160 bytes, platforms: darwin, linux, windows)
type player struct {
	e *Engine // +0x0
	mu sync.Mutex // +0x8
	rm sync.Mutex // +0x10
	ring []float32 // +0x18
	r int64 // +0x30
	w int64 // +0x38
	marks []aheadMark // +0x40
	target atomic.Int64 // +0x58
	fresh int // +0x60
	gen int64 // +0x68
	wake chan struct {} // +0x70
	short atomic.Int64 // +0x78
	beat atomic.Int64 // +0x80
	hands atomic.Int64 // +0x88
	was bool // +0x90
	away atomic.Bool // +0x94
	over atomic.Pointer[songPlay] // +0x98
}

// ============================================================================
// Recovered Function Map (20 symbols in ahead.go)
// ============================================================================
// L0039-L0045 (  416 B)  main.newPlayer
// L0064-L0082 (  512 B)  main.(*player).flush  func()
// L0088-L0099 (  352 B)  main.(*player).heard  func(int64) int64
//     L0090-L0090 (   64 B)  main.(*player).heard.deferwrap1
// L0103-L0125 (  960 B)  main.(*player).put
//     L0105-L0105 (   64 B)  main.(*player).put.deferwrap1
// L0128-L0143 (  288 B)  main.(*player).fill
// L0151-L0175 ( 1152 B)  main.(*player).studio
//     L0155-L0155 (   64 B)  main.(*player).studio.func1
// L0176-L0185 (  416 B)  main.(*player).take
//     L0178-L0178 (   64 B)  main.(*player).take.deferwrap1
// L0189-L0208 (  992 B)  main.(*player).step
//     L0191-L0191 (   64 B)  main.(*player).step.deferwrap1
// L0210-L0224 (  320 B)  main.(*player).run
// L0243-L0261 (  384 B)  main.(*crewT).start  func()
//     L0247-L0259 (  224 B)  main.(*crewT).start.func1
// L0262-L0272 (  160 B)  main.(*crewT).one  func() bool
// L0276-L0293 (  416 B)  main.(*crewT).join
// L0295-L0298 (   96 B)  main.(*crewT).leave  func()
// L0299-L0311 (  192 B)  main.(*crewT).do
