// Recovered from Howie Studio (howiestudio/wavpack.go)
// Platforms: darwin, linux, windows
package main

// main.wvPass (size: 88 bytes, platforms: darwin, linux, windows)
type wvPass struct {
	term int // +0x0
	delta int // +0x8
	w [2]int32 // +0x10
	s [2][8]int32 // +0x18
}

// ============================================================================
// Recovered Function Map (7 symbols in wavpack.go)
// ============================================================================
// L0019-L0027 (  128 B)  main.wvLog
// L0036-L0036 (   32 B)  main.isWV
// L0038-L0220 ( 6048 B)  main.readWV
//     L0040-L0044 (  224 B)  main.readWV.func1
//     L0187-L0204 (  288 B)  main.readWV.func3
// L0223-L0295 ( 1216 B)  main.(*wvPass).run
// L0297-L0387 ( 3104 B)  main.wvWords
