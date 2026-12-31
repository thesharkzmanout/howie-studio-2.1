// Recovered from Howie Studio (howiestudio/looks.go)
// Platforms: darwin, linux, windows
package main

// main.pan (size: 72 bytes, platforms: darwin, linux, windows)
type pan struct {
	a *App // +0x0
	t *Track // +0x8
	s *Slot // +0x10
	d *FxDef // +0x18
	x float64 // +0x20
	y float64 // +0x28
	w float64 // +0x30
	h float64 // +0x38
	set func(int) func(float64) // +0x40
}

// ============================================================================
// Recovered Function Map (57 symbols in looks.go)
// ============================================================================
// L0036-L0108 ( 4320 B)  main.init.10
// L0036-L0108 ( 4320 B)  main.init.9
//     L0065-L0078 (  448 B)  main.init.10.func1
//     L0065-L0078 (  448 B)  main.init.9.func1
//     L0079-L0084 (  320 B)  main.init.10.func2
//     L0079-L0084 (  320 B)  main.init.9.func2
// L0083-L0083 (  128 B)  main.init.10.func2.1
// L0083-L0083 (  128 B)  main.init.9.func2.1
//     L0085-L0092 (  256 B)  main.init.10.func3
//     L0085-L0092 (  256 B)  main.init.9.func3
//     L0093-L0103 (  448 B)  main.init.10.func4
//     L0093-L0103 (  448 B)  main.init.9.func4
//     L0108-L0126 (  960 B)  main.pedalPic.func1
// L0150-L0183 ( 1440 B)  main.guessLook
// L0189-L0189 (  256 B)  main.map.init.5
// L0283-L0303 (  864 B)  main.(*App).face
// L0314-L0339 ( 1728 B)  main.mainKnobs
// L0343-L0355 (  864 B)  main.wholeFace
// L0359-L0362 (  928 B)  main.map.init.6
// L0369-L0380 (  576 B)  main.(*pan).val
// L0382-L0382 (  160 B)  main.(*pan).tg
// L0385-L0444 ( 7232 B)  main.(*pan).item
//     L0393-L0397 (  416 B)  main.(*pan).item.func1
// L0396-L0396 (  256 B)  main.(*pan).item.func1.1
//     L0406-L0406 (  160 B)  main.(*pan).item.func2
// L0406-L0406 (   96 B)  main.(*pan).item.func2.1
//     L0412-L0414 (  128 B)  main.(*pan).item.func3
// L0413-L0413 (   96 B)  main.(*pan).item.func3.1
//     L0419-L0419 (   96 B)  main.(*pan).item.func4
//     L0426-L0426 (   96 B)  main.(*pan).item.func5
//     L0430-L0430 (  128 B)  main.(*pan).item.func6
// L0430-L0430 (  192 B)  main.(*pan).item.func6.1
//     L0435-L0435 (  128 B)  main.(*pan).item.func7
//     L0441-L0441 (   64 B)  main.(*pan).item.func8
// L0446-L0449 (  448 B)  main.(*pan).knob
// L0452-L0490 ( 3040 B)  main.(*pan).pick
//     L0482-L0488 (  608 B)  main.(*pan).pick.func1
// L0486-L0486 (   64 B)  main.(*pan).pick.func1.1
// L0493-L0549 ( 3264 B)  main.(*pan).timeBox
//     L0495-L0499 (  448 B)  main.(*pan).timeBox.func1
//     L0528-L0547 (  608 B)  main.(*pan).timeBox.func2
// L0550-L0560 (  896 B)  main.(*App).pickBox2
// L0563-L0573 ( 1824 B)  main.(*pan).num
// L0576-L0588 ( 1600 B)  main.(*pan).field
// L0591-L0608 ( 1824 B)  main.(*pan).bar
// L0611-L0637 ( 1696 B)  main.(*pan).under
// L0640-L0696 ( 3296 B)  main.(*pan).rows
// L0705-L0719 (  672 B)  main.(*App).faceW
// L0723-L0765 ( 1664 B)  main.(*App).knobsW
// L0768-L0914 ( 9088 B)  main.(*pan).draw  func()
//     L0835-L0846 ( 1376 B)  main.(*pan).draw.func1
//     L0855-L0855 (   96 B)  main.(*pan).draw.func2
//     L0860-L0860 (   96 B)  main.(*pan).draw.func3
//     L0865-L0869 (   96 B)  main.(*pan).draw.func4
// L0917-L0954 ( 4576 B)  main.(*pan).sliders
// L0957-L0981 ( 3360 B)  main.(*pan).deess
// L0984-L1004 (  704 B)  main.(*App).traceOf
