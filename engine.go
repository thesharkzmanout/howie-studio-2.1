// Recovered from Howie Studio (howiestudio/engine.go)
// Platforms: darwin, linux, windows
package main

import (
	"sync"
	"sync/atomic"
	"time"
)

// main.Engine (size: 18200 bytes, platforms: darwin, linux, windows)
type Engine struct {
	border []*Track // +0x0
	mu sync.Mutex // +0x18
	P *Project // +0x20
	playing bool // +0x28
	rec bool // +0x29
	pos int64 // +0x30
	startAt int64 // +0x38
	met bool // +0x40
	metVol float64 // +0x48
	count int64 // +0x50
	countN int64 // +0x58
	countIn bool // +0x60
	twoBars bool // +0x61
	mst *mastering // +0x68
	pdc int // +0x70
	load float64 // +0x78
	l [128]float32 // +0x80
	r [128]float32 // +0x280
	dl [2]*dly // +0x480
	mph float64 // +0x490
	menv float64 // +0x498
	mf float64 // +0x4a0
	offline bool // +0x4a8
	later *lateGain // +0x4b0
	job trackJob // +0x4b8
	crew bool // +0x558
	pl *player // +0x560
	inMu sync.Mutex // +0x568
	ring []float32 // +0x570
	rw int // +0x588
	rr int // +0x590
	inPk [2]float64 // +0x598
	inCut [2]cutTop // +0x5a8
	top outTop // +0x5e8
	inAt atomic.Int64 // +0x5f0
	side [2]float64 // +0x5f8
	lone atomic.Int32 // +0x608
	recBuf []float32 // +0x610
	recOn bool // +0x628
	padOn bool // +0x629
	padBuf []float32 // +0x630
	recStart int64 // +0x648
	recWrap int // +0x650
	recBase int64 // +0x658
	outLat int // +0x660
	hush int // +0x668
	nap int // +0x670
	inLat int // +0x678
	recOff float64 // +0x680
	probe atomic.Pointer[lateProbe] // +0x688
	tunerBuf []float32 // +0x690
	tunerN int // +0x6a8
	spec [2048]float32 // +0x6b0
	specN int // +0x26b0
	specPre [2048]float32 // +0x26b8
	specTrk int // +0x46b8
	specSlot int // +0x46c0
	prev *Src // +0x46c8
	prevPos int // +0x46d0
	xruns int64 // +0x46d8
	notedMu sync.Mutex // +0x46e0
	noted []recNote // +0x46e8
	stamp time.Time // +0x4700
}

// main.lufs (size: 296 bytes, platforms: darwin, linux, windows)
type lufs struct {
	a bq // +0x0
	b bq // +0x68
	acc float64 // +0xd0
	n int // +0xd8
	blk []float64 // +0xe0
	cnt int // +0xf8
	intg float64 // +0x100
	gated []float64 // +0x108
	peak float64 // +0x120
}

// main.mastering (size: 1464 bytes, platforms: darwin, linux, windows)
type mastering struct {
	eq [3]bq // +0x0
	mt [10]bq // +0x138
	mb *mband // +0x548
	sat *saturator // +0x550
	w FX // +0x558
	lim *limiter // +0x568
	pre *lufs // +0x570
	sl int // +0x578
	g float64 // +0x580
	up float64 // +0x588
	tone [3]float64 // +0x590
	toned bool // +0x5a8
	n int // +0x5b0
}

// main.trackJob (size: 160 bytes, platforms: darwin, linux, windows)
type trackJob struct {
	e *Engine // +0x0
	n int // +0x8
	maxT int // +0x10
	tm float64 // +0x18
	run bool // +0x20
	solo bool // +0x21
	bsolo bool // +0x22
	c FxCtx // +0x28
	mon *[256]float32 // +0x98
}

// main.trackRT (size: 8384 bytes, platforms: darwin, linux, windows)
type trackRT struct {
	idle int // +0x0
	bentBy int // +0x8
	hand int // +0x10
	quick bool // +0x18
	heard map[int]*Src // +0x20
	lev map[int]clipLev // +0x28
	moves []knobMove // +0x30
	mixWas float64 // +0x48
	mixOn bool // +0x50
	l []float32 // +0x58
	r []float32 // +0x70
	sl []float32 // +0x88
	sr []float32 // +0xa0
	kl []float32 // +0xb8
	kr []float32 // +0xd0
	kd [2]*dly // +0xe8
	key bool // +0xf8
	duck [16]duckSt // +0x100
	tl []float32 // +0x1f00
	tr []float32 // +0x1f18
	dl []float32 // +0x1f30
	dr []float32 // +0x1f48
	pl []float32 // +0x1f60
	pr []float32 // +0x1f78
	ol []float32 // +0x1f90
	or []float32 // +0x1fa8
	bend *pitchBend // +0x1fc0
	side *trackRT // +0x1fc8
	ab float64 // +0x1fd0
	abOn bool // +0x1fd8
	abA [2]*dly // +0x1fe0
	abB [2]*dly // +0x1ff0
	pd [2]*dly // +0x2000
	nd [2]*dly // +0x2010
	to *Track // +0x2020
	in int // +0x2028
	inWas int // +0x2030
	dry *[2]*dly // +0x2038
	d [2]*dly // +0x2040
	gl float64 // +0x2050
	gr float64 // +0x2058
	pkL float64 // +0x2060
	pkR float64 // +0x2068
	rmsv float64 // +0x2070
	sg map[int]float64 // +0x2078
	lat int // +0x2080
	quiet int // +0x2088
	none int // +0x2090
	fxmix float64 // +0x2098
	hold float64 // +0x20a0
	holdT int // +0x20a8
	lufs *lufs // +0x20b0
	inst *instRT // +0x20b8
}

// ============================================================================
// Recovered Function Map (44 symbols in engine.go)
// ============================================================================
// L0080-L0083 (  608 B)  main.newEngine
// L0085-L0110 (  928 B)  main.(*Engine).setProject
//     L0087-L0087 (   64 B)  main.(*Engine).setProject.deferwrap1
// L0113-L0119 (  256 B)  main.(*Engine).seek  func(float64)
// L0122-L0163 ( 2144 B)  main.(*Engine).Capture
//     L0124-L0124 (   64 B)  main.(*Engine).Capture.deferwrap1
// L0165-L0172 (  256 B)  main.(*Engine).play  func(float64)
// L0205-L0236 (  736 B)  main.(*Engine).startRec  func() bool
// L0240-L0327 ( 2816 B)  main.(*Engine).stop  func() bool
//     L0242-L0242 (   64 B)  main.(*Engine).stop.deferwrap1
// L0331-L0355 ( 1824 B)  main.carve
// L0367-L0457 ( 2720 B)  main.(*Engine).clips
//     L0401-L0437 (  864 B)  main.(*Engine).clips.func1
// L0459-L0644 (10240 B)  main.(*Engine).runFX
//     L0499-L0652 (  160 B)  main.(*Engine).runFX.func1
// L0661-L0691 (  768 B)  main.(*trackRT).meter
// L0694-L0704 (  320 B)  main.(*trackRT).fade  func(int)
// L0707-L0738 (  960 B)  main.(*Engine).strip
// L0740-L1541 (10304 B)  main.(*Engine).chunk
// L0991-L1030 (  672 B)  main.(*Engine).busOrder
// L1039-L1045 (  224 B)  main.(*Track).busHeard
// L1047-L1065 (  480 B)  main.(*Engine).feedsSolo
// L1067-L1093 (  992 B)  main.(*Engine).sends
// L1094-L1119 (  928 B)  main.(*Engine).metronome
// L1126-L1157 (  672 B)  main.(*Engine).rests  func(int) bool
// L1172-L1213 ( 1536 B)  main.(*Engine).process
//     L1174-L1174 (   64 B)  main.(*Engine).process.deferwrap1
//     L1183-L1183 (   64 B)  main.(*Engine).process.deferwrap2
//     L1191-L1191 (  128 B)  main.(*Engine).process.func1
// L1216-L1223 (  224 B)  main.(*Project).end  func() float64
// L1235-L1416 ( 4928 B)  main.renderTo
// L1353-L1354 (  704 B)  main.newMastering
// L1362-L1416 ( 2624 B)  main.(*mastering).front
// L1400-L1415 (  640 B)  main.(*mastering).run
// L1416-L1416 (   32 B)  main.clampi
// L1430-L1434 (  160 B)  main.newLufs
// L1436-L1462 ( 1344 B)  main.(*lufs).add
// L1463-L1463 (  128 B)  main.toLU
// L1464-L1472 (  128 B)  main.(*lufs).short  func() float64
// L1474-L1493 (  224 B)  main.(*lufs).integrate  func()
// L1494-L1501 (  224 B)  main.loudness
// L1516-L1527 (  224 B)  main.(*trackJob).muted
// L1544-L1680 ( 4192 B)  main.(*trackJob).do
// L1651-L1674 (  800 B)  main.shift
