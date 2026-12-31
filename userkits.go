// Recovered from Howie Studio (howiestudio/userkits.go)
// Platforms: darwin, linux, windows
package main

// main.userKit (size: 56 bytes, platforms: darwin, linux, windows)
type userKit struct {
	name string // +0x0
	dir string // +0x10
	items []kitItem // +0x20
}

// ============================================================================
// Recovered Function Map (56 symbols in userkits.go)
// ============================================================================
// L0024-L0024 (   96 B)  main.kitsDir
// L0047-L0086 ( 2592 B)  main.kitKind
// L0090-L0110 (  928 B)  main.kitLike
//     L0109-L0109 (   64 B)  main.kitLike.func1
// L0114-L0142 ( 1312 B)  main.peekKit
//     L0118-L0125 (  736 B)  main.peekKit.func1
//     L0136-L0136 (   64 B)  main.peekKit.deferwrap1
// L0146-L0260 ( 6304 B)  main.addKit
//     L0159-L0159 (   64 B)  main.addKit.deferwrap1
//     L0170-L0178 (  640 B)  main.addKit.func1
// L0175-L0175 (   64 B)  main.addKit.func1.1
//     L0185-L0185 (   64 B)  main.addKit.deferwrap2
// L0262-L0282 (  928 B)  main.readKit
//     L0264-L0270 (  928 B)  main.readKit.func1
//     L0276-L0280 (  352 B)  main.readKit.func2
// L0284-L0295 (  480 B)  main.loadKits
//     L0294-L0294 (  128 B)  main.loadKits.func1
// L0309-L0319 ( 2304 B)  main.(*userKit).sum  func() string
// L0323-L0335 ( 2080 B)  main.(*userKit).forRows
// L0339-L0356 ( 2272 B)  main.(*userKit).forPads
// L0371-L0377 (  480 B)  main.kitPad
// L0381-L0431 (  288 B)  main.(*App).useKit
//     L0383-L0430 (  640 B)  main.(*App).useKit.func1
// L0390-L0396 (  640 B)  main.(*App).useKit.func1.1
// L0408-L0429 ( 1408 B)  main.(*App).useKit.func1.2
// L0418-L0428 ( 1184 B)  main.(*App).useKit.func1.2.1
// L0438-L0471 (  288 B)  main.(*App).addKitUI
//     L0442-L0470 (  576 B)  main.(*App).addKitUI.func1
// L0446-L0446 (   96 B)  main.(*App).addKitUI.func1.1
// L0453-L0552 ( 2528 B)  main.(*App).addKitUI.func1.2
// L0474-L0493 ( 1024 B)  main.looseKit
// L0497-L0532 (  160 B)  main.(*App).hearKit
//     L0498-L0531 ( 1920 B)  main.(*App).hearKit.func1
// L0525-L0530 (  224 B)  main.(*App).hearKit.func1.1
// L0533-L0549 (  928 B)  main.(*App).pickKits
// L0552-L0585 ( 1760 B)  main.(*App).kitDone.1
// L0562-L0568 (  128 B)  main.(*App).kitDone.1.1
// L0589-L0631 ( 4736 B)  main.(*App).rowMenu
//     L0591-L0639 (  448 B)  main.(*App).rowMenu.func1
//     L0594-L0594 (   64 B)  main.(*App).rowMenu.func2
//     L0594-L0594 (   64 B)  main.(*App).rowMenu.func3
//     L0594-L0594 (   64 B)  main.(*App).rowMenu.func4
//     L0594-L0594 (   64 B)  main.(*App).rowMenu.func5
//     L0615-L0615 (   96 B)  main.(*App).rowMenu.func6
//     L0622-L0626 (  384 B)  main.(*App).rowMenu.func7
//     L0628-L0628 (   96 B)  main.(*App).rowMenu.func8
// L0628-L0628 (   96 B)  main.(*App).rowMenu.func8.1
// L0633-L0639 (  640 B)  main.(*App).dropRow
// L0639-L0665 (  448 B)  main.(*App).putRow.1
//     L0639-L0665 (  448 B)  main.(*App).putRow.func1
// L0641-L0664 (  576 B)  main.(*App).putRow.1.1
// L0641-L0664 (  576 B)  main.(*App).putRow.func1.1
// L0650-L0661 (  704 B)  main.(*App).putRow.1.1.1
// L0650-L0661 (  704 B)  main.(*App).putRow.func1.1.1
// L0670-L0675 (   64 B)  main.kitCount
// L0679-L0692 (  704 B)  main.(*App).newKit
