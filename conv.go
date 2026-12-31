// Recovered from Howie Studio (howiestudio/conv.go)
// Platforms: darwin, linux, windows
package main

import "sync/atomic"

// main.convolver (size: 74344 bytes, platforms: darwin, linux, windows)
type convolver struct {
	k *kernel // +0x0
	next atomic.Pointer[kernel] // +0x8
	want irKey // +0x10
	have bool // +0x38
	busy atomic.Bool // +0x3c
	n int // +0x40
	bn int // +0x48
	hist [2][256]float32 // +0x50
	inA [2][256]float64 // +0x850
	outA [2][128]float64 // +0x1850
	inB [2][2048]float64 // +0x2050
	outB [2][1024]float64 // +0xa050
	nxtB [2][1024]float64 // +0xe050
	fa [2][][]float32 // +0x12050
	fb [2][][]float32 // +0x12080
	ia int // +0x120b0
	ib int // +0x120b8
	acc [2][]float32 // +0x120c0
	accA [2][]float32 // +0x120f0
	step int // +0x12120
	fade float64 // +0x12128
	pre [2]*dly // +0x12130
	dd [2]*dly // +0x12140
	lo bq // +0x12150
	hi bq // +0x121b8
	fA *FFT // +0x12220
	fB *FFT // +0x12228
	re []float64 // +0x12230
	im []float64 // +0x12248
	fixed *kernel // +0x12260
}

// ============================================================================
// Recovered Function Map (17 symbols in conv.go)
// ============================================================================
// L0060-L0072 ( 1312 B)  main.newConv
// L0079-L0093 (  736 B)  main.(*convolver).spec
// L0094-L0119 (  704 B)  main.makeKernel
//     L0103-L0116 ( 1504 B)  main.makeKernel.func1
// L0123-L0137 (  736 B)  main.(*convolver).back
// L0140-L0179 ( 1984 B)  main.(*convolver).push
// L0183-L0199 (  736 B)  main.(*convolver).workB  func()
// L0220-L0304 ( 4064 B)  main.makeRoom
// L0308-L0341 ( 1216 B)  main.reshape
// L0358-L0362 (   64 B)  main.(*convolver).Latency  func([]float64) int
// L0364-L0438 ( 5088 B)  main.(*convolver).Run  func([]float32, []float32, []float64, *FxCtx)
//     L0381-L0388 (  928 B)  main.(*convolver).Run.func1
//     L0394-L0394 (   96 B)  main.(*convolver).Run.func2
// L0447-L0468 ( 1440 B)  main.mapKernel
//     L0451-L0451 (   64 B)  main.mapKernel.deferwrap1
//     L0462-L0462 (   64 B)  main.mapKernel.deferwrap2
// L0471-L0489 ( 1440 B)  main.mapRoom
