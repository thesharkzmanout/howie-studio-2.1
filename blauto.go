// Recovered from Howie Studio (howiestudio/blauto.go)
// Platforms: darwin, linux, windows
package main

// main.Project (size: 496 bytes, platforms: darwin, linux, windows)
type Project struct {
	Name string // +0x0
	BPM float64 // +0x10
	Sig int // +0x18
	Key int // +0x20
	Scale int // +0x28
	Tracks []*Track // +0x30
	Buses []*Track // +0x48
	Master *Track // +0x60
	Mst Master // +0x68
	CycleOn bool // +0xe0
	CycleA float64 // +0xe8
	CycleB float64 // +0xf0
	Notes string // +0xf8
	Markers []Marker // +0x108
	NextID int // +0x120
	Srcs []*Src // +0x128
	Custom []*CustomFx `json:",omitempty"` // +0x140
	Thumb []uint8 `json:",omitempty"` // +0x158
	Dur float64 `json:",omitempty"` // +0x170
	Ending int `json:",omitempty"` // +0x178
	HistIn string `json:",omitempty"` // +0x180
	hist *history // +0x190
	auto bool // +0x198
	lost int // +0x1a0
	kept []string // +0x1a8
	Ver int `json:",omitempty"` // +0x1c0
	Jam *jamRef `json:",omitempty"` // +0x1c8
	jam *jamRef // +0x1d0
	cover []uint8 // +0x1d8
}

// ============================================================================
// Recovered Function Map (16 symbols in blauto.go)
// ============================================================================
// L0019-L0045 ( 2112 B)  main.blPoints
//     L0044-L0044 (   96 B)  main.blPoints.func1
// L0050-L0085 ( 1728 B)  main.blLane
// L0089-L0163 ( 7648 B)  main.(*Project).blAuto
//     L0101-L0106 (  192 B)  main.(*Project).blAuto.func2.func1
//     L0109-L0113 (  128 B)  main.(*Project).blAuto.func3
//     L0122-L0122 (  288 B)  main.(*Project).blAuto.func5
//     L0123-L0123 (   32 B)  main.(*Project).blAuto.func6
//     L0124-L0124 (   32 B)  main.(*Project).blAuto.func7
//     L0135-L0135 (  288 B)  main.(*Project).blAuto.func8
// L0168-L0249 ( 3296 B)  main.(*Project).blKnob
//     L0174-L0179 (  320 B)  main.(*Project).blKnob.func1
//     L0188-L0188 (   32 B)  main.(*Project).blKnob.func2
//     L0190-L0204 (  672 B)  main.(*Project).blKnob.func3
//     L0231-L0236 (  352 B)  main.(*Project).blKnob.func5
//     L0241-L0246 (  160 B)  main.(*Project).blKnob.func6
