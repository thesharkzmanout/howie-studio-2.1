// Recovered from Howie Studio (howiestudio/collabgap.go)
// Platforms: darwin, linux, windows
package main

// main.jamRef (size: 48 bytes, platforms: darwin, linux, windows)
type jamRef struct {
	ID string // +0x0
	Rev int // +0x10
	Told []string `json:",omitempty"` // +0x18
}

// main.jamTooBig (size: 16 bytes, platforms: darwin, linux, windows)
type jamTooBig string

// ============================================================================
// Recovered Function Map (26 symbols in collabgap.go)
// ============================================================================
// L0035-L0100 ( 4864 B)  main.(*Project).gaps
//     L0036-L0046 (  832 B)  main.(*Project).gaps.func1
//     L0047-L0111 (  640 B)  main.(*Project).gaps.func2
//     L0099-L0099 (   96 B)  main.(*Project).gaps.func3
// L0129-L0136 (  384 B)  main.some
// L0142-L0199 ( 3904 B)  main.gapTexts
// L0203-L0221 ( 1984 B)  main.printable
// L0225-L0316 ( 4000 B)  main.(*App).gapDlg
//     L0252-L0261 (  640 B)  main.(*App).gapDlg.func2
//     L0262-L0267 (   96 B)  main.(*App).gapDlg.func3
//     L0276-L0290 (  864 B)  main.(*App).gapDlg.func4
// L0278-L0278 (  128 B)  main.(*App).gapDlg.func4.1
// L0282-L0320 (  224 B)  main.(*App).gapDlg.func4.2
//     L0294-L0315 ( 1120 B)  main.(*App).gapDlg.func5
// L0307-L0320 (  224 B)  main.(*App).gapDlg.func5.1
// L0320-L0347 (  768 B)  main.(*App).printAll.1
// L0327-L0329 (  128 B)  main.(*App).printAll.1.1
// L0336-L0346 (  192 B)  main.(*App).printAll.1.2
// L0337-L0341 (  160 B)  main.(*App).printAll.1.2.1
// L0353-L0362 (  800 B)  main.(*App).jamUntold
// L0364-L0372 (  832 B)  main.(*jamRef).tell
// L0388-L0392 ( 1152 B)  main.(*App).tellLost
// L0398-L0449 ( 3488 B)  main.keepNew
// L0458-L0458 (   32 B)  main.jamTooBig.Error  func() string
// L0461-L0470 (  960 B)  main.tooBig
//     L0466-L0466 (  384 B)  main.tooBig.func1
