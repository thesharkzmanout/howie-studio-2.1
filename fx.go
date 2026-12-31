// Recovered from Howie Studio (howiestudio/fx.go)
// Platforms: darwin, linux, windows
package main

// main.FxDef (size: 136 bytes, platforms: darwin, linux, windows)
type FxDef struct {
	ID string // +0x0
	Name string // +0x10
	Cat string // +0x20
	Desc string // +0x30
	P []PD // +0x40
	New func() FX // +0x58
	SC bool // +0x60
	Custom *CustomFx // +0x68
	Old bool // +0x70
	Plug *PlugRef // +0x78
	Lost bool // +0x80
}

// main.PD (size: 88 bytes, platforms: darwin, linux, windows)
type PD struct {
	N string // +0x0
	Min float64 // +0x10
	Max float64 // +0x18
	Def float64 // +0x20
	U string // +0x28
	Log bool // +0x38
	Vol bool // +0x39
	Opt []string // +0x40
}

// main.amp (size: 10744 bytes, platforms: darwin, linux, windows)
type amp struct {
	a shaper // +0x0
	b shaper // +0x12f0
	c cab // +0x25e0
	bass bool // +0x2850
	t [4]bq // +0x2858
}

// main.cab (size: 624 bytes, platforms: darwin, linux, windows)
type cab struct {
	q [6]bq // +0x0
}

// main.comp (size: 136 bytes, platforms: darwin, linux, windows)
type comp struct {
	env float64 // +0x0
	gr float64 // +0x8
	hp bq // +0x10
	look [2]*dly // +0x78
}

// main.compressor (size: 136 bytes, platforms: darwin, linux, windows)
type compressor struct {
	comp // +0x0
}

// main.crusher (size: 24 bytes, platforms: darwin, linux, windows)
type crusher struct {
	h [2]float64 // +0x0
	ph float64 // +0x10
}

// main.curveEQ (size: 832 bytes, platforms: darwin, linux, windows)
type curveEQ struct {
	b [8]bq // +0x0
}

// main.deess (size: 952 bytes, platforms: darwin, linux, windows)
type deess struct {
	b [2]lr4 // +0x0
	env float64 // +0x340
	gr float64 // +0x348
	bp bq // +0x350
}

// main.ducker (size: 136 bytes, platforms: darwin, linux, windows)
type ducker struct {
	comp // +0x0
}

// main.fet (size: 136 bytes, platforms: darwin, linux, windows)
type fet struct {
	comp // +0x0
}

// main.fnFX (size: 8 bytes, platforms: darwin, linux, windows)
type fnFX func([]float32, []float32, []float64, *FxCtx)

// main.gate (size: 160 bytes, platforms: darwin, linux, windows)
type gate struct {
	comp // +0x0
	hold int // +0x88
	open bool // +0x90
	showGR float64 // +0x98
}

// main.grFn (size: 16 bytes, platforms: darwin, linux, windows)
type grFn struct {
	f func([]float32, []float32, []float64, *FxCtx) float64 // +0x0
	g float64 // +0x8
}

// main.limiter (size: 56 bytes, platforms: darwin, linux, windows)
type limiter struct {
	d [2]*dly // +0x0
	pk *dly // +0x10
	env float64 // +0x18
	gr float64 // +0x20
	hold int // +0x28
	min float64 // +0x30
}

// main.mband (size: 1296 bytes, platforms: darwin, linux, windows)
type mband struct {
	a lr4 // +0x0
	b lr4 // +0x1a0
	ap lr4 // +0x340
	env [3]float64 // +0x4e0
	gr [3]float64 // +0x4f8
}

// main.opto (size: 144 bytes, platforms: darwin, linux, windows)
type opto struct {
	comp // +0x0
	slow float64 // +0x88
}

// main.pedal (size: 4856 bytes, platforms: darwin, linux, windows)
type pedal struct {
	shaper // +0x0
	kind int // +0x12f0
}

// main.rider (size: 16 bytes, platforms: darwin, linux, windows)
type rider struct {
	lv float64 // +0x0
	g float64 // +0x8
}

// main.saturator (size: 4848 bytes, platforms: darwin, linux, windows)
type saturator struct {
	shaper // +0x0
}

// main.shaper (size: 4848 bytes, platforms: darwin, linux, windows)
type shaper struct {
	os ov2 // +0x0
	pre [3]bq // +0xf30
	pos [3]bq // +0x1068
	dc [2]lp1 // +0x11a0
	mode int // +0x11c0
	dly [2][17]float64 // +0x11c8
	dp int // +0x12d8
	px [2]float64 // +0x12e0
}

// main.transient (size: 32 bytes, platforms: darwin, linux, windows)
type transient struct {
	f float64 // +0x0
	s float64 // +0x8
	h float64 // +0x10
	sl float64 // +0x18
}

// main.wrapGR (size: 16 bytes, platforms: darwin, linux, windows)
type wrapGR struct {
	c *compressor // +0x0
	m func([]float64) []float64 // +0x8
}

// ============================================================================
// Recovered Function Map (116 symbols in fx.go)
// ============================================================================
// L0034-L0034 (  160 B)  main.kn
// L0070-L0076 (  192 B)  main.(*FxDef).idx
// L0078-L0091 (  576 B)  main.PD.norm
// L0093-L0108 (  608 B)  main.PD.denorm
// L0113-L0113 (  192 B)  main.fnFX.Run  func([]float32, []float32, []float64, *FxCtx)
// L0123-L0138 ( 1056 B)  main.(*curveEQ).Run  func([]float32, []float32, []float64, *FxCtx)
// L0147-L0147 (   32 B)  main.(*comp).GR  func() float64
// L0163-L0192 ( 1728 B)  main.(*compressor).Run  func([]float32, []float32, []float64, *FxCtx)
// L0200-L0228 ( 1344 B)  main.(*opto).Run  func([]float32, []float32, []float64, *FxCtx)
// L0236-L0261 ( 1600 B)  main.(*fet).Run  func([]float32, []float32, []float64, *FxCtx)
// L0277-L0277 (   32 B)  main.(*limiter).GR  func() float64
// L0278-L0278 (   32 B)  main.(*limiter).Latency  func([]float64) int
// L0279-L0305 ( 1248 B)  main.(*limiter).lim
// L0306-L0306 (  224 B)  main.(*limiter).Run  func([]float32, []float32, []float64, *FxCtx)
// L0316-L0316 (   32 B)  main.(*gate).GR  func() float64
// L0318-L0351 ( 1120 B)  main.(*gate).Run  func([]float32, []float32, []float64, *FxCtx)
// L0359-L0359 (   32 B)  main.(*deess).GR  func() float64
// L0360-L0398 ( 1920 B)  main.(*deess).Run  func([]float32, []float32, []float64, *FxCtx)
// L0406-L0406 (  160 B)  main.(*mband).GR  func() float64
// L0407-L0442 ( 1856 B)  main.(*mband).Run  func([]float32, []float32, []float64, *FxCtx)
// L0446-L0474 ( 1120 B)  main.(*transient).Run  func([]float32, []float32, []float64, *FxCtx)
// L0479-L0509 ( 1184 B)  main.(*ducker).Run  func([]float32, []float32, []float64, *FxCtx)
// L0513-L0513 (   32 B)  main.(*rider).GR  func() float64
// L0514-L0532 (  896 B)  main.(*rider).Run  func([]float32, []float32, []float64, *FxCtx)
// L0545-L0567 ( 1056 B)  main.shape
// L0583-L0597 (  160 B)  main.bendOf
//     L0585-L0596 (  352 B)  main.bendOf.func1
//     L0601-L0608 (  384 B)  main.bender.func1
//     L0610-L0620 (  288 B)  main.bender.func2
// L0624-L0649 ( 2560 B)  main.(*shaper).drive
// L0650-L0650 (   32 B)  main.(*shaper).Latency  func([]float64) int
// L0654-L0659 (  704 B)  main.(*saturator).Run  func([]float32, []float32, []float64, *FxCtx)
// L0666-L0689 ( 1152 B)  main.(*pedal).Run  func([]float32, []float32, []float64, *FxCtx)
// L0696-L0709 (  832 B)  main.(*crusher).Run  func([]float32, []float32, []float64, *FxCtx)
// L0714-L0736 ( 2048 B)  main.(*cab).run
// L0738-L0738 (   32 B)  main.(*amp).Latency  func([]float64) int
// L0747-L0777 ( 1856 B)  main.(*amp).Run  func([]float32, []float32, []float64, *FxCtx)
// L0779-L0959 (45600 B)  main.init.4
// L0779-L0959 (45600 B)  main.init.5
//     L0788-L0788 (   64 B)  main.init.4.func1
//     L0788-L0788 (   64 B)  main.init.5.func1
//     L0795-L0797 (  128 B)  main.init.4.func2
//     L0795-L0797 (  128 B)  main.init.5.func2
// L0797-L0805 (  480 B)  main.init.4.func2.1
// L0797-L0805 (  480 B)  main.init.5.func2.1
//     L0807-L0809 (  128 B)  main.init.4.func3
//     L0807-L0809 (  128 B)  main.init.5.func3
// L0809-L0817 (  544 B)  main.init.4.func3.1
// L0809-L0817 (  544 B)  main.init.5.func3.1
//     L0819-L0821 (  128 B)  main.init.4.func4
//     L0819-L0821 (  128 B)  main.init.5.func4
// L0821-L0829 (  736 B)  main.init.4.func4.1
// L0821-L0829 (  736 B)  main.init.5.func4.1
//     L0831-L0833 (  128 B)  main.init.4.func5
//     L0831-L0833 (  128 B)  main.init.5.func5
// L0833-L0838 (  416 B)  main.init.4.func5.1
// L0833-L0838 (  416 B)  main.init.5.func5.1
//     L0840-L0843 (  192 B)  main.init.4.func6
//     L0840-L0843 (  192 B)  main.init.5.func6
// L0843-L0853 (  768 B)  main.init.4.func6.1
// L0843-L0853 (  768 B)  main.init.5.func6.1
//     L0855-L0857 (  192 B)  main.init.4.func7
//     L0855-L0857 (  192 B)  main.init.5.func7
// L0857-L0868 (  992 B)  main.init.4.func7.1
// L0857-L0868 (  992 B)  main.init.5.func7.1
//     L0871-L0871 (   64 B)  main.init.4.func8
//     L0871-L0871 (   64 B)  main.init.5.func8
//     L0874-L0874 (   64 B)  main.init.4.func9
//     L0874-L0874 (   64 B)  main.init.5.func9
//     L0876-L0876 (   64 B)  main.init.4.func10
//     L0876-L0876 (   64 B)  main.init.5.func10
//     L0878-L0880 (  128 B)  main.init.4.func11
//     L0878-L0880 (  128 B)  main.init.5.func11
// L0880-L0881 (  384 B)  main.init.4.func11.1
// L0880-L0881 (  384 B)  main.init.5.func11.1
//     L0885-L0885 (  416 B)  main.init.4.func12
//     L0885-L0885 (  416 B)  main.init.5.func12
//     L0887-L0887 (   64 B)  main.init.4.func13
//     L0887-L0887 (   64 B)  main.init.5.func13
//     L0889-L0914 (  192 B)  main.init.4.func14
//     L0889-L0914 (  192 B)  main.init.5.func14
// L0891-L0913 (  800 B)  main.init.4.func14.1
// L0891-L0913 (  832 B)  main.init.5.func14.1
//     L0916-L0916 (   64 B)  main.init.4.func15
//     L0916-L0916 (   64 B)  main.init.5.func15
//     L0918-L0918 (   64 B)  main.init.4.func16
//     L0918-L0918 (   64 B)  main.init.5.func16
//     L0921-L0921 (   64 B)  main.init.4.func17
//     L0921-L0921 (   64 B)  main.init.5.func17
//     L0923-L0923 (   64 B)  main.init.4.func18
//     L0923-L0923 (   64 B)  main.init.5.func18
//     L0926-L0926 (   64 B)  main.init.4.func19
//     L0926-L0926 (   64 B)  main.init.5.func19
//     L0929-L0929 (   64 B)  main.init.4.func20
//     L0929-L0929 (   64 B)  main.init.5.func20
//     L0933-L0933 (   96 B)  main.init.4.func21
//     L0933-L0933 (   96 B)  main.init.5.func21
//     L0935-L0935 (   64 B)  main.init.4.func22
//     L0935-L0935 (   64 B)  main.init.5.func22
//     L0937-L0946 (  192 B)  main.init.4.func23
//     L0937-L0946 (  192 B)  main.init.5.func23
// L0939-L0946 (  416 B)  main.init.4.func23.1
// L0939-L0946 (  416 B)  main.init.5.func23.1
//     L0949-L0949 (   64 B)  main.init.4.func24
//     L0949-L0949 (   64 B)  main.init.5.func24
//     L0953-L0953 (   64 B)  main.init.4.func25
//     L0953-L0953 (   64 B)  main.init.5.func25
//     L0955-L0957 (  128 B)  main.init.4.func26
//     L0955-L0957 (  128 B)  main.init.5.func26
// L0957-L0957 (  320 B)  main.init.4.func26.1
// L0957-L0957 (  320 B)  main.init.5.func26.1
// L0961-L0970 (  256 B)  main.gain
// L0977-L0977 (   32 B)  main.(*wrapGR).GR  func() float64
// L0978-L0978 (  320 B)  main.(*wrapGR).Run  func([]float32, []float32, []float64, *FxCtx)
// L0985-L0985 (   32 B)  main.(*grFn).GR  func() float64
// L0986-L0986 (  192 B)  main.(*grFn).Run  func([]float32, []float32, []float64, *FxCtx)
