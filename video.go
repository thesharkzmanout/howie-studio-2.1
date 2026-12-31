// Recovered from Howie Studio (howiestudio/video.go)
// Platforms: darwin, linux, windows
package main

// main.vidPic (size: 240 bytes, platforms: darwin, linux, windows)
type vidPic struct {
	W int // +0x0
	H int // +0x8
	px int // +0x10
	set vidSet // +0x18
	base []uint32 // +0x30
	pix []uint32 // +0x48
	hit uint32 // +0x60
	lite uint32 // +0x64
	move *vidGrid // +0x68
	line *vidGrid // +0x70
	dur float64 // +0x78
	ring [][2]int16 // +0x80
	smooth []float64 // +0x98
	touched []bool // +0xb0
	bw int // +0xc8
	bars int // +0xd0
	tall int // +0xd8
	barW int // +0xe0
	barGo int // +0xe8
}

// ============================================================================
// Recovered Function Map (32 symbols in video.go)
// ============================================================================
// L0024-L0029 (  192 B)  main.vidPick
// L0062-L0090 ( 1120 B)  main.vidColours
// L0094-L0284 ( 7392 B)  main.newVid
//     L0155-L0158 (  512 B)  main.newVid.func3
//     L0160-L0163 (  384 B)  main.newVid.func4
//     L0165-L0170 (  480 B)  main.newVid.func5
//     L0172-L0218 ( 2592 B)  main.newVid.func6
//     L0224-L0227 (  320 B)  main.newVid.func8
// L0288-L0347 ( 2560 B)  main.(*vidPic).step
// L0349-L0355 (  256 B)  main.(*vidPic).fall
// L0357-L0381 (  576 B)  main.(*vidPic).paint
// L0384-L0432 ( 2432 B)  main.vidLevels
// L0438-L0453 (  576 B)  main.vidWav
// L0457-L0516 ( 4032 B)  main.makeVideo
//     L0459-L0459 (   96 B)  main.makeVideo.func1
// L0524-L0544 (  928 B)  main.(*App).vidArt
// L0557-L0602 ( 3008 B)  main.(*App).vidLook
// L0605-L0705 ( 1952 B)  main.(*App).videoDlg
//     L0614-L0621 (  672 B)  main.(*App).videoDlg.func1
//     L0622-L0628 (  224 B)  main.(*App).videoDlg.func2
//     L0630-L0656 ( 1568 B)  main.(*App).videoDlg.func3
//     L0660-L0681 (  864 B)  main.(*App).videoDlg.func4
//     L0684-L0704 ( 1312 B)  main.(*App).videoDlg.func5
// L0707-L0796 ( 1088 B)  main.(*App).exportVideo
//     L0724-L0795 ( 2784 B)  main.(*App).exportVideo.func1
// L0730-L0730 (  128 B)  main.(*App).exportVideo.func1.1
// L0731-L0731 (   96 B)  main.(*App).exportVideo.func1.2
// L0757-L0757 (   96 B)  main.(*App).exportVideo.func1.3
// L0773-L0773 (  128 B)  main.(*App).exportVideo.func1.4
// L0775-L0775 (  576 B)  main.(*App).exportVideo.func1.5
// L0779-L0794 ( 1216 B)  main.(*App).exportVideo.func1.6
// L0784-L0793 (  576 B)  main.(*App).exportVideo.func1.6.1
