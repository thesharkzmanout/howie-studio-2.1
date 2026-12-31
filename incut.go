// Recovered from Howie Studio (howiestudio/incut.go)
// Platforms: darwin, linux, windows
package main

// main.cutTop (size: 32 bytes, platforms: darwin, linux, windows)
type cutTop struct {
	top float64 // +0x0
	run int // +0x8
	hits int // +0x10
	idle int // +0x18
}

// ============================================================================
// Recovered Function Map (10 symbols in incut.go)
// ============================================================================
// L0022-L0036 (  160 B)  main.(*cutTop).add
// L0050-L0053 (  256 B)  main.(*Engine).tooLoud  func(int) bool
//     L0052-L0052 (   64 B)  main.(*Engine).tooLoud.deferwrap1
// L0059-L0192 ( 4736 B)  main.unclip
// L0197-L0211 (  288 B)  main.oneSide
// L0218-L0224 (  512 B)  main.(*Engine).sides
// L0235-L0250 ( 1344 B)  main.(*Project).oneSided
// L0254-L0280 (  672 B)  main.(*App).middle
//     L0255-L0278 ( 1280 B)  main.(*App).middle.func1
// L0283-L0283 (  192 B)  main.(*Engine).deaf  func(int64) bool
