// Recovered from Howie Studio (howiestudio/match.go)
// Platforms: darwin, linux, windows
package main

// main.fitter (size: 200 bytes, platforms: darwin, linux, windows)
type fitter struct {
	defs []*FxDef // +0x0
	p [][]float64 // +0x18
	on []bool // +0x30
	l []float32 // +0x48
	r []float32 // +0x60
	want features // +0x78
	pre int // +0xa8
	bpm float64 // +0xb0
	key int // +0xb8
	scale int // +0xc0
}

// ============================================================================
// Recovered Function Map (41 symbols in match.go)
// ============================================================================
// L0032-L0056 ( 1376 B)  main.featuresOf
// L0060-L0080 (  768 B)  main.dist
// L0091-L0139 ( 1344 B)  main.lagOf
// L0158-L0176 ( 1376 B)  main.(*fitter).render
// L0178-L0182 (  512 B)  main.(*fitter).score
// L0199-L0586 (39168 B)  main.matchFX
//     L0283-L0320 ( 1408 B)  main.matchFX.func3
//     L0321-L0321 (  352 B)  main.matchFX.func4
//     L0322-L0322 (  320 B)  main.matchFX.func5
//     L0324-L0347 ( 1792 B)  main.matchFX.func6
// L0337-L0337 (  352 B)  main.matchFX.func6.1
//     L0337-L0337 (   64 B)  main.matchFX.func6.1.deferwrap1
//     L0351-L0370 ( 1600 B)  main.matchFX.func7
// L0359-L0359 (  192 B)  main.matchFX.func7.1
// L0366-L0366 (  192 B)  main.matchFX.func7.2
//     L0434-L0434 (  224 B)  main.matchFX.func9
//     L0434-L0434 (   64 B)  main.matchFX.func9.deferwrap1
//     L0470-L0482 ( 2944 B)  main.matchFX.func10
// L0477-L0477 (  128 B)  main.matchFX.func10.1
//     L0477-L0477 (  128 B)  main.matchFX.func10.func1
//     L0513-L0517 (  256 B)  main.matchFX.func13
//     L0539-L0539 (  224 B)  main.matchFX.func14
//     L0539-L0539 (   64 B)  main.matchFX.func14.deferwrap1
// L0590-L0677 ( 2656 B)  main.captureRoom
// L0681-L0712 ( 1184 B)  main.response
// L0723-L0757 (  992 B)  main.findEcho
// L0759-L0783 (  864 B)  main.findTail
// L0787-L0832 (  768 B)  main.detectTuning
//     L0788-L0814 ( 1248 B)  main.detectTuning.func1
// L0836-L0850 (  256 B)  main.closeness
// L0854-L0875 (  704 B)  main.(*App).matchDlg
//     L0860-L0874 (  640 B)  main.(*App).matchDlg.func1
// L0876-L0905 (  960 B)  main.(*App).match
//     L0886-L0904 ( 1056 B)  main.(*App).match.func1
// L0891-L0893 (   96 B)  main.(*App).match.func1.1
// L0899-L0899 (  256 B)  main.(*App).match.func1.2
// L0903-L0903 (  576 B)  main.(*App).match.func1.3
// L0906-L0930 ( 2176 B)  main.(*App).matched
//     L0912-L0920 (  512 B)  main.(*App).matched.func1
//     L0923-L0923 (  128 B)  main.(*App).matched.func2
// L0933-L0956 ( 1888 B)  main.addReference
