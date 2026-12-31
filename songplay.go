// Recovered from Howie Studio (howiestudio/songplay.go)
// Platforms: darwin, linux, windows
package main

import "sync/atomic"

// main.mixT (size: 72 bytes, platforms: darwin, linux, windows)
type mixT struct {
	pcm []int16 // +0x0
	n atomic.Int64 // +0x18
	end atomic.Int64 // +0x20
	done atomic.Bool // +0x28
	halt atomic.Bool // +0x2c
	peak []uint8 // +0x30
}

// main.songPlay (size: 152 bytes, platforms: darwin, linux, windows)
type songPlay struct {
	path string // +0x0
	name string // +0x10
	song *libItem // +0x20
	ver int // +0x28
	mix atomic.Pointer[mixT] // +0x30
	on atomic.Bool // +0x38
	wait atomic.Bool // +0x3c
	pos atomic.Int64 // +0x40
	vol atomic.Uint64 // +0x48
	err string // +0x50
	ended atomic.Bool // +0x60
	have []heldMix // +0x68
	g float32 // +0x80
	was *mixT // +0x88
	at int64 // +0x90
}

// ============================================================================
// Recovered Function Map (22 symbols in songplay.go)
// ============================================================================
// L0061-L0107 ( 1056 B)  main.(*songPlay).add
// L0112-L0144 (  960 B)  main.workOut
// L0147-L0197 (  896 B)  main.makeMix
//     L0160-L0171 (  416 B)  main.makeMix.func1
// L0201-L0220 (  672 B)  main.(*mixT).outline  func(int)
// L0223-L0223 (   96 B)  main.mixDir
// L0224-L0225 (  320 B)  main.mixKey
// L0232-L0269 ( 1824 B)  main.saveMix
//     L0260-L0260 (  160 B)  main.saveMix.func1
// L0270-L0294 (  992 B)  main.loadMix
// L0300-L0313 (  256 B)  main.(*App).listen
// L0316-L0422 ( 2656 B)  main.(*App).hearVer
//     L0354-L0368 (  256 B)  main.(*App).hearVer.func1
// L0358-L0367 (  480 B)  main.(*App).hearVer.func1.1
//     L0369-L0421 ( 1664 B)  main.(*App).hearVer.func2
// L0370-L0374 (  224 B)  main.(*App).hearVer.func2.1
// L0372-L0372 (  192 B)  main.(*App).hearVer.func2.1.1
//     L0376-L0376 (   64 B)  main.(*App).hearVer.func2.deferwrap1
// L0398-L0398 (   64 B)  main.(*App).hearVer.func2.2
// L0404-L0404 (  128 B)  main.(*App).hearVer.func2.3
// L0423-L0431 (  384 B)  main.(*App).songFail
// L0444-L0447 (  288 B)  main.(*App).seekSong
