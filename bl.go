// Recovered from Howie Studio (howiestudio/bl.go)
// Platforms: darwin, linux, windows
package main

// main.blCtl (size: 80 bytes, platforms: darwin, linux, windows)
type blCtl struct {
	n string // +0x0
	to string // +0x10
	unit string // +0x20
	opt []string // +0x30
	f func(float64, map[string]float64) // +0x48
}

// main.blFx (size: 88 bytes, platforms: darwin, linux, windows)
type blFx struct {
	look string // +0x0
	n string // +0x10
	id string // +0x20
	base map[string]float64 // +0x30
	ctl []blCtl // +0x38
	raw bool // +0x50
}

// ============================================================================
// Recovered Function Map (30 symbols in bl.go)
// ============================================================================
//     L0039-L0039 (   96 B)  main.init.func16
//     L0042-L0042 (  160 B)  main.init.func17
//     L0061-L0129 (31136 B)  main.init.func22
// L0073-L0083 (  544 B)  main.init.func22.2
// L0085-L0086 (  288 B)  main.init.func22.3
// L0086-L0086 (  160 B)  main.init.func22.3.1
// L0088-L0096 ( 2240 B)  main.init.func22.4
// L0104-L0104 (  160 B)  main.init.func22.5
// L0104-L0104 (  160 B)  main.init.func22.6
// L0104-L0104 (   96 B)  main.init.func22.7
// L0105-L0105 (   96 B)  main.init.func22.8
// L0107-L0109 (  128 B)  main.init.func22.9
// L0110-L0110 (   96 B)  main.init.func22.10
// L0111-L0111 (  192 B)  main.init.func22.11
// L0111-L0111 (  224 B)  main.init.func22.12
// L0111-L0111 (  192 B)  main.init.func22.13
// L0112-L0112 (  160 B)  main.init.func22.14
// L0112-L0112 (  160 B)  main.init.func22.15
// L0112-L0112 (  128 B)  main.init.func22.16
// L0113-L0113 (   96 B)  main.init.func22.17
// L0113-L0113 (   96 B)  main.init.func22.18
// L0114-L0114 (   96 B)  main.init.func22.19
// L0115-L0115 (  128 B)  main.init.func22.20
// L0117-L0117 (   96 B)  main.init.func22.21
// L0125-L0125 (  256 B)  main.init.func22.22
// L0134-L0154 ( 1248 B)  main.(*blFx).controls
//     L0149-L0149 (   96 B)  main.(*blFx).controls.func1
// L0158-L0177 (  608 B)  main.findBl
// L0183-L0211 (  768 B)  main.(*blCtl).value
// L0215-L0239 ( 1184 B)  main.(*blFx).state
