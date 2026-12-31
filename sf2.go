// Recovered from Howie Studio (howiestudio/sf2.go)
// Platforms: darwin, linux, windows
package main

import (
	"io"
	"sync"
)

// main.soundFont (size: 104 bytes, platforms: darwin, linux, windows)
type soundFont struct {
	name string // +0x0
	raw io.ReaderAt // +0x10
	size int // +0x20
	pre []*sfPreset // +0x28
	mu sync.Mutex // +0x40
	got map[int]*sfSample // +0x48
	head []sfHead // +0x50
}

// ============================================================================
// Recovered Function Map (8 symbols in sf2.go)
// ============================================================================
// L0054-L0069 (  448 B)  main.loadSF
// L0073-L0177 ( 7712 B)  main.readSF
//     L0075-L0079 (  192 B)  main.readSF.func1
//     L0085-L0085 (   32 B)  main.readSF.func3
//     L0089-L0109 (  928 B)  main.readSF.func4
//     L0173-L0175 (   96 B)  main.readSF.func8
// L0181-L0240 ( 3680 B)  main.(*soundFont).zone
// L0244-L0261 (  896 B)  main.(*soundFont).sample
