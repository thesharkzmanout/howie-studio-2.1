//go:build windows

// Recovered from Howie Studio (howiestudio/win_com.go)
// Platforms: windows
package main

// main.stream (size: 72 bytes, platforms: windows)
type stream struct {
	cl uintptr // +0x0
	svc uintptr // +0x8
	ev uintptr // +0x10
	frames uint32 // +0x18
	name string // +0x20
	lat int // +0x30
	conv *micConv // +0x38
	vol uintptr // +0x40
}

// ============================================================================
// Recovered Function Map (58 symbols in win_com.go)
// ============================================================================
// L0031-L0035 (  256 B)  main.com
// L0037-L0041 (   64 B)  main.rel
// L0048-L0050 (  128 B)  main.p
// L0083-L0099 (  160 B)  main.fmtFloat
// L0112-L0125 (  512 B)  main.setAu
// L0127-L0142 (  576 B)  main.devName
//     L0132-L0132 (   64 B)  main.devName.deferwrap1
// L0146-L0158 (  576 B)  main.devNames
// L0160-L0169 (  512 B)  main.setNames
//     L0162-L0162 (   64 B)  main.setNames.deferwrap1
// L0173-L0207 ( 1792 B)  main.openDev
//     L0178-L0178 (   64 B)  main.openDev.deferwrap1
//     L0188-L0188 (   64 B)  main.openDev.deferwrap2
// L0210-L0217 (  224 B)  main.devID
// L0228-L0232 (  320 B)  main.setOpen
// L0233-L0276 ( 1760 B)  main.watchDevices
// L0291-L0314 (  704 B)  main.(*stream).slider
// L0317-L0327 (  256 B)  main.(*stream).close  func()
// L0328-L0410 ( 3424 B)  main.openStream
//     L0333-L0333 (   64 B)  main.openStream.deferwrap1
// L0414-L0421 (  544 B)  main.micWhy
// L0423-L0431 (  256 B)  main.rtThread
// L0436-L0471 (  352 B)  main.restartAudio
//     L0438-L0438 (   64 B)  main.restartAudio.func1
//     L0440-L0443 (  160 B)  main.restartAudio.func2
// L0441-L0441 (  192 B)  main.restartAudio.func2.1
//     L0441-L0441 (   64 B)  main.restartAudio.func2.1.deferwrap1
// L0442-L0442 (  192 B)  main.restartAudio.func2.2
//     L0442-L0442 (   64 B)  main.restartAudio.func2.2.deferwrap1
//     L0444-L0448 (  160 B)  main.restartAudio.func3
// L0447-L0447 (   32 B)  main.restartAudio.func3.1
//     L0453-L0470 (  512 B)  main.restartAudio.func4
//     L0456-L0456 (   64 B)  main.restartAudio.func4.deferwrap1
//     L0458-L0458 (   64 B)  main.restartAudio.func4.deferwrap2
// L0463-L0467 (  736 B)  main.restartAudio.func4.1
// L0472-L0480 (  224 B)  main.stopAudio
//     L0475-L0475 (   64 B)  main.stopAudio.func1
// L0482-L0506 (  512 B)  main.playLoop
//     L0493-L0493 (  160 B)  main.playLoop.func1
// L0512-L0568 ( 3008 B)  main.playOnce
//     L0520-L0520 (   64 B)  main.playOnce.deferwrap1
//     L0536-L0536 (  224 B)  main.playOnce.func1
// L0570-L0598 (  480 B)  main.capLoop
// L0599-L0681 ( 3616 B)  main.capOnce
//     L0604-L0604 (   64 B)  main.capOnce.deferwrap1
// L0693-L0735 ( 2240 B)  main.waveOut
//     L0699-L0699 (   96 B)  main.waveOut.deferwrap1
//     L0713-L0713 (  192 B)  main.waveOut.func1
// L0764-L0774 (   96 B)  main.mfUp
//     L0765-L0773 (  416 B)  main.mfUp.func1
// L0776-L0779 (   96 B)  main.mfThread
//     L0779-L0779 (  128 B)  main.mfThread.func1
// L0782-L0850 ( 4096 B)  main.platDecode
//     L0791-L0791 (   64 B)  main.platDecode.deferwrap1
// L0853-L0940 ( 4256 B)  main.mfEncode
//     L0864-L0869 (  128 B)  main.mfEncode.func1
//     L0872-L0872 (  128 B)  main.mfEncode.func2
//     L0873-L0880 (  448 B)  main.mfEncode.func3
