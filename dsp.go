// Recovered from Howie Studio (howiestudio/dsp.go)
// Platforms: darwin, linux, windows
package main

// main.FFT (size: 80 bytes, platforms: darwin, linux, windows)
type FFT struct {
	n int // +0x0
	cs []float64 // +0x8
	sn []float64 // +0x20
	rev []int // +0x38
}

// main.bq (size: 104 bytes, platforms: darwin, linux, windows)
type bq struct {
	b0 float64 // +0x0
	b1 float64 // +0x8
	b2 float64 // +0x10
	a1 float64 // +0x18
	a2 float64 // +0x20
	z [2][2]float64 // +0x28
	k [4]float64 // +0x48
}

// main.dly (size: 32 bytes, platforms: darwin, linux, windows)
type dly struct {
	b []float32 // +0x0
	i int // +0x18
}

// main.fdn (size: 424 bytes, platforms: darwin, linux, windows)
type fdn struct {
	d [8]*dly // +0x0
	lp [8]lp1 // +0x40
	hp [8]lp1 // +0xc0
	ap [2][4]*dly // +0x140
	pre [2]*dly // +0x180
	er *dly // +0x190
	ph float64 // +0x198
	size float64 // +0x1a0
}

// main.gshift (size: 24 bytes, platforms: darwin, linux, windows)
type gshift struct {
	d [2]*dly // +0x0
	ph float64 // +0x10
}

// main.lp1 (size: 16 bytes, platforms: darwin, linux, windows)
type lp1 struct {
	y float64 // +0x0
	a float64 // +0x8
}

// main.lr4 (size: 416 bytes, platforms: darwin, linux, windows)
type lr4 struct {
	l1 bq // +0x0
	l2 bq // +0x68
	h1 bq // +0xd0
	h2 bq // +0x138
}

// main.os2 (size: 1536 bytes, platforms: darwin, linux, windows)
type os2 struct {
	x [2][8]float64 // +0x0
	d [2][79]float64 // +0x80
	at [2]int // +0x570
	dry [2][7]float64 // +0x580
	p [2]int // +0x5f0
}

// main.ov2 (size: 3888 bytes, platforms: darwin, linux, windows)
type ov2 struct {
	x [2][80]float64 // +0x0
	d [2][159]float64 // +0x500
	xa [2]int // +0xef0
	da [2]int // +0xf00
	z [2][2]float64 // +0xf10
}

// main.stft (size: 256 bytes, platforms: darwin, linux, windows)
type stft struct {
	n int // +0x0
	hop int // +0x8
	pos int // +0x10
	fill int // +0x18
	f *FFT // +0x20
	win []float64 // +0x28
	in [2][]float64 // +0x40
	out [2][]float64 // +0x70
	re [2][]float64 // +0xa0
	im [2][]float64 // +0xd0
}

// main.tracker (size: 8384 bytes, platforms: darwin, linux, windows)
type tracker struct {
	lp [2]lp1 // +0x0
	bqf bq // +0x20
	buf [1024]float64 // +0x88
	n int // +0x2088
	dec int // +0x2090
	period float64 // +0x2098
	conf float64 // +0x20a0
	last float64 // +0x20a8
	fmin float64 // +0x20b0
	fmax float64 // +0x20b8
}

// ============================================================================
// Recovered Function Map (21 symbols in dsp.go)
// ============================================================================
// L0012-L0012 (  160 B)  main.coef
// L0034-L0077 ( 1504 B)  main.(*bq).set
// L0078-L0083 (  128 B)  main.(*bq).do  func(int, float64) float64
// L0085-L0118 (  992 B)  main.(*bq).run
// L0121-L0126 (  416 B)  main.(*bq).mag
// L0131-L0131 (  192 B)  main.(*lp1).f  func(float64)
// L0137-L0142 (  224 B)  main.(*lr4).set  func(float64)
// L0157-L0158 (  448 B)  main.(*lr4).do
// L0189-L0198 (  288 B)  main.(*dly).rd
// L0241-L0269 ( 1024 B)  main.(*os2).do
// L0303-L0304 (   96 B)  main.bessel0
// L0309-L0340 (  992 B)  main.(*ov2).do
// L0358-L0380 (  768 B)  main.newFFT
// L0382-L0428 ( 1248 B)  main.(*FFT).do
// L0439-L0448 (  704 B)  main.newSTFT
// L0452-L0483 ( 1504 B)  main.(*stft).run
// L0497-L0509 (  288 B)  main.(*tracker).push  func(float64)
// L0510-L0571 ( 1088 B)  main.(*tracker).detect  func()
// L0582-L0595 (  672 B)  main.(*gshift).do
// L0613-L0624 (  640 B)  main.newFDN
// L0629-L0686 ( 2880 B)  main.(*fdn).run
