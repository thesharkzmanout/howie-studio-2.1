// Recovered from Howie Studio (howiestudio/vox.go)
// Platforms: darwin, linux, windows
package main

import (
	"sync"
	"time"
)

// main.Src (size: 248 bytes, platforms: darwin, linux, windows)
type Src struct {
	ID int // +0x0
	Name string // +0x8
	File string // +0x18
	IR bool `json:",omitempty"` // +0x28
	In string `json:",omitempty"` // +0x30
	Parts []string `json:",omitempty"` // +0x40
	parts []string // +0x58
	disk string // +0x70
	bak string // +0x80
	L []float32 `json:"-"` // +0x90
	R []float32 `json:"-"` // +0xa8
	pk *peaks // +0xc0
	proc map[string]*Src // +0xc8
	busy map[string]bool // +0xd0
	rough map[string]bool // +0xd8
	asked map[string]time.Time // +0xe0
	vm *voxMemo // +0xe8
	mu sync.Mutex // +0xf0
}

// main.VNote (size: 96 bytes, platforms: darwin, linux, windows)
type VNote struct {
	A float64 // +0x0
	V float64 // +0x8
	B float64 // +0x10
	M float64 // +0x18
	D float64 `json:",omitempty"` // +0x20
	Flat float64 `json:",omitempty"` // +0x28
	Calm float64 `json:",omitempty"` // +0x30
	G float64 `json:",omitempty"` // +0x38
	F float64 `json:",omitempty"` // +0x40
	T float64 `json:",omitempty"` // +0x48
	S float64 `json:",omitempty"` // +0x50
	Own bool `json:",omitempty"` // +0x58
}

// main.voxMap (size: 48 bytes, platforms: darwin, linux, windows)
type voxMap struct {
	m []float32 // +0x0
	lv []float32 // +0x18
}

// ============================================================================
// Recovered Function Map (32 symbols in vox.go)
// ============================================================================
// L0038-L0038 (  256 B)  main.(*VNote).same  func() bool
// L0045-L0054 (  192 B)  main.(*Clip).voxed  func() bool
// L0056-L0065 (  448 B)  main.voxKey
// L0069-L0087 ( 1184 B)  main.voxWith
//     L0086-L0086 (   96 B)  main.voxWith.func1
// L0111-L0123 (  480 B)  main.(*voxMap).low
// L0133-L0571 ( 2528 B)  main.(*voxMap).steady
//     L0155-L0571 (  800 B)  main.(*voxMap).steady.func2
// L0202-L0248 ( 1984 B)  main.voxListen
//     L0243-L0243 (   64 B)  main.voxListen.func1
// L0252-L0314 ( 2304 B)  main.voxNotes
// L0318-L0325 (  416 B)  main.voxMid
//     L0324-L0324 (   64 B)  main.voxMid.func1
// L0330-L0428 ( 3616 B)  main.voxSplit
// L0448-L0454 (  480 B)  main.(*Src).memo
//     L0450-L0450 (   64 B)  main.(*Src).memo.deferwrap1
// L0456-L0470 (  704 B)  main.(*Src).listen
//     L0459-L0459 (   64 B)  main.(*Src).listen.deferwrap1
// L0474-L0478 (  288 B)  main.(*Src).heard
//     L0477-L0477 (   64 B)  main.(*Src).heard.deferwrap1
// L0482-L0486 (  448 B)  main.(*Src).voxDone
//     L0485-L0485 (   64 B)  main.(*Src).voxDone.deferwrap1
// L0490-L0564 ( 1760 B)  main.(*Src).voxed
//     L0513-L0547 ( 2144 B)  main.(*Src).voxed.func1
//     L0553-L0559 (  192 B)  main.(*Src).voxed.func2
// L0575-L0768 ( 9312 B)  main.voxSing
//     L0581-L0581 (   96 B)  main.voxSing.func1
//     L0603-L0622 ( 1248 B)  main.voxSing.func2
//     L0604-L0604 (   64 B)  main.voxSing.func2.deferwrap1
//     L0719-L0728 (  736 B)  main.voxSing.func5
// L0772-L0906 ( 4448 B)  main.voxPhrase
//     L0779-L0810 (  512 B)  main.voxPhrase.func1
