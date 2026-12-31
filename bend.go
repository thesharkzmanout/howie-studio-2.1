// Recovered from Howie Studio (howiestudio/bend.go)
// Platforms: darwin, linux, windows
package main

// main.pitchBend (size: 256 bytes, platforms: darwin, linux, windows)
type pitchBend struct {
	pv *pvoc // +0x0
	in [2][]float32 // +0x8
	st []float64 // +0x38
	n int // +0x50
	out [2][]float64 // +0x58
	sum []float64 // +0x88
	o0 float64 // +0xa0
	awake bool // +0xa8
	a *pvFrame // +0xb0
	b *pvFrame // +0xb8
	c *pvFrame // +0xc0
	sb float64 // +0xc8
	sc float64 // +0xd0
	q float64 // +0xd8
	calm int // +0xe0
	g float64 // +0xe8
	was float64 // +0xf0
	hasWas bool // +0xf8
}

// ============================================================================
// Recovered Function Map (8 symbols in bend.go)
// ============================================================================
// L0101-L0152 ( 2304 B)  main.(*pitchBend).Run
// L0154-L0173 ( 2368 B)  main.(*pitchBend).wake  func(int)
// L0174-L0176 (  160 B)  main.(*pitchBend).look
// L0179-L0184 (  352 B)  main.(*pitchBend).next  func()
// L0188-L0225 ( 1888 B)  main.(*pitchBend).work  func(float64)
// L0228-L0251 (  576 B)  main.(*pitchBend).read
// L0265-L0284 ( 1376 B)  main.(*Engine).bend
//     L0278-L0282 (  128 B)  main.(*Engine).bend.func1
