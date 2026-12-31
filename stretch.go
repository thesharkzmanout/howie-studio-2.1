// Recovered from Howie Studio (howiestudio/stretch.go)
// Platforms: darwin, linux, windows
package main

// main.pvoc (size: 192 bytes, platforms: darwin, linux, windows)
type pvoc struct {
	easy bool // +0x0
	n int // +0x8
	hs int // +0x10
	h int // +0x18
	win []float64 // +0x20
	syn []float64 // +0x38
	w []*pvWork // +0x50
	fr [3]*pvFrame // +0x68
	heap []pvNode // +0x80
	done []bool // +0x98
	seen int // +0xb0
	rnd uint32 // +0xb8
}

// ============================================================================
// Recovered Function Map (12 symbols in stretch.go)
// ============================================================================
// L0050-L0073 ( 1696 B)  main.newPvoc
// L0081-L0119 ( 1472 B)  main.(*pvoc).look
// L0134-L0157 (  384 B)  main.(*pvoc).pop
// L0161-L0244 ( 5216 B)  main.(*pvoc).lay
// L0247-L0265 (  800 B)  main.(*pvoc).back
// L0269-L0297 (  992 B)  main.(*pvoc).spread
//     L0281-L0292 (  352 B)  main.(*pvoc).spread.func1
//     L0282-L0282 (   64 B)  main.(*pvoc).spread.func1.deferwrap1
// L0300-L0354 ( 3264 B)  main.(*pvoc).longer
//     L0309-L0309 (  192 B)  main.(*pvoc).longer.func1
//     L0324-L0324 (  320 B)  main.(*pvoc).longer.func2
//     L0328-L0337 (  544 B)  main.(*pvoc).longer.func3
