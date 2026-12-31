// Recovered from Howie Studio (howiestudio/latency.go)
// Platforms: darwin, linux, windows
package main

import (
	"sync"
	"sync/atomic"
)

// main.lateProbe (size: 80 bytes, platforms: darwin, linux, windows)
type lateProbe struct {
	mu sync.Mutex // +0x0
	pos int64 // +0x8
	in []float32 // +0x10
	maps []float64 // +0x28
	wait int64 // +0x40
	step atomic.Int32 // +0x48
	done atomic.Bool // +0x4c
}

// ============================================================================
// Recovered Function Map (17 symbols in latency.go)
// ============================================================================
// L0043-L0063 (  480 B)  main.(*lateProbe).speak
//     L0046-L0046 (   64 B)  main.(*lateProbe).speak.deferwrap1
// L0066-L0080 (  736 B)  main.(*lateProbe).hear
//     L0068-L0068 (   64 B)  main.(*lateProbe).hear.deferwrap1
// L0082-L0090 (  320 B)  main.median
// L0095-L0148 ( 1504 B)  main.(*lateProbe).answer
//     L0097-L0097 (   64 B)  main.(*lateProbe).answer.deferwrap1
// L0166-L0169 (  288 B)  main.(*App).setNudge
// L0171-L0194 (  608 B)  main.(*App).lateGo
//     L0172-L0184 (  352 B)  main.(*App).lateGo.func1
// L0195-L0198 (   96 B)  main.(*App).lateStop
// L0201-L0226 (  768 B)  main.(*App).lateTick
// L0228-L0301 (  672 B)  main.(*App).lateDlg
// L0231-L0300 ( 3968 B)  main.(*App).lateDlg.1
//     L0231-L0300 ( 4640 B)  main.(*App).lateDlg.func1
// L0259-L0259 (   96 B)  main.(*App).lateDlg.1.1
// L0259-L0259 (   96 B)  main.(*App).lateDlg.func1.1
