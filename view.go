// Recovered from Howie Studio (howiestudio/view.go)
// Platforms: darwin, linux, windows
package main

import (
	"sync"
	"sync/atomic"
	"time"
)

// main.App (size: 4464 bytes, platforms: darwin, linux, windows)
type App struct {
	tk takeKeep // +0x0
	pic *smallPic // +0x30
	picTried bool // +0x38
	popShut float64 // +0x40
	setAt [2]float64 // +0x48
	headOn bool // +0x58
	more map[int]bool // +0x60
	trace map[int][]float64 // +0x68
	traceT map[int]float64 // +0x70
	sights map[int]*sightBox // +0x78
	waveMem map[uint64]*waveCols // +0x80
	st stutUI // +0x88
	scr scratchUI // +0xa8
	hs harmUI // +0xd0
	sm smoothUI // +0xf8
	frames int // +0x120
	faceBox [4]float64 // +0x128
	bl *blSession // +0x148
	bringing carrying // +0x150
	u *UI // +0x1b8
	e *Engine // +0x1c0
	P *Project // +0x1c8
	path string // +0x1d0
	W float64 // +0x1e0
	H float64 // +0x1e8
	t0 float64 // +0x1f0
	pps float64 // +0x1f8
	sy float64 // +0x200
	th float64 // +0x208
	panel float64 // +0x210
	tab int // +0x218
	zTo float64 // +0x220
	zX float64 // +0x228
	zT float64 // +0x230
	fit float64 // +0x238
	glide float64 // +0x240
	syTo float64 // +0x248
	openK float64 // +0x250
	woke time.Time // +0x258
	recAt time.Time // +0x270
	recMic bool // +0x288
	laneEnd float64 // +0x290
	syMax float64 // +0x298
	head float64 // +0x2a0
	headP float64 // +0x2a8
	headT float64 // +0x2b0
	inHold float64 // +0x2b8
	savedAt string // +0x2c0
	stage bool // +0x2d0
	pvTo float64 // +0x2d8
	pvMid float64 // +0x2e0
	pvY float64 // +0x2e8
	pg []pitchPt // +0x2f0
	pgSlot int // +0x308
	pgNow float64 // +0x310
	pgLo float64 // +0x318
	pgTo float64 // +0x320
	open bool // +0x328
	sel int // +0x330
	clips map[int]bool // +0x338
	dg drag // +0x340
	auto bool // +0x3c0
	awrite bool // +0x3c1
	snap int // +0x3c8
	magnet bool // +0x3d0
	pullT float64 // +0x3d8
	pullAt float64 // +0x3e0
	pageT0 float64 // +0x3e8
	pagePps float64 // +0x3f0
	pageIn bool // +0x3f8
	hist [][]uint8 // +0x400
	hi int // +0x418
	armSel int // +0x420
	armMany bool // +0x428
	dirty bool // +0x429
	saved []uint8 // +0x430
	unsaved bool // +0x448
	job *job // +0x450
	mu sync.Mutex // +0x458
	posts []func() // +0x460
	toast string // +0x478
	toastT float64 // +0x488
	cb []Clip // +0x490
	cbT []int // +0x4a8
	cbPat [][]Note // +0x4c0
	cbTrk int // +0x4d8
	cbFX []FxState // +0x4e0
	rackX float64 // +0x4f8
	mixX float64 // +0x500
	barT float64 // +0x508
	stripAt map[int]float64 // +0x510
	mixSel int // +0x518
	mixW float64 // +0x520
	autoSaved float64 // +0x528
	up updState // +0x530
	cab cable // +0x590
	backing atomic.Bool // +0x5b8
	jb jamBox // +0x5c0
	rd rowDrag // +0x660
	lift bool // +0x6b0
	stemOff map[int]bool // +0x6b8
	plugShow *PlugRef // +0x6c0
	plugShowAt float64 // +0x6c8
	plugAt float64 // +0x6d0
	lt lateTest // +0x6d8
	lastCaret float64 // +0x710
	hush map[int]float64 // +0x718
	atPt *Lane // +0x720
	atPtN int // +0x728
	wrote struct { l *Lane; t0 float64; t1 float64 } // +0x730
	eqSel map[int]int // +0x748
	notesFocus bool // +0x750
	peakDb map[int]float64 // +0x758
	fftc *FFT // +0x760
	specA []float64 // +0x768
	specB []float64 // +0x780
	live liveTake // +0x798
	quitting bool // +0x7c8
	clipHot int // +0x7d0
	clipView struct { id int; a float64; b float64; held float64; ran bool; from float64; box [4]float64 } // +0x7d8
	hello float64 // +0x828
	mstAdv bool // +0x830
	pb pbState // +0x838
	fb fbState // +0x868
	b builder // +0x890
	ph phoneUI // +0x918
	ply playUI // +0xb10
	rl rollUI // +0xb88
	dr drumUI // +0xd08
	pd padUI // +0xd60
	syn synUI // +0xdd8
	sp songPlay // +0xe30
	hm homeUI // +0xec8
	vx voxUI // +0xf98
	lp loopUI // +0x10d0
	cbPad *Pad // +0x1128
	midiTo atomic.Pointer[Track] // +0x1130
	on map[int][]int // +0x1138
	onTrk *Track // +0x1140
	prevChain []*Slot // +0x1148
	prevName string // +0x1160
}

// ============================================================================
// Recovered Function Map (156 symbols in view.go)
// ============================================================================
// L0012-L0036 (  544 B)  main.(*App).main
// L0038-L0054 (  736 B)  main.(*UI).IBtn
// L0058-L0074 ( 2016 B)  main.(*UI).Quiet
// L0077-L0395 (16192 B)  main.(*App).top
//     L0163-L0189 ( 1888 B)  main.(*App).top.func1
//     L0191-L0191 (  256 B)  main.(*App).top.func2
//     L0192-L0192 (  224 B)  main.(*App).top.func3
//     L0193-L0199 (  320 B)  main.(*App).top.func4
//     L0206-L0208 (  416 B)  main.(*App).top.func5
//     L0220-L0224 (   64 B)  main.(*App).top.func6.func1
//     L0228-L0228 (   64 B)  main.(*App).top.func6.func2
//     L0233-L0249 (  704 B)  main.(*App).top.func7
//     L0259-L0259 (   96 B)  main.(*App).top.func8
// L0259-L0259 (   32 B)  main.(*App).top.func8.1
//     L0265-L0267 (  800 B)  main.(*App).top.func9
//     L0268-L0268 (   64 B)  main.(*App).top.func10
// L0268-L0268 (   32 B)  main.(*App).top.func10.1
//     L0270-L0276 (   96 B)  main.(*App).top.func11
// L0271-L0273 (   64 B)  main.(*App).top.func11.1
//     L0283-L0283 (   96 B)  main.(*App).top.func12
// L0283-L0283 (   32 B)  main.(*App).top.func12.1
//     L0293-L0330 ( 2240 B)  main.(*App).top.func13
//     L0343-L0343 (   32 B)  main.(*App).top.func14
//     L0381-L0383 (   96 B)  main.(*App).top.func15
// L0382-L0382 (   64 B)  main.(*App).top.func15.1
//     L0390-L0392 (   96 B)  main.(*App).top.func16
// L0391-L0391 (   64 B)  main.(*App).top.func16.1
// L0399-L0402 (  160 B)  main.(*App).setMenu
// L0405-L0419 (  320 B)  main.(*App).barRoom
// L0422-L0440 ( 4576 B)  main.(*App).mFile
//     L0425-L0432 (  672 B)  main.(*App).mFile.func1
// L0429-L0429 (  192 B)  main.(*App).mFile.func1.1
// L0429-L0429 (   64 B)  main.(*App).mFile.func1.1.1
//     L0434-L0434 (   64 B)  main.(*App).mFile.func2
//     L0439-L0439 (   64 B)  main.(*App).mFile.func3
//     L0440-L0440 (   64 B)  main.(*App).mFile.func4
//     L0440-L0440 (   64 B)  main.(*App).mFile.func5
//     L0440-L0440 (   64 B)  main.(*App).mFile.func6
// L0442-L0446 ( 1312 B)  main.(*App).mEdit
//     L0444-L0444 (   64 B)  main.(*App).mEdit.func1
//     L0444-L0444 (   64 B)  main.(*App).mEdit.func2
//     L0445-L0445 (   64 B)  main.(*App).mEdit.func3
//     L0446-L0446 (  224 B)  main.(*App).mEdit.func4
// L0448-L0459 ( 1824 B)  main.(*App).mTrack
//     L0451-L0451 (   64 B)  main.(*App).mTrack.func1
// L0461-L0465 (  224 B)  main.(*App).newBus
//     L0462-L0462 (  224 B)  main.(*App).newBus.func1
// L0466-L0518 ( 8832 B)  main.(*App).trackMenu
//     L0467-L0467 (  928 B)  main.(*App).trackMenu.func1
// L0467-L0467 (  128 B)  main.(*App).trackMenu.func1.1
// L0467-L0467 (   96 B)  main.(*App).trackMenu.func1.1.1
//     L0468-L0475 (  864 B)  main.(*App).trackMenu.func2
// L0472-L0472 (   96 B)  main.(*App).trackMenu.func2.1
// L0472-L0472 (   32 B)  main.(*App).trackMenu.func2.1.1
//     L0477-L0477 (   64 B)  main.(*App).trackMenu.func3
//     L0480-L0480 (   64 B)  main.(*App).trackMenu.func4
//     L0485-L0485 (   64 B)  main.(*App).trackMenu.func5
//     L0485-L0485 (   64 B)  main.(*App).trackMenu.func6
// L0485-L0485 (   96 B)  main.(*App).trackMenu.func6.1
//     L0488-L0488 (   64 B)  main.(*App).trackMenu.func7
//     L0491-L0491 (   64 B)  main.(*App).trackMenu.func8
// L0491-L0491 (   96 B)  main.(*App).trackMenu.func8.1
//     L0495-L0495 (   64 B)  main.(*App).trackMenu.func9
//     L0498-L0498 (   64 B)  main.(*App).trackMenu.func10
//     L0498-L0498 (   64 B)  main.(*App).trackMenu.func11
//     L0502-L0502 (  224 B)  main.(*App).trackMenu.func12
//     L0502-L0502 (   64 B)  main.(*App).trackMenu.func13
//     L0502-L0502 (   64 B)  main.(*App).trackMenu.func14
// L0502-L0502 (   96 B)  main.(*App).trackMenu.func14.1
//     L0507-L0507 (   96 B)  main.(*App).trackMenu.func15
// L0507-L0507 (   32 B)  main.(*App).trackMenu.func15.1
//     L0510-L0510 (   64 B)  main.(*App).trackMenu.func16
//     L0510-L0510 (  224 B)  main.(*App).trackMenu.func17
//     L0510-L0510 (   64 B)  main.(*App).trackMenu.func18
// L0510-L0510 (   96 B)  main.(*App).trackMenu.func18.1
//     L0513-L0513 (   64 B)  main.(*App).trackMenu.func19
//     L0516-L0516 (   64 B)  main.(*App).trackMenu.func20
// L0520-L0522 ( 1056 B)  main.(*App).mTools
//     L0521-L0521 (  544 B)  main.(*App).mTools.func1
//     L0521-L0521 (  544 B)  main.(*App).mTools.func2
//     L0521-L0521 (   64 B)  main.(*App).mTools.func3
//     L0521-L0521 ( 1440 B)  main.(*App).mTools.func4
//     L0521-L0521 (   64 B)  main.(*App).mTools.func5
// L0526-L0555 ( 2176 B)  main.(*App).mSettings
//     L0527-L0534 (  768 B)  main.(*App).mSettings.func1
// L0531-L0531 (   64 B)  main.(*App).mSettings.func1.1
//     L0534-L0534 (   64 B)  main.(*App).mSettings.func2
//     L0534-L0534 (   64 B)  main.(*App).mSettings.func3
//     L0534-L0534 (   64 B)  main.(*App).mSettings.func4
//     L0534-L0534 (   64 B)  main.(*App).mSettings.func5
//     L0534-L0541 (  704 B)  main.(*App).mSettings.func6
// L0538-L0538 (   64 B)  main.(*App).mSettings.func6.1
//     L0560-L0560 (   64 B)  main.(*App).mHelp.func1
// L0577-L0752 ( 9344 B)  main.(*App).timeline
// L0757-L0762 (  416 B)  main.(*App).hbar
// L0766-L0785 (  896 B)  main.(*App).hbarMouse
// L0786-L0794 (  672 B)  main.(*App).hbarDraw
// L0797-L0818 ( 1376 B)  main.(*App).vbar
// L0819-L1006 ( 7776 B)  main.(*App).ruler
//     L0857-L0857 (   32 B)  main.(*App).ruler.func2
//     L0874-L0899 ( 3040 B)  main.(*App).ruler.func3
//     L0960-L0960 (   32 B)  main.(*App).ruler.func4
//     L0970-L0990 (  608 B)  main.(*App).ruler.func5
// L1008-L1015 (  224 B)  main.fmtPan
// L1018-L1129 ( 5984 B)  main.(*App).drawClip
// L1132-L1136 (  128 B)  main.fadeCol
// L1138-L1142 (  128 B)  main.sgnS
// L1146-L1178 ( 1024 B)  main.(*App).clipZone
// L1181-L1337 ( 7264 B)  main.(*App).laneMouse
//     L1267-L1267 (   96 B)  main.(*App).laneMouse.func1
//     L1267-L1270 (  128 B)  main.(*App).laneMouse.func2
// L1268-L1268 (  192 B)  main.(*App).laneMouse.func2.1
//     L1273-L1273 (   96 B)  main.(*App).laneMouse.func3
//     L1273-L1277 (  352 B)  main.(*App).laneMouse.func4
// L1344-L1359 (  576 B)  main.(*App).headHere
// L1362-L1392 ( 1120 B)  main.(*App).headDrag
// L1411-L1428 (  576 B)  main.(*App).edgePan
// L1432-L1449 (  512 B)  main.(*App).edgePanV
// L1452-L1631 ( 3616 B)  main.(*App).laneDrag
//     L1491-L1502 ( 1056 B)  main.(*App).laneDrag.func1
//     L1524-L1545 ( 1792 B)  main.(*App).laneDrag.func2
//     L1547-L1635 (  704 B)  main.(*App).laneDrag.func3
//     L1559-L1612 ( 4000 B)  main.(*App).laneDrag.func4
//     L1615-L1635 ( 1120 B)  main.(*App).laneDrag.func5
// L1644-L1653 (  544 B)  main.(*App).showLine
// L1654-L1690 ( 6880 B)  main.(*App).clipMenu
//     L1662-L1662 (   32 B)  main.(*App).clipMenu.func1
//     L1662-L1662 (   64 B)  main.(*App).clipMenu.func2
//     L1663-L1663 (   64 B)  main.(*App).clipMenu.func3
//     L1664-L1664 (   64 B)  main.(*App).clipMenu.func4
//     L1664-L1672 (  960 B)  main.(*App).clipMenu.func5
// L1666-L1669 (   64 B)  main.(*App).clipMenu.func5.1
//     L1672-L1672 (   64 B)  main.(*App).clipMenu.func10
//     L1672-L1672 (   64 B)  main.(*App).clipMenu.func11
//     L1672-L1672 (   64 B)  main.(*App).clipMenu.func12
//     L1672-L1672 (   64 B)  main.(*App).clipMenu.func6
//     L1672-L1672 (   64 B)  main.(*App).clipMenu.func7
//     L1672-L1672 (   64 B)  main.(*App).clipMenu.func8
//     L1672-L1672 (   64 B)  main.(*App).clipMenu.func9
//     L1678-L1678 (   64 B)  main.(*App).clipMenu.func13
//     L1684-L1684 (   96 B)  main.(*App).clipMenu.func14
// L1684-L1684 (   96 B)  main.(*App).clipMenu.func14.1
//     L1687-L1687 (   96 B)  main.(*App).clipMenu.func15
// L1687-L1687 (   64 B)  main.(*App).clipMenu.func15.1
//     L1688-L1688 (   64 B)  main.(*App).clipMenu.func16
//     L1689-L1689 (   64 B)  main.(*App).clipMenu.func17
//     L1690-L1690 (   64 B)  main.(*App).clipMenu.func18
// L1694-L1759 ( 3360 B)  main.(*App).drawAuto
// L1762-L1766 (  224 B)  main.(*App).laneStep
// L1768-L1817 ( 2720 B)  main.(*App).autoMouse
//     L1788-L1788 (  320 B)  main.(*App).autoMouse.func1
//     L1793-L1811 (  864 B)  main.(*App).autoMouse.func2
// L1820-L1824 (  288 B)  main.(*App).nearT
// L1829-L1839 (  288 B)  main.(*App).wroteDone
// L1840-L1870 (  768 B)  main.(*App).autoDrag
//     L1868-L1868 (   64 B)  main.(*App).autoDrag.func1
