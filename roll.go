// Recovered from Howie Studio (howiestudio/roll.go)
// Platforms: darwin, linux, windows
package main

// main.rollUI (size: 384 bytes, platforms: darwin, linux, windows)
type rollUI struct {
	trk int // +0x0
	t0 float64 // +0x8
	ppb float64 // +0x10
	sy float64 // +0x18
	rh float64 // +0x20
	shown int // +0x28
	midP int // +0x30
	stay int // +0x38
	tool int // +0x40
	ourType bool // +0x48
	ourTool int // +0x50
	mute bool // +0x58
	fold bool // +0x59
	focus bool // +0x5a
	grid int // +0x60
	long float64 // +0x68
	held float64 // +0x70
	cb []Note // +0x78
	ping int // +0x90
	pingT float64 // +0x98
	ring []int // +0xa0
	ringTrk int // +0xb8
	ringT float64 // +0xc0
	drag string // +0xc8
	x float64 // +0xd8
	y float64 // +0xe0
	at float64 // +0xe8
	c *Clip // +0xf0
	i int // +0xf8
	row int // +0x100
	moved bool // +0x108
	tog bool // +0x109
	auto bool // +0x10a
	was map[*Clip][]Note // +0x110
	rowsTrk int // +0x118
	rhNow float64 // +0x120
	rowsAt []int // +0x128
	view [4]float64 // +0x140
	ran bool // +0x160
	from float64 // +0x168
	headWas float64 // +0x170
	find func(float64, float64) (*Clip, int, string) // +0x178
}

// ============================================================================
// Recovered Function Map (81 symbols in roll.go)
// ============================================================================
// L0073-L0090 (  544 B)  main.(*rollUI).rowsNew
// L0093-L0099 (  288 B)  main.(*Clip).shown
// L0103-L0146 ( 2752 B)  main.(*App).rows
// L0150-L0161 (  160 B)  main.(*App).smartRoll
// L0176-L0189 (  416 B)  main.(*App).setRollLook
// L0190-L0199 (  704 B)  main.(*App).rollLookMenu
//     L0196-L0196 (   64 B)  main.(*App).rollLookMenu.func1
// L0200-L0203 (  224 B)  main.(*App).rowsAll
//     L0202-L0202 (   32 B)  main.(*App).rowsAll.func1
// L0205-L0223 ( 1376 B)  main.(*App).rowName
// L0228-L0253 (  448 B)  main.(*App).eachSel
//     L0238-L0252 ( 1024 B)  main.(*App).eachSel.func1
// L0272-L0295 ( 1024 B)  main.(*App).clipAt
// L0300-L0360 ( 2912 B)  main.(*App).settle
// L0363-L0369 (  256 B)  main.(*App).hear
// L0371-L0376 (  160 B)  main.(*App).quietPing
// L0378-L0908 (26304 B)  main.(*App).rollTab
//     L0464-L0473 (  480 B)  main.(*App).rollTab.func1
//     L0487-L0496 (  768 B)  main.(*App).rollTab.func2
//     L0570-L0570 (   32 B)  main.(*App).rollTab.func5
//     L0642-L0642 (   64 B)  main.(*App).rollTab.func8
//     L0686-L0717 ( 1632 B)  main.(*App).rollTab.func9
//     L0731-L0759 (  960 B)  main.(*App).rollTab.func10
// L0911-L0917 (  352 B)  main.(*App).takeNow
//     L0916-L0916 (   64 B)  main.(*App).takeNow.deferwrap1
// L0920-L1034 ( 7264 B)  main.(*App).rollTools
//     L0966-L0973 (  128 B)  main.(*App).rollTools.func1
// L0972-L0972 (  192 B)  main.(*App).rollTools.func1.1
//     L1000-L1000 (   32 B)  main.(*App).rollTools.func2
// L1042-L1074 ( 1376 B)  main.(*App).noteActs
//     L1044-L1050 (  768 B)  main.(*App).noteActs.func1
//     L1053-L1062 (  128 B)  main.(*App).noteActs.func2
// L1058-L1061 (  320 B)  main.(*App).noteActs.func2.1
//     L1063-L1068 (   96 B)  main.(*App).noteActs.func3
// L1064-L1066 (  320 B)  main.(*App).noteActs.func3.1
//     L1069-L1071 (  128 B)  main.(*App).noteActs.func4
// L1070-L1070 (  128 B)  main.(*App).noteActs.func4.1
//     L1072-L1072 (   96 B)  main.(*App).noteActs.func5
//     L1073-L1073 (   64 B)  main.(*App).noteActs.func6
//     L1074-L1074 (   64 B)  main.(*App).noteActs.func7
// L1079-L1095 (  544 B)  main.(*App).slideNotes
//     L1094-L1094 (   32 B)  main.(*App).slideNotes.func1
// L1096-L1108 (  160 B)  main.(*App).transpose
//     L1098-L1104 (   96 B)  main.(*App).transpose.func1
// L1109-L1114 (  256 B)  main.(*App).legato
//     L1112-L1112 (  192 B)  main.(*App).legato.func1
//     L1114-L1122 (  288 B)  main.(*App).legato.func2
// L1126-L1478 (14304 B)  main.(*App).rollMouse
//     L1144-L1148 (  128 B)  main.(*App).rollMouse.func1
//     L1150-L1150 (  128 B)  main.(*App).rollMouse.func2
//     L1160-L1187 (  448 B)  main.(*App).rollMouse.func4
// L1163-L1185 ( 2016 B)  main.(*App).rollMouse.func4.1
//     L1245-L1245 (  544 B)  main.(*App).rollMouse.func5
//     L1290-L1298 (  416 B)  main.(*App).rollMouse.func6
//     L1333-L1341 (  288 B)  main.(*App).rollMouse.func7
//     L1394-L1417 (  928 B)  main.(*App).rollMouse.func9
//     L1427-L1436 (  416 B)  main.(*App).rollMouse.func10
//     L1445-L1445 (  576 B)  main.(*App).rollMouse.func11
//     L1449-L1454 (  288 B)  main.(*App).rollMouse.func12
// L1465-L1476 (  480 B)  main.(*App).velWheel
//     L1470-L1473 (  512 B)  main.(*App).velWheel.func1
// L1480-L1497 ( 1920 B)  main.(*App).rollMenu
//     L1483-L1483 (   96 B)  main.(*App).rollMenu.func1
// L1483-L1502 (  288 B)  main.(*App).rollMenu.func1.1
//     L1483-L1485 (   64 B)  main.(*App).rollMenu.func2
//     L1494-L1515 (   96 B)  main.(*App).rollMenu.func3
//     L1494-L1494 (   64 B)  main.(*App).rollMenu.func4
//     L1495-L1495 (  160 B)  main.(*App).rollMenu.func5
//     L1495-L1495 (   64 B)  main.(*App).rollMenu.func6
//     L1495-L1515 (   64 B)  main.(*App).rollMenu.func7
//     L1496-L1496 (   64 B)  main.(*App).rollMenu.func8
// L1504-L1513 (  704 B)  main.(*App).allNotes
// L1515-L1525 (  416 B)  main.(*App).delNotes.1
//     L1515-L1525 (  416 B)  main.(*App).delNotes.func1
// L1527-L1544 ( 1184 B)  main.(*App).copyNotes
// L1545-L1568 (  352 B)  main.(*App).pasteNotes
//     L1553-L1567 ( 1280 B)  main.(*App).pasteNotes.func1
// L1569-L1588 (  896 B)  main.(*App).dupNotes
// L1591-L1637 ( 1600 B)  main.(*App).rollKey
//     L1630-L1630 (  160 B)  main.(*App).rollKey.func1
//     L1631-L1631 (   64 B)  main.(*App).rollKey.func2
