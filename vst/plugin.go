//go:build windows

// Recovered from Howie Studio (howiestudio/vst/plugin.go)
// Platforms: windows
package vst

import (
	"sync"
	"sync/atomic"
)

// vst.Class (size: 80 bytes, platforms: darwin, windows)
type Class struct {
	ID string // +0x0
	Name string // +0x10
	Vendor string // +0x20
	Sub string // +0x30
	Version string // +0x40
}

// vst.ID (size: 16 bytes, platforms: windows)
type ID [16]uint8

// vst.Plugin (size: 376 bytes, platforms: windows)
type Plugin struct {
	fac uintptr // +0x0
	comp uintptr // +0x8
	proc uintptr // +0x10
	ctrl uintptr // +0x18
	compCP uintptr // +0x20
	ctrlCP uintptr // +0x28
	app uintptr // +0x30
	handler uintptr // +0x38
	frame uintptr // +0x40
	apart bool // +0x48
	running bool // +0x49
	most int // +0x50
	rate float64 // +0x58
	Resize func(int, int) // +0x60
	Edited func(uint32, float64) // +0x68
	view uintptr // +0x70
	in []bus // +0x78
	out []bus // +0x90
	bin []buffers // +0xa8
	bout []buffers // +0xc0
	hasNotes bool // +0xd8
	d *processData // +0xe0
	ctx *context // +0xe8
	ev *events // +0xf0
	chIn *changes // +0xf8
	chOut *changes // +0x100
	evIn uintptr // +0x108
	evOut uintptr // +0x110
	chInP uintptr // +0x118
	chOutP uintptr // +0x120
	mu sync.Mutex // +0x128
	pend map[uint32]uintptr // +0x130
	order []uint32 // +0x138
	Lat atomic.Int32 // +0x150
	again atomic.Uint32 // +0x154
	mine []uintptr // +0x158
	old *oldPlug // +0x170
}

// vst.attrs (size: 40 bytes, platforms: windows)
type attrs struct {
	mu sync.Mutex // +0x0
	m map[string]any // +0x8
	k []*uint8 // +0x10
}

// vst.buffers (size: 24 bytes, platforms: windows)
type buffers struct {
	n int32 // +0x0
	silence uint64 // +0x8
	ch uintptr // +0x10
}

// vst.bus (size: 48 bytes, platforms: windows)
type bus struct {
	ch [][]float32 // +0x0
	ptr []uintptr // +0x18
}

// vst.busInfo (size: 276 bytes, platforms: windows)
type busInfo struct {
	media int32 // +0x0
	dir int32 // +0x4
	channels int32 // +0x8
	name [128]uint16 // +0xc
	typ int32 // +0x10c
	flags uint32 // +0x110
}

// vst.changes (size: 56 bytes, platforms: windows)
type changes struct {
	q []uintptr // +0x0
	v []*queue // +0x18
	n int // +0x30
}

// vst.class (size: 48 bytes, platforms: windows)
type class struct {
	ids []ID // +0x0
	vt []uintptr // +0x18
}

// vst.classes (size: 72 bytes, platforms: windows)
type classes struct {
	app *class // +0x0
	handler *class // +0x8
	frame *class // +0x10
	stream *class // +0x18
	events *class // +0x20
	changes *class // +0x28
	queue *class // +0x30
	message *class // +0x38
	attrs *class // +0x40
}

// vst.context (size: 112 bytes, platforms: windows)
type context struct {
	state uint32 // +0x0
	rate float64 // +0x8
	samples int64 // +0x10
	clock int64 // +0x18
	going int64 // +0x20
	beat float64 // +0x28
	bar float64 // +0x30
	loopA float64 // +0x38
	loopB float64 // +0x40
	tempo float64 // +0x48
	num int32 // +0x50
	den int32 // +0x54
	chord uint32 // +0x58
	smpte int32 // +0x5c
	frames uint32 // +0x60
	fflags uint32 // +0x64
	toClock int32 // +0x68
}

// vst.event (size: 48 bytes, platforms: windows)
type event struct {
	bus int32 // +0x0
	off int32 // +0x4
	beat float64 // +0x8
	flags uint16 // +0x10
	typ uint16 // +0x12
	_ uint32 // +0x14
	ch int16 // +0x18
	pitch int16 // +0x1a
	a uint32 // +0x1c
	b uint32 // +0x20
	c uint32 // +0x24
	d uint32 // +0x28
	_ uint32 // +0x2c
}

// vst.events (size: 24 bytes, platforms: windows)
type events struct {
	e []event // +0x0
}

// vst.float64bits (size: 8 bytes, platforms: windows)
type float64bits uint64

// vst.fn (size: 16 bytes, platforms: windows)
type fn struct {
	f func(uintptr, uintptr, uintptr, uintptr) uintptr // +0x0
	double bool // +0x8
}

// vst.message (size: 16 bytes, platforms: windows)
type message struct {
	id *uint8 // +0x0
	att uintptr // +0x8
}

// vst.object (size: 40 bytes, platforms: windows)
type object struct {
	vt uintptr // +0x0
	c *class // +0x8
	refs int32 // +0x10
	v any // +0x18
}

// vst.oldEvents (size: 2080 bytes, platforms: windows)
type oldEvents struct {
	n int32 // +0x0
	_ uintptr // +0x8
	each [258]uintptr // +0x10
}

// vst.oldNote (size: 32 bytes, platforms: windows)
type oldNote struct {
	typ int32 // +0x0
	size int32 // +0x4
	at int32 // +0x8
	flags int32 // +0xc
	long int32 // +0x10
	off int32 // +0x14
	midi [4]uint8 // +0x18
	_ [4]uint8 // +0x1c
}

// vst.oldTime (size: 88 bytes, platforms: windows)
type oldTime struct {
	sample float64 // +0x0
	rate float64 // +0x8
	nano float64 // +0x10
	beat float64 // +0x18
	tempo float64 // +0x20
	bar float64 // +0x28
	from float64 // +0x30
	to float64 // +0x38
	num int32 // +0x40
	den int32 // +0x44
	smpte int32 // +0x48
	frames int32 // +0x4c
	next int32 // +0x50
	flags uint32 // +0x54
}

// vst.paramInfo (size: 792 bytes, platforms: windows)
type paramInfo struct {
	id uint32 // +0x0
	title [128]uint16 // +0x4
	short [128]uint16 // +0x104
	units [128]uint16 // +0x204
	steps int32 // +0x304
	def float64 // +0x308
	unit int32 // +0x310
	flags int32 // +0x314
}

// vst.point (size: 16 bytes, platforms: windows)
type point struct {
	at int32 // +0x0
	bits uintptr // +0x8
}

// vst.processData (size: 80 bytes, platforms: windows)
type processData struct {
	mode int32 // +0x0
	size int32 // +0x4
	n int32 // +0x8
	ins int32 // +0xc
	outs int32 // +0x10
	in uintptr // +0x18
	out uintptr // +0x20
	chIn uintptr // +0x28
	chOut uintptr // +0x30
	evIn uintptr // +0x38
	evOut uintptr // +0x40
	ctx uintptr // +0x48
}

// vst.queue (size: 32 bytes, platforms: windows)
type queue struct {
	id uint32 // +0x0
	p []point // +0x8
}

// vst.rect (size: 16 bytes, platforms: windows)
type rect struct {
	l int32 // +0x0
	t int32 // +0x4
	r int32 // +0x8
	b int32 // +0xc
}

// vst.setup (size: 24 bytes, platforms: windows)
type setup struct {
	mode int32 // +0x0
	size int32 // +0x4
	most int32 // +0x8
	rate float64 // +0x10
}

// vst.stream (size: 32 bytes, platforms: windows)
type stream struct {
	b []uint8 // +0x0
	at int // +0x18
}

// ============================================================================
// Recovered Function Map (33 symbols in vst/plugin.go)
// ============================================================================
// L0091-L0122 ( 1984 B)  howiestudio/vst.Classes
//     L0098-L0098 (   64 B)  howiestudio/vst.Classes.deferwrap1
// L0175-L0188 (  192 B)  howiestudio/vst.(*changes).add
// L0190-L0746 (  672 B)  howiestudio/vst.(*Plugin).newChanges
// L0200-L0210 (  416 B)  howiestudio/vst.(*Plugin).edited
// L0217-L0233 (  384 B)  howiestudio/vst.(*Plugin).Settle  func()
// L0236-L0746 ( 2016 B)  howiestudio/vst.New
//     L0253-L0259 (  384 B)  howiestudio/vst.New.func1
// L0304-L0311 (  384 B)  howiestudio/vst.(*Plugin).read
//     L0307-L0307 (   96 B)  howiestudio/vst.(*Plugin).read.deferwrap1
// L0313-L0317 (  480 B)  howiestudio/vst.(*Plugin).write
//     L0315-L0315 (   96 B)  howiestudio/vst.(*Plugin).write.deferwrap1
// L0321-L0336 (  480 B)  howiestudio/vst.(*Plugin).State  func() []uint8
// L0338-L0360 (  448 B)  howiestudio/vst.(*Plugin).SetState  func([]uint8) bool
// L0363-L0368 (   96 B)  howiestudio/vst.(*Plugin).latency  func()
// L0371-L0746 ( 3008 B)  howiestudio/vst.(*Plugin).Start
//     L0379-L0384 (  320 B)  howiestudio/vst.(*Plugin).Start.func1
//     L0399-L0419 ( 1312 B)  howiestudio/vst.(*Plugin).Start.func3
// L0448-L0458 (  192 B)  howiestudio/vst.(*Plugin).Stop  func()
// L0461-L0520 ( 2944 B)  howiestudio/vst.(*Plugin).Process
// L0524-L0538 (  608 B)  howiestudio/vst.(*Plugin).Flush  func()
// L0541-L0558 (  768 B)  howiestudio/vst.(*Plugin).turned  func()
// L0570-L0578 (  192 B)  howiestudio/vst.wide
// L0580-L0595 (  896 B)  howiestudio/vst.(*Plugin).Params
// L0604-L0615 (  224 B)  howiestudio/vst.(*Plugin).Set  func(uint32, float64)
// L0632-L0746 (  896 B)  howiestudio/vst.(*Plugin).Look
// L0656-L0664 (  256 B)  howiestudio/vst.(*Plugin).Size
// L0668-L0676 (  192 B)  howiestudio/vst.(*Plugin).Scale  func(float64)
// L0677-L0682 (  288 B)  howiestudio/vst.(*Plugin).Attach  func(uintptr) bool
// L0684-L0689 (   96 B)  howiestudio/vst.(*Plugin).CanSize  func() bool
// L0691-L0700 (  384 B)  howiestudio/vst.(*Plugin).SetSize
// L0702-L0713 (  224 B)  howiestudio/vst.(*Plugin).Unlook  func()
// L0715-L0741 (  576 B)  howiestudio/vst.(*Plugin).Close  func()
