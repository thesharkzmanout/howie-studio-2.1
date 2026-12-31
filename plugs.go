// Recovered from Howie Studio (howiestudio/plugs.go)
// Platforms: darwin, linux, windows
package main

import (
	"sync"
	"sync/atomic"
)

// main.PlugRef (size: 120 bytes, platforms: darwin, linux, windows)
type PlugRef struct {
	ID string // +0x0
	Name string // +0x10
	Vendor string // +0x20
	Sub string `json:",omitempty"` // +0x30
	File string `json:",omitempty"` // +0x40
	Key string `json:",omitempty"` // +0x50
	State []uint8 `json:",omitempty"` // +0x60
}

// main.plugFX (size: 168 bytes, platforms: darwin, linux, windows)
type plugFX struct {
	ref PlugRef // +0x0
	q atomic.Pointer[plugProc] // +0x78
	mu sync.Mutex // +0x80
	begun atomic.Bool // +0x88
	fail atomic.Value // +0x90
	used atomic.Int64 // +0xa0
}

// ============================================================================
// Recovered Function Map (55 symbols in plugs.go)
// ============================================================================
// L0034-L0034 (   96 B)  main.(*PlugRef).inst  func() bool
// L0037-L0051 (  960 B)  main.(*PlugRef).kind  func() string
// L0061-L0072 (  736 B)  main.keepState
//     L0068-L0068 (   64 B)  main.keepState.deferwrap1
// L0074-L0077 (  320 B)  main.stateOf
//     L0076-L0076 (   64 B)  main.stateOf.deferwrap1
// L0081-L0089 (  352 B)  main.(*PlugRef).take
//     L0107-L0111 (  224 B)  main.init.func150
//     L0107-L0111 (  224 B)  main.init.func151
// L0130-L0130 (   96 B)  main.plugCache
// L0133-L0165 ( 2336 B)  main.regPlug
//     L0142-L0142 (  192 B)  main.regPlug.func1
// L0168-L0178 (  832 B)  main.lostPlug
// L0180-L0180 (   32 B)  main.noFX
//     L0180-L0180 (   32 B)  main.noFX.func1
// L0185-L0194 (  544 B)  main.putDef
//     L0187-L0187 (   64 B)  main.putDef.deferwrap1
// L0197-L0225 ( 3168 B)  main.(*Project).plugKeys  func() []string
// L0229-L0244 (  448 B)  main.warmPlugs
//     L0234-L0234 (  224 B)  main.warmPlugs.func1
// L0246-L0261 (  384 B)  main.plugByName
// L0265-L0283 (  768 B)  main.loadPlugs
// L0286-L0375 (  192 B)  main.(*App).findPlugs
//     L0290-L0374 ( 4032 B)  main.(*App).findPlugs.func1
//     L0291-L0291 (   32 B)  main.(*App).findPlugs.func1.deferwrap1
// L0298-L0315 (  896 B)  main.(*App).findPlugs.func1.1
// L0358-L0364 (  416 B)  main.(*App).findPlugs.func1.2
// L0367-L0373 (  352 B)  main.(*App).findPlugs.func1.3
// L0376-L0376 (  128 B)  main.isDLL
// L0379-L0388 (  224 B)  main.oldPlugFile
// L0392-L0437 ( 2528 B)  main.dllNames
//     L0393-L0393 (   32 B)  main.dllNames.func1
//     L0398-L0398 (   64 B)  main.dllNames.deferwrap1
// L0439-L0439 (   96 B)  main.isFile
// L0458-L0465 (  320 B)  main.newPlugFX
// L0469-L0500 ( 1440 B)  main.(*plugFX).start  func()
//     L0471-L0471 (   64 B)  main.(*plugFX).start.deferwrap1
// L0501-L0516 (  416 B)  main.(*plugFX).stop  func()
//     L0511-L0514 (  160 B)  main.(*plugFX).stop.func1
// L0519-L0535 (  384 B)  main.(*plugFX).trouble
// L0539-L0542 (   64 B)  main.(*plugFX).Latency  func([]float64) int
// L0544-L0559 (  640 B)  main.(*plugFX).through
// L0561-L0565 (  288 B)  main.(*plugFX).Run  func([]float32, []float32, []float64, *FxCtx)
// L0570-L0586 ( 1376 B)  main.plugsOf
// L0591-L0600 (  128 B)  main.(*App).plugTurned
//     L0595-L0597 (   64 B)  main.(*App).plugTurned.func1
// L0603-L0644 ( 1184 B)  main.(*App).plugTick
//     L0610-L0624 (  320 B)  main.(*App).plugTick.func1
//     L0625-L0631 (  288 B)  main.(*App).plugTick.func2
//     L0628-L0628 (   64 B)  main.(*App).plugTick.func2.gowrap1
// L0647-L0666 (  608 B)  main.(*App).plugNews
// L0670-L0681 (  192 B)  main.(*App).plugSync
//     L0675-L0680 (  256 B)  main.(*App).plugSync.func1
// L0685-L0695 (  544 B)  main.quitPlugs
// L0698-L0703 (  288 B)  main.(*App).openPlug
