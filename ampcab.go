// Recovered from Howie Studio (howiestudio/ampcab.go)
// Platforms: darwin, linux, windows
package main

// main.cabFIR (size: 20504 bytes, platforms: darwin, linux, windows)
type cabFIR struct {
	h [1024]float32 // +0x0
	x [2][2048]float32 // +0x1000
	at int // +0x5000
	want string // +0x5008
}

// ============================================================================
// Recovered Function Map (2 symbols in ampcab.go)
// ============================================================================
// L0026-L0080 ( 1728 B)  main.cabKernel
// L0082-L0099 ( 1056 B)  main.(*cabFIR).run
