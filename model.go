// Recovered from Howie Studio (howiestudio/model.go)
// Platforms: darwin, linux, windows
package main

// main.Lane (size: 72 bytes, platforms: darwin, linux, windows)
type Lane struct {
	Target string // +0x0
	Pts []Pt // +0x10
	Off bool // +0x28
	now float64 // +0x30
	next float64 // +0x38
	moving bool // +0x40
}

// main.Slot (size: 184 bytes, platforms: darwin, linux, windows)
type Slot struct {
	ID int // +0x0
	Type string // +0x8
	Off bool // +0x18
	Mix float64 // +0x20
	P []float64 // +0x28
	SC int // +0x40
	Min bool `json:",omitempty"` // +0x48
	Look string `json:",omitempty"` // +0x50
	Plug *PlugRef `json:",omitempty"` // +0x60
	fx FX // +0x68
	def *FxDef // +0x78
	rp []float64 // +0x80
	dl *[2]*dly // +0x98
	bad bool // +0xa0
	lm float64 // +0xa8
	lmOn bool // +0xb0
	lv float32 // +0xb4
}

// main.Track (size: 344 bytes, platforms: darwin, linux, windows)
type Track struct {
	ID int // +0x0
	Name string // +0x8
	Kind int // +0x18
	Color int // +0x20
	Vol float64 // +0x28
	Pan float64 // +0x30
	Trim float64 // +0x38
	Mute bool // +0x40
	Solo bool // +0x41
	Arm bool // +0x42
	Mon bool // +0x43
	Input int // +0x48
	Out int // +0x50
	Sends map[int]float64 // +0x58
	PreSend bool // +0x60
	Duck []Duck `json:",omitempty"` // +0x68
	Ghost bool `json:",omitempty"` // +0x80
	Lead bool `json:",omitempty"` // +0x81
	FX []*Slot // +0x88
	FXMix float64 // +0xa0
	FXOff bool // +0xa8
	Preset string // +0xb0
	PresetSum uint64 `json:",omitempty"` // +0xc0
	Two bool `json:",omitempty"` // +0xc8
	Flip bool `json:",omitempty"` // +0xc9
	FXB []*Slot `json:",omitempty"` // +0xd0
	PresetB string `json:",omitempty"` // +0xe8
	SumB uint64 `json:",omitempty"` // +0xf8
	Clips []*Clip // +0x100
	Auto []*Lane // +0x118
	AutoShow string // +0x130
	Inst *Inst `json:",omitempty"` // +0x140
	rt *trackRT // +0x148
	look bool // +0x150
}

// ============================================================================
// Recovered Function Map (25 symbols in model.go)
// ============================================================================
// L0142-L0144 ( 1632 B)  main.newRT
// L0210-L0210 (   32 B)  main.(*Project).id  func() int
// L0227-L0233 (  576 B)  main.(*Project).track
// L0235-L0242 (  608 B)  main.(*Project).addSrc
// L0241-L0241 (   32 B)  main.(*Src).dur  func() float64
// L0247-L0247 (   32 B)  main.(*Project).keyed  func() bool
// L0256-L0265 (  608 B)  main.newProject
// L0267-L0271 (  512 B)  main.(*Project).addBus
// L0273-L0276 (  448 B)  main.(*Project).addTrack
// L0278-L0294 ( 1184 B)  main.(*Project).newSlot
// L0296-L0312 ( 1216 B)  main.(*Project).slotsFrom
// L0314-L0324 (  832 B)  main.(*Slot).state
// L0326-L0330 (  128 B)  main.(*Slot).make  func() FX
// L0332-L0351 ( 1248 B)  main.(*Slot).ready  func()
// L0354-L0424 ( 3584 B)  main.parseChain
// L0428-L0444 (  224 B)  main.(*Lane).at
// L0449-L0460 (  384 B)  main.(*Lane).play
// L0466-L0501 (  896 B)  main.(*Lane).thin  func(float64, float64, float64)
//     L0475-L0492 (  448 B)  main.(*Lane).thin.func3
// L0503-L0503 (   96 B)  main.(*Lane).sort.1
//     L0503-L0503 (   96 B)  main.(*Lane).sort.func1
// L0505-L0517 (  512 B)  main.(*Lane).write  func(float64, float64, float64)
// L0526-L0532 (  256 B)  main.(*Track).auto
// L0536-L0542 (  288 B)  main.(*Track).autoPlay
// L0572-L0581 (  256 B)  main.volDB
