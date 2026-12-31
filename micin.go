//go:build windows

// Recovered from Howie Studio (howiestudio/micin.go)
// Platforms: windows
package main

// main.micConv (size: 160 bytes, platforms: windows)
type micConv struct {
	ch int // +0x0
	size int // +0x8
	rate int // +0x10
	float bool // +0x18
	h int // +0x20
	rows int // +0x28
	tab []float32 // +0x30
	past [2][]float32 // +0x48
	at float64 // +0x78
	step float64 // +0x80
	out []float32 // +0x88
}

// ============================================================================
// Recovered Function Map (8 symbols in micin.go)
// ============================================================================
// L0014-L0026 (  320 B)  main.plainDev
// L0028-L0028 (  256 B)  main.sameDev
// L0031-L0045 (  352 B)  main.devPick
// L0049-L0062 (  576 B)  main.tellApart
// L0076-L0090 (  768 B)  main.newMicConv
// L0107-L0150 ( 2592 B)  main.(*micConv).add
// L0170-L0179 (  224 B)  main.(*micUp).set
// L0181-L0195 (  192 B)  main.(*micUp).do
