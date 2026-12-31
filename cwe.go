// Recovered from Howie Studio (howiestudio/cwe.go)
// Platforms: darwin, linux, windows
package main

import (
	"math/rand"
	"sync/atomic"
)

// main.amyRoad (size: 368 bytes, platforms: darwin, linux, windows)
type amyRoad struct {
	tone fbank // +0x0
	bias fbank // +0x20
	d [2]*dly // +0x40
	up [2][3]float64 // +0x50
	ph float64 // +0x80
	wn float64 // +0x88
	fn float64 // +0x90
	rnd *rand.Rand // +0x98
	hiss [2]bq // +0xa0
}

// main.breaker (size: 72 bytes, platforms: darwin, linux, windows)
type breaker struct {
	swing // +0x0
	c twoCap // +0x8
	ear fbank // +0x28
}

// main.breaker560 (size: 2080 bytes, platforms: darwin, linux, windows)
type breaker560 struct {
	b [10][2]bq // +0x0
}

// main.clearVox (size: 240 bytes, platforms: darwin, linux, windows)
type clearVox struct {
	a *spectral // +0x0
	b *spectral // +0x8
	d [2]*dly // +0x10
	q [2]bq // +0x20
}

// main.cwe2a (size: 112 bytes, platforms: darwin, linux, windows)
type cwe2a struct {
	swing // +0x0
	g float64 // +0x8
	h float64 // +0x10
	ts float64 // +0x18
	ear fbank // +0x20
	tone fbank // +0x40
	dc [2]float64 // +0x60
}

// main.cwe76 (size: 80 bytes, platforms: darwin, linux, windows)
type cwe76 struct {
	swing // +0x0
	e1 float64 // +0x8
	e2 float64 // +0x10
	gs float64 // +0x18
	tone fbank // +0x20
	dc [2]float64 // +0x40
}

// main.cweBass (size: 792 bytes, platforms: darwin, linux, windows)
type cweBass struct {
	swing // +0x0
	l1 bq // +0x8
	h1 bq // +0x70
	l2 bq // +0xd8
	h2 bq // +0x140
	a bq // +0x1a8
	b bq // +0x210
	c bq // +0x278
	e float64 // +0x2e0
	gs float64 // +0x2e8
	lim float64 // +0x2f0
	ee [2]float64 // +0x2f8
	gg [2]float64 // +0x308
}

// main.cweVox (size: 4200 bytes, platforms: darwin, linux, windows)
type cweVox struct {
	swing // +0x0
	d [2]*dly // +0x8
	q [256]float64 // +0x18
	w [256]int // +0x818
	h int // +0x1018
	t int // +0x1020
	n int // +0x1028
	f float64 // +0x1030
	s0 float64 // +0x1038
	s1 float64 // +0x1040
	c float64 // +0x1048
	gate float64 // +0x1050
	gg float64 // +0x1058
	peak float64 // +0x1060
}

// main.fbank (size: 32 bytes, platforms: darwin, linux, windows)
type fbank struct {
	b []bq // +0x0
	w float64 // +0x18
}

// main.float6 (size: 1864 bytes, platforms: darwin, linux, windows)
type float6 struct {
	swing // +0x0
	b [6]floatBand // +0x8
	hp [2]bq // +0x5a8
	lp [2]bq // +0x678
}

// main.hyDelay (size: 232 bytes, platforms: darwin, linux, windows)
type hyDelay struct {
	d [2]*dly // +0x0
	at [2]hop // +0x10
	lp fbank // +0x40
	hp fbank // +0x60
	lp2 fbank // +0x80
	hp2 fbank // +0xa0
	ph float64 // +0xc0
	hold [2]float64 // +0xc8
	cnt int // +0xd8
	noise *rand.Rand // +0xe0
}

// main.hyVerb (size: 240 bytes, platforms: darwin, linux, windows)
type hyVerb struct {
	c *convolver // +0x0
	want hyKey // +0x8
	next atomic.Pointer[kernel] // +0x60
	busy atomic.Bool // +0x68
	have bool // +0x6c
	fade float64 // +0x70
	pre [2]*dly // +0x78
	hi bq // +0x88
}

// main.singers (size: 136 bytes, platforms: darwin, linux, windows)
type singers struct {
	v *voicefx // +0x0
	g [4]*glide // +0x8
	dl [2]*dly // +0x28
	late [4]*dly // +0x38
	rt [4]float64 // +0x58
	per float64 // +0x78
	held float64 // +0x80
}

// main.solidG (size: 144 bytes, platforms: darwin, linux, windows)
type solidG struct {
	swing // +0x0
	c twoCap // +0x8
	hp bq // +0x28
}

// main.swing (size: 8 bytes, platforms: darwin, linux, windows)
type swing struct {
	m float64 // +0x0
}

// main.t4max (size: 24 bytes, platforms: darwin, linux, windows)
type t4max struct {
	swing // +0x0
	a *limiter // +0x8
	e float64 // +0x10
}

// main.twoCap (size: 32 bytes, platforms: darwin, linux, windows)
type twoCap struct {
	g1 float64 // +0x0
	g2 float64 // +0x8
	gs float64 // +0x10
	ms float64 // +0x18
}

// ============================================================================
// Recovered Function Map (89 symbols in cwe.go)
// ============================================================================
// L0038-L0055 (  704 B)  main.(*fbank).set
// L0077-L0077 (   32 B)  main.(*swing).GR  func() float64
// L0102-L0190 ( 5792 B)  main.(*cwe76).Run  func([]float32, []float32, []float64, *FxCtx)
// L0195-L0231 ( 4704 B)  main.(*cwe2a).Run  func([]float32, []float32, []float64, *FxCtx)
// L0238-L0262 ( 1760 B)  main.(*twoCap).run
// L0284-L0321 ( 4160 B)  main.(*breaker).Run  func([]float32, []float32, []float64, *FxCtx)
//     L0314-L0315 (  480 B)  main.(*breaker).Run.func2
//     L0316-L0320 (   96 B)  main.(*breaker).Run.func3
// L0340-L0379 ( 2208 B)  main.(*solidG).Run  func([]float32, []float32, []float64, *FxCtx)
//     L0368-L0373 (  352 B)  main.(*solidG).Run.func1
//     L0374-L0378 (   96 B)  main.(*solidG).Run.func2
// L0395-L0395 (   32 B)  main.(*cweVox).Latency  func([]float64) int
// L0398-L0453 ( 2176 B)  main.(*cweVox).Run  func([]float32, []float32, []float64, *FxCtx)
// L0468-L0514 ( 3104 B)  main.(*cweBass).Run  func([]float32, []float32, []float64, *FxCtx)
// L0527-L0542 ( 1344 B)  main.(*breaker560).Run  func([]float32, []float32, []float64, *FxCtx)
// L0564-L0571 ( 5760 B)  main.float6Defs
// L0573-L0596 (  800 B)  main.cutBy
// L0597-L0676 ( 4928 B)  main.(*float6).Run  func([]float32, []float32, []float64, *FxCtx)
// L0701-L0701 (   32 B)  main.(*amyRoad).Latency  func([]float64) int
// L0704-L0763 ( 3936 B)  main.(*amyRoad).Run  func([]float32, []float32, []float64, *FxCtx)
// L0779-L0865 ( 6144 B)  main.hyKernel
// L0869-L0907 ( 4256 B)  main.(*hyVerb).Run  func([]float32, []float32, []float64, *FxCtx)
//     L0877-L0877 (  160 B)  main.(*hyVerb).Run.func2
// L0924-L0991 ( 5216 B)  main.(*hyDelay).Run  func([]float32, []float32, []float64, *FxCtx)
// L1001-L1001 (   32 B)  main.(*t4max).Latency  func([]float64) int
// L1004-L1039 ( 1696 B)  main.(*t4max).Run  func([]float32, []float32, []float64, *FxCtx)
// L1049-L1050 (  416 B)  main.newClear
// L1052-L1052 (   32 B)  main.(*clearVox).Latency  func([]float64) int
// L1055-L1073 ( 1280 B)  main.(*clearVox).Run  func([]float32, []float32, []float64, *FxCtx)
// L1087-L1092 ( 1056 B)  main.newSingers
// L1094-L1094 (   32 B)  main.(*singers).Latency  func([]float64) int
// L1097-L1103 ( 4512 B)  main.singersDefs
// L1109-L1165 ( 3072 B)  main.(*singers).Run  func([]float32, []float32, []float64, *FxCtx)
//     L1137-L1137 (   32 B)  main.(*singers).Run.func2
// L1167-L1201 (29568 B)  main.init.2
//     L1169-L1169 (  320 B)  main.init.2.func1
//     L1170-L1170 (  384 B)  main.init.2.func2
//     L1172-L1172 (   64 B)  main.init.2.func3
//     L1174-L1174 (   64 B)  main.init.2.func4
//     L1176-L1176 (   64 B)  main.init.2.func5
//     L1179-L1179 (   64 B)  main.init.2.func6
//     L1181-L1181 (   64 B)  main.init.2.func7
//     L1187-L1187 (   64 B)  main.init.2.func8
//     L1188-L1188 (   64 B)  main.init.2.func9
//     L1189-L1189 (  640 B)  main.init.2.func10
//     L1191-L1191 (  416 B)  main.init.2.func11
//     L1194-L1194 (  608 B)  main.init.2.func12
//     L1196-L1196 (  480 B)  main.init.2.func13
//     L1198-L1198 (   64 B)  main.init.2.func14
//     L1199-L1199 (   64 B)  main.init.2.func15
//     L1200-L1200 (   64 B)  main.init.2.func16
// L1203-L1336 ( 3968 B)  main.init.3
// L1203-L1336 ( 3968 B)  main.init.4
//     L1207-L1211 (  416 B)  main.init.3.func1
//     L1207-L1211 (  416 B)  main.init.4.func1
//     L1223-L1231 (  352 B)  main.init.3.func2
//     L1223-L1231 (  352 B)  main.init.4.func2
//     L1232-L1241 (  544 B)  main.init.3.func3
//     L1232-L1241 (  544 B)  main.init.4.func3
//     L1242-L1248 (  288 B)  main.init.3.func4
//     L1242-L1248 (  288 B)  main.init.4.func4
//     L1249-L1256 (  288 B)  main.init.3.func5
//     L1249-L1256 (  288 B)  main.init.4.func5
//     L1257-L1264 (  288 B)  main.init.3.func6
//     L1257-L1264 (  288 B)  main.init.4.func6
//     L1265-L1270 (  512 B)  main.init.3.func7
//     L1265-L1270 (  512 B)  main.init.4.func7
//     L1271-L1276 (  352 B)  main.init.3.func8
//     L1271-L1276 (  352 B)  main.init.4.func8
//     L1277-L1283 (  416 B)  main.init.3.func9
//     L1277-L1283 (  416 B)  main.init.4.func9
// L1279-L1279 (  256 B)  main.init.3.func9.1
// L1279-L1279 (  288 B)  main.init.4.func9.1
//     L1284-L1291 (  288 B)  main.init.3.func10
//     L1284-L1291 (  288 B)  main.init.4.func10
//     L1292-L1301 (  416 B)  main.init.3.func11
//     L1292-L1301 (  416 B)  main.init.4.func11
//     L1302-L1307 (  288 B)  main.init.3.func12
//     L1302-L1307 (  288 B)  main.init.4.func12
//     L1308-L1313 (  160 B)  main.init.3.func13
//     L1308-L1313 (  160 B)  main.init.4.func13
//     L1314-L1319 (  416 B)  main.init.3.func14
//     L1314-L1319 (  416 B)  main.init.4.func14
//     L1320-L1326 (  448 B)  main.init.3.func15
//     L1320-L1326 (  448 B)  main.init.4.func15
//     L1327-L1332 (  256 B)  main.init.3.func16
//     L1327-L1332 (  256 B)  main.init.4.func16
// L1330-L1330 (  128 B)  main.init.3.func16.1
// L1330-L1330 (  128 B)  main.init.4.func16.1
