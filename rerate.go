//go:build windows

// Recovered from Howie Studio (howiestudio/rerate.go)
// Platforms: windows
package main

// main.reRate (size: 72 bytes, platforms: windows)
type reRate struct {
	from int // +0x0
	to int // +0x8
	h []float32 // +0x10
	ph int // +0x28
	tab []float32 // +0x30
}

// ============================================================================
// Recovered Function Map (2 symbols in rerate.go)
// ============================================================================
// L0016-L0051 ( 1120 B)  main.newReRate
// L0064-L0085 (  704 B)  main.(*reRate).get
