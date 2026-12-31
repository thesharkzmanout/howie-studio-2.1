// Recovered from Howie Studio (howiestudio/rigreg.go)
// Platforms: darwin, linux, windows
package main

// ============================================================================
// Recovered Function Map (78 symbols in rigreg.go)
// ============================================================================
// L0021-L0130 (49088 B)  main.init.15
// L0021-L0130 (49088 B)  main.init.17
//     L0025-L0025 (  448 B)  main.init.15.func3
//     L0025-L0025 (  448 B)  main.init.17.func3
//     L0027-L0027 (  448 B)  main.init.15.func4
//     L0027-L0027 (  448 B)  main.init.17.func4
//     L0029-L0040 (  512 B)  main.init.15.func5
//     L0029-L0040 (  512 B)  main.init.17.func5
//     L0041-L0051 (  416 B)  main.init.15.func6
//     L0041-L0051 (  416 B)  main.init.17.func6
//     L0052-L0053 (  128 B)  main.init.15.func7
//     L0052-L0053 (  128 B)  main.init.17.func7
// L0053-L0053 (   64 B)  main.init.15.func7.1
// L0053-L0053 (   64 B)  main.init.17.func7.1
//     L0055-L0056 (  128 B)  main.init.15.func8
//     L0055-L0056 (  128 B)  main.init.17.func8
// L0056-L0056 (  128 B)  main.init.15.func8.1
// L0056-L0056 (  128 B)  main.init.17.func8.1
//     L0059-L0059 (   64 B)  main.init.15.func9
//     L0059-L0059 (   64 B)  main.init.17.func9
//     L0061-L0061 (  352 B)  main.init.15.func10
//     L0061-L0061 (  352 B)  main.init.17.func10
//     L0063-L0063 (   64 B)  main.init.15.func11
//     L0063-L0063 (   64 B)  main.init.17.func11
//     L0064-L0064 (   64 B)  main.init.15.func12
//     L0064-L0064 (   64 B)  main.init.17.func12
//     L0066-L0066 (   64 B)  main.init.15.func13
//     L0066-L0066 (   64 B)  main.init.17.func13
//     L0072-L0074 (  224 B)  main.init.15.func14
//     L0072-L0074 (  224 B)  main.init.17.func14
// L0074-L0081 (  608 B)  main.init.15.func14.1
// L0074-L0081 (  608 B)  main.init.17.func14.1
//     L0083-L0085 (  128 B)  main.init.15.func15
//     L0083-L0085 (  128 B)  main.init.17.func15
// L0085-L0088 (  352 B)  main.init.15.func15.1
// L0085-L0088 (  352 B)  main.init.17.func15.1
//     L0091-L0091 (   64 B)  main.init.15.func16
//     L0091-L0091 (   64 B)  main.init.17.func16
//     L0094-L0094 (   64 B)  main.init.15.func17
//     L0094-L0094 (   64 B)  main.init.17.func17
//     L0096-L0096 (   64 B)  main.init.15.func18
//     L0096-L0096 (   64 B)  main.init.17.func18
//     L0097-L0097 (   64 B)  main.init.15.func19
//     L0097-L0097 (   64 B)  main.init.17.func19
//     L0098-L0098 (   64 B)  main.init.15.func20
//     L0098-L0098 (   64 B)  main.init.17.func20
//     L0102-L0102 (  384 B)  main.init.15.func21
//     L0102-L0102 (  384 B)  main.init.17.func21
//     L0103-L0103 (   64 B)  main.init.15.func22
//     L0103-L0103 (   64 B)  main.init.17.func22
//     L0105-L0105 (  256 B)  main.init.15.func23
//     L0105-L0105 (  256 B)  main.init.17.func23
//     L0106-L0106 (   64 B)  main.init.15.func24
//     L0106-L0106 (   64 B)  main.init.17.func24
//     L0107-L0108 (  224 B)  main.init.15.func25
//     L0107-L0108 (  224 B)  main.init.17.func25
// L0108-L0108 (   64 B)  main.init.15.func25.1
// L0108-L0108 (   96 B)  main.init.15.func25.2
// L0108-L0108 (   64 B)  main.init.17.func25.1
// L0108-L0108 (   96 B)  main.init.17.func25.2
//     L0111-L0112 (  352 B)  main.init.15.func26
//     L0111-L0112 (  352 B)  main.init.17.func26
//     L0115-L0115 (  384 B)  main.init.15.func27
//     L0115-L0115 (  384 B)  main.init.17.func27
//     L0117-L0117 (   96 B)  main.init.15.func28
//     L0117-L0117 (   96 B)  main.init.17.func28
//     L0118-L0118 (   64 B)  main.init.15.func29
//     L0118-L0118 (   64 B)  main.init.17.func29
//     L0120-L0120 (   64 B)  main.init.15.func30
//     L0120-L0120 (   64 B)  main.init.17.func30
//     L0121-L0121 (   64 B)  main.init.15.func31
//     L0121-L0121 (   64 B)  main.init.17.func31
//     L0123-L0123 (   64 B)  main.init.15.func32
//     L0123-L0123 (   64 B)  main.init.17.func32
//     L0126-L0126 (   64 B)  main.init.15.func33
//     L0126-L0126 (   64 B)  main.init.17.func33
//     L0128-L0128 (  384 B)  main.init.15.func34
//     L0128-L0128 (  384 B)  main.init.17.func34
