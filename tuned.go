// Recovered from Howie Studio (howiestudio/tuned.go)
// Platforms: darwin, linux, windows
package main

// main.chorX (size: 336 bytes, platforms: darwin, linux, windows)
type chorX struct {
	d [2]*dly // +0x0
	hp bq // +0x10
	l1 bq // +0x78
	l2 bq // +0xe0
	ph float64 // +0x148
}

// main.deessX (size: 128 bytes, platforms: darwin, linux, windows)
type deessX struct {
	hp bq // +0x0
	env float64 // +0x68
	g float64 // +0x70
	gr float64 // +0x78
}

// main.digi (size: 2104 bytes, platforms: darwin, linux, windows)
type digi struct {
	pk float64 // +0x0
	env float64 // +0x8
	gr float64 // +0x10
	k [3]float64 // +0x18
	tab [512]float32 // +0x30
	mk float64 // +0x830
}

// main.dimX (size: 224 bytes, platforms: darwin, linux, windows)
type dimX struct {
	d *dly // +0x0
	hp bq // +0x8
	lp bq // +0x70
	ph float64 // +0xd8
}

// main.gateX (size: 600 bytes, platforms: darwin, linux, windows)
type gateX struct {
	env float64 // +0x0
	g float64 // +0x8
	gr float64 // +0x10
	hold int // +0x18
	pk [34]float64 // +0x20
	at [34]int // +0x130
	a int // +0x240
	n int // +0x248
	now int // +0x250
}

// main.graphEQ (size: 728 bytes, platforms: darwin, linux, windows)
type graphEQ struct {
	b [7]bq // +0x0
}

// main.kindFX (size: 48 bytes, platforms: darwin, linux, windows)
type kindFX struct {
	old FX // +0x0
	nu FX // +0x10
	k int // +0x20
	mk func() FX // +0x28
}

// main.kindGR (size: 64 bytes, platforms: darwin, linux, windows)
type kindGR struct {
	kindFX // +0x0
	last FX // +0x30
}

// main.optoX (size: 2104 bytes, platforms: darwin, linux, windows)
type optoX struct {
	fbk bool // +0x0
	hp lp1 // +0x8
	pk float64 // +0x18
	env float64 // +0x20
	gr float64 // +0x28
	tab [512]float32 // +0x30
	key float64 // +0x830
}

// main.panX (size: 8 bytes, platforms: darwin, linux, windows)
type panX struct {
	ph float64 // +0x0
}

// main.shelf1 (size: 40 bytes, platforms: darwin, linux, windows)
type shelf1 struct {
	b0 float64 // +0x0
	b1 float64 // +0x8
	a1 float64 // +0x10
	x float64 // +0x18
	y float64 // +0x20
}

// main.springX (size: 864 bytes, platforms: darwin, linux, windows)
type springX struct {
	f *fdn // +0x0
	a []float32 // +0x8
	b []float32 // +0x20
	z [60]float64 // +0x38
	d *dly // +0x218
	hp bq // +0x220
	lp bq // +0x288
	hs bq // +0x2f0
	fit *springFit // +0x358
}

// main.studioX (size: 392 bytes, platforms: darwin, linux, windows)
type studioX struct {
	f *fdn // +0x0
	a []float32 // +0x8
	b []float32 // +0x20
	hp [2]lp1 // +0x38
	hs [2]bq // +0x58
	fit *revFit // +0x128
	was [2]float64 // +0x130
	q revFit // +0x140
}

// main.tapeX (size: 1808 bytes, platforms: darwin, linux, windows)
type tapeX struct {
	os os2 // +0x0
	pre [2]shelf1 // +0x600
	pos [2]shelf1 // +0x650
	ph float64 // +0x6a0
	top bq // +0x6a8
}

// main.wizer (size: 80 bytes, platforms: darwin, linux, windows)
type wizer struct {
	ap [4]*dly // +0x0
	l1 lp1 // +0x20
	l2 lp1 // +0x30
	lo lp1 // +0x40
}

// ============================================================================
// Recovered Function Map (75 symbols in tuned.go)
// ============================================================================
// L0022-L0029 (  224 B)  main.(*kindFX).pick
// L0031-L0031 (  288 B)  main.(*kindFX).Run  func([]float32, []float32, []float64, *FxCtx)
// L0032-L0036 (  224 B)  main.(*kindFX).Latency  func([]float64) int
// L0044-L0047 (  352 B)  main.(*kindGR).Run  func([]float32, []float32, []float64, *FxCtx)
// L0048-L0052 (  192 B)  main.(*kindGR).GR  func() float64
// L0056-L0069 ( 1056 B)  main.tuned
//     L0062-L0067 (  384 B)  main.tuned.func1
// L0080-L0095 ( 2528 B)  main.init.20
// L0080-L0095 ( 2528 B)  main.init.22
//     L0081-L0081 (   64 B)  main.init.20.func1
//     L0081-L0081 (   64 B)  main.init.22.func1
//     L0082-L0082 (   64 B)  main.init.20.func2
//     L0082-L0082 (   64 B)  main.init.22.func2
//     L0083-L0083 (   64 B)  main.init.20.func3
//     L0083-L0083 (   64 B)  main.init.22.func3
//     L0084-L0084 (   64 B)  main.init.20.func4
//     L0084-L0084 (   64 B)  main.init.22.func4
//     L0085-L0085 (   64 B)  main.init.20.func5
//     L0085-L0085 (   64 B)  main.init.22.func5
//     L0086-L0086 (   64 B)  main.init.20.func6
//     L0086-L0086 (   64 B)  main.init.22.func6
//     L0087-L0473 (   64 B)  main.init.20.func7
//     L0087-L0473 (   64 B)  main.init.22.func7
//     L0088-L0520 (  224 B)  main.init.20.func8
//     L0088-L0520 (  224 B)  main.init.22.func8
//     L0089-L0089 (   64 B)  main.init.20.func9
//     L0089-L0089 (   64 B)  main.init.22.func9
//     L0090-L0577 (  384 B)  main.init.20.func10
//     L0090-L0577 (  384 B)  main.init.22.func10
//     L0091-L0622 (  288 B)  main.init.20.func11
//     L0091-L0622 (  288 B)  main.init.22.func11
//     L0092-L0092 (   64 B)  main.init.20.func12
//     L0092-L0092 (   64 B)  main.init.22.func12
//     L0093-L0093 (  448 B)  main.init.20.func13
//     L0093-L0093 (  448 B)  main.init.22.func13
//     L0094-L0661 (  224 B)  main.init.20.func14
//     L0094-L0661 (  224 B)  main.init.22.func14
// L0120-L0137 (  672 B)  main.(*bq).slider
// L0139-L0154 (  832 B)  main.(*graphEQ).Run  func([]float32, []float32, []float64, *FxCtx)
// L0167-L0167 (   32 B)  main.(*digi).GR  func() float64
// L0170-L0203 ( 1152 B)  main.kneeCurve
//     L0172-L0176 (   32 B)  main.kneeCurve.func1
//     L0180-L0180 (  160 B)  main.kneeCurve.func2
//     L0193-L0203 (  256 B)  main.kneeCurve.func3
// L0204-L0245 ( 1536 B)  main.(*digi).Run  func([]float32, []float32, []float64, *FxCtx)
// L0265-L0265 (   32 B)  main.(*gateX).GR  func() float64
// L0268-L0279 (  448 B)  main.(*gateX).peak
// L0281-L0316 ( 1568 B)  main.(*gateX).Run  func([]float32, []float32, []float64, *FxCtx)
// L0324-L0324 (   32 B)  main.(*deessX).GR  func() float64
// L0325-L0348 (  896 B)  main.(*deessX).Run  func([]float32, []float32, []float64, *FxCtx)
// L0367-L0367 (   32 B)  main.(*optoX).GR  func() float64
// L0368-L0421 ( 2272 B)  main.(*optoX).Run  func([]float32, []float32, []float64, *FxCtx)
// L0427-L0431 (  384 B)  main.(*shelf1).set  func(float64, float64)
// L0464-L0471 (  256 B)  main.tapeSat
// L0474-L0474 (   32 B)  main.(*tapeX).Latency  func([]float64) int
// L0475-L0511 ( 3136 B)  main.(*tapeX).Run  func([]float32, []float32, []float64, *FxCtx)
//     L0483-L0487 (  288 B)  main.(*tapeX).Run.func1
// L0521-L0543 ( 1632 B)  main.(*dimX).Run  func([]float32, []float32, []float64, *FxCtx)
// L0548-L0567 (  704 B)  main.(*panX).Run  func([]float32, []float32, []float64, *FxCtx)
// L0579-L0609 ( 2304 B)  main.(*chorX).Run  func([]float32, []float32, []float64, *FxCtx)
// L0626-L0644 (  864 B)  main.(*wizer).Run  func([]float32, []float32, []float64, *FxCtx)
// L0698-L0707 ( 1504 B)  main.(*studioX).params
// L0709-L0714 (  192 B)  main.logs
// L0716-L0744 ( 2240 B)  main.(*studioX).Run  func([]float32, []float32, []float64, *FxCtx)
// L0759-L0760 (  384 B)  main.newSpringX
// L0765-L0792 ( 1760 B)  main.(*springX).Run  func([]float32, []float32, []float64, *FxCtx)
// L0798-L0811 (  448 B)  main.mapFilter
// L0815-L0816 (  480 B)  main.spaceDamp
// L0820-L0853 ( 1280 B)  main.dampen
// L0858-L0895 ( 3296 B)  main.spaceLev
// L0900-L1016 ( 2560 B)  main.makeMap
//     L0945-L1003 ( 2432 B)  main.makeMap.func1
//     L0946-L0946 (   64 B)  main.makeMap.func1.deferwrap1
//     L1005-L1005 (   64 B)  main.makeMap.gowrap1
//     L1006-L1006 (   64 B)  main.makeMap.gowrap2
