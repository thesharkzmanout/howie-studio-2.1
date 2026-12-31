// Recovered from Howie Studio (howiestudio/sampler.go)
// Platforms: darwin, linux, windows
package main

// main.Inst (size: 192 bytes, platforms: darwin, linux, windows)
type Inst struct {
	Kind int // +0x0
	Snd string // +0x8
	Pads []*Pad `json:",omitempty"` // +0x18
	Pats []*Pat `json:",omitempty"` // +0x30
	Kit string `json:",omitempty"` // +0x48
	Cur int // +0x58
	Oct int // +0x60
	Det float64 `json:",omitempty"` // +0x68
	Slide bool `json:",omitempty"` // +0x70
	Smart bool `json:",omitempty"` // +0x71
	Chord int `json:",omitempty"` // +0x78
	Spread int `json:",omitempty"` // +0x80
	Strum float64 `json:",omitempty"` // +0x88
	StrumWay int `json:",omitempty"` // +0x90
	Arp int `json:",omitempty"` // +0x98
	ArpDiv int `json:",omitempty"` // +0xa0
	ArpOct int `json:",omitempty"` // +0xa8
	Plug *PlugRef `json:",omitempty"` // +0xb0
	pfx *plugFX // +0xb8
}

// ============================================================================
// Recovered Function Map (99 symbols in sampler.go)
// ============================================================================
// L0026-L0027 (  224 B)  main.newPad
// L0031-L0056 (  480 B)  main.(*App).setPad
//     L0041-L0055 (  640 B)  main.(*App).setPad.func1
// L0059-L0077 ( 1056 B)  main.noteOf
// L0081-L0114 (  832 B)  main.pitchNow
//     L0119-L0135 (  576 B)  main.(*App).loadPads.func1
// L0123-L0133 (  256 B)  main.(*App).loadPads.func1.1
// L0137-L0141 (  384 B)  main.(*App).pickPad
// L0144-L0176 ( 2112 B)  main.(*App).padRec
//     L0165-L0165 (   64 B)  main.(*App).padRec.func1
// L0179-L0221 ( 1184 B)  main.padTake
// L0225-L0277 ( 1664 B)  main.hits
//     L0261-L0261 (   96 B)  main.hits.func1
// L0281-L0309 (  672 B)  main.(*App).slicePad
//     L0292-L0307 (  736 B)  main.(*App).slicePad.func1
// L0311-L0409 ( 5664 B)  main.(*App).padsTab
// L0411-L0424 ( 2240 B)  main.(*App).padMenu
//     L0414-L0414 (   64 B)  main.(*App).padMenu.func1
//     L0414-L0414 (   64 B)  main.(*App).padMenu.func2
//     L0414-L0414 (   64 B)  main.(*App).padMenu.func3
//     L0416-L0416 (  928 B)  main.(*App).padMenu.func4
// L0416-L0416 (  128 B)  main.(*App).padMenu.func4.1
// L0416-L0416 (   96 B)  main.(*App).padMenu.func4.1.1
//     L0417-L0417 (  256 B)  main.(*App).padMenu.func5
//     L0419-L0419 (  288 B)  main.(*App).padMenu.func6
// L0419-L0419 (   96 B)  main.(*App).padMenu.func6.1
//     L0421-L0421 (   96 B)  main.(*App).padMenu.func7
// L0421-L0421 (   96 B)  main.(*App).padMenu.func7.1
// L0427-L0695 (20768 B)  main.(*App).padEdit
//     L0483-L0483 (   64 B)  main.(*App).padEdit.func1
//     L0488-L0488 (  128 B)  main.(*App).padEdit.func2
// L0488-L0488 (   96 B)  main.(*App).padEdit.func2.1
//     L0496-L0496 (   64 B)  main.(*App).padEdit.func3
//     L0496-L0496 (   64 B)  main.(*App).padEdit.func4
//     L0497-L0497 (   64 B)  main.(*App).padEdit.func5
//     L0497-L0497 (   64 B)  main.(*App).padEdit.func6
// L0497-L0497 (   32 B)  main.(*App).padEdit.func6.1
//     L0498-L0498 (   64 B)  main.(*App).padEdit.func7
//     L0499-L0499 (   64 B)  main.(*App).padEdit.func8
//     L0501-L0501 (   64 B)  main.(*App).padEdit.func9
//     L0591-L0600 (  256 B)  main.(*App).padEdit.func10
//     L0612-L0612 (   96 B)  main.(*App).padEdit.func11.func1
// L0612-L0612 (   64 B)  main.(*App).padEdit.func11.func1.1
//     L0616-L0616 (   32 B)  main.(*App).padEdit.func12
//     L0617-L0617 (  160 B)  main.(*App).padEdit.func13
//     L0618-L0618 (  160 B)  main.(*App).padEdit.func14
//     L0619-L0619 (  160 B)  main.(*App).padEdit.func15
//     L0620-L0620 (  160 B)  main.(*App).padEdit.func16
//     L0621-L0621 (  160 B)  main.(*App).padEdit.func17
//     L0622-L0622 (  160 B)  main.(*App).padEdit.func18
//     L0627-L0631 (  576 B)  main.(*App).padEdit.func19
// L0629-L0629 (   96 B)  main.(*App).padEdit.func19.1
// L0629-L0629 (   32 B)  main.(*App).padEdit.func19.1.1
//     L0635-L0635 (   64 B)  main.(*App).padEdit.func20
//     L0638-L0638 (   64 B)  main.(*App).padEdit.func21
//     L0645-L0645 (   32 B)  main.(*App).padEdit.func22
//     L0657-L0657 (   64 B)  main.(*App).padEdit.func23
//     L0662-L0662 (   64 B)  main.(*App).padEdit.func24
// L0666-L0671 (  832 B)  main.(*App).groupMenu
//     L0667-L0667 (   64 B)  main.(*App).groupMenu.func1
// L0667-L0667 (   32 B)  main.(*App).groupMenu.func1.1
//     L0669-L0669 (   96 B)  main.(*App).groupMenu.func2
// L0669-L0669 (   32 B)  main.(*App).groupMenu.func2.1
// L0673-L0685 (  928 B)  main.(*App).rootMenu
//     L0674-L0681 (  448 B)  main.(*App).rootMenu.func1
// L0676-L0676 (   32 B)  main.(*App).rootMenu.func1.1
//     L0683-L0683 (   96 B)  main.(*App).rootMenu.func2
// L0683-L0683 (   32 B)  main.(*App).rootMenu.func2.1
// L0701-L0716 (  480 B)  main.(*App).padNorm
//     L0714-L0714 (  128 B)  main.(*App).padNorm.func1
// L0717-L0737 (  928 B)  main.(*App).padCrop
//     L0732-L0735 (  128 B)  main.(*App).padCrop.func1
// L0740-L0770 ( 1440 B)  main.(*App).voiceTab
//     L0754-L0754 (   32 B)  main.(*App).voiceTab.func1
// L0773-L0773 (   96 B)  main.kitDir
// L0775-L0813 ( 4000 B)  main.(*App).kitMenu
//     L0781-L0781 (   64 B)  main.(*App).kitMenu.func1
//     L0783-L0783 (   64 B)  main.(*App).kitMenu.func2
//     L0786-L0864 (  256 B)  main.(*App).kitMenu.func3
//     L0793-L0834 (  224 B)  main.(*App).kitMenu.func4
//     L0802-L0811 (  928 B)  main.(*App).kitMenu.func5
// L0803-L0810 (  832 B)  main.(*App).kitMenu.func5.1
// L0808-L0808 (   96 B)  main.(*App).kitMenu.func5.1.1
//     L0811-L0811 (   64 B)  main.(*App).kitMenu.func6
// L0811-L0811 (  128 B)  main.(*App).kitMenu.func6.1
// L0816-L0831 ( 1632 B)  main.saveKit
// L0834-L0843 (  224 B)  main.(*App).loadKit.1
// L0836-L0842 (  160 B)  main.(*App).loadKit.1.1
// L0841-L0841 (   64 B)  main.(*App).loadKit.1.1.1
// L0845-L0860 (  736 B)  main.(*Project).takeKit
// L0864-L0901 ( 1440 B)  main.(*App).starterKit.1
//     L0864-L0901 ( 1440 B)  main.(*App).starterKit.func1
// L0870-L0879 (  256 B)  main.(*App).starterKit.1.1
// L0870-L0879 (  256 B)  main.(*App).starterKit.func1.1
// L0886-L0900 (  160 B)  main.(*App).starterKit.1.2
// L0886-L0900 (  160 B)  main.(*App).starterKit.func1.2
// L0887-L0899 (  576 B)  main.(*App).starterKit.1.2.1
// L0887-L0899 (  576 B)  main.(*App).starterKit.func1.2.1
// L0903-L0921 ( 1408 B)  main.(*Inst).clone
