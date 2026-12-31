// Recovered from Howie Studio (howiestudio/fx2.go)
// Platforms: darwin, linux, windows
package main

// main.bounce (size: 272 bytes, platforms: darwin, linux, windows)
type bounce struct {
	d [2]*dly // +0x0
	lp [2]bq // +0x10
	t [2]hop // +0xe0
}

// main.hop (size: 24 bytes, platforms: darwin, linux, windows)
type hop struct {
	t float64 // +0x0
	was float64 // +0x8
	k float64 // +0x10
}

// main.latFn (size: 16 bytes, platforms: darwin, linux, windows)
type latFn struct {
	f fnFX // +0x0
	n int // +0x8
}

// main.spectral (size: 160 bytes, platforms: darwin, linux, windows)
type spectral struct {
	s *stft // +0x0
	nf []float64 // +0x8
	g []float64 // +0x20
	pw []float64 // +0x38
	tail []float64 // +0x50
	min [][]float64 // +0x68
	k int // +0x80
	mi int // +0x88
	mode int // +0x90
	first bool // +0x98
}

// main.tune (size: 256 bytes, platforms: darwin, linux, windows)
type tune struct {
	v *voicer // +0x0
	cur float64 // +0x8
	quiet int // +0x10
	g [3]vcGlide // +0x18
	out float64 // +0x90
	in float64 // +0x98
	ph float64 // +0xa0
	dl [2]*dly // +0xa8
	held float64 // +0xb8
	sm [2][2]float64 // +0xc0
	far [3]*glide // +0xe0
	mon bool // +0xf8
}

// main.voicefx (size: 40 bytes, platforms: darwin, linux, windows)
type voicefx struct {
	v *voicer // +0x0
	dl [2]*dly // +0x8
	mode int // +0x18
	held float64 // +0x20
}

// ============================================================================
// Recovered Function Map (175 symbols in fx2.go)
// ============================================================================
// L0014-L0014 (   96 B)  main.midiOf
// L0023-L0023 (  384 B)  main.newMod
// L0051-L0060 (  128 B)  main.(*tune).Latency  func([]float64) int
// L0065-L0075 (  288 B)  main.inScale
// L0077-L0091 (  832 B)  main.snapNote
// L0095-L0110 (  672 B)  main.diaShift
// L0126-L0230 ( 3136 B)  main.(*tune).Run  func([]float32, []float32, []float64, *FxCtx)
//     L0133-L0133 (   64 B)  main.(*tune).Run.func1
//     L0138-L0138 (   96 B)  main.(*tune).Run.func2
//     L0147-L0185 ( 1600 B)  main.(*tune).Run.func3
// L0233-L0257 (  672 B)  main.(*tune).leap
// L0270-L0270 (   32 B)  main.(*voicefx).Latency  func([]float64) int
// L0271-L0326 ( 2272 B)  main.(*voicefx).Run  func([]float32, []float32, []float64, *FxCtx)
// L0329-L0341 (  512 B)  main.(*voicefx).notes
//     L0333-L0333 (   32 B)  main.(*voicefx).notes.func1
// L0343-L0346 (   32 B)  main.b2f
// L0362-L0372 (  640 B)  main.newSpec
// L0374-L0374 (   32 B)  main.(*spectral).Latency  func([]float64) int
// L0375-L0434 (  480 B)  main.(*spectral).Run  func([]float32, []float32, []float64, *FxCtx)
//     L0383-L0433 ( 1856 B)  main.(*spectral).Run.func1
// L0444-L1177 (62304 B)  main.init.5
// L0444-L1177 (62304 B)  main.init.6
//     L0447-L0447 (   64 B)  main.init.5.func1.func1
//     L0447-L0447 (   64 B)  main.init.6.func1.func1
//     L0449-L0450 (  128 B)  main.init.5.func2
//     L0449-L0450 (  128 B)  main.init.6.func2
// L0450-L0468 ( 1120 B)  main.init.5.func2.1
// L0450-L0468 ( 1120 B)  main.init.6.func2.1
//     L0470-L0471 (  128 B)  main.init.5.func3
//     L0470-L0471 (  128 B)  main.init.6.func3
// L0471-L0486 (  896 B)  main.init.5.func3.1
// L0471-L0486 (  896 B)  main.init.6.func3.1
//     L0488-L0489 (  128 B)  main.init.5.func4
//     L0488-L0489 (  128 B)  main.init.6.func4
// L0489-L0499 (  832 B)  main.init.5.func4.1
// L0489-L0499 (  832 B)  main.init.6.func4.1
//     L0501-L0503 (  160 B)  main.init.5.func5
//     L0501-L0503 (  160 B)  main.init.6.func5
// L0503-L0524 ( 1056 B)  main.init.5.func5.1
// L0503-L0524 ( 1056 B)  main.init.6.func5.1
//     L0526-L0533 (  352 B)  main.init.5.func6
//     L0526-L0533 (  352 B)  main.init.6.func6
//     L0535-L0542 (  256 B)  main.init.5.func7
//     L0535-L0542 (  256 B)  main.init.6.func7
//     L0545-L0546 (  192 B)  main.init.5.func8
//     L0545-L0546 (  192 B)  main.init.6.func8
// L0546-L0552 (  768 B)  main.init.5.func8.1
// L0546-L0552 (  768 B)  main.init.6.func8.1
//     L0554-L0555 (  192 B)  main.init.5.func9
//     L0554-L0555 (  192 B)  main.init.6.func9
// L0555-L0561 (  768 B)  main.init.5.func9.1
// L0555-L0561 (  768 B)  main.init.6.func9.1
//     L0563-L0564 (  128 B)  main.init.5.func10
//     L0563-L0564 (  128 B)  main.init.6.func10
// L0564-L0573 (  480 B)  main.init.5.func10.1
// L0564-L0573 (  480 B)  main.init.6.func10.1
//     L0575-L0578 (  160 B)  main.init.5.func11
//     L0575-L0578 (  160 B)  main.init.6.func11
// L0578-L0594 (  928 B)  main.init.5.func11.1
// L0578-L0594 (  928 B)  main.init.6.func11.1
//     L0596-L0598 (  192 B)  main.init.5.func12
//     L0596-L0598 (  192 B)  main.init.6.func12
// L0598-L0616 ( 1344 B)  main.init.5.func12.1
// L0598-L0616 ( 1344 B)  main.init.6.func12.1
//     L0626-L0626 (  384 B)  main.init.5.func13
//     L0626-L0626 (  384 B)  main.init.6.func13
//     L0627-L0631 (  544 B)  main.init.5.func14
//     L0627-L0631 (  544 B)  main.init.6.func14
// L0631-L1207 ( 2624 B)  main.init.5.func14.1
// L0631-L1207 ( 2624 B)  main.init.6.func14.1
//     L0685-L0687 (  448 B)  main.init.5.func15
//     L0685-L0687 (  448 B)  main.init.6.func15
// L0687-L0713 ( 1504 B)  main.init.5.func15.1
// L0687-L0713 ( 1504 B)  main.init.6.func15.1
//     L0715-L0718 ( 1216 B)  main.init.5.func16
//     L0715-L0718 ( 1216 B)  main.init.6.func16
// L0718-L0731 (  864 B)  main.init.5.func16.1
// L0718-L0731 (  864 B)  main.init.6.func16.1
//     L0733-L0735 (  448 B)  main.init.5.func17
//     L0733-L0735 (  448 B)  main.init.6.func17
// L0735-L0750 (  800 B)  main.init.5.func17.1
// L0735-L0750 (  800 B)  main.init.6.func17.1
//     L0760-L0760 (  224 B)  main.init.5.func18
//     L0760-L0760 (  224 B)  main.init.6.func18
//     L0761-L0765 (  256 B)  main.init.5.func19
//     L0761-L0765 (  288 B)  main.init.6.func19
//     L0766-L0781 (  736 B)  main.init.5.func20
//     L0766-L0781 (  736 B)  main.init.6.func20
//     L0782-L0784 (  384 B)  main.init.5.func21
//     L0782-L0784 (  384 B)  main.init.6.func21
// L0784-L0792 ( 1568 B)  main.init.5.func21.1
// L0784-L0792 ( 1568 B)  main.init.6.func21.1
//     L0794-L0796 (  352 B)  main.init.5.func22
//     L0794-L0796 (  352 B)  main.init.6.func22
// L0796-L0802 ( 1024 B)  main.init.5.func22.1
// L0796-L0802 ( 1024 B)  main.init.6.func22.1
//     L0804-L0808 (  448 B)  main.init.5.func23
//     L0804-L0808 (  448 B)  main.init.6.func23
// L0808-L0829 ( 1824 B)  main.init.5.func23.1
// L0808-L0829 ( 1824 B)  main.init.6.func23.1
//     L0831-L0835 (  768 B)  main.init.5.func24
//     L0831-L0835 (  768 B)  main.init.6.func24
// L0835-L0848 ( 1280 B)  main.init.5.func24.1
// L0835-L0848 ( 1280 B)  main.init.6.func24.1
//     L0850-L0853 (  384 B)  main.init.5.func25
//     L0850-L0853 (  384 B)  main.init.6.func25
// L0853-L0870 ( 1184 B)  main.init.5.func25.1
// L0853-L0870 ( 1184 B)  main.init.6.func25.1
//     L0879-L0879 (  416 B)  main.init.5.func26
//     L0879-L0879 (  416 B)  main.init.6.func26
//     L0881-L0881 (  512 B)  main.init.5.func27
//     L0881-L0881 (  512 B)  main.init.6.func27
//     L0883-L0883 (  544 B)  main.init.5.func28
//     L0883-L0883 (  544 B)  main.init.6.func28
//     L0885-L0887 (  192 B)  main.init.5.func29
//     L0885-L0887 (  192 B)  main.init.6.func29
// L0887-L0895 (  640 B)  main.init.5.func29.1
// L0887-L0895 (  640 B)  main.init.6.func29.1
//     L0897-L0899 (  192 B)  main.init.5.func30
//     L0897-L0899 (  192 B)  main.init.6.func30
// L0899-L0922 ( 1152 B)  main.init.5.func30.1
// L0899-L0922 ( 1152 B)  main.init.6.func30.1
//     L0924-L0926 (  384 B)  main.init.5.func31
//     L0924-L0926 (  384 B)  main.init.6.func31
// L0926-L0961 ( 2912 B)  main.init.5.func31.1
// L0926-L0961 ( 2912 B)  main.init.6.func31.1
//     L0963-L0985 (  224 B)  main.init.5.func32
//     L0963-L0985 (  224 B)  main.init.6.func32
// L0966-L0985 ( 1376 B)  main.init.5.func32.1
// L0966-L0985 ( 1376 B)  main.init.6.func32.1
//     L0989-L0992 (  288 B)  main.init.5.func33
//     L0989-L0992 (  288 B)  main.init.6.func33
// L0992-L1003 (  672 B)  main.init.5.func33.1
// L0992-L1003 (  672 B)  main.init.6.func33.1
//     L1005-L1007 (  448 B)  main.init.5.func34
//     L1005-L1007 (  448 B)  main.init.6.func34
// L1007-L1019 (  512 B)  main.init.5.func34.1
// L1007-L1019 (  512 B)  main.init.6.func34.1
//     L1022-L1022 (   32 B)  main.init.5.func35
// L1022-L1042 (  736 B)  main.init.5.func35.1
//     L1022-L1022 (   32 B)  main.init.6.func35
// L1022-L1042 (  736 B)  main.init.6.func35.1
//     L1046-L1046 (   64 B)  main.init.5.func36
//     L1046-L1046 (   64 B)  main.init.6.func36
//     L1047-L1047 (   64 B)  main.init.5.func37
//     L1047-L1047 (   64 B)  main.init.6.func37
//     L1048-L1061 (  224 B)  main.init.5.func38
//     L1048-L1061 (  224 B)  main.init.6.func38
// L1051-L1061 (  608 B)  main.init.5.func38.1
// L1051-L1061 (  608 B)  main.init.6.func38.1
//     L1063-L1065 (  128 B)  main.init.5.func39
//     L1063-L1065 (  128 B)  main.init.6.func39
// L1065-L1071 (  576 B)  main.init.5.func39.1
// L1065-L1071 (  576 B)  main.init.6.func39.1
//     L1073-L1101 (  288 B)  main.init.5.func40
//     L1073-L1101 (  288 B)  main.init.6.func40
// L1077-L1100 (  960 B)  main.init.5.func40.1
// L1077-L1100 (  960 B)  main.init.6.func40.1
//     L1105-L1111 (  800 B)  main.init.5.func41
//     L1105-L1111 (  800 B)  main.init.6.func41
// L1111-L1131 ( 1600 B)  main.init.5.func41.1
// L1111-L1131 ( 1600 B)  main.init.6.func41.1
//     L1137-L1139 (  160 B)  main.init.5.func42
//     L1137-L1139 (  160 B)  main.init.6.func42
// L1139-L1157 (  896 B)  main.init.5.func42.1
// L1139-L1157 (  896 B)  main.init.6.func42.1
//     L1161-L1164 (  448 B)  main.init.5.func43
//     L1161-L1164 (  448 B)  main.init.6.func43
// L1164-L1175 ( 1088 B)  main.init.5.func43.1
// L1164-L1175 ( 1088 B)  main.init.6.func43.1
// L1184-L1184 (   32 B)  main.(*latFn).Latency  func([]float64) int
// L1185-L1185 (  192 B)  main.(*latFn).Run  func([]float32, []float32, []float64, *FxCtx)
// L1210-L1230 (  256 B)  main.(*hop).rd
// L1218-L1230 (  352 B)  main.(*hop).ln
// L1234-L1271 ( 2560 B)  main.(*bounce).run  func([]float32, []float32, []float64, *FxCtx)
