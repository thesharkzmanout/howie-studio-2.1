// Recovered from Howie Studio (howiestudio/bring.go)
// Platforms: darwin, linux, windows
package main

import "sync"

// main.carrying (size: 104 bytes, platforms: darwin, linux, windows)
type carrying struct {
	mu sync.Mutex // +0x0
	wait []string // +0x8
	on bool // +0x20
	note string // +0x28
	made int // +0x38
	bad string // +0x40
	dry []string // +0x50
}

// ============================================================================
// Recovered Function Map (7 symbols in bring.go)
// ============================================================================
// L0020-L0078 ( 3072 B)  main.brought
//     L0025-L0025 (   64 B)  main.brought.deferwrap1
// L0082-L0100 (  896 B)  main.landSong
// L0104-L0119 ( 1248 B)  main.songPresets
// L0133-L0136 (  224 B)  main.(*carrying).now
//     L0135-L0135 (   64 B)  main.(*carrying).now.deferwrap1
// L0233-L0241 ( 1184 B)  main.(*App).landed
