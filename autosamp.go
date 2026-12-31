// Recovered from Howie Studio (howiestudio/autosamp.go)
// Platforms: darwin, linux, windows
package main

// main.asHeard (size: 144 bytes, platforms: darwin, linux, windows)
type asHeard struct {
	a int // +0x0
	b int // +0x8
	bpm float64 // +0x10
	key int // +0x18
	scale int // +0x20
	cents float64 // +0x28
	one bool // +0x30
	note float64 // +0x38
	hiss float64 // +0x40
	hum float64 // +0x48
	rumble bool // +0x50
	floor []float64 // +0x58
	said bool // +0x70
	humAt []asLine // +0x78
}

// main.asLine (size: 16 bytes, platforms: darwin, linux, windows)
type asLine struct {
	hz float64 // +0x0
	amp float64 // +0x8
}

// ============================================================================
// Recovered Function Map (33 symbols in autosamp.go)
// ============================================================================
// L0061-L0109 ( 1568 B)  main.asListen
//     L0063-L0063 (   32 B)  main.asListen.func1
// L0114-L0125 (  736 B)  main.(*asHeard).wholeBars  func(int)
// L0131-L0274 ( 4832 B)  main.asHits
//     L0218-L0218 (   96 B)  main.asHits.func1
// L0278-L0324 ( 1632 B)  main.asEdges
// L0328-L0349 (  768 B)  main.asNote
// L0354-L0362 (  576 B)  main.asExact
// L0368-L0378 (  320 B)  main.asGrid
// L0382-L0424 ( 1792 B)  main.asTempo
// L0428-L0453 ( 1088 B)  main.asHitTempo
// L0457-L0465 (  160 B)  main.asRings
// L0470-L0472 (  160 B)  main.asKey
// L0475-L0570 ( 2496 B)  main.asKeyOf
//     L0480-L0520 ( 1984 B)  main.asKeyOf.func1
// L0575-L0590 (  256 B)  main.asShift
// L0617-L0655 ( 1600 B)  main.asLook
// L0659-L0765 ( 5536 B)  main.(*asHeard).noise
//     L0664-L0664 (  224 B)  main.(*asHeard).noise.func1
//     L0672-L0685 ( 1152 B)  main.(*asHeard).noise.func2
//     L0694-L0694 (  128 B)  main.(*asHeard).noise.func3
// L0769-L0828 ( 3296 B)  main.(*asHeard).mains
//     L0776-L0776 (  192 B)  main.(*asHeard).mains.func1
//     L0777-L0785 (  448 B)  main.(*asHeard).mains.func2
// L0831-L0918 ( 2912 B)  main.(*asHeard).clean
//     L0873-L0909 ( 1504 B)  main.(*asHeard).clean.func1
// L0922-L0957 ( 1664 B)  main.asLine.away
// L0962-L1068 ( 1600 B)  main.asCuts
// L1029-L1051 (  544 B)  main.asFirst
// L1092-L1165 ( 2816 B)  main.asMake
//     L1094-L1094 (   32 B)  main.asMake.func1
//     L1119-L1119 (   64 B)  main.asMake.func3
//     L1132-L1132 (   64 B)  main.asMake.func4
