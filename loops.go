// Recovered from Howie Studio (howiestudio/loops.go)
// Platforms: darwin, linux, windows
package main

// main.loopDef (size: 128 bytes, platforms: darwin, linux, windows)
type loopDef struct {
	name string // +0x0
	cat string // +0x10
	snd string // +0x20
	bars int // +0x30
	beat int // +0x38
	n string // +0x40
	oct int // +0x50
	chain string // +0x58
	vol float64 // +0x68
	aka string // +0x70
}

// main.shelfItem (size: 120 bytes, platforms: darwin, linux, windows)
type shelfItem struct {
	id string // +0x0
	name string // +0x10
	info string // +0x20
	cat string // +0x30
	aka string // +0x40
	loop *loopDef // +0x50
	snd *sound // +0x58
	key int // +0x60
	file string // +0x68
}

// ============================================================================
// Recovered Function Map (21 symbols in loops.go)
// ============================================================================
// L0025-L0038 ( 1344 B)  main.chords
// L0042-L0055 ( 1152 B)  main.walk
// L0059-L0084 ( 6496 B)  main.init.10
// L0059-L0084 ( 6496 B)  main.init.11
// L0087-L0122 ( 1984 B)  main.(*loopDef).notes
// L0130-L0148 ( 2528 B)  main.(*Project).loopTrack
// L0152-L0166 (  608 B)  main.(*loopDef).audio
// L0187-L0196 (  192 B)  main.(*shelfItem).audio
// L0198-L0222 ( 2784 B)  main.shelf
// L0226-L0385 ( 2624 B)  main.(*App).loopDlg
//     L0258-L0264 (  288 B)  main.(*App).loopDlg.func1
//     L0265-L0383 ( 7808 B)  main.(*App).loopDlg.func2
// L0334-L0360 ( 3136 B)  main.(*App).loopDlg.func2.1
// L0389-L0393 (  224 B)  main.(*App).padUnder
// L0395-L0418 (  608 B)  main.(*App).tryItem
//     L0399-L0417 (  352 B)  main.(*App).tryItem.func1
// L0402-L0416 (  864 B)  main.(*App).tryItem.func1.1
// L0421-L0484 ( 1472 B)  main.(*App).useItem
//     L0441-L0441 (   64 B)  main.(*App).useItem.func1
//     L0455-L0466 ( 1312 B)  main.(*App).useItem.func2
//     L0471-L0482 (  960 B)  main.(*App).useItem.func3
