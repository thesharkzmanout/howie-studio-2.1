// Recovered from Howie Studio (howiestudio/plugwire.go)
// Platforms: darwin, linux, windows
package main

import (
	"io"
	"sync"
	"sync/atomic"
	"howiestudio/vst"
)

// main.plugProc (size: 240 bytes, platforms: darwin, linux, windows)
type plugProc struct {
	w plugWire // +0x0
	ask chime // +0x18
	did chime // +0x28
	out io.Writer // +0x38
	outMu sync.Mutex // +0x48
	kill func() // +0x50
	ready atomic.Bool // +0x58
	dead atomic.Bool // +0x5c
	shown atomic.Bool // +0x60
	why atomic.Value // +0x68
	lat atomic.Int32 // +0x78
	seq uint32 // +0x7c
	behind bool // +0x80
	missed int // +0x88
	used atomic.Int64 // +0x90
	mu sync.Mutex // +0x98
	state []uint8 // +0xa0
	news bool // +0xb8
	asked chan struct {} // +0xc0
	touched atomic.Bool // +0xc8
	params []vst.Param // +0xd0
	readyOnce chan struct {} // +0xe8
}

// ============================================================================
// Recovered Function Map (17 symbols in plugwire.go)
// ============================================================================
// L0094-L0098 (  544 B)  main.newPlugProc
// L0100-L0105 (  544 B)  main.(*plugProc).send
//     L0103-L0103 (   64 B)  main.(*plugProc).send.deferwrap1
// L0108-L0161 ( 2208 B)  main.(*plugProc).listen  func(io.Reader)
//     L0123-L0123 (   64 B)  main.(*plugProc).listen.func1
//     L0127-L0127 (   64 B)  main.(*plugProc).listen.func2
//     L0154-L0154 (   64 B)  main.(*plugProc).listen.func3
// L0165-L0183 (  512 B)  main.(*plugProc).sync
//     L0175-L0175 (  128 B)  main.(*plugProc).sync.gowrap1
// L0186-L0233 ( 1888 B)  main.(*plugProc).run
// L0251-L0405 ( 3872 B)  main.(*plugHost).serve
//     L0254-L0272 (  768 B)  main.(*plugHost).serve.func1
//     L0277-L0282 (  448 B)  main.(*plugHost).serve.func2
//     L0287-L0317 ( 1824 B)  main.(*plugHost).serve.func3
//     L0289-L0289 (   64 B)  main.(*plugHost).serve.func3.deferwrap1
//     L0318-L0324 (  384 B)  main.(*plugHost).serve.func4
//     L0373-L0377 (  256 B)  main.(*plugHost).serve.func5
