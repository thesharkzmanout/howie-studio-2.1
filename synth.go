// Recovered from Howie Studio (howiestudio/synth.go)
// Platforms: darwin, linux, windows
package main

import (
	"math/rand"
	"sync"
)

// main.bank (size: 48 bytes, platforms: darwin, linux, windows)
type bank struct {
	s *sound // +0x0
	mu sync.Mutex // +0x8
	z map[int]*zone // +0x10
	busy map[int]bool // +0x18
	full bool // +0x20
	prev *bank // +0x28
}

// main.holder (size: 40 bytes, platforms: darwin, linux, windows)
type holder struct {
	*wavs // +0x0
	f float64 // +0x8
	N int // +0x10
	A int // +0x18
	k float64 // +0x20
}

// main.osc (size: 40 bytes, platforms: darwin, linux, windows)
type osc struct {
	ph float64 // +0x0
	inc float64 // +0x8
	vr float64 // +0x10
	vd float64 // +0x18
	vph float64 // +0x20
}

// main.sound (size: 144 bytes, platforms: darwin, linux, windows)
type sound struct {
	id string // +0x0
	name string // +0x10
	cat string // +0x20
	step int // +0x30
	rel float64 // +0x38
	vel float64 // +0x40
	gain float64 // +0x48
	wet float64 // +0x50
	tail float64 // +0x58
	mono bool // +0x60
	once bool // +0x61
	kit map[int]*hit // +0x68
	make func(int, *wavs) // +0x70
	sf *sfPreset // +0x78
	font *soundFont // +0x80
	my *patch // +0x88
}

// main.wavs (size: 88 bytes, platforms: darwin, linux, windows)
type wavs struct {
	l []float64 // +0x0
	r []float64 // +0x18
	rnd *rand.Rand // +0x30
	a int // +0x38
	b int // +0x40
	loud float64 // +0x48
	asis bool // +0x50
}

// ============================================================================
// Recovered Function Map (40 symbols in synth.go)
// ============================================================================
// L0038-L0038 (   96 B)  main.hz
// L0049-L0052 (  224 B)  main.(*wavs).size
// L0060-L0076 (  576 B)  main.(*wavs).ring
// L0079-L0093 ( 1280 B)  main.(*wavs).noise
// L0097-L0107 (  864 B)  main.(*wavs).round
// L0110-L0143 ( 1120 B)  main.(*wavs).room  func(float64, float64, float64)
// L0144-L0150 (  480 B)  main.(*wavs).eq
// L0153-L0158 (  384 B)  main.(*wavs).push  func(float64, float64)
// L0159-L0163 (  288 B)  main.(*wavs).peak  func() float64
// L0167-L0209 ( 1376 B)  main.(*wavs).done
// L0222-L0229 (  768 B)  main.(*wavs).hold
// L0233-L0234 (  320 B)  main.(*holder).at
// L0242-L0249 (  256 B)  main.(*osc).step
// L0262-L0264 (  224 B)  main.(*osc).saw
// L0266-L0274 (  448 B)  main.(*osc).pulse  func(int, float64) float64
// L0276-L0276 (   96 B)  main.(*osc).sin
// L0278-L0279 (  416 B)  main.(*holder).osc
// L0283-L0288 (  160 B)  main.(*holder).rise  func(int, float64) float64
// L0292-L0306 (  896 B)  main.(*holder).air
// L0312-L0324 (  384 B)  main.(*svf).lp
// L0330-L0330 (  160 B)  main.(*ladder).lp
// L0337-L0389 ( 1568 B)  main.(*wavs).string
// L0410-L0416 (  480 B)  main.bankOf
// L0421-L0425 (  256 B)  main.(*sound).keyFor  func(int) int
//     L0432-L0432 (   32 B)  main.init.func166
//     L0432-L0432 (   32 B)  main.init.func172
//     L0433-L0433 (   32 B)  main.init.func167
//     L0433-L0433 (   32 B)  main.init.func168
//     L0433-L0433 (   32 B)  main.init.func173
// L0436-L0452 (  544 B)  main.(*bank).build
// L0456-L0484 (  800 B)  main.(*bank).get
//     L0472-L0478 (  256 B)  main.(*bank).get.func1
//     L0483-L0483 (   96 B)  main.(*bank).get.func2
// L0488-L0556 (  544 B)  main.(*bank).near
//     L0493-L0493 (   64 B)  main.(*bank).near.deferwrap1
// L0507-L0516 (  384 B)  main.(*bank).ready  func(int) bool
//     L0512-L0512 (   64 B)  main.(*bank).ready.deferwrap1
// L0520-L0553 (  352 B)  main.(*bank).warm  func()
//     L0522-L0527 (  224 B)  main.(*bank).warm.func1
//     L0537-L0552 (  416 B)  main.(*bank).warm.func2
