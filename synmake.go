// Recovered from Howie Studio (howiestudio/synmake.go)
// Platforms: darwin, linux, windows
package main

import "sync"

// main.kneader (size: 48 bytes, platforms: darwin, linux, windows)
type kneader struct {
	mu sync.Mutex // +0x0
	b *bank // +0x8
	keys []int // +0x10
	run bool // +0x28
}

// main.patch (size: 472 bytes, platforms: darwin, linux, windows)
type patch struct {
	name string // +0x0
	v [45]float64 // +0x10
	draw [3][32]int8 // +0x178
}

// ============================================================================
// Recovered Function Map (34 symbols in synmake.go)
// ============================================================================
//     L0065-L0101 (18752 B)  main.init.func165
//     L0065-L0101 (18752 B)  main.init.func166
//     L0065-L0101 (18752 B)  main.init.func171
// L0111-L0119 (  320 B)  main.newPatch
// L0121-L0125 (  384 B)  main.drawnFrom
// L0129-L0148 ( 1024 B)  main.waveShape
// L0154-L0162 (  512 B)  main.(*patch).look  func(int, float64) float64
// L0168-L0185 ( 2208 B)  main.(*patch).id  func() string
// L0188-L0211 ( 1152 B)  main.readPatch
// L0215-L0218 (  416 B)  main.(*patch).same
// L0220-L0227 (  544 B)  main.(*patch).sound
// L0233-L0250 (  448 B)  main.sndBy
// L0256-L0318 ( 2272 B)  main.(*patch).table
// L0321-L0329 (  320 B)  main.adsr
// L0340-L0581 (11584 B)  main.(*patch).render  func(int, *wavs)
// L0583-L0592 (  320 B)  main.synFilter
// L0596-L0596 (   96 B)  main.mineDir
// L0598-L0609 (  448 B)  main.loadMine
// L0612-L0631 ( 1024 B)  main.setMine
//     L0613-L0613 (  192 B)  main.setMine.func1
// L0640-L0654 (  768 B)  main.keepMine
// L0656-L0665 (  448 B)  main.dropMine
// L0680-L0689 (  384 B)  main.(*kneader).give
//     L0687-L0687 (   96 B)  main.(*kneader).give.func1
// L0690-L0734 ( 1408 B)  main.(*kneader).work  func()
//     L0700-L0700 (  192 B)  main.(*kneader).work.func1
//     L0700-L0700 (   64 B)  main.(*kneader).work.func1.deferwrap1
//     L0723-L0723 (   96 B)  main.(*kneader).work.func2
// L0740-L0743 (  256 B)  main.(*bank).peek
//     L0742-L0742 (   64 B)  main.(*bank).peek.deferwrap1
// L0747-L0782 ( 1280 B)  main.(*bank).after
//     L0766-L0766 (   64 B)  main.(*bank).after.deferwrap1
// L0785-L0793 (   96 B)  main.forgetMine
//     L0786-L0791 (  320 B)  main.forgetMine.func1
