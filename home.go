// Recovered from Howie Studio (howiestudio/home.go)
// Platforms: darwin, linux, windows
package main

import "time"

// main.libItem (size: 72 bytes, platforms: darwin, linux, windows)
type libItem struct {
	path string // +0x0
	name string // +0x10
	t time.Time // +0x20
	mb float64 // +0x38
	info *libInfo // +0x40
}

// ============================================================================
// Recovered Function Map (80 symbols in home.go)
// ============================================================================
// L0043-L0063 (  608 B)  main.(*App).goHome
//     L0061-L0061 (  192 B)  main.(*App).goHome.func1
// L0079-L0109 (  384 B)  main.(*App).homeScan
//     L0088-L0108 (  608 B)  main.(*App).homeScan.func1
// L0091-L0093 (  128 B)  main.(*App).homeScan.func1.1
// L0099-L0099 (  160 B)  main.(*App).homeScan.func1.2
// L0102-L0107 (   64 B)  main.(*App).homeScan.func1.3
// L0112-L0139 (  832 B)  main.(*App).songs
//     L0125-L0128 (   32 B)  main.(*App).songs.func1
//     L0130-L0137 (  416 B)  main.(*App).songs.func2
// L0150-L0164 (  672 B)  main.sinceText
// L0168-L0181 (  384 B)  main.(*App).openSong
//     L0180-L0180 (   64 B)  main.(*App).openSong.func1
// L0184-L0194 (  224 B)  main.(*App).swap
// L0196-L0231 ( 1888 B)  main.(*App).songMove
// L0234-L0278 ( 2944 B)  main.(*App).songMenu
//     L0237-L0241 (  384 B)  main.(*App).songMenu.func1
//     L0241-L0249 (  736 B)  main.(*App).songMenu.func2
// L0242-L0248 (  256 B)  main.(*App).songMenu.func2.1
//     L0251-L0251 (   64 B)  main.(*App).songMenu.func3
//     L0251-L0251 (   64 B)  main.(*App).songMenu.func4
//     L0252-L0258 (  960 B)  main.(*App).songMenu.func5
// L0253-L0257 (  448 B)  main.(*App).songMenu.func5.1
//     L0259-L0259 (   64 B)  main.(*App).songMenu.func6
//     L0260-L0260 (   64 B)  main.(*App).songMenu.func7
//     L0262-L0262 (   64 B)  main.(*App).songMenu.func8
//     L0264-L0274 (  224 B)  main.(*App).songMenu.func9
// L0265-L0273 (  352 B)  main.(*App).songMenu.func9.1
// L0267-L0272 (  224 B)  main.(*App).songMenu.func9.1.1
//     L0276-L0276 (   64 B)  main.(*App).songMenu.func10
//     L0278-L0285 (  416 B)  main.(*App).songMenu.func11
// L0289-L0298 (  256 B)  main.(*App).dropSong
// L0300-L0322 ( 1696 B)  main.(*App).showMenu
//     L0317-L0317 (   32 B)  main.(*App).showMenu.func1
// L0325-L0329 (  160 B)  main.(*App).pickCover
// L0330-L0341 (  672 B)  main.(*App).coverFrom
// L0342-L0357 (  384 B)  main.(*App).setCover
//     L0346-L0356 (  224 B)  main.(*App).setCover.func1
// L0348-L0355 (  608 B)  main.(*App).setCover.func1.1
// L0368-L0400 (  384 B)  main.(*App).startNew
//     L0375-L0399 ( 2144 B)  main.(*App).startNew.func1
// L0403-L0451 ( 1440 B)  main.(*App).newDlg
//     L0407-L0407 (   64 B)  main.(*App).newDlg.func1
//     L0413-L0450 ( 1440 B)  main.(*App).newDlg.func2
// L0417-L0425 ( 1280 B)  main.(*App).newDlg.func2.1
// L0454-L0465 ( 2272 B)  main.(*App).bringIn
// L0467-L0489 (  640 B)  main.(*App).openFile
//     L0470-L0470 (   64 B)  main.(*App).openFile.func1
//     L0479-L0487 (  832 B)  main.(*App).openFile.func2
// L0492-L0516 (  928 B)  main.(*App).homeDrop
//     L0510-L0515 (  160 B)  main.(*App).homeDrop.func1
// L0520-L0569 ( 2176 B)  main.(*App).homeKeys
// L0572-L0587 (  416 B)  main.(*App).nextSong
// L0592-L0660 ( 3456 B)  main.(*App).songWave
// L0663-L0681 ( 1248 B)  main.(*App).playKey
// L0684-L0696 (  672 B)  main.(*App).spin
// L0699-L0704 (  448 B)  main.(*App).dance
// L0707-L0715 (  480 B)  main.(*App).artBox
// L0718-L0731 (  576 B)  main.(*libItem).facts
// L0735-L0767 (  640 B)  main.(*App).homeTick
// L0769-L0776 (   96 B)  main.(*App).home
// L0779-L1058 (12736 B)  main.(*App).pcHome
//     L0830-L0839 (  192 B)  main.(*App).pcHome.func1
//     L0927-L0927 (   64 B)  main.(*App).pcHome.func2
//     L0966-L1047 ( 5504 B)  main.(*App).pcHome.func3
// L1061-L1069 (  384 B)  main.(*App).homeHowie
// L1071-L1105 ( 1216 B)  main.(*App).emptyHome
// L1108-L1164 ( 4608 B)  main.(*App).songCard
// L1165-L1171 (  288 B)  main.minSec
// L1175-L1240 ( 3200 B)  main.(*App).playerBar
//     L1233-L1233 (   64 B)  main.(*App).playerBar.func1
// L1235-L1239 (  224 B)  main.(*App).setLevel
// L1243-L1406 ( 5728 B)  main.(*App).phHome
//     L1306-L1330 (  960 B)  main.(*App).phHome.func1
//     L1339-L1379 ( 2336 B)  main.(*App).phHome.func2
// L1409-L1415 (  352 B)  main.(*App).phKeepTick
//     L1413-L1413 (  192 B)  main.(*App).phKeepTick.func1
// L1418-L1441 ( 1984 B)  main.(*App).phMini
// L1444-L1533 ( 4608 B)  main.(*App).phSongPage
// L1536-L1547 (  320 B)  main.(*App).pageStep
