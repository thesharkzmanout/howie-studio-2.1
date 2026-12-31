// Recovered from Howie Studio (howiestudio/inst.go)
// Platforms: darwin, linux, windows
package main

import (
	"sync"
	"sync/atomic"
	"howiestudio/vst"
)

// main.Clip (size: 224 bytes, platforms: darwin, linux, windows)
type Clip struct {
	ID int // +0x0
	Src int // +0x8
	Name string // +0x10
	Start float64 // +0x20
	Off float64 // +0x28
	Len float64 // +0x30
	Gain float64 // +0x38
	FadeIn float64 // +0x40
	FadeOut float64 // +0x48
	Pitch float64 // +0x50
	Rate float64 // +0x58
	Det float64 `json:",omitempty"` // +0x60
	Rev bool // +0x68
	Mute bool // +0x69
	Loop float64 // +0x70
	Takes []Take `json:",omitempty"` // +0x78
	Take int // +0x90
	Notes []Note `json:",omitempty"` // +0x98
	Pat int `json:",omitempty"` // +0xb0
	Beat float64 `json:",omitempty"` // +0xb8
	Vox []VNote `json:",omitempty"` // +0xc0
	VoxSrc int `json:",omitempty"` // +0xd8
}

// main.Pat (size: 208 bytes, platforms: darwin, linux, windows)
type Pat struct {
	Bars int // +0x0
	Swing float64 // +0x8
	Steps [8][]uint8 // +0x10
}

// main.arpState (size: 40 bytes, platforms: darwin, linux, windows)
type arpState struct {
	keys []liveEv // +0x0
	left int // +0x18
	n int // +0x20
}

// main.instRT (size: 424 bytes, platforms: darwin, linux, windows)
type instRT struct {
	v []vox // +0x0
	extra []Note // +0x18
	next int64 // +0x30
	mu sync.Mutex // +0x38
	q []liveEv // +0x40
	ring atomic.Int32 // +0x58
	down [2]atomic.Uint64 // +0x60
	amb *hall // +0x70
	ambOf *sound // +0x78
	still float64 // +0x80
	arp arpState // +0x88
	late []lateKey // +0xb0
	clock int64 // +0xc8
	padAt atomic.Uint64 // +0xd0
	padN atomic.Int32 // +0xd8
	pn []vst.Note // +0xe0
	rest int // +0xf8
	ilat int // +0x100
	jam int // +0x108
	jamAt atomic.Int64 // +0x110
	hold bool // +0x118
	held map[int]bool // +0x120
	age int64 // +0x128
	revs map[int]*Src // +0x130
	bend float64 // +0x138
	bendT float64 // +0x140
	two [4][]float32 // +0x148
}

// main.vox (size: 344 bytes, platforms: darwin, linux, windows)
type vox struct {
	l []float32 // +0x0
	r []float32 // +0x18
	pos float64 // +0x30
	inc float64 // +0x38
	aim float64 // +0x40
	slN int // +0x48
	slTo float64 // +0x50
	from float64 // +0x58
	to float64 // +0x60
	la float64 // +0x68
	lb float64 // +0x70
	xf float64 // +0x78
	gl float32 // +0x80
	gr float32 // +0x84
	env float64 // +0x88
	ea float64 // +0x90
	er float64 // +0x98
	off bool // +0xa0
	dead bool // +0xa1
	still int // +0xa8
	sus float64 // +0xb0
	dk float64 // +0xb8
	key int // +0xc0
	chn int // +0xc8
	group int // +0xd0
	end int64 // +0xd8
	wait int // +0xe0
	last int // +0xe8
	once bool // +0xf0
	lp float64 // +0xf8
	z1 float64 // +0x100
	z2 float64 // +0x108
	hp float64 // +0x110
	h1 float64 // +0x118
	h2 float64 // +0x120
	age int64 // +0x128
	plug bool // +0x130
	told bool // +0x131
	vel int // +0x138
	det float64 // +0x140
	z *zone // +0x148
	bk *bank // +0x150
}

// ============================================================================
// Recovered Function Map (43 symbols in inst.go)
// ============================================================================
// L0095-L0132 ( 1888 B)  main.(*Inst).fix  func()
// L0141-L0141 (   32 B)  main.(*Clip).noted  func() bool
// L0144-L0148 (  160 B)  main.(*Track).notesOf
// L0153-L0167 (  832 B)  main.(*Pat).notes
//     L0166-L0166 (   96 B)  main.(*Pat).notes.func1
// L0183-L0190 (  160 B)  main.sortNotes
// L0184-L0188 (   96 B)  main.sortNotes.1
//     L0184-L0188 (   96 B)  main.sortNotes.func1
// L0273-L1082 ( 5984 B)  main.(*Engine).playInst
//     L0387-L0389 (  128 B)  main.(*Engine).playInst.func1
// L0406-L0429 (  768 B)  main.(*instRT).key
// L0433-L0452 (  704 B)  main.(*instRT).room
// L0455-L0492 ( 1760 B)  main.(*instRT).follow
// L0503-L0566 ( 1952 B)  main.(*Engine).instNotes
//     L0521-L0556 ( 1632 B)  main.(*Engine).instNotes.func1
// L0569-L0587 (  512 B)  main.(*instRT).slide
// L0593-L0637 ( 2560 B)  main.(*instRT).sfOn
// L0639-L0640 (  128 B)  main.velGain
// L0645-L0768 ( 3968 B)  main.(*Engine).noteOn
// L0771-L0786 (  384 B)  main.(*instRT).clear
// L0787-L0805 (  768 B)  main.(*instRT).place
// L0808-L0811 (  160 B)  main.(*vox).cut  func(int)
// L0812-L0818 (  576 B)  main.(*instRT).backwards
// L0821-L0839 (  352 B)  main.hermite
// L0842-L0984 ( 3520 B)  main.(*vox).run
// L0987-L1010 ( 1024 B)  main.(*Engine).jamOn
// L1013-L1019 (  256 B)  main.(*Engine).lag  func() int64
//     L1018-L1018 (   64 B)  main.(*Engine).lag.deferwrap1
// L1023-L1055 ( 1312 B)  main.(*Engine).chase
// L1087-L1108 ( 1024 B)  main.(*arpState).order
//     L1090-L1090 (   64 B)  main.(*arpState).order.func1
// L1110-L1153 (  736 B)  main.(*Engine).arpeggio
//     L1114-L1135 ( 1120 B)  main.(*Engine).arpeggio.func1
// L1157-L1158 (  128 B)  main.(*Engine).press
// L1160-L1160 (  128 B)  main.(*Engine).lift
// L1161-L1185 ( 1504 B)  main.(*Engine).live
// L1188-L1201 (  320 B)  main.(*Engine).hands  func(bool)
// L1202-L1221 ( 1632 B)  main.(*Engine).pedal
// L1231-L1273 ( 2208 B)  main.(*Engine).played
// L1277-L1283 (  480 B)  main.(*Engine).lap  func(int64)
// L1286-L1318 ( 1600 B)  main.(*Engine).takeNotes  func(int64) bool
// L1322-L1348 ( 1760 B)  main.(*Project).lay
// L1348-L1348 (  256 B)  main.(*Clip).own  func()
