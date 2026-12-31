// Recovered from Howie Studio (howiestudio/sights.go)
// Platforms: darwin, linux, windows
package main

import "sync"

// main.jobLine (size: 40 bytes, platforms: darwin, linux, windows)
type jobLine struct {
	mu sync.Mutex // +0x0
	q []func() // +0x8
	busy bool // +0x20
}

// main.sight (size: 136 bytes, platforms: darwin, linux, windows)
type sight struct {
	kind int // +0x0
	a []float32 // +0x8
	b []float32 // +0x20
	more [][]float32 // +0x38
	c []float32 // +0x50
	w int // +0x68
	h int // +0x70
	span float64 // +0x78
	key uint64 // +0x80
}

// ============================================================================
// Recovered Function Map (24 symbols in sights.go)
// ============================================================================
// L0031-L0031 (  192 B)  main.map.init.9
// L0050-L0057 (  352 B)  main.kindOfSight
// L0084-L0096 (  448 B)  main.(*App).sightKey
// L0101-L0171 ( 2240 B)  main.(*App).see
//     L0125-L0125 (   64 B)  main.(*App).see.deferwrap1
//     L0138-L0150 (  512 B)  main.(*App).see.func1
// L0174-L0181 ( 1152 B)  main.(*sight).clone
// L0185-L0206 (  608 B)  main.(*sight).toward
// L0212-L0230 ( 1216 B)  main.through
// L0242-L0245 (  224 B)  main.(*sightShelf).get
//     L0244-L0244 (   64 B)  main.(*sightShelf).get.deferwrap1
// L0247-L0261 (  640 B)  main.(*sightShelf).put
//     L0249-L0249 (   64 B)  main.(*sightShelf).put.deferwrap1
// L0272-L0296 (  448 B)  main.(*jobLine).add  func(func())
//     L0274-L0274 (   64 B)  main.(*jobLine).add.deferwrap1
//     L0280-L0293 (  256 B)  main.(*jobLine).add.func1
// L0302-L0317 (  704 B)  main.hissN
// L0322-L0331 (  384 B)  main.hann
// L0335-L0375 ( 1920 B)  main.inBands
// L0379-L0411 ( 2368 B)  main.aVoice
//     L0381-L0381 (   64 B)  main.aVoice.deferwrap1
// L0414-L0757 (20448 B)  main.makeSight
//     L0416-L0416 (  224 B)  main.makeSight.func1
//     L0434-L0449 (  896 B)  main.makeSight.func3
