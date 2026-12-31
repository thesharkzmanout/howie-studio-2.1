// Recovered from Howie Studio (howiestudio/stutfx.go)
// Platforms: darwin, linux, windows
package main

import "sync/atomic"

// main.stutFX (size: 320 bytes, platforms: darwin, linux, windows)
type stutFX struct {
	m [2]*dly // +0x0
	n int // +0x10
	on bool // +0x18
	piece [2][]float32 // +0x20
	have int // +0x50
	at int // +0x58
	long int // +0x60
	many int // +0x68
	env float64 // +0x70
	top float64 // +0x78
	quiet int // +0x80
	armed bool // +0x88
	soft int // +0x90
	step atomic.Int32 // +0x98
	pk [40]atomic.Uint32 // +0x9c
}

// ============================================================================
// Recovered Function Map (8 symbols in stutfx.go)
// ============================================================================
// L0032-L0033 (  512 B)  main.newStut
// L0037-L0068 ( 1312 B)  main.(*stutFX).Run  func([]float32, []float32, []float64, *FxCtx)
// L0070-L0145 ( 2720 B)  main.(*stutFX).words
// L0148-L0260 ( 5728 B)  main.(*pan).stut  func(float64, float64, float64, float64)
//     L0222-L0233 (  800 B)  main.(*pan).stut.func1
//     L0234-L0234 (   96 B)  main.(*pan).stut.func2
//     L0244-L0244 (  128 B)  main.(*pan).stut.func3
// L0263-L0291 (  992 B)  main.(*App).stutHere
