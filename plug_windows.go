// Recovered from Howie Studio (howiestudio/plug_windows.go)
// Platforms: windows
package main

import (
	"time"
	"howiestudio/vst"
)

// main.plugWin (size: 72 bytes, platforms: windows)
type plugWin struct {
	h uintptr // +0x0
	p *vst.Plugin // +0x8
	boss uint32 // +0x10
	made bool // +0x14
	style uintptr // +0x18
	top bool // +0x20
	mine bool // +0x21
	gone bool // +0x22
	last time.Time // +0x28
	seen *plugHost // +0x40
}

// main.winBell (size: 8 bytes, platforms: windows)
type winBell uintptr

// ============================================================================
// Recovered Function Map (30 symbols in plug_windows.go)
// ============================================================================
// L0052-L0052 (  128 B)  main.winBell.Ring  func()
// L0053-L0055 (  160 B)  main.winBell.Wait  func(int) bool
// L0060-L0072 (  832 B)  main.shared
// L0077-L0164 (  128 B)  main.init.14
//     L0078-L0111 ( 1440 B)  main.init.14.func1
// L0100-L0105 (  128 B)  main.init.14.func1.1
// L0106-L0109 (  192 B)  main.init.14.func1.2
//     L0110-L0110 (  288 B)  main.init.14.func1.gowrap1
//     L0113-L0162 ( 1120 B)  main.init.14.func2
// L0127-L0137 (  640 B)  main.init.14.func2.1
//     L0149-L0149 (   64 B)  main.init.14.func2.gowrap1
//     L0164-L0174 ( 1408 B)  main.init.14.func3
// L0183-L0281 ( 3424 B)  main.plugMain
//     L0202-L0205 (  128 B)  main.plugMain.func1
//     L0207-L0216 (  448 B)  main.plugMain.func2
//     L0218-L0218 (   64 B)  main.plugMain.func3
//     L0247-L0253 (  800 B)  main.plugMain.func4
//     L0249-L0249 (   64 B)  main.plugMain.func4.deferwrap1
//     L0269-L0269 (  128 B)  main.plugMain.func5
//     L0270-L0273 (  128 B)  main.plugMain.func6
//     L0274-L0277 (  160 B)  main.plugMain.func7
// L0285-L0322 ( 1536 B)  main.plugOpen
// L0343-L0360 (  384 B)  main.plugProcW
// L0363-L0369 (  160 B)  main.(*plugWin).dpi  func() uintptr
// L0373-L0383 (  512 B)  main.(*plugWin).size  func(int, int)
// L0385-L0435 ( 1952 B)  main.(*plugWin).open  func(*vst.Plugin, string) error
//     L0415-L0415 (   96 B)  main.(*plugWin).open.func1
// L0437-L0445 (  192 B)  main.(*plugWin).shut  func(*vst.Plugin)
// L0448-L0481 (  608 B)  main.(*plugWin).pump  func(int) bool
// L0485-L0507 (  736 B)  main.(*plugWin).stay  func()
