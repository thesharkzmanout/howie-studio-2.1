// Recovered from Howie Studio (howiestudio/vorbis.go)
// Platforms: darwin, linux, windows
package main

// main.vbook (size: 88 bytes, platforms: darwin, linux, windows)
type vbook struct {
	dims int // +0x0
	n int // +0x8
	fast []int32 // +0x10
	tree [][2]int32 // +0x28
	vec []float32 // +0x40
}

// main.vfloor (size: 1536 bytes, platforms: darwin, linux, windows)
type vfloor struct {
	part []int // +0x0
	dims [16]int // +0x18
	sub [16]int // +0x98
	master [16]int // +0x118
	books [16][8]int // +0x198
	mul int // +0x598
	x []int // +0x5a0
	order []int // +0x5b8
	lo []int // +0x5d0
	hi []int // +0x5e8
}

// main.vmdct (size: 128 bytes, platforms: darwin, linux, windows)
type vmdct struct {
	n int // +0x0
	tw []complex128 // +0x8
	fft []complex128 // +0x20
	z []complex128 // +0x38
	u []float32 // +0x50
	rev []int // +0x68
}

// main.vresid (size: 4144 bytes, platforms: darwin, linux, windows)
type vresid struct {
	typ int // +0x0
	begin int // +0x8
	end int // +0x10
	psize int // +0x18
	classes int // +0x20
	book int // +0x28
	books [64][8]int // +0x30
}

// ============================================================================
// Recovered Function Map (13 symbols in vorbis.go)
// ============================================================================
// L0049-L0069 (  448 B)  main.(*vbook).dec
// L0076-L0152 ( 1408 B)  main.(*vbook).build  func([]uint8) error
// L0196-L0213 (  704 B)  main.(*vorbis).head
// L0216-L0433 (16256 B)  main.(*vorbis).setup
//     L0253-L0259 (  256 B)  main.(*vorbis).setup.func1
// L0436-L0462 ( 1504 B)  main.(*vfloor).read
// L0465-L0536 ( 1920 B)  main.(*vfloor).curve
// L0538-L0632 ( 2848 B)  main.(*vresid).read
// L0644-L0658 (  928 B)  main.newVmdct
// L0660-L0689 ( 1088 B)  main.(*vmdct).do
// L0692-L0772 ( 4864 B)  main.(*vorbis).block
// L0777-L0879 ( 4032 B)  main.readOgg
//     L0778-L0782 (  192 B)  main.readOgg.func1
