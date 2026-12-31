//go:build windows

// Recovered from Howie Studio (howiestudio/vst/old.go)
// Platforms: windows
package vst

import "sync/atomic"

// vst.oldPlug (size: 10512 bytes, platforms: windows)
type oldPlug struct {
	e uintptr // +0x0
	p *Plugin // +0x8
	in [][]float32 // +0x10
	out [][]float32 // +0x28
	pi []uintptr // +0x40
	po []uintptr // +0x58
	notes [256]oldNote // +0x70
	ev oldEvents // +0x2070
	time oldTime // +0x2890
	busy atomic.Bool // +0x28e8
	open bool // +0x28ec
	shown bool // +0x28ed
	dir *uint8 // +0x28f0
	keep []uint8 // +0x28f8
}

// ============================================================================
// Recovered Function Map (20 symbols in vst/old.go)
// ============================================================================
//     L0071-L0071 (   32 B)  howiestudio/vst.init.func1
// L0076-L0154 ( 2368 B)  howiestudio/vst.oldHost
// L0161-L0167 (  768 B)  howiestudio/vst.(*oldPlug).do
//     L0164-L0164 (  192 B)  howiestudio/vst.(*oldPlug).do.func1
// L0169-L0172 (  288 B)  howiestudio/vst.(*oldPlug).str
// L0176-L0189 (  800 B)  howiestudio/vst.oldMake
// L0193-L0211 (  864 B)  howiestudio/vst.OldClasses
// L0216-L0228 (  352 B)  howiestudio/vst.newOld
// L0231-L0263 ( 1664 B)  howiestudio/vst.(*oldPlug).start
// L0266-L0272 (  128 B)  howiestudio/vst.(*oldPlug).stop  func()
// L0279-L0334 ( 2272 B)  howiestudio/vst.(*oldPlug).process
// L0337-L0350 (  640 B)  howiestudio/vst.(*oldPlug).state  func() []uint8
// L0352-L0371 (  704 B)  howiestudio/vst.(*oldPlug).setState  func([]uint8) bool
// L0373-L0375 (  160 B)  howiestudio/vst.(*oldPlug).get
// L0377-L0379 (  192 B)  howiestudio/vst.(*oldPlug).set
// L0380-L0386 (  672 B)  howiestudio/vst.(*oldPlug).params
// L0390-L0397 (  224 B)  howiestudio/vst.(*oldPlug).size
// L0399-L0406 (  160 B)  howiestudio/vst.(*oldPlug).look
// L0408-L0413 (  384 B)  howiestudio/vst.(*oldPlug).attach  func(uintptr) bool
// L0421-L0429 (  192 B)  howiestudio/vst.(*oldPlug).close  func()
