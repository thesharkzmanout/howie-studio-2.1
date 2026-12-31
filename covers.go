// Recovered from Howie Studio (howiestudio/covers.go)
// Platforms: darwin, linux, windows
package main

import "image"

// main.turned (size: 24 bytes, platforms: darwin, linux, windows)
type turned struct {
	image.Image // +0x0
	o int // +0x10
}

// ============================================================================
// Recovered Function Map (16 symbols in covers.go)
// ============================================================================
// L0023-L0102 ( 1696 B)  main.makeCover
// L0060-L0090 (  960 B)  main.turnOf
// L0104-L0109 (  224 B)  main.turned.Bounds  func() image.Rectangle
// L0111-L0130 (  384 B)  main.turned.At  func(int, int) color.Color
// L0133-L0145 (  384 B)  main.readCover
//     L0138-L0138 (   64 B)  main.readCover.deferwrap1
// L0149-L0154 (  448 B)  main.putCover
//     L0154-L0154 (   64 B)  main.putCover.func1
// L0159-L0206 ( 2016 B)  main.editZip
// L0224-L0269 ( 1344 B)  main.(*App).art
//     L0253-L0268 (  640 B)  main.(*App).art.func1
// L0267-L0267 (   96 B)  main.(*App).art.func1.1
// L0273-L0286 (  512 B)  main.(*App).forgetArt
// L0289-L0323 ( 1952 B)  main.cutArt
// L0327-L0341 ( 1184 B)  main.(*Canvas).Stamp
// L0344-L0400 ( 3008 B)  main.sceneOf
